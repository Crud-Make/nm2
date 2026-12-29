package main

import (
	"context"
	"log/slog"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente"
	agctl "github.com/Crud-Make/nm2/api/internal/agente/controladoria"
	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/chat"
	"github.com/Crud-Make/nm2/api/internal/conhecimento"
	"github.com/Crud-Make/nm2/api/internal/controladoria"
	"github.com/Crud-Make/nm2/api/internal/midia"
	"github.com/Crud-Make/nm2/api/internal/orquestrador"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Teto da explicação do documento anexado na conversa com o agente (Thiago, 16/12/2026: "a IA lê mas não explica nada").
const (
	prazoExplicar  = 90 * time.Second
	tokensExplicar = 8000
	textoMaximo    = 200_000
	// pdfMaximoModelo cabe com folga nos 50 MB de arquivo por pedido da OpenAI (guia File inputs); maior vai como texto.
	pdfMaximoModelo = 20 << 20
)

const instrucoesExplicar = `Uma pessoa da equipe anexou este documento na conversa. Leia inteiro e explique em português
do Brasil, para quem vai trabalhar com ele: o que é o documento; quem são as partes ou pessoas citadas; os pontos
principais (pedidos, fatos, argumentos, decisões, valores); datas e prazos que aparecem; e o que parece pedir de
providência. Use só o que está no documento e diga quando algo não aparece; não invente. Análise jurídica é apoio:
lembre da revisão do advogado responsável quando opinar.`

// explicar manda o documento ao modelo (PDF e imagem inteiros; texto como texto) e devolve a explicação; vazio quando
// o tipo não dá para ler, o teto do mês estourou ou o modelo falhou: a pessoa ainda vê que o arquivo foi guardado.
func (o ouvidoComMemoria) explicar(ctx context.Context, quem sessao.Identidade, nome string, arquivo *midia.Parcial) string {
	if o.modelo == nil || o.teto.Estourado(ctx, quem.TenantID) {
		return ""
	}
	msg := ia.Mensagem{Papel: ia.PapelUsuario, Texto: "Arquivo: " + nome}
	tipo := arquivo.Mime(nome)
	if tipo == ia.TipoPDF && arquivo.Tamanho <= pdfMaximoModelo || ia.ImagemAceita(tipo, int(arquivo.Tamanho)) {
		dados, err := arquivo.Ler(pdfMaximoModelo)
		if err != nil {
			slog.WarnContext(ctx, "agente_interno.explicar_documento", "tenant_id", quem.TenantID.String(), "erro", err)
			return ""
		}
		msg.Imagens = []ia.Imagem{{Tipo: tipo, Dados: dados}}
	} else {
		// PDF acima do limite da API, Word, Excel e texto: vai só o começo do texto extraído.
		texto, err := conhecimento.TextoDoConteudo(ctx, arquivo.Conteudo())
		if err != nil {
			return ""
		}
		if r := []rune(texto); len(r) > textoMaximo {
			texto = string(r[:textoMaximo])
		}
		msg.Texto += "\n\n" + texto
	}
	ctx, cancelar := context.WithTimeout(ctx, prazoExplicar)
	defer cancelar()
	r, err := o.modelo.Conversar(ctx, ia.Pedido{Modelo: ia.ModeloConversa, Estavel: equipe.ContextoInterno + instrucoesExplicar,
		Mensagens: []ia.Mensagem{msg}, MaxTokens: tokensExplicar})
	o.teto.Somar(ctx, quem.TenantID, r.Uso.CustoCentavos)
	if err != nil {
		slog.WarnContext(ctx, "agente_interno.explicar_documento", "tenant_id", quem.TenantID.String(), "erro", err)
		return ""
	}
	return strings.TrimSpace(r.Texto)
}

// lancar passa o documento ao agente da controladoria (spec 077, item 4): ele acha ou cria a pasta e registra pendência;
// dentro do teto do Caco, o documento vai para a pasta em código mesmo que o modelo não chame a ferramenta. Sem pasta na
// tela, usa a última pasta usada pelo Caco com essa pessoa. Volta o que o agente diz, ou vazio.
// Acima do teto (spec 092) o que gravaria vira cartão, com a referência do anexo já guardado na base, e o agente avisa
// quando o documento ainda não está na pasta.
func (o ouvidoComMemoria) lancar(ctx context.Context, quem sessao.Identidade, pasta pgtype.UUID, anexo *equipe.Anexo, arquivo *midia.Parcial, explicacao string) (string, chat.Cartao) {
	if o.pasta == nil {
		return "", nil
	}
	nome := anexo.Nome
	chave := quem.TenantID.String() + "|" + quem.UsuarioID.String()
	if !pasta.Valid && o.ultimas != nil {
		if v, ok := o.ultimas.Load(chave); ok {
			pasta = v.(pgtype.UUID)
		}
	}
	pt := o.portaoDoAnexo(ctx, quem, pasta, anexo)
	if pt.Suspenso {
		return agente.TextoCacoSuspenso, nil
	}
	dados, err := arquivo.Ler(controladoria.AnexoMaximo) // acima do limite da pasta, fica só na memória do escritório
	if err != nil {
		slog.WarnContext(ctx, "agente_interno.lancar_controladoria", "tenant_id", quem.TenantID.String(), "erro", err)
		return "", nil
	}
	ctx = equipe.ComPortao(ctx, pt)
	if o.modelo == nil || o.teto.Estourado(ctx, quem.TenantID) {
		if pasta.Valid && equipe.Permite(ctx, "guardar_documento_automatico", equipe.NivelExecutivo) {
			if err := o.porta.GuardarDocumento(ctx, quem, pasta, "", nome, dados); err != nil {
				slog.WarnContext(ctx, "agente_interno.arquivar_sem_modelo", "tenant_id", quem.TenantID.String(), "erro", err)
			}
		}
		return "", nil
	}
	texto := "Anexei o arquivo " + nome + ". Lance na pasta do cliente.\n\nO que o documento diz:\n" + explicacao
	r, usada, err := o.pasta.LancarDocumento(ctx, equipe.Pedido{Quem: quem, Agora: time.Now(), ClienteID: pasta,
		Mensagens: []ia.Mensagem{{Papel: ia.PapelUsuario, Texto: texto}}}, agctl.Documento{Nome: nome, Dados: dados})
	o.teto.Somar(ctx, quem.TenantID, r.Uso.CustoCentavos)
	if usada.Valid && o.ultimas != nil {
		o.ultimas.Store(chave, usada)
	}
	if !usada.Valid {
		slog.WarnContext(ctx, "agente_interno.documento_sem_pasta", "tenant_id", quem.TenantID.String())
	}
	if err != nil {
		slog.WarnContext(ctx, "agente_interno.lancar_controladoria", "tenant_id", quem.TenantID.String(), "erro", err)
		return "", nil
	}
	return strings.TrimSpace(r.Texto), cartaoDe(quem, pt.Proposta)
}

// portaoDoAnexo é o portão do Caco (spec 092) com o anexo já guardado e a pasta, que vão no roteiro do cartão.
func (o ouvidoComMemoria) portaoDoAnexo(ctx context.Context, quem sessao.Identidade, pasta pgtype.UUID, anexo *equipe.Anexo) *equipe.Portao {
	pt := agente.PortaoDoCaco(ctx, o.porta.pool, quem.TenantID, "controladoria")
	if anexo.FonteID != "" {
		pt.Anexo = anexo
	}
	if pasta.Valid {
		pt.Cliente = pasta.String()
	}
	return pt
}

// cartaoDe grava o cartão da proposta na transação da mensagem do anexo; nil sem proposta.
func cartaoDe(quem sessao.Identidade, a *equipe.Acao) chat.Cartao {
	if a == nil {
		return nil
	}
	acao := *a
	return func(ctx context.Context, tx pgx.Tx, conversa, mensagem pgtype.UUID) (pgtype.UUID, error) {
		return orquestrador.CartaoDoAnexo(ctx, tx, quem, conversa, mensagem, acao, "controladoria")
	}
}

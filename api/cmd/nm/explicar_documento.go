package main

import (
	"context"
	"log/slog"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	agctl "github.com/Crud-Make/nm2/api/internal/agente/controladoria"
	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/conhecimento"
	"github.com/Crud-Make/nm2/api/internal/midia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Teto da explicação do documento anexado na conversa com o agente (Thiago, 16/12/2026: "a IA lê mas não explica nada").
const (
	prazoExplicar  = 90 * time.Second
	tokensExplicar = 8000
	textoMaximo    = 200_000
	// pdfMaximoModelo cabe nos 32 MB do pedido à Anthropic depois do base64; maior vai como texto.
	pdfMaximoModelo = 20 << 20
)

const instrucoesExplicar = `Uma pessoa da equipe anexou este documento na conversa. Leia inteiro e explique em português
do Brasil, para quem vai trabalhar com ele: o que é o documento; quem são as partes ou pessoas citadas; os pontos
principais (pedidos, fatos, argumentos, decisões, valores); datas e prazos que aparecem; e o que parece pedir de
providência. Use só o que está no documento e diga quando algo não aparece; não invente. Análise jurídica é apoio:
lembre da revisão do advogado responsável quando opinar.`

// explicar manda o documento ao modelo (PDF e imagem inteiros; texto como texto) e devolve a explicação; vazio quando
// o tipo não dá para ler, o teto do mês estourou ou o modelo falhou: a pessoa ainda vê que o arquivo foi guardado.
func (o ouvidoComMemoria) explicar(ctx context.Context, quem sessao.Identidade, nome string, dados []byte) string {
	if o.modelo == nil || o.teto.Estourado(ctx, quem.TenantID) {
		return ""
	}
	msg := ia.Mensagem{Papel: ia.PapelUsuario, Texto: "Arquivo: " + nome}
	tipo := midia.MimeDe(dados, nome)
	if tipo == ia.TipoPDF && len(dados) <= pdfMaximoModelo || ia.ImagemAceita(tipo, len(dados)) {
		msg.Imagens = []ia.Imagem{{Tipo: tipo, Dados: dados}}
	} else {
		// PDF acima do limite da API, Word, Excel e texto: vai só o começo do texto extraído.
		texto, err := conhecimento.TextoDe(ctx, dados)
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

// lancar passa o documento ao agente da controladoria (spec 077, item 4): ele acha ou cria a pasta, guarda e registra
// pendência sozinho; volta o que ele diz, ou vazio sem modelo, com o teto estourado ou na falha.
func (o ouvidoComMemoria) lancar(ctx context.Context, quem sessao.Identidade, pasta pgtype.UUID, nome string, dados []byte, explicacao string) string {
	if o.modelo == nil || o.pasta == nil || o.teto.Estourado(ctx, quem.TenantID) {
		return ""
	}
	texto := "Anexei o arquivo " + nome + ". Lance na pasta do cliente.\n\nO que o documento diz:\n" + explicacao
	r, err := o.pasta.Lancar(ctx, equipe.Pedido{Quem: quem, Agora: time.Now(), ClienteID: pasta,
		Mensagens: []ia.Mensagem{{Papel: ia.PapelUsuario, Texto: texto}}}, agctl.Documento{Nome: nome, Dados: dados})
	o.teto.Somar(ctx, quem.TenantID, r.Uso.CustoCentavos)
	if err != nil {
		slog.WarnContext(ctx, "agente_interno.lancar_controladoria", "tenant_id", quem.TenantID.String(), "erro", err)
		return ""
	}
	return strings.TrimSpace(r.Texto)
}

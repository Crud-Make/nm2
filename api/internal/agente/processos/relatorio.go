package processos

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/producao"
)

// AcaoRelatorio é o tipo do cartão do relatório (spec 111, item 4).
const AcaoRelatorio = "processos.relatorio"

// maxNarrativa é quanto o modelo escreve: o relatório inteiro tem que caber no cartão, que mostra o que será gravado.
const maxNarrativa = 900

const promptRelatorio = `Quando a pessoa pedir um relatório de um cliente, de um processo ou da operação, leia ver_dados_do_relatorio e depois chame
propor_relatorio com a sua narrativa: só o que os dados dizem, sem número que não esteja neles. Os dados, a data e as fontes
o sistema põe sozinho. Aceito no cartão, vira rascunho na Produção Jurídica; ninguém recebe nada.
`

const alvoDoRelatorio = `"alvo":{"type":"string","enum":["cliente","processo","operacao"]},
			"busca":{"type":"string","maxLength":100,"description":"nome ou CPF/CNPJ do cliente, número ou parte contrária do processo; vazio na operacao"}`

// Ferramentas do relatório (spec 111); entram com ComRelatorio.
var (
	VerDadosDoRelatorio = ia.Ferramenta{
		Nivel:     1,
		Nome:      "ver_dados_do_relatorio",
		Descricao: "Lê os dados que entram no relatório de um cliente, de um processo ou da operação do escritório; só leitura (spec 111)",
		Esquema:   json.RawMessage(`{"type":"object","additionalProperties":false,"required":["alvo"],"properties":{` + alvoDoRelatorio + `}}`),
	}
	ProporRelatorio = ia.Ferramenta{
		Nivel:     2,
		Nome:      "propor_relatorio",
		Descricao: "Propõe o relatório do cliente, do processo ou da operação, com os dados do sistema e a narrativa; só vira rascunho na Produção Jurídica quando a pessoa confirma no cartão (spec 111)",
		Esquema: json.RawMessage(`{"type":"object","additionalProperties":false,"required":["alvo","narrativa"],"properties":{` + alvoDoRelatorio + `,
			"narrativa":{"type":"string","minLength":20,"maxLength":900,"description":"texto corrido, só com o que ver_dados_do_relatorio devolveu"}}}`),
	}
)

// ComRelatorio liga o relatório; nomes é a porta do módulo usuario que a Produção usa para o autor do documento.
func (e *Equipe) ComRelatorio(nomes producao.Nomes) *Equipe { e.nomes = nomes; return e }

type entradaRelatorio struct{ Alvo, Busca, Narrativa string }

// dadosLidos é o que ver_dados_do_relatorio devolve ao modelo.
type dadosLidos struct {
	Dados  []string `json:"dados"`
	Titulo string   `json:"titulo"`
	de     relatorio
}

// AlvoDaConsulta diz ao registro de quem são os dados (spec 116, item 13); os da operação não são de um só.
func (d dadosLidos) AlvoDaConsulta() (tipo, id string) {
	return clienteOuProcesso(d.de.cliente, d.de.processo)
}

// clienteOuProcesso é o alvo do que se liga aos dois: de quem é diz mais que o processo.
func clienteOuProcesso(cliente, processo pgtype.UUID) (tipo, id string) {
	if cliente.Valid {
		return equipe.AlvoCliente, cliente.String()
	}
	return equipe.AlvoProcesso, processo.String()
}

type dadosRelatorio struct {
	Chave      pgtype.UUID `json:"chave"`
	Titulo     string      `json:"titulo"`
	Texto      string      `json:"texto"`
	ClienteID  pgtype.UUID `json:"clienteId"`
	ProcessoID pgtype.UUID `json:"processoId"`
}

func (v *vez) chamarRelatorio(ctx context.Context, ch ia.Chamada) ia.Resultado {
	t := v.p.Quem.TenantID
	if !v.p.Quem.Papel.Alcanca(papelDaEscrita) {
		return equipe.Recusar(ctx, ch.Nome, t, semPermissao)
	}
	var e entradaRelatorio
	if !ler(ch.Entrada, &e) {
		return equipe.Recusar(ctx, ch.Nome, t, "Entrada inválida: alvo é cliente, processo ou operacao.")
	}
	r, recusa, err := v.montarRelatorio(ctx, e)
	if err != nil {
		return equipe.Devolver(ctx, ch.Nome, t, nil, err, "Não consegui ler os dados do relatório agora.")
	}
	if recusa != "" {
		return equipe.Recusar(ctx, ch.Nome, t, recusa)
	}
	if ch.Nome == VerDadosDoRelatorio.Nome {
		return equipe.DevolverConteudo(ctx, ch.Nome, t, "dados do relatório", dadosLidos{Dados: r.dados, Titulo: r.titulo, de: r}, nil, "")
	}
	return v.proporRelatorio(ctx, ch, r, strings.TrimSpace(e.Narrativa))
}

// proporRelatorio junta os dados lidos agora com a narrativa; o cartão mostra o texto inteiro que será gravado.
func (v *vez) proporRelatorio(ctx context.Context, ch ia.Chamada, r relatorio, narrativa string) ia.Resultado {
	t := v.p.Quem.TenantID
	if v.acao != nil || equipe.JaPropos(ctx) {
		return equipe.Recusar(ctx, ch.Nome, t, "Já há uma proposta nesta resposta; a próxima vem depois da confirmação.")
	}
	if n := utf8.RuneCountInString(narrativa); n < 20 || n > maxNarrativa {
		return equipe.Recusar(ctx, ch.Nome, t, fmt.Sprintf("A narrativa vai de 20 a %d letras.", maxNarrativa))
	}
	if n := numeroSemFonte(narrativa, r.texto("")); n != "" {
		return equipe.Recusar(ctx, ch.Nome, t, "O número "+n+" da narrativa não está nos dados do relatório; escreva só com o que ver_dados_do_relatorio devolveu.")
	}
	d := dadosRelatorio{Chave: NovaChave(), Titulo: r.titulo, Texto: r.texto(narrativa), ClienteID: r.cliente, ProcessoID: r.processo}
	resumo := "Gravar em rascunho na Produção Jurídica, sem enviar a ninguém:\n\n" + d.Texto
	if utf8.RuneCountInString(resumo) > equipe.MaxResumo {
		return equipe.Recusar(ctx, ch.Nome, t, "O relatório não cabe no cartão; encurte a narrativa.")
	}
	b, err := json.Marshal(d)
	if err != nil {
		return equipe.Devolver(ctx, ch.Nome, t, nil, err, "Não consegui montar a proposta agora.")
	}
	v.acao = &equipe.Acao{Tipo: AcaoRelatorio, Resumo: resumo, Dados: b}
	equipe.Propor(ctx, v.acao)
	return equipe.Devolver(ctx, ch.Nome, t, map[string]string{"proposta": d.Titulo + ": o texto inteiro está no cartão e a pessoa confirma ali."}, nil, "")
}

var numeros = regexp.MustCompile(`\d+`)

// numeroSemFonte devolve o primeiro número da narrativa que não está nos dados.
// shortcut: não pega número por extenso, tratar se aparecer relatório com conta inventada em palavras.
func numeroSemFonte(narrativa, dados string) string {
	fonte := numeros.FindAllString(dados, -1)
	for _, n := range numeros.FindAllString(narrativa, -1) {
		if !slices.Contains(fonte, n) {
			return n
		}
	}
	return ""
}

// executarRelatorio grava o texto que a pessoa leu no cartão; a chave faz o aceite repetido devolver o mesmo rascunho.
func (e *Equipe) executarRelatorio(ctx context.Context, quem sessao.Identidade, ac equipe.Acao) (string, error) {
	if !quem.Papel.Alcanca(papelDaEscrita) {
		return "", ErrSemPermissao
	}
	var d dadosRelatorio
	if err := json.Unmarshal(ac.Dados, &d); err != nil || e.nomes == nil {
		return "", fmt.Errorf("ler ação %s: %w", ac.Tipo, errors.Join(err, producao.ErrPedidoInvalido))
	}
	doc, err := producao.GravarRelatorio(ctx, e.pool, e.nomes, quem.TenantID, producao.PedidoRedigir{Categoria: "outro", TipoDocumento: d.Titulo,
		Pedido: "relatório", ClienteID: d.ClienteID, ProcessoID: d.ProcessoID, AutorID: quem.UsuarioID, ChaveIdempotencia: "cartao:" + d.Chave.String()}, d.Texto)
	switch {
	case errors.Is(err, producao.ErrClienteNaoEncontrado), errors.Is(err, producao.ErrProcessoNaoEncontrado):
		return "", &equipe.NaoFeita{Motivo: "Não gravei o relatório: o cliente ou o processo não está mais no cadastro."}
	case err != nil:
		return "", &equipe.NaoFeita{Motivo: "Não gravei o relatório: deu erro. Tente de novo.", Causa: err}
	}
	return fmt.Sprintf("Relatório em rascunho: %q, em %s?documento=%s. Nada foi enviado.", doc.Nome, linkProducao, doc.ID), nil
}

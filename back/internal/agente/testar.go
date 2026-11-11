package agente

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/agente/internal/db"
	"github.com/Crud-Make/nm2/back/internal/conversa"
	"github.com/Crud-Make/nm2/back/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// Régua do teste (contrato: POST /v1/agentes/{papel}/testar).
const (
	mensagemMaxTeste = 2000
	versaoPublicada  = "publicada"
)

// ErrSemRascunho é testar o rascunho de um papel que não tem rascunho: vira 409.
var ErrSemRascunho = errors.New("não há rascunho para testar")

// ErrLimiteDoMes é testar com o teto do mês estourado: vira 409 (spec 023, cenário 8).
var ErrLimiteDoMes = errors.New("o limite do mês acabou")

// Teste é o que o turno faria com a mensagem de teste; nada foi enviado nem gravado (cenário 31).
type Teste struct {
	Respostas     []string        `json:"respostas"`
	Passaria      string          `json:"passaria,omitempty"`
	Escolha       *EscolhaDoTeste `json:"escolha,omitempty"` // ausente sem agentes criados ligados (spec 029, cenário 2)
	Vetos         []string        `json:"vetos"`
	Ferramentas   []string        `json:"ferramentas"`
	TokensEntrada int             `json:"tokensEntrada"`
	TokensSaida   int             `json:"tokensSaida"`
	CustoCentavos float64         `json:"custoCentavos"`
}

// Testar roda o motor real com a versão pedida do Atendimento ou de um criado; a leitura da versão termina antes da IA.
func (m *Modulo) Testar(ctx context.Context, tenant pgtype.UUID, chave, versao, mensagem string) (Teste, error) {
	if chave != PapelAtendimento && conferirPapel(chave) == nil {
		return Teste{}, ErrPapelInvalido
	}
	if versao != StatusRascunho && versao != versaoPublicada {
		return Teste{}, &ErroCampo{"versao", "rascunho ou publicada"}
	}
	if n := utf8.RuneCountInString(mensagem); n < 1 || n > mensagemMaxTeste {
		return Teste{}, &ErroCampo{"mensagem", fmt.Sprintf("de 1 a %d caracteres", mensagemMaxTeste)}
	}
	if m.turno == nil || !m.temChaveIA(ctx) {
		return Teste{}, ErrSemChaveIA
	}
	if m.consumo.bloqueado(ctx, tenant) {
		return Teste{}, ErrLimiteDoMes
	}
	p, err := m.versaoDoTeste(ctx, tenant, chave, versao)
	if err != nil {
		return Teste{}, err
	}
	var agente pgtype.UUID // zero: o Atendimento geral; o criado vem pelo id da chave, já conferida acima
	if chave != PapelAtendimento && agente.Scan(chave) != nil {
		return Teste{}, ErrPapelInvalido
	}
	return m.turno.ensaiar(ctx, tenant, agente, p, mensagem)
}

// ensaiar trata a mensagem como a primeira de uma conversa vazia de WhatsApp com a janela aberta e com a IA.
// O prazo é o de uma chamada ao modelo: passou dele, a tela mostra que a IA não respondeu.
// agente é o criado em teste; zero é o Atendimento geral.
func (t *Turno) ensaiar(ctx context.Context, tenant, agente pgtype.UUID, p db.LerPapelParaTurnoRow, mensagem string) (Teste, error) {
	ctx, cancelar := context.WithTimeout(ctx, ia.PrazoChamada)
	defer cancelar()
	agora := t.agora()
	c := conversa.Contexto{
		Atendimento: atendimentoIA, Canal: "whatsapp", JanelaAberta: true, Compromissos: []string{},
		Mensagens:       []conversa.MensagemDoContexto{{Direcao: "entrada", Tipo: "text", Autor: "cliente", Texto: mensagem, EnviadaEm: agora}},
		UltimaEntradaEm: agora,
	}
	e := &execucao{tenant: tenant, c: c, papel: p, agente: agente, inicio: agora, contaVeto: map[string]int{}, ensaio: true}
	e.rajada, e.audio = rajada(c.Mensagens)
	escolha, uso := t.escolhaDoTeste(ctx, tenant, e.rajada)
	e.somar(uso)
	err := t.conduzir(ctx, e)
	// O teste também gasta, inclusive quando falha (spec 023, cenário 1).
	t.consumo.somar(ctx, tenant, e.uso.CustoCentavos)
	if err != nil {
		return Teste{}, fmt.Errorf("ensaio do turno: %w", err)
	}
	r := Teste{
		Respostas: naoNulo(e.respostas), Vetos: naoNulo(e.vetos), Ferramentas: naoNulo(e.ferramentas),
		TokensEntrada: e.uso.Entrada, TokensSaida: e.uso.Saida, CustoCentavos: e.uso.CustoCentavos, Escolha: escolha,
	}
	if e.resultado == resultadoPassou {
		r.Passaria = e.motivo.texto
	}
	slog.InfoContext(ctx, "agente: teste do turno", "resultado", e.resultado, "motivo", e.motivo.codigo,
		"vetos", len(e.vetos), "tokens_entrada", r.TokensEntrada, "tokens_saida", r.TokensSaida, "custo_centavos", r.CustoCentavos)
	return r, nil
}

// versaoDoTeste lê a versão pedida do agente da chave; os papéis nascem aqui se ainda não existem (primeira execução).
func (m *Modulo) versaoDoTeste(ctx context.Context, tenant pgtype.UUID, chave, versao string) (db.LerPapelParaTurnoRow, error) {
	var c Chave
	var vs []db.LerVersoesAtuaisRow
	err := pgx.BeginFunc(ctx, m.pool, func(tx pgx.Tx) error {
		if err := GarantirPapeis(ctx, tx, tenant, m.nicho); err != nil {
			return err
		}
		var err error
		if c, err = chaveParaEscrever(ctx, tx, tenant, chave); err != nil {
			return err
		}
		if vs, err = db.New(tx).LerVersoesAtuais(ctx, tenant); err != nil {
			return fmt.Errorf("ler versões do teste: %w", err)
		}
		return nil
	})
	if err != nil {
		return db.LerPapelParaTurnoRow{}, err
	}
	for _, v := range vs {
		if v.AgenteID == c.ID && v.Status == versao {
			return db.LerPapelParaTurnoRow{Ligado: true, Versao: v.Numero, Instrucoes: v.Instrucoes, PalavrasPassagem: v.PalavrasPassagem}, nil
		}
	}
	if versao == StatusRascunho {
		return db.LerPapelParaTurnoRow{}, ErrSemRascunho
	}
	return db.LerPapelParaTurnoRow{}, fmt.Errorf("agente %s sem versão publicada", c.ID.String())
}

func (m *Modulo) testarHTTP(w http.ResponseWriter, r *http.Request) {
	var corpo struct {
		Mensagem string `json:"mensagem"`
		Versao   string `json:"versao"`
	}
	if !m.agenteDoCaminho(w, r) || !lerCorpo(w, r, corpoMaxTestar, &corpo) {
		return
	}
	tenant, _ := sessao.TenantID(r.Context())
	teste, err := m.Testar(r.Context(), tenant, r.PathValue("papel"), corpo.Versao, corpo.Mensagem)
	if err != nil {
		falharTeste(w, r, err)
		return
	}
	responder(w, http.StatusOK, teste)
}

// falharTeste: o erro do provedor vira 503 sem detalhe; o log leva só o erro, nunca a mensagem nem a resposta.
func falharTeste(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, ErrSemRascunho):
		sessao.Problema(w, http.StatusConflict, "Não há rascunho para testar")
	case errors.Is(err, ErrLimiteDoMes):
		sessao.Problema(w, http.StatusConflict, "O limite do mês acabou")
	case errors.Is(err, ia.ErrChaveRecusada), errors.Is(err, ia.ErrIndisponivel), errors.Is(err, context.DeadlineExceeded):
		slog.WarnContext(r.Context(), "agente: teste sem resposta do modelo", "erro", err)
		sessao.Problema(w, http.StatusServiceUnavailable, "O atendimento automático não respondeu; tente de novo em instantes")
	default:
		falhar(w, r, "testar", err)
	}
}

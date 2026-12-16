package minutas

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/minutas/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Consenso (spec 066-C): a mesma pergunta sobre a minuta vai a vários modelos em paralelo e uma síntese aponta acordos,
// divergências e a resposta recomendada. Nada é gravado na minuta; tokens e custo somam nela e no gasto da IA.

const (
	maxPerguntaConsenso = 4000
	maxTokensOpiniao    = 4000
	maxTokensSintese    = 4000
	corpoMaxConsenso    = 16 << 10
	prazoOpiniao        = 2 * time.Minute
	motivoTetoConsenso  = "O teto mensal de gasto da IA do escritório foi atingido."
)

// opinioesConsenso: só há o provedor da decisão 010 e a API recusa temperature, então a variedade vem do modelo e do esforço.
var opinioesConsenso = []struct{ nome, modelo, esforco string }{
	{"Sonnet (profundo)", ia.ModeloConversa, ia.EsforcoAlto},
	{"Sonnet (direto)", ia.ModeloConversa, ia.EsforcoBaixo},
	{"Haiku", ia.ModeloRapido, ia.EsforcoMedio},
}

const instrucoesOpiniao = `Você é um advogado brasileiro experiente. Responda à pergunta do colega sobre a minuta abaixo.
- Fundamente; não invente fato, lei, súmula ou julgado que você não tenha certeza de existir.
- Marcadores como [NOME_0001] substituem dados pessoais: copie-os exatamente como vieram.`

const instrucoesSintese = `Você recebe a mesma pergunta jurídica respondida por modelos diferentes. Compare as respostas e
responda SÓ com um objeto JSON, sem texto fora dele:
{"acordos": ["ponto em que as respostas concordam"], "divergencias": ["ponto em que discordam, dizendo quem diz o quê"], "recomendada": "a melhor resposta, consolidada"}
- Marcadores como [NOME_0001] substituem dados pessoais: copie-os exatamente como vieram.`

// ErrConsensoInvalido é a pergunta vazia ou longa demais: vira 422.
var ErrConsensoInvalido = errors.New("minutas: pergunta do consenso inválida")

// Opiniao é a resposta de um modelo; MotivoFalha diz por que ele ficou de fora.
type Opiniao struct {
	Modelo      string `json:"modelo"`
	Texto       string `json:"texto,omitempty"`
	MotivoFalha string `json:"motivoFalha,omitempty"`
}

// Consenso é o resultado: as opiniões e a síntese delas.
type Consenso struct {
	Opinioes     []Opiniao `json:"opinioes"`
	Acordos      []string  `json:"acordos"`
	Divergencias []string  `json:"divergencias"`
	Recomendada  string    `json:"recomendada"`
}

// LigarTeto entrega o teto de gasto da IA do escritório (spec 023) ao consenso.
func (m *Modulo) LigarTeto(t Teto) { m.teto = t }

// PedirConsenso roda a pergunta nos modelos em paralelo, fora de transação, e sintetiza com os que responderam.
func (m *Modulo) PedirConsenso(ctx context.Context, q Quem, id pgtype.UUID, pergunta string) (Consenso, error) {
	mi, err := m.acharDocumento(ctx, q, id)
	if err != nil {
		return Consenso{}, err
	}
	if n := utf8.RuneCountInString(strings.TrimSpace(pergunta)); n < 1 || utf8.RuneCountInString(pergunta) > maxPerguntaConsenso {
		return Consenso{}, ErrConsensoInvalido
	}
	if err := m.conferirChatDocumento(ctx, mi, pergunta); err != nil {
		return Consenso{}, err
	}
	if m.teto.Estourado != nil && m.teto.Estourado(ctx, q.TenantID) {
		return Consenso{}, ErrIAFora{Motivo: motivoTetoConsenso}
	}
	doc, err := lerVersaoAtual(ctx, db.New(m.pool), mi)
	if err != nil {
		return Consenso{}, err
	}
	// tarjarTrecho com o texto vazio só monta o anonimizador da minuta (terceiros também, se sigilosa).
	_, anon, err := m.tarjarTrecho(ctx, mi, "")
	if err != nil {
		return Consenso{}, err
	}
	pedido, err := anon.tarjarGuardado("Minuta:\n"+paragrafosNumerados(doc)+"\n\nPergunta:\n"+pergunta, "a pergunta")
	if err != nil {
		return Consenso{}, err
	}
	opinioes := m.ouvirModelos(ctx, mi, pedido)
	var boas []Opiniao
	for _, o := range opinioes {
		if o.MotivoFalha == "" {
			boas = append(boas, o)
		}
	}
	if len(boas) == 0 {
		return Consenso{}, ErrIAFora{Motivo: opinioes[0].MotivoFalha}
	}
	c := m.sintetizar(ctx, mi, pedido, boas)
	c.Opinioes = opinioes
	destarjar(&c, anon)
	slog.InfoContext(ctx, "minuta.consenso", "tenant_id", q.TenantID.String(), "minuta_id", id.String(), "modelos_ok", len(boas))
	return c, nil
}

// destarjar devolve os dados pessoais no lugar dos marcadores em tudo o que sai.
func destarjar(c *Consenso, anon *anonimizador) {
	for i := range c.Opinioes {
		c.Opinioes[i].Texto = anon.devolver(c.Opinioes[i].Texto)
	}
	for i := range c.Acordos {
		c.Acordos[i] = anon.devolver(c.Acordos[i])
	}
	for i := range c.Divergencias {
		c.Divergencias[i] = anon.devolver(c.Divergencias[i])
	}
	c.Recomendada = anon.devolver(c.Recomendada)
}

// ouvirModelos chama cada modelo na sua goroutine com prazo próprio; quem falha fica com o motivo.
func (m *Modulo) ouvirModelos(ctx context.Context, mi db.Minuta, pedido string) []Opiniao {
	saida := make([]Opiniao, len(opinioesConsenso))
	var wg sync.WaitGroup
	for i, o := range opinioesConsenso {
		wg.Go(func() {
			saida[i].Modelo = o.nome
			cctx, cancelar := context.WithTimeout(ctx, prazoOpiniao)
			defer cancelar()
			texto, err := m.chamarConsenso(cctx, mi, ia.Pedido{
				Modelo: o.modelo, Esforco: o.esforco, Estavel: instrucoesOpiniao, MaxTokens: maxTokensOpiniao,
				Mensagens: []ia.Mensagem{{Papel: ia.PapelUsuario, Texto: pedido}},
			})
			saida[i].Texto, saida[i].MotivoFalha = texto, motivoConsenso(err)
		})
	}
	wg.Wait()
	return saida
}

// sintetizar compara as opiniões; sem síntese (falha ou JSON torto), a recomendada é a primeira opinião e a divergência diz.
func (m *Modulo) sintetizar(ctx context.Context, mi db.Minuta, pedido string, boas []Opiniao) Consenso {
	var b strings.Builder
	b.WriteString(pedido)
	for _, o := range boas {
		fmt.Fprintf(&b, "\n\n--- Resposta de %s ---\n%s", o.Modelo, o.Texto)
	}
	cctx, cancelar := context.WithTimeout(ctx, prazoOpiniao)
	defer cancelar()
	texto, err := m.chamarConsenso(cctx, mi, ia.Pedido{
		Modelo: ia.ModeloConversa, Esforco: ia.EsforcoMedio, Estavel: instrucoesSintese, MaxTokens: maxTokensSintese,
		Mensagens: []ia.Mensagem{{Papel: ia.PapelUsuario, Texto: b.String()}},
	})
	var c Consenso
	if err == nil && json.Unmarshal([]byte(jsonDoTexto(texto)), &c) == nil && c.Recomendada != "" {
		c.Acordos, c.Divergencias = append([]string{}, c.Acordos...), append([]string{}, c.Divergencias...) // nunca null
		return c
	}
	return Consenso{Acordos: []string{}, Divergencias: []string{"A síntese não saiu; segue a resposta de " + boas[0].Modelo + "."},
		Recomendada: boas[0].Texto}
}

// jsonDoTexto tira o que vier antes da primeira chave e depois da última (cerca de código, por exemplo).
func jsonDoTexto(s string) string {
	i, j := strings.Index(s, "{"), strings.LastIndex(s, "}")
	if i < 0 || j < i {
		return s
	}
	return s[i : j+1]
}

// chamarConsenso chama o modelo e soma o uso na minuta e no gasto do escritório, inclusive da chamada que falhou.
func (m *Modulo) chamarConsenso(ctx context.Context, mi db.Minuta, p ia.Pedido) (string, error) {
	r, err := m.modelo.Conversar(ctx, p)
	// Somar com contexto próprio: o prazo da chamada pode ter vencido e o gasto precisa ficar.
	sctx, cancelar := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancelar()
	if errSoma := m.somarUso(sctx, mi.TenantID, mi.ID, r.Uso); errSoma != nil {
		slog.WarnContext(ctx, "minutas: somar uso do consenso", "minuta_id", mi.ID.String(), "erro", errSoma)
	}
	if m.teto.Somar != nil {
		m.teto.Somar(sctx, mi.TenantID, r.Uso.CustoCentavos)
	}
	return r.Texto, err
}

// motivoConsenso traduz o erro no motivo que o advogado lê; nil vira vazio.
func motivoConsenso(err error) string {
	if err == nil {
		return ""
	}
	if motivo, ok := motivoIA(err); ok {
		return string(motivo)
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return "O modelo demorou demais e ficou de fora."
	}
	return "O modelo falhou e ficou de fora."
}

func (m *Modulo) consensoHTTP(w http.ResponseWriter, r *http.Request) {
	id, ok := idDaRota(w, r)
	if !ok {
		return
	}
	var c struct {
		Pergunta string `json:"pergunta"`
	}
	if !lerJSON(w, r, &c) {
		return
	}
	res, err := m.PedirConsenso(r.Context(), quemDe(r), id, c.Pergunta)
	var fora ErrIAFora
	sobrou, temDado := errors.AsType[ErrDadoPessoalSobrou](err)
	switch {
	case temDado:
		problemaComDetalhe(w, http.StatusUnprocessableEntity, "dado pessoal na pergunta", sobrou.Error())
	case errors.As(err, &fora):
		problemaComDetalhe(w, http.StatusServiceUnavailable, "provedor de ia indisponivel", fora.Motivo)
	case errors.Is(err, ErrConsensoInvalido), errors.Is(err, ErrPedidoGrande):
		sessao.Problema(w, http.StatusUnprocessableEntity, "pergunta fora do limite")
	case err != nil:
		responderErro(w, r, "pedir consenso", err)
	default:
		responder(w, http.StatusOK, res)
	}
}

// gastarIA põe o custo de uma chamada no gasto de IA do mês (spec 023), inclusive a que falhou; o prazo da chamada pode
// ter vencido e o gasto precisa ficar.
func (m *Modulo) gastarIA(ctx context.Context, tenant pgtype.UUID, uso ia.Uso) {
	if m.teto.Somar != nil && uso.CustoCentavos > 0 {
		m.teto.Somar(context.WithoutCancel(ctx), tenant, uso.CustoCentavos)
	}
}

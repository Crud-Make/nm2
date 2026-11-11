package processo

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// maxSugestoes é o slice(0, 4) do NM ONE (processo-insights/index.ts:158).
const maxSugestoes = 4

// Sugestao é uma ação proposta; só o advogado a dispara (processo-insights/index.ts:18-20).
type Sugestao struct {
	Titulo   string `json:"titulo"`
	Detalhe  string `json:"detalhe"`
	Urgencia string `json:"urgencia"`
	Tipo     string `json:"tipo"`
}

// Insights é a leitura do processo pela IA (schema InsightsDoProcesso).
type Insights struct {
	Situacao                string     `json:"situacao"`
	NivelAtencao            string     `json:"nivelAtencao"`
	OQueAUltimaExige        *string    `json:"oQueAUltimaMovimentacaoExige"`
	PrazoAparente           *string    `json:"prazoAparente"`
	CabeCeleridade          bool       `json:"cabeCeleridade"`
	JustificativaCeleridade *string    `json:"justificativaCeleridade"`
	Sugestoes               []Sugestao `json:"sugestoes"`
	ObservacaoFinal         *string    `json:"observacaoFinal"`
	DiasParado              int        `json:"diasParado"`
	GeradoEm                time.Time  `json:"geradoEm"`
}

// insightsDaIA é o JSON pedido no prompt, em snake_case como no NM ONE.
type insightsDaIA struct {
	Situacao                string     `json:"situacao"`
	NivelAtencao            string     `json:"nivel_atencao"`
	OQueAUltimaExige        *string    `json:"o_que_a_ultima_movimentacao_exige"`
	PrazoAparente           *string    `json:"prazo_aparente"`
	CabeCeleridade          bool       `json:"cabe_celeridade"`
	JustificativaCeleridade *string    `json:"justificativa_celeridade"`
	Sugestoes               []Sugestao `json:"sugestoes"`
	ObservacaoFinal         *string    `json:"observacao_final"`
}

// AnalisarProcesso lê a ficha do processo do tenant e pede a leitura à IA; nada é gravado (spec 055, parte A).
func (a *Assistente) AnalisarProcesso(ctx context.Context, b Banco, tenant, id pgtype.UUID, agora time.Time) (Insights, error) {
	f, err := VerFicha(ctx, b, tenant, id)
	if err != nil {
		return Insights{}, err
	}
	var d insightsDaIA
	p := Pedido{Onde: "insights", Instrucao: instrucaoInsights, Contexto: contextoDosInsights(f, agora), MaxTokens: 1400}
	if err := a.PedirJSON(ctx, tenant, p, &d); err != nil {
		return Insights{}, err
	}
	return normalizarInsights(d, f.DiasParado, agora), nil
}

// normalizarInsights corta em 4 sugestões e põe os enums no lugar, como a blindagem do NM ONE (index.ts:156-158).
func normalizarInsights(d insightsDaIA, diasParado int, agora time.Time) Insights {
	sug := make([]Sugestao, 0, maxSugestoes)
	for _, s := range d.Sugestoes {
		if len(sug) == maxSugestoes {
			break
		}
		s.Urgencia = umDe(s.Urgencia, "baixa", "alta", "media", "baixa")
		s.Tipo = umDe(s.Tipo, "acompanhamento", "providencia", "prazo", "celeridade", "acompanhamento")
		sug = append(sug, s)
	}
	return Insights{
		Situacao: d.Situacao, NivelAtencao: umDe(d.NivelAtencao, "baixa", "alta", "media", "baixa"),
		OQueAUltimaExige: d.OQueAUltimaExige, PrazoAparente: d.PrazoAparente, CabeCeleridade: d.CabeCeleridade,
		JustificativaCeleridade: d.JustificativaCeleridade, Sugestoes: sug, ObservacaoFinal: d.ObservacaoFinal,
		DiasParado: diasParado, GeradoEm: agora,
	}
}

func insightsHTTP(b Banco, a *Assistente) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := processoDaRota(w, r, b)
		if !ok {
			return
		}
		tenant, _ := sessao.TenantID(r.Context())
		ins, err := a.AnalisarProcesso(r.Context(), b, tenant, id, time.Now())
		if e, eia := errors.AsType[*ErroIA](err); eia {
			slog.WarnContext(r.Context(), "ia do processo: sem resposta", "motivo", e.Motivo, "erro", e.causa)
			ProblemaIA(w, e.Motivo)
			return
		}
		if err != nil {
			falhar(w, r, "insights do processo", err)
			return
		}
		responder(w, ins)
	}
}

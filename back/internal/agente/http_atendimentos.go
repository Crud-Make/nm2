package agente

import (
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/conversa"
	"github.com/Crud-Make/nm2/back/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/back/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// rotasAtendimentos são as rotas da aba Atendimentos (spec 024); o x-limites de cada uma está no contrato.
func (m *Modulo) rotasAtendimentos(v sessao.Validador) []rota.Rota {
	return []rota.Rota{
		{Metodo: http.MethodGet, Caminho: "/v1/atendimentos",
			Handler: sessao.Proteger(v, sessao.Atendente, limite.Novo(120, time.Minute), m.listarAtendimentosHTTP)},
		{Metodo: http.MethodGet, Caminho: "/v1/atendimentos/resumo",
			Handler: sessao.Proteger(v, sessao.Atendente, limite.Novo(120, time.Minute), m.resumoAtendimentosHTTP)},
		{Metodo: http.MethodGet, Caminho: "/v1/atendimentos/{id}",
			Handler: sessao.Proteger(v, sessao.Atendente, limite.Novo(120, time.Minute), m.verAtendimentoHTTP)},
	}
}

type atendimentoJSON struct {
	ID          string     `json:"id"`
	ConversaID  string     `json:"conversaId"`
	Contato     string     `json:"contato"`
	IniciadoEm  time.Time  `json:"iniciadoEm"`
	TerminadoEm *time.Time `json:"terminadoEm,omitempty"`
	Resultado   string     `json:"resultado"`
	Motivo      string     `json:"motivo"`
	Versao      int32      `json:"versao,omitempty"`
	Vetos       []string   `json:"vetos"`
	Ferramentas []string   `json:"ferramentas"`
}

type mensagemDoAtendimentoJSON struct {
	Texto string    `json:"texto"`
	Tipo  string    `json:"tipo"`
	Em    time.Time `json:"em"`
}

type atendimentoDetalheJSON struct {
	atendimentoJSON
	MensagensDoCliente []mensagemDoAtendimentoJSON `json:"mensagensDoCliente"`
	MensagensDoAgente  []mensagemDoAtendimentoJSON `json:"mensagensDoAgente"`
}

func (m *Modulo) listarAtendimentosHTTP(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	f := FiltroAtendimentos{Resultado: q.Get("resultado"), Depois: q.Get("depois")}
	if c := q.Get("conversa"); c != "" && f.Conversa.Scan(c) != nil {
		sessao.Problema(w, http.StatusBadRequest, "conversa invalida")
		return
	}
	if !agenteDoFiltro(w, r, &f.Agente) {
		return
	}
	tenant, _ := sessao.TenantID(r.Context())
	p, err := m.ListarAtendimentos(r.Context(), tenant, f)
	if err != nil {
		falharAtendimentos(w, r, "listar atendimentos", err)
		return
	}
	itens := make([]atendimentoJSON, 0, len(p.Itens))
	for _, a := range p.Itens {
		itens = append(itens, atendimentoParaJSON(a))
	}
	corpo := map[string]any{"itens": itens}
	if p.Proximo != "" {
		corpo["proximo"] = p.Proximo
	}
	responder(w, http.StatusOK, corpo)
}

func (m *Modulo) verAtendimentoHTTP(w http.ResponseWriter, r *http.Request) {
	var id pgtype.UUID
	if id.Scan(r.PathValue("id")) != nil {
		sessao.Problema(w, http.StatusBadRequest, "id invalido")
		return
	}
	tenant, _ := sessao.TenantID(r.Context())
	d, err := m.VerAtendimento(r.Context(), tenant, id)
	if err != nil {
		falharAtendimentos(w, r, "ver atendimento", err)
		return
	}
	responder(w, http.StatusOK, atendimentoDetalheJSON{atendimentoJSON: atendimentoParaJSON(d.Atendimento),
		MensagensDoCliente: mensagensParaJSON(d.DoCliente), MensagensDoAgente: mensagensParaJSON(d.DoAgente)})
}

func (m *Modulo) resumoAtendimentosHTTP(w http.ResponseWriter, r *http.Request) {
	var agente pgtype.UUID
	if !agenteDoFiltro(w, r, &agente) {
		return
	}
	tenant, _ := sessao.TenantID(r.Context())
	s, err := m.ResumirAtendimentos(r.Context(), tenant, agente)
	if err != nil {
		falharAtendimentos(w, r, "resumo dos atendimentos", err)
		return
	}
	corpo := map[string]any{"dias": s.Dias, "total": s.Total, "vetos": s.Vetos, "ferramentas": s.Ferramentas,
		"porResultado": map[string]int{"respondeu": s.Respondeu, "passou": s.Passou, "filtrado": s.Filtrado, "falhou": s.Falhou}}
	// Sem base de cálculo, o campo some: a tela mostra "sem dado", nunca 0 (spec 052, cenário 4).
	for nome, v := range map[string]*float64{"primeiraRespostaMedioSegundos": s.PrimeiraRespostaMedia,
		"primeiraRespostaMedianaSegundos": s.PrimeiraRespostaMediana, "conhecimentoPctBom": s.ConhecimentoPctBom} {
		if v != nil {
			corpo[nome] = *v
		}
	}
	responder(w, http.StatusOK, corpo)
}

func atendimentoParaJSON(a Atendimento) atendimentoJSON {
	j := atendimentoJSON{ID: a.ID.String(), ConversaID: a.Conversa.String(), Contato: a.Contato, IniciadoEm: a.Inicio,
		Resultado: a.Resultado, Motivo: a.Motivo, Versao: a.Versao, Vetos: a.Vetos, Ferramentas: a.Ferramentas}
	if !a.Fim.IsZero() {
		j.TerminadoEm = &a.Fim
	}
	return j
}

func mensagensParaJSON(ms []conversa.MensagemDoTurno) []mensagemDoAtendimentoJSON {
	js := make([]mensagemDoAtendimentoJSON, 0, len(ms))
	for _, m := range ms {
		js = append(js, mensagemDoAtendimentoJSON{Texto: m.Texto, Tipo: m.Tipo, Em: m.Em})
	}
	return js
}

func falharAtendimentos(w http.ResponseWriter, r *http.Request, onde string, err error) {
	switch {
	case errors.Is(err, ErrAtendimentoNaoExiste):
		sessao.Problema(w, http.StatusNotFound, "atendimento nao encontrado")
	case errors.Is(err, ErrCursorInvalido), errors.Is(err, ErrFiltroInvalido):
		sessao.Problema(w, http.StatusBadRequest, "filtro invalido")
	default:
		slog.ErrorContext(r.Context(), "agente: "+onde, "erro", err)
		sessao.Problema(w, http.StatusInternalServerError, "erro interno")
	}
}

// agenteDoFiltro lê o ?agente= (spec 029); ausente = todos. false = o 400 já foi escrito. Agente de outro escritório
// não dá erro: a consulta é do tenant da sessão e volta vazia.
func agenteDoFiltro(w http.ResponseWriter, r *http.Request, agente *pgtype.UUID) bool {
	if a := r.URL.Query().Get("agente"); a != "" && agente.Scan(a) != nil {
		sessao.Problema(w, http.StatusBadRequest, "agente invalido")
		return false
	}
	return true
}

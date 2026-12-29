package conhecimento

import (
	"errors"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Limites do contrato para a decisão da direção.
const (
	corpoDecisao    = 65536
	perguntaEditada = 1000
	respostaEditada = 8000
	motivoMaximo    = 500
)

// RotasPropostas são as da fila do que ensinaram ao Caco (spec 112): só a direção.
func (s *Servico) RotasPropostas(v sessao.Validador) []rota.Rota {
	adm := func(porMinuto int, h http.HandlerFunc) http.HandlerFunc {
		return sessao.Proteger(v, sessao.Admin, limite.Novo(porMinuto, time.Minute), h)
	}
	const base = "/v1/conhecimento/propostas"
	return []rota.Rota{
		{Metodo: http.MethodGet, Caminho: base, Handler: adm(120, s.listarPropostasHTTP)},
		{Metodo: http.MethodGet, Caminho: base + "/{id}/parecidos", Handler: adm(30, s.parecidosHTTP)},
		{Metodo: http.MethodPost, Caminho: base + "/{id}/aprovar", Handler: cortarCorpo(corpoDecisao, adm(60, s.aprovarPropostaHTTP))},
		{Metodo: http.MethodPost, Caminho: base + "/{id}/recusar", Handler: cortarCorpo(corpoDecisao, adm(60, s.recusarPropostaHTTP))},
	}
}

func (s *Servico) listarPropostasHTTP(w http.ResponseWriter, r *http.Request) {
	tenant, _ := sessao.TenantID(r.Context())
	itens, err := s.ListarPropostas(r.Context(), tenant, r.URL.Query().Get("historico") == "true")
	if err != nil {
		falhar(w, r, "listar propostas", err)
		return
	}
	responder(w, http.StatusOK, map[string]any{"itens": itens})
}

func (s *Servico) parecidosHTTP(w http.ResponseWriter, r *http.Request) {
	id, ok := idDoCaminho(w, r)
	if !ok {
		return
	}
	tenant, _ := sessao.TenantID(r.Context())
	itens, err := s.Parecidos(r.Context(), tenant, id)
	if err != nil {
		falhar(w, r, "parecidos da proposta", err)
		return
	}
	responder(w, http.StatusOK, map[string]any{"itens": itens})
}

func (s *Servico) aprovarPropostaHTTP(w http.ResponseWriter, r *http.Request) {
	var corpo struct {
		Pergunta  string  `json:"pergunta"`
		Resposta  string  `json:"resposta"`
		Substitui string  `json:"substitui"`
		ValeAte   *string `json:"valeAte"`
	}
	id, ok := s.lerDecisao(w, r, &corpo)
	if !ok {
		return
	}
	if utf8.RuneCountInString(corpo.Pergunta) > perguntaEditada || utf8.RuneCountInString(corpo.Resposta) > respostaEditada {
		sessao.Problema(w, http.StatusBadRequest, "dados invalidos")
		return
	}
	valeAte, frase := lerSituacao(situacaoOficial, corpo.ValeAte, time.Now())
	if frase == "" && valeAte.Valid && valeAte.Time.Format(formatoData) < time.Now().In(fusoSP).Format(formatoData) {
		frase = "A data em que deixa de valer já passou."
	}
	if frase != "" {
		recusar(w, frase)
		return
	}
	quem, _ := sessao.Ler(r.Context())
	err := s.AprovarProposta(r.Context(), quem, id, Decisao{Pergunta: corpo.Pergunta, Resposta: corpo.Resposta, Substitui: corpo.Substitui, ValeAte: valeAte})
	if err != nil {
		falharDecisao(w, r, "aprovar proposta", err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Servico) recusarPropostaHTTP(w http.ResponseWriter, r *http.Request) {
	var corpo struct {
		Motivo string `json:"motivo"`
	}
	id, ok := s.lerDecisao(w, r, &corpo)
	if !ok {
		return
	}
	corpo.Motivo = strings.TrimSpace(corpo.Motivo)
	if corpo.Motivo == "" || utf8.RuneCountInString(corpo.Motivo) > motivoMaximo {
		sessao.Problema(w, http.StatusBadRequest, "dados invalidos")
		return
	}
	quem, _ := sessao.Ler(r.Context())
	if err := s.RecusarProposta(r.Context(), quem, id, corpo.Motivo); err != nil {
		falharDecisao(w, r, "recusar proposta", err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func falharDecisao(w http.ResponseWriter, r *http.Request, onde string, err error) {
	switch {
	case errors.Is(err, errJaDecidida):
		sessao.Problema(w, http.StatusConflict, "Esta proposta já foi decidida")
	case errors.Is(err, errSubstituidoFoi):
		sessao.Problema(w, http.StatusConflict, "O que seria substituído já não vale; abra a proposta de novo")
	case errors.Is(err, errCitaCaso):
		recusar(w, "O texto cita cliente, processo ou tarefa restrita. Tire isso para valer para todo o escritório.")
	default:
		falhar(w, r, onde, err)
	}
}

// lerDecisao confere a proposta antes de ler o corpo: a de outro escritório dá 404 sem olhar o que veio.
func (s *Servico) lerDecisao(w http.ResponseWriter, r *http.Request, corpo any) (pgtype.UUID, bool) {
	id, ok := idDoCaminho(w, r)
	if !ok {
		return id, false
	}
	tenant, _ := sessao.TenantID(r.Context())
	if _, err := lerProposta(r.Context(), s.pool, tenant, id); err != nil {
		falhar(w, r, "ler proposta", err)
		return id, false
	}
	return id, lerJSON(w, r, corpo)
}

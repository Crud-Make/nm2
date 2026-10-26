package conhecimento

import (
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// PapelAtendimento é o único papel com materiais hoje (contrato, enum de papel).
const PapelAtendimento = "atendimento"

type trechoJSON struct {
	Conteudo string  `json:"conteudo"`
	Nota     float64 `json:"nota"`
	Fonte    string  `json:"fonte"`
}

func (s *Servico) buscarHTTP(w http.ResponseWriter, r *http.Request) {
	var corpo struct {
		Pergunta string `json:"pergunta"`
		Papel    string `json:"papel"`
		Limite   *int   `json:"limite"`
	}
	if !lerJSON(w, r, &corpo) {
		return
	}
	limite := limitePadrao
	if corpo.Limite != nil {
		limite = *corpo.Limite
	}
	n := utf8.RuneCountInString(strings.TrimSpace(corpo.Pergunta))
	if n == 0 || n > perguntaMaxima || limite < 1 || limite > limiteMaximo || corpo.Papel != "" && corpo.Papel != PapelAtendimento {
		sessao.Problema(w, http.StatusBadRequest, "dados invalidos")
		return
	}
	tenant, _ := sessao.TenantID(r.Context())
	res, err := s.Buscar(r.Context(), tenant, corpo.Papel, corpo.Pergunta, limite)
	if err != nil {
		falhar(w, r, "buscar", err)
		return
	}
	itens := make([]trechoJSON, 0, len(res.Itens))
	for _, t := range res.Itens {
		itens = append(itens, trechoJSON(t))
	}
	resposta := map[string]any{"itens": itens, "limiar": res.Limiar}
	if res.MelhorNota != nil {
		resposta["melhorNota"] = *res.MelhorNota
	}
	responder(w, http.StatusOK, resposta)
}

func (s *Servico) fontesDoAgenteHTTP(w http.ResponseWriter, r *http.Request) {
	tenant, _ := sessao.TenantID(r.Context())
	ids, err := s.FontesDoAgente(r.Context(), tenant, r.PathValue("papel"))
	if err != nil {
		falhar(w, r, "ler fontes do agente", err)
		return
	}
	responder(w, http.StatusOK, map[string]any{"fonteIds": textos(ids)})
}

func (s *Servico) definirFontesHTTP(w http.ResponseWriter, r *http.Request) {
	var corpo struct {
		FonteIDs []pgtype.UUID `json:"fonteIds"`
	}
	if !lerJSON(w, r, &corpo) {
		return
	}
	if corpo.FonteIDs == nil || len(corpo.FonteIDs) > 200 || repetido(corpo.FonteIDs) {
		sessao.Problema(w, http.StatusBadRequest, "dados invalidos")
		return
	}
	tenant, _ := sessao.TenantID(r.Context())
	if err := s.DefinirFontesDoAgente(r.Context(), tenant, r.PathValue("papel"), corpo.FonteIDs); err != nil {
		falhar(w, r, "definir fontes do agente", err)
		return
	}
	responder(w, http.StatusOK, map[string]any{"fonteIds": textos(corpo.FonteIDs)})
}

func textos(ids []pgtype.UUID) []string {
	saida := make([]string, 0, len(ids))
	for _, id := range ids {
		saida = append(saida, id.String())
	}
	return saida
}

func repetido(ids []pgtype.UUID) bool {
	vistos := make(map[[16]byte]bool, len(ids))
	for _, id := range ids {
		if vistos[id.Bytes] {
			return true
		}
		vistos[id.Bytes] = true
	}
	return false
}

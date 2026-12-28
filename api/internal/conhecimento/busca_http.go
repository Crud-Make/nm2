package conhecimento

import (
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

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
	if n == 0 || n > perguntaMaxima || limite < 1 || limite > limiteMaximo || corpo.Papel != "" && corpo.Papel != agente.PapelAtendimento {
		sessao.Problema(w, http.StatusBadRequest, "dados invalidos")
		return
	}
	tenant, _ := sessao.TenantID(r.Context())
	res, err := s.Buscar(r.Context(), tenant, corpo.Papel, corpo.Pergunta, limite, false)
	if err != nil {
		falhar(w, r, "buscar", err)
		return
	}
	// O modo ID volta até 30 trechos; a rota segue o contrato (até limite, no máximo 10).
	resposta := map[string]any{"itens": res.Itens[:min(len(res.Itens), limite)], "limiar": res.Limiar}
	if res.MelhorNota != nil {
		resposta["melhorNota"] = *res.MelhorNota
	}
	if res.SoPorPalavra {
		resposta["soPorPalavra"] = true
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
	tenant, _ := sessao.TenantID(r.Context())
	if _, err := s.agenteParaEscrever(r.Context(), tenant, r.PathValue("papel")); err != nil { // 404 antes do corpo
		falhar(w, r, "definir fontes do agente", err)
		return
	}
	if !lerJSON(w, r, &corpo) {
		return
	}
	if corpo.FonteIDs == nil || len(corpo.FonteIDs) > maxFontesAgente || repetido(corpo.FonteIDs) {
		sessao.Problema(w, http.StatusBadRequest, "dados invalidos")
		return
	}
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

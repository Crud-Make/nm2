package historico

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// recusarConsulta traduz o erro do caso de uso no status do contrato e audita a falha sem conteúdo.
func (m *Modulo) recusarConsulta(w http.ResponseWriter, r *http.Request, quem sessao.Identidade, ferramenta, base string, err error) {
	var ambiguo ErrFiltroAmbiguo
	switch {
	case errors.As(err, &ambiguo):
		m.auditarFalha(r, quem, ferramenta, base, "erro", "filtro_ambiguo")
		w.Header().Set("Content-Type", "application/problem+json")
		w.WriteHeader(http.StatusUnprocessableEntity)
		_ = json.NewEncoder(w).Encode(map[string]any{"status": http.StatusUnprocessableEntity, // cliente que já foi embora não é erro
			"title": "filtro ambiguo ou inexistente", "campo": ambiguo.Campo, "candidatos": naoNulos(ambiguo.Candidatos)})
	case errors.Is(err, ErrBaseAtualRestrita):
		m.auditarFalha(r, quem, ferramenta, base, "negada", "base_atual_restrita")
		sessao.Problema(w, http.StatusForbidden, "as tarefas de hoje so podem ser consultadas por administradores ate a area ser identificada")
	case errors.Is(err, ErrConsultaInvalida), errors.Is(err, ErrCursorInvalido):
		m.auditarFalha(r, quem, ferramenta, base, "erro", "consulta_invalida")
		sessao.Problema(w, http.StatusBadRequest, "consulta invalida")
	case errors.Is(err, ErrPermissoesMudaram):
		m.auditarFalha(r, quem, ferramenta, base, "negada", "permissoes_mudaram")
		sessao.Problema(w, http.StatusConflict, "as permissoes mudaram; refaca a consulta")
	case errors.Is(err, ErrNaoEncontrado):
		m.auditarFalha(r, quem, ferramenta, base, "negada", "nao_encontrado")
		sessao.Problema(w, http.StatusNotFound, "nao encontrado")
	default:
		slog.ErrorContext(r.Context(), "historico: consulta", "ferramenta", ferramenta, "erro", err)
		m.auditarFalha(r, quem, ferramenta, base, "erro", "erro_interno")
		sessao.Problema(w, http.StatusInternalServerError, "erro interno")
	}
}

// parametrosDe guarda a consulta normalizada: entidade, base, fotografia, agrupamento, ordem e os filtros já
// resolvidos nos valores do arquivo (nunca o texto livre da pessoa).
func parametrosDe(c Consulta, filtros map[string]any) json.RawMessage {
	b, err := json.Marshal(map[string]any{"entidade": c.Entidade, "base": c.Base, "fotografiaId": c.FotografiaID,
		"agruparPor": c.AgruparPor, "ordenar": c.Ordenar, "filtros": filtros})
	if err != nil {
		return nil
	}
	return b
}

func (m *Modulo) auditarOK(r *http.Request, quem sessao.Identidade, ferramenta string, parametros json.RawMessage,
	base string, foto *FotografiaDaConsulta, total int, assinatura string, ids []string) {
	if m.auditar == nil {
		return
	}
	a := Auditoria{Ferramenta: ferramenta, Resultado: "ok", Itens: len(ids), Fontes: ids, Origem: "http",
		Parametros: parametros, Base: base, Assinatura: assinatura}
	if assinatura != "" {
		a.Total = &total
	}
	if foto != nil {
		var id pgtype.UUID
		if id.Scan(foto.ID) == nil {
			a.FotografiaID = id
		}
	}
	m.auditar(r.Context(), quem, a)
}

func (m *Modulo) auditarFalha(r *http.Request, quem sessao.Identidade, ferramenta, base, resultado, motivo string) {
	if m.auditar == nil {
		return
	}
	m.auditar(r.Context(), quem, Auditoria{Ferramenta: ferramenta, Resultado: resultado, Motivo: motivo,
		Origem: "http", Base: base})
}

package agenda

import (
	"log/slog"
	"net/http"

	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// verAgenda é o GET /v1/agenda.
func (m *Modulo) verAgenda(w http.ResponseWriter, r *http.Request) {
	quem, _ := sessao.Ler(r.Context())
	e, err := m.VerAgenda(r.Context(), quem.TenantID)
	if err != nil {
		falhar(w, r, "ver agenda", err)
		return
	}
	corpo := map[string]string{"status": e.Status}
	if e.CalendarioID != "" {
		corpo["calendarioId"], corpo["calendarioNome"] = e.CalendarioID, e.CalendarioNome
	}
	responder(w, http.StatusOK, corpo)
}

// conectar é o GET /v1/agenda/google/conectar: leva o admin ao consentimento do Google.
func (m *Modulo) conectar(w http.ResponseWriter, r *http.Request) {
	quem, _ := sessao.Ler(r.Context())
	http.Redirect(w, r, m.URLConexao(quem), http.StatusFound)
}

// retorno é o GET /v1/agenda/google/retorno: o front só vê o redirecionamento para /agenda?conexao=ok|erro.
func (m *Modulo) retorno(w http.ResponseWriter, r *http.Request) {
	quem, _ := sessao.Ler(r.Context())
	consulta := r.URL.Query()
	if err := m.conferir(quem.SessaoID, consulta.Get("state")); err != nil {
		sessao.Problema(w, http.StatusBadRequest, "state invalido")
		return
	}
	destino := "/agenda?conexao=ok"
	if consulta.Get("error") != "" || consulta.Get("code") == "" {
		destino = "/agenda?conexao=erro"
	} else if err := m.ConcluirConexao(r.Context(), quem, consulta.Get("state"), consulta.Get("code")); err != nil {
		falhaNaConexao(r, err)
		destino = "/agenda?conexao=erro"
	}
	http.Redirect(w, r, destino, http.StatusFound)
}

// calendarios é o GET /v1/agenda/calendarios.
func (m *Modulo) calendarios(w http.ResponseWriter, r *http.Request) {
	quem, _ := sessao.Ler(r.Context())
	itens, err := m.ListarCalendarios(r.Context(), quem.TenantID)
	if err != nil {
		falhar(w, r, "listar calendários", err)
		return
	}
	saida := make([]map[string]any, 0, len(itens))
	for _, c := range itens {
		saida = append(saida, map[string]any{"id": c.ID, "nome": c.Nome, "principal": c.Principal})
	}
	responder(w, http.StatusOK, map[string]any{"itens": saida})
}

// escolherCalendario é o PUT /v1/agenda/calendario.
func (m *Modulo) escolherCalendario(w http.ResponseWriter, r *http.Request) {
	var corpo struct {
		CalendarioID string `json:"calendarioId"`
	}
	if !lerCorpo(w, r, &corpo) {
		return
	}
	if corpo.CalendarioID == "" {
		sessao.Problema(w, http.StatusBadRequest, "calendarioId obrigatorio")
		return
	}
	quem, _ := sessao.Ler(r.Context())
	if err := m.EscolherCalendario(r.Context(), quem.TenantID, corpo.CalendarioID); err != nil {
		falhar(w, r, "escolher calendário", err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// falhaNaConexao registra por que a conexão não fechou; o admin só vê conexao=erro.
func falhaNaConexao(r *http.Request, err error) {
	slog.WarnContext(r.Context(), "agenda: concluir conexão", "erro", err)
}

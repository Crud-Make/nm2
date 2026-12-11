package agenda

import (
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agenda/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

type reuniaoJSON struct {
	ID         string    `json:"id"`
	ConversaID string    `json:"conversaId"`
	Inicio     time.Time `json:"inicio"`
	Fim        time.Time `json:"fim"`
	Status     string    `json:"status"`
	MarcadaPor string    `json:"marcadaPor"`
	Link       string    `json:"link,omitempty"`
}

func paraJSON(r db.Reunio) reuniaoJSON {
	return reuniaoJSON{ID: r.ID.String(), ConversaID: r.ConversaID.String(), Inicio: r.Inicio.Time, Fim: r.Fim.Time,
		Status: r.Status, MarcadaPor: r.MarcadaPor, Link: r.Link}
}

// horariosLivres é o GET /v1/agenda/horarios-livres?de=&ate=.
func (m *Modulo) horariosLivres(w http.ResponseWriter, r *http.Request) {
	de, ok1 := instanteOpcional(w, r, "de")
	ate, ok2 := instanteOpcional(w, r, "ate")
	if !ok1 || !ok2 {
		return
	}
	var usuario pgtype.UUID
	if u := r.URL.Query().Get("usuarioId"); u != "" && usuario.Scan(u) != nil {
		sessao.Problema(w, http.StatusBadRequest, "usuarioId invalido")
		return
	}
	quem, _ := sessao.Ler(r.Context())
	itens, err := m.HorariosLivresDaPessoa(r.Context(), quem.TenantID, usuario, de, ate)
	if err != nil {
		falhar(w, r, "horários livres", err)
		return
	}
	saida := make([]map[string]time.Time, 0, len(itens))
	for _, h := range itens {
		saida = append(saida, map[string]time.Time{"inicio": h.Inicio, "fim": h.Fim})
	}
	responder(w, http.StatusOK, map[string]any{"itens": saida})
}

func instanteOpcional(w http.ResponseWriter, r *http.Request, nome string) (*time.Time, bool) {
	texto := r.URL.Query().Get(nome)
	if texto == "" {
		return nil, true
	}
	t, err := time.Parse(time.RFC3339, texto)
	if err != nil {
		sessao.Problema(w, http.StatusBadRequest, nome+" invalido")
		return nil, false
	}
	return &t, true
}

// listarReunioes é o GET /v1/conversas/{id}/reunioes.
func (m *Modulo) listarReunioes(w http.ResponseWriter, r *http.Request) {
	id, ok := idDaRota(w, r)
	if !ok {
		return
	}
	quem, _ := sessao.Ler(r.Context())
	itens, err := m.ListarReunioes(r.Context(), quem.TenantID, id)
	if err != nil {
		falhar(w, r, "listar reuniões", err)
		return
	}
	saida := make([]reuniaoJSON, 0, len(itens))
	for _, it := range itens {
		saida = append(saida, paraJSON(it))
	}
	responder(w, http.StatusOK, map[string]any{"itens": saida})
}

// marcarReuniao é o POST /v1/conversas/{id}/reunioes.
func (m *Modulo) marcarReuniao(w http.ResponseWriter, r *http.Request) {
	id, ok := idDaRota(w, r)
	if !ok {
		return
	}
	quem, _ := sessao.Ler(r.Context())
	// A conversa de outro escritório dá 404 antes de o corpo ser lido (gate de tenant).
	if err := m.conversaDoTenant(r.Context(), db.New(m.pool), quem.TenantID, id); err != nil {
		falhar(w, r, "buscar conversa", err)
		return
	}
	var corpo struct {
		Inicio            time.Time   `json:"inicio"`
		ChaveIdempotencia pgtype.UUID `json:"chaveIdempotencia"`
	}
	if !lerCorpo(w, r, &corpo) {
		return
	}
	if corpo.Inicio.IsZero() || !corpo.ChaveIdempotencia.Valid {
		sessao.Problema(w, http.StatusBadRequest, "inicio e chaveIdempotencia obrigatorios")
		return
	}
	reuniao, err := m.Marcar(r.Context(), PedidoMarcar{
		TenantID: quem.TenantID, ConversaID: id, Inicio: corpo.Inicio, Chave: corpo.ChaveIdempotencia,
	})
	if err != nil {
		falhar(w, r, "marcar reunião", err)
		return
	}
	responder(w, http.StatusCreated, paraJSON(reuniao))
}

// desmarcarReuniao é o DELETE /v1/reunioes/{id}.
func (m *Modulo) desmarcarReuniao(w http.ResponseWriter, r *http.Request) {
	id, ok := idDaRota(w, r)
	if !ok {
		return
	}
	quem, _ := sessao.Ler(r.Context())
	reuniao, err := m.Desmarcar(r.Context(), quem.TenantID, id)
	if err != nil {
		falhar(w, r, "desmarcar reunião", err)
		return
	}
	responder(w, http.StatusOK, paraJSON(reuniao))
}

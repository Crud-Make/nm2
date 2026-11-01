package temporeal

import (
	"slices"

	"github.com/jackc/pgx/v5/pgtype"
)

// TipoPresenca é o aviso de entrar ou sair de online; só memória, sem NOTIFY (decisão 016).
const TipoPresenca = "chat.presenca"

// Publicar entrega um aviso só de memória (chat.digitando) ao tenant dele, sem gravar e sem NOTIFY (decisão 016).
func (h *Hub) Publicar(a Aviso) {
	if !a.TenantID.Valid {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	h.entregar(a)
}

// Online devolve quem do tenant tem ao menos um stream aberto neste processo (decisão 016).
func (h *Hub) Online(tenantID pgtype.UUID) []pgtype.UUID {
	h.mu.Lock()
	defer h.mu.Unlock()
	ids := make([]pgtype.UUID, 0, len(h.online[tenantID]))
	for id := range h.online[tenantID] {
		ids = append(ids, id)
	}
	slices.SortFunc(ids, func(a, b pgtype.UUID) int { return slices.Compare(a.Bytes[:], b.Bytes[:]) })
	return ids
}

// entrar soma um stream do usuário; o primeiro avisa chat.presenca. Lock já tomado; sem usuário não conta.
func (h *Hub) entrar(tenantID, usuarioID pgtype.UUID) {
	if !usuarioID.Valid {
		return
	}
	if h.online[tenantID] == nil {
		h.online[tenantID] = map[pgtype.UUID]int{}
	}
	h.online[tenantID][usuarioID]++
	if h.online[tenantID][usuarioID] == 1 {
		h.entregar(Aviso{TenantID: tenantID, Tipo: TipoPresenca, UsuarioID: usuarioID})
	}
}

// sair tira um stream do usuário; o último avisa chat.presenca. Lock já tomado.
func (h *Hub) sair(tenantID, usuarioID pgtype.UUID) {
	if h.online[tenantID][usuarioID] == 0 {
		return
	}
	h.online[tenantID][usuarioID]--
	if h.online[tenantID][usuarioID] > 0 {
		return
	}
	delete(h.online[tenantID], usuarioID)
	if len(h.online[tenantID]) == 0 {
		delete(h.online, tenantID)
	}
	h.entregar(Aviso{TenantID: tenantID, Tipo: TipoPresenca, UsuarioID: usuarioID})
}

package chat

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/chat/internal/db"
)

// Participante é uma pessoa da conversa no painel (item 17).
type Participante struct {
	UsuarioID string    `json:"usuarioId"`
	Nome      string    `json:"nome"`
	Admin     bool      `json:"admin"`
	EntrouEm  time.Time `json:"entrouEm"`
}

// ListarParticipantes devolve quem está na conversa; a rota já conferiu que quem pede participa.
// Quem saiu da equipe ou não tem nome aparece como "Colaborador", como na direta.
func ListarParticipantes(ctx context.Context, b Banco, nomes Nomes, tenant, conversa pgtype.UUID) ([]Participante, error) {
	linhas, err := db.New(b).ListarParticipantes(ctx, db.ListarParticipantesParams{TenantID: tenant, ConversaID: conversa})
	if err != nil {
		return nil, fmt.Errorf("listar participantes: %w", err)
	}
	ids := make([]pgtype.UUID, 0, len(linhas))
	for _, l := range linhas {
		ids = append(ids, l.UsuarioID)
	}
	achados, err := nomes(ctx, tenant, ids)
	if err != nil {
		return nil, fmt.Errorf("nomes dos participantes: %w", err)
	}
	out := make([]Participante, 0, len(linhas))
	for _, l := range linhas {
		nome := achados[l.UsuarioID]
		if nome == "" {
			nome = "Colaborador"
		}
		out = append(out, Participante{UsuarioID: l.UsuarioID.String(), Nome: nome, Admin: l.Admin, EntrouEm: l.EntrouEm.Time})
	}
	return out, nil
}

func verParticipantesHTTP(b Transacional, nomes Nomes) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, quem, ok := conversaDoCaminho(w, r, b)
		if !ok {
			return
		}
		ps, err := ListarParticipantes(r.Context(), b, nomes, quem.TenantID, id)
		if err != nil {
			falhar(w, r, "listar participantes", err)
			return
		}
		responder(w, http.StatusOK, map[string]any{"itens": ps})
	}
}

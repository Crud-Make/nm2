package chat

import (
	"context"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/chat/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

const maxNovosParticipantes = 200

// AdicionarParticipantes põe pessoas da equipe na conversa (item 18): qualquer participante pode; direta e a do agente não recebem.
// Quem já está fica como está; só avisa chat.conversa quando alguém entrou.
func AdicionarParticipantes(ctx context.Context, b Transacional, nomes Nomes, quem sessao.Identidade, conversa pgtype.UUID, ids []pgtype.UUID) error {
	tipo, err := tipoDe(ctx, b, quem.TenantID, conversa)
	if err != nil {
		return err
	}
	switch tipo {
	case "direta":
		return &ErrRegra{"Conversa direta não recebe participantes"}
	case tipoAgente:
		return &ErrRegra{"A conversa com o agente não recebe participantes"}
	}
	if _, err := conferirUsuarios(ctx, nomes, quem.TenantID, ids); err != nil {
		return err
	}
	err = eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		q := db.New(tx)
		n, err := q.IncluirParticipantes(ctx, db.IncluirParticipantesParams{TenantID: quem.TenantID, ConversaID: conversa, Usuarios: ids, Admins: []pgtype.UUID{}})
		if err != nil || n == 0 {
			return err
		}
		return q.Avisar(ctx, db.AvisarParams{TenantID: quem.TenantID, ConversaID: conversa, Tipo: avisoConversa})
	})
	return embrulhar("adicionar participantes", err)
}

type corpoParticipantes struct {
	UsuarioIDs []string `json:"usuarioIds"`
}

func participantesHTTP(b Transacional, nomes Nomes) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, quem, ok := conversaDoCaminho(w, r, b)
		if !ok {
			return
		}
		var c corpoParticipantes
		if !lerCorpo(w, r, &c) {
			return
		}
		ids, ok := uuids(c.UsuarioIDs)
		if !ok {
			sessao.Problema(w, http.StatusBadRequest, "Dados do chat inválidos")
			return
		}
		if len(ids) == 0 || len(ids) > maxNovosParticipantes {
			sessao.Problema(w, http.StatusUnprocessableEntity, "Escolha de 1 a 200 pessoas")
			return
		}
		if err := AdicionarParticipantes(r.Context(), b, nomes, quem, id, ids); err != nil {
			falhar(w, r, "adicionar participantes", err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

// uuids converte a lista do corpo; um id inválido reprova a lista toda.
func uuids(textos []string) ([]pgtype.UUID, bool) {
	ids := make([]pgtype.UUID, 0, len(textos))
	for _, t := range textos {
		var id pgtype.UUID
		if id.Scan(t) != nil {
			return nil, false
		}
		ids = append(ids, id)
	}
	return ids, true
}

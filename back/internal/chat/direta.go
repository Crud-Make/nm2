package chat

import (
	"context"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/chat/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// AbrirDireta devolve a direta com a pessoa ou cria uma, os dois como admin (item 6); criada diz se nasceu agora.
// O UNIQUE de par_direto faz duas chamadas ao mesmo tempo darem uma conversa só.
func AbrirDireta(ctx context.Context, b Transacional, nomes Nomes, quem sessao.Identidade, outro pgtype.UUID) (Conversa, bool, error) {
	if outro == quem.UsuarioID {
		return Conversa{}, false, &ErrRegra{"Escolha outra pessoa da equipe"}
	}
	if _, err := conferirUsuarios(ctx, nomes, quem.TenantID, []pgtype.UUID{outro}); err != nil {
		return Conversa{}, false, err
	}
	dupla := []pgtype.UUID{quem.UsuarioID, outro}
	var aberta db.AbrirDiretaRow
	err := eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		q := db.New(tx)
		var err error
		aberta, err = q.AbrirDireta(ctx, db.AbrirDiretaParams{TenantID: quem.TenantID, ParDireto: pgtype.Text{String: parDireto(quem.UsuarioID, outro), Valid: true}, CriadoPor: quem.UsuarioID})
		if err != nil || !aberta.Criada {
			return err
		}
		p := db.IncluirParticipantesParams{TenantID: quem.TenantID, ConversaID: aberta.ID, Usuarios: dupla, Admins: dupla}
		if _, err := q.IncluirParticipantes(ctx, p); err != nil {
			return err
		}
		return q.Avisar(ctx, db.AvisarParams{TenantID: quem.TenantID, ConversaID: aberta.ID, Tipo: avisoConversa})
	})
	if err != nil {
		return Conversa{}, false, fmt.Errorf("abrir direta: %w", err)
	}
	if aberta.Criada {
		medirConversaCriada(ctx, "direta", false)
	}
	c, err := Ver(ctx, b, nomes, quem, aberta.ID)
	return c, aberta.Criada, err
}

// parDireto são os dois ids em ordem: a mesma dupla dá sempre o mesmo texto, quem quer que abra.
func parDireto(a, b pgtype.UUID) string {
	x, y := a.String(), b.String()
	if y < x {
		x, y = y, x
	}
	return x + ":" + y
}

func diretaHTTP(b Transacional, nomes Nomes) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var corpo struct {
			UsuarioID string `json:"usuarioId"`
		}
		var outro pgtype.UUID
		if !lerCorpo(w, r, &corpo) {
			return
		}
		if outro.Scan(corpo.UsuarioID) != nil {
			sessao.Problema(w, http.StatusBadRequest, "Dados do chat inválidos")
			return
		}
		quem, _ := sessao.Ler(r.Context())
		c, criada, err := AbrirDireta(r.Context(), b, nomes, quem, outro)
		if err != nil {
			falhar(w, r, "abrir direta", err)
			return
		}
		status := http.StatusOK
		if criada {
			status = http.StatusCreated
		}
		responder(w, status, c)
	}
}

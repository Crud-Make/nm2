package funil

import (
	"context"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/funil/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// palpites são os selos da triagem (item 18).
var palpites = map[string]bool{"recado": true, "novo_caso": true, "andamento": true}

// Palpitar grava o palpite do agente de Atendimento (item 18, cenário 30). Palpite não decide: contato já triado
// fica como está, e o pedido responde igual.
func Palpitar(ctx context.Context, b Banco, tenant, contato pgtype.UUID, palpite string) error {
	q := db.New(b)
	n, err := q.Palpitar(ctx, db.PalpitarParams{TenantID: tenant, ContatoID: contato, Palpite: palpite})
	if err != nil {
		return fmt.Errorf("gravar palpite: %w", err)
	}
	if n == 0 {
		_, err = triagemAtual(ctx, q, tenant, contato) // 0 linhas: já decidido ou não é do escritório (404)
	}
	return err
}

func palpiteHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		contato, ok := contatoDoCaminho(w, r, b)
		if !ok {
			return
		}
		var c struct {
			Palpite string `json:"palpite"`
		}
		if err := lerCorpo(r, &c); err != nil || !palpites[c.Palpite] {
			recusarCorpo(w, err)
			return
		}
		tenant, _ := sessao.TenantID(r.Context())
		if err := Palpitar(r.Context(), b, tenant, contato, c.Palpite); err != nil {
			falhar(w, r, "gravar palpite", err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

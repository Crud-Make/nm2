package servidor

import (
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/conhecimento"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/usuario"
)

// Fila do que ensinaram ao Caco (spec 112): sem embedding no gate; a proposta de outro tenant dá 404.
func init() {
	registrar(func(t *testing.T, b baseDoGate) []rota.Rota {
		base, err := conhecimento.New(b.pool, nil, t.TempDir())
		if err != nil {
			t.Fatal(err)
		}
		base.LigarNomes(usuario.New(b.pool).Nomes)
		return base.RotasPropostas(b.usuarios.Validador())
	})
	for _, acao := range []string{"parecidos", "aprovar", "recusar"} {
		fabricas["/v1/conhecimento/propostas/{id}/"+acao] = propostaConhecimentoDoB
	}
}

func propostaConhecimentoDoB(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	var id string
	if err := pool.QueryRow(t.Context(), `WITH tn AS (INSERT INTO tenants (nome) VALUES ('gate propostas') RETURNING id)
		INSERT INTO conhecimentos_propostos (tenant_id, pergunta, pergunta_chave, resposta_sugerida, resposta_chave)
		SELECT id, 'Pergunta?', 'p', 'Resposta.', 'r' FROM tn RETURNING id::text`).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

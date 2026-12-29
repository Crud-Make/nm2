package servidor

import (
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
	"github.com/Crud-Make/nm2/api/internal/tarefa/tempo"
)

// Controle de tempo do ClickNM (spec 055-G), como o api/cmd/nm/rotas_clicknm_tempo.go; a tarefa e o lançamento do B
// dão 404.
func init() {
	registrar(func(_ *testing.T, b baseDoGate) []rota.Rota {
		return tempo.RotasClickNMTempo(b.usuarios.Validador(), b.pool, tarefa.Donos{Nomes: b.usuarios.Nomes})
	})
	for _, c := range []string{"cronometro", "tempo", "estimativas"} {
		fabricas["/v1/tarefas/{id}/"+c] = tarefaDoB
	}
	fabricas["/v1/clicknm/tempo/{id}"] = tempoDoB
}

func tempoDoB(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	return idDoB(t, pool, tarefaDoBSQL+`,
	u AS (INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
	      SELECT tenant_id, uuidv7()::text || '@gate.invalid', 'B', 'atendente', 'x' FROM f RETURNING tenant_id, id)
	INSERT INTO tempo_lancamentos (tenant_id, tarefa_id, usuario_id, inicio, fim, duracao_seg)
	SELECT f.tenant_id, f.id, u.id, now() - interval '1 hour', now(), 3600 FROM f, u RETURNING id`)
}

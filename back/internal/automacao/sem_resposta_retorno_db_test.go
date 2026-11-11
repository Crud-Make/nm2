package automacao

import (
	"testing"

	"github.com/Crud-Make/nm2/back/internal/conversa"
	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
)

// Spec 028, cenário 11: conversa com retorno vivo, ou disparado há menos de 24 h, sai da cobrança "sem resposta".
func TestSemRetorno_TiraQuemTemRetorno(t *testing.T) {
	pool := testebanco.Pool(t)
	e := novoEscritorio(t, pool)
	pagina := []conversa.SemResposta{{ID: e.conversa}}
	casos := []struct {
		nome, sql string
		cobra     bool
	}{
		{"sem retorno", `SELECT 1`, true},
		{"vivo", `INSERT INTO retornos (tenant_id, conversa_id, motivo, prometido, para_quando)
			VALUES ($1, $2, 'm', 'p', now() + interval '2 days')`, false},
		{"disparado há 2 h", `UPDATE retornos SET disparado_em = now() - interval '2 hours' WHERE tenant_id = $1 AND conversa_id = $2`, false},
		{"disparado há 25 h", `UPDATE retornos SET disparado_em = now() - interval '25 hours' WHERE tenant_id = $1 AND conversa_id = $2`, true},
	}
	for _, c := range casos {
		args := []any{e.tenant, e.conversa}
		if c.sql == `SELECT 1` {
			args = nil
		}
		if _, err := pool.Exec(t.Context(), c.sql, args...); err != nil {
			t.Fatal(err)
		}
		cobrar, err := semRetorno(t.Context(), pool, e.tenant, pagina)
		if err != nil {
			t.Fatal(err)
		}
		if (len(cobrar) == 1) != c.cobra {
			t.Errorf("%s: cobrar = %d conversas, quero cobra=%v", c.nome, len(cobrar), c.cobra)
		}
	}
	if len(pagina) != 1 {
		t.Error("semRetorno mexeu na página de quem chamou")
	}
}

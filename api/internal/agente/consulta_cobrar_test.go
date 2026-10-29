package agente

import (
	"testing"
	"time"
)

// Spec 021, cenário 10: parada há 24 h esperando a equipe abre aviso, no máximo 3 vezes; contar não mexe na data.
func TestCobrarConsultas_TresVezesSemMexerNaData(t *testing.T) {
	a := novoAmbiente(t)
	conv := conversaDoRetorno(t, a.pool, a.tenantA)
	id := consultaAberta(t, a.pool, a.tenantA, conv)
	var abertaEm time.Time
	err := a.pool.QueryRow(t.Context(), `UPDATE consultas SET aguardando_desde = now() - interval '23 hours'
		WHERE id = $1 RETURNING aberta_em`, id).Scan(&abertaEm)
	if err != nil {
		t.Fatal(err)
	}
	cobrar := func(passadas string) (cobrancas int, titulo string) {
		t.Helper()
		if _, err := a.pool.Exec(t.Context(), `UPDATE consultas SET aguardando_desde = now() - $2::interval WHERE id = $1`, id, passadas); err != nil {
			t.Fatal(err)
		}
		if _, err := CobrarConsultas(t.Context(), a.pool); err != nil {
			t.Fatal(err)
		}
		err := a.pool.QueryRow(t.Context(), `SELECT c.cobrancas, coalesce((SELECT titulo FROM avisos WHERE tenant_id = c.tenant_id
			AND tipo = 'consulta_equipe' AND ref_id = c.conversa_id AND status = 'aberto'), '') FROM consultas c WHERE c.id = $1`,
			id).Scan(&cobrancas, &titulo)
		if err != nil {
			t.Fatal(err)
		}
		return cobrancas, titulo
	}
	if n, _ := cobrar("23 hours"); n != 0 {
		t.Errorf("com 23 h = %d cobranças, quero 0", n)
	}
	if n, titulo := cobrar("25 hours"); n != 1 || titulo != "Consulta à equipe sem resposta (cobrança 1 de 3)" {
		t.Errorf("com 25 h = %d, aviso %q", n, titulo)
	}
	if n, _ := cobrar("25 hours"); n != 1 {
		t.Errorf("de novo antes de 48 h = %d, quero 1", n)
	}
	for _, horas := range []string{"49 hours", "73 hours", "200 hours"} {
		cobrar(horas)
	}
	n, titulo := cobrar("300 hours")
	if n != 3 || titulo != "Consulta à equipe sem resposta (cobrança 3 de 3)" {
		t.Errorf("depois de muitas horas = %d, aviso %q; quero 3", n, titulo)
	}
	var depois time.Time
	var eventos int
	err = a.pool.QueryRow(t.Context(), `SELECT aberta_em, (SELECT count(*) FROM eventos_consulta WHERE consulta_id = $1 AND tipo = 'cobrada')
		FROM consultas WHERE id = $1`, id).Scan(&depois, &eventos)
	if err != nil || !depois.Equal(abertaEm) || eventos != 3 {
		t.Errorf("aberta_em %v -> %v, eventos cobrada = %d (%v)", abertaEm, depois, eventos, err)
	}
}

// Cenário 8 e 10: o cliente responde, a consulta volta a esperar a equipe e começa um ciclo novo de cobrança.
func TestCobrarConsultas_AtualizarRecomecaOCiclo(t *testing.T) {
	a := novoAmbiente(t)
	conv := conversaDoRetorno(t, a.pool, a.tenantA)
	id := consultaAberta(t, a.pool, a.tenantA, conv)
	envelhecer := func() int {
		t.Helper()
		if _, err := a.pool.Exec(t.Context(), `UPDATE consultas SET aguardando_desde = now() - interval '25 hours' WHERE id = $1`, id); err != nil {
			t.Fatal(err)
		}
		if _, err := CobrarConsultas(t.Context(), a.pool); err != nil {
			t.Fatal(err)
		}
		var n int
		if err := a.pool.QueryRow(t.Context(), `SELECT cobrancas FROM consultas WHERE id = $1`, id).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	if n := envelhecer(); n != 1 {
		t.Fatalf("primeira cobrança = %d, quero 1", n)
	}
	if _, err := a.pool.Exec(t.Context(), `UPDATE consultas SET status = 'aguardando_cliente' WHERE id = $1`, id); err != nil {
		t.Fatal(err)
	}
	c, err := AtualizarConsulta(t.Context(), a.pool, PedidoMudanca{Tenant: a.tenantA, Consulta: id, Texto: "O cliente pode de manhã"})
	if err != nil || c.Cobrancas != 0 || c.Status != ConsultaAguardandoEquipe {
		t.Fatalf("atualizar = %+v (%v), quero esperando a equipe com 0 cobranças", c, err)
	}
	if n := envelhecer(); n != 1 {
		t.Errorf("cobrança depois de 24 h da nova espera = %d, quero 1", n)
	}
}

package main

import (
	"testing"

	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

// A tarefa pedida por voz só com a data vence naquele dia em Brasília, como a do chat (spec 084).
func TestTarefaPorVoz_VenceNoDiaDito(t *testing.T) {
	pool := testebanco.Pool(t)
	tenant, _ := escritorioDoClickUp(t, pool)
	_, fazer, err := prepararTarefaVoz(dependencias{pool: pool}).Preparar(t.Context(), atendente(t, pool, tenant),
		map[string]any{"titulo": "Protocolar recurso", "prazo": "2027-01-20"})
	if err != nil || fazer == nil {
		t.Fatalf("preparar = %v", err)
	}
	if _, err := fazer(t.Context()); err != nil {
		t.Fatal(err)
	}
	var dia string
	if err := pool.QueryRow(t.Context(), `SELECT to_char(prazo AT TIME ZONE 'America/Sao_Paulo', 'YYYY-MM-DD') FROM tarefas
		WHERE tenant_id = $1 AND descricao = 'Protocolar recurso'`, tenant).Scan(&dia); err != nil {
		t.Fatal(err)
	}
	if dia != "2027-01-20" {
		t.Errorf("prazo = %s, quer 2027-01-20", dia)
	}
}

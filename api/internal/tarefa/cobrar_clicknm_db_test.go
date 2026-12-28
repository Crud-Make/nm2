package tarefa

import (
	"strings"
	"testing"
	"time"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Teste que prova (spec 055-L1): a cobrança não cobra arquivada, de lista na lixeira nem de status fechado, e o aviso da fatal nomeia
// cada responsável (principal e da lista) uma vez por dia.
func TestCobrarClickNM(t *testing.T) {
	m := novaMesa(t)
	ten := m.tenant["a"]
	prazo := time.Now().Add(24 * time.Hour)
	bia := m.inserir(t, `INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash, ativo)
		VALUES ($1, uuidv7() || '@teste.br', 'Bia Souza', 'atendente', 'x', true) RETURNING id`, ten)
	espaco := m.inserir(t, `INSERT INTO espacos (tenant_id, nome, ordem) VALUES ($1, 'Jurídico', 'a') RETURNING id`, ten)
	feito := m.inserir(t, `INSERT INTO status_tarefa (tenant_id, espaco_id, nome, grupo, ordem)
		VALUES ($1, $2, 'Feito', 'fechado', 0) RETURNING id`, ten, espaco)
	tarefa := `INSERT INTO tarefas (tenant_id, descricao, origem, prazo, responsavel_id) VALUES ($1, $2, 'pessoa', $3, $4) RETURNING id`
	duas := m.inserir(t, tarefa, ten, "Protocolar o recurso", prazo, m.usuario["a"])
	m.inserir(t, `INSERT INTO tarefas_responsaveis (tenant_id, tarefa_id, usuario_id) VALUES ($1, $2, $3) RETURNING tarefa_id`, ten, duas, bia)
	arquivada := m.inserir(t, tarefa, ten, "Arquivada", prazo, m.usuario["a"])
	fechada := m.inserir(t, tarefa, ten, "Fechada", prazo, m.usuario["a"])
	if _, err := m.pool.Exec(t.Context(), `UPDATE tarefas SET arquivada_em = now() WHERE id = $1`, arquivada); err != nil {
		t.Fatal(err)
	}
	if _, err := m.pool.Exec(t.Context(), `UPDATE tarefas SET status_id = $2 WHERE id = $1`, fechada, feito); err != nil {
		t.Fatal(err)
	}
	lixeira := m.inserir(t, `INSERT INTO listas (tenant_id, espaco_id, nome, ordem, apagado_em)
		VALUES ($1, $2, 'Lista apagada', 'a', now()) RETURNING id`, ten, espaco)
	daLixeira := m.inserir(t, `INSERT INTO tarefas (tenant_id, descricao, origem, prazo, responsavel_id, lista_id, prioridade, atualizada_em)
		VALUES ($1, 'De lista apagada', 'pessoa', now() - interval '1 hour', $2, $3, 'urgente', now() - interval '2 days') RETURNING id`,
		ten, m.usuario["a"], lixeira)
	for range 2 {
		m.cobrar(t, 9, 0)
	}
	var cobrada bool
	if err := m.pool.QueryRow(t.Context(), `SELECT cobrada_em IS NOT NULL OR escalada_em IS NOT NULL FROM tarefas WHERE id = $1`,
		daLixeira).Scan(&cobrada); err != nil || cobrada {
		t.Fatalf("tarefa de lista apagada cobrada ou escalada: %v %v", cobrada, err)
	}
	atrasadas, err := Atrasadas(t.Context(), m.pool, sessao.Identidade{TenantID: ten, Papel: sessao.Admin}, 10)
	if err != nil || len(atrasadas) != 0 {
		t.Fatalf("o Caco conta a tarefa de lista apagada como atrasada: %+v %v", atrasadas, err)
	}
	rows, err := m.pool.Query(t.Context(), `SELECT ref_id::text, corpo FROM avisos WHERE tenant_id = $1 AND tipo = 'tarefa_fatal'`, ten)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var avisos []string
	for rows.Next() {
		var ref, corpo string
		if err := rows.Scan(&ref, &corpo); err != nil {
			t.Fatal(err)
		}
		if ref != duas.String() {
			t.Fatalf("cobrou a tarefa %s (arquivada, da lixeira ou fechada)", ref)
		}
		avisos = append(avisos, corpo)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	if len(avisos) != 1 || !strings.Contains(avisos[0], "Responsáveis: ") || !strings.Contains(avisos[0], "Bia Souza") {
		t.Fatalf("avisos = %q, quero 1 no dia com os dois responsáveis", avisos)
	}
}

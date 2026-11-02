package agente

import (
	"encoding/json"
	"slices"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
)

// Spec 045: ver_tarefa devolve a tarefa do escritório da conversa; a de outro escritório não volta.
func TestVerTarefa_SoDoEscritorio(t *testing.T) {
	c := novoCenario(t)
	conv := c.receber(t, "5511900450001", "oi")
	var outro, minha, alheia pgtype.UUID
	ctx := t.Context()
	if err := c.pool.QueryRow(ctx, `INSERT INTO tenants (nome) VALUES ('Outro') RETURNING id`).Scan(&outro); err != nil {
		t.Fatal(err)
	}
	inserir := `INSERT INTO tarefas (tenant_id, descricao, prioridade, origem) VALUES ($1, $2, 'media', 'pessoa') RETURNING id`
	if err := c.pool.QueryRow(ctx, inserir, c.tenant, "Protocolar a petição").Scan(&minha); err != nil {
		t.Fatal(err)
	}
	if err := c.pool.QueryRow(ctx, inserir, outro, "sigilosa").Scan(&alheia); err != nil {
		t.Fatal(err)
	}
	e := &execucao{tenant: c.tenant, conv: conv}
	r := c.ferramenta(t, e, ferramentaVerTarefa, `{"id":"`+minha.String()+`"}`)
	var tf struct{ ID, Descricao string }
	if err := json.Unmarshal([]byte(r.Conteudo), &tf); r.Erro || err != nil || tf.ID != minha.String() || tf.Descricao != "Protocolar a petição" {
		t.Fatalf("ver_tarefa = %+v, quero a tarefa do escritório", r)
	}
	if r := c.ferramenta(t, e, ferramentaVerTarefa, `{"id":"`+alheia.String()+`"}`); !r.Erro || r.Conteudo != "Tarefa não encontrada." {
		t.Errorf("tarefa de outro escritório = %+v, quero não encontrada", r)
	}
	if r := c.ferramenta(t, e, ferramentaVerTarefa, `{"id":"x"}`); !r.Erro {
		t.Errorf("id inválido = %+v, quero recusa", r)
	}
}

// Spec 045: listar_tarefas lista só o escritório da conversa, com os filtros da rota, e vazio é lista vazia.
func TestListarTarefas_SoDoEscritorioEFiltros(t *testing.T) {
	c := novoCenario(t)
	conv := c.receber(t, "5511900450002", "oi")
	ctx := t.Context()
	var outro pgtype.UUID
	if err := c.pool.QueryRow(ctx, `INSERT INTO tenants (nome) VALUES ('Outro') RETURNING id`).Scan(&outro); err != nil {
		t.Fatal(err)
	}
	inserir := `INSERT INTO tarefas (tenant_id, descricao, prioridade, origem, status, concluida_em)
		VALUES ($1, $2, 'media', 'pessoa', $3, CASE WHEN $3 = 'concluida' THEN now() END)`
	for _, v := range [][3]any{{c.tenant, "aberta", "pendente"}, {c.tenant, "feita", "concluida"}, {outro, "sigilosa", "pendente"}} {
		if _, err := c.pool.Exec(ctx, inserir, v[0], v[1], v[2]); err != nil {
			t.Fatal(err)
		}
	}
	e := &execucao{tenant: c.tenant, conv: conv}
	listar := func(entrada string) (int, []string) {
		t.Helper()
		r := c.ferramenta(t, e, ferramentaListarTarefas, entrada)
		var p struct {
			Total int
			Itens []struct{ Descricao string }
		}
		if err := json.Unmarshal([]byte(r.Conteudo), &p); r.Erro || err != nil {
			t.Fatalf("listar %s = %+v", entrada, r)
		}
		ds := []string{}
		for _, i := range p.Itens {
			ds = append(ds, i.Descricao)
		}
		return p.Total, ds
	}
	if n, ds := listar(`{}`); n != 2 || slices.Contains(ds, "sigilosa") {
		t.Errorf("todas = %d %v, quero as 2 do escritório", n, ds)
	}
	if n, ds := listar(`{"status":"pendente"}`); n != 1 || ds[0] != "aberta" {
		t.Errorf("pendentes = %d %v, quero só a aberta", n, ds)
	}
	if n, ds := listar(`{"clienteId":"00000000-0000-0000-0000-000000000000"}`); n != 0 || len(ds) != 0 {
		t.Errorf("cliente sem tarefa = %d %v, quero vazio", n, ds)
	}
	if r := c.ferramenta(t, e, ferramentaListarTarefas, `{"status":"x"}`); !r.Erro {
		t.Errorf("status inválido = %+v, quero recusa", r)
	}
}

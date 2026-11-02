package agente

import (
	"encoding/json"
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

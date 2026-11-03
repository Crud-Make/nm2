package agente

import (
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
)

// Spec 031, decisão 13: o agente marca item do barema só do próprio escritório.

func (c *cenario) itemBarema(t *testing.T, tenant pgtype.UUID) pgtype.UUID {
	t.Helper()
	var id pgtype.UUID
	err := c.pool.QueryRow(t.Context(), `
		WITH cl AS (INSERT INTO clientes (tenant_id, nome) VALUES ($1, 'Cliente') RETURNING id)
		INSERT INTO itens_barema (tenant_id, cliente_id, modelo_nome, rotulo, ordem)
		SELECT $1, cl.id, 'Previdenciário', 'RG', 1 FROM cl RETURNING id`, tenant).Scan(&id)
	if err != nil {
		t.Fatalf("criar item do barema: %v", err)
	}
	return id
}

func TestBarema_FerramentaRegistradaComONomeDoContrato(t *testing.T) {
	if nomeConhecido("marcar_item_barema") != ferramentaMarcarItemBarema {
		t.Fatal("marcar_item_barema não está entre as ferramentas do agente")
	}
}

func TestBarema_AgenteMarcaSoDoProprioEscritorio(t *testing.T) {
	c := novoCenario(t)
	outro := novoCenario(t)
	itemA := c.itemBarema(t, c.tenant)
	entrada := `{"itemId":"` + itemA.String() + `","status":"recebido"}`
	if r := c.ferramenta(t, &execucao{tenant: outro.tenant}, ferramentaMarcarItemBarema, entrada); !r.Erro ||
		r.Conteudo != baremaItemSumiu {
		t.Fatalf("tenant B no item de A = %+v, quero %q", r, baremaItemSumiu)
	}
	recebido := `SELECT count(*) FROM itens_barema WHERE id = $1 AND status = 'recebido'`
	if c.contar(t, recebido, itemA) != 0 {
		t.Fatal("o agente do B mudou o item do A")
	}
	if r := c.ferramenta(t, &execucao{tenant: c.tenant}, ferramentaMarcarItemBarema, entrada); r.Erro {
		t.Fatalf("marcar no próprio escritório = %+v", r)
	}
	if c.contar(t, recebido, itemA) != 1 {
		t.Fatal("o item não ficou recebido")
	}
	pendente := `{"itemId":"` + itemA.String() + `","status":"pendente"}`
	if r := c.ferramenta(t, &execucao{tenant: c.tenant}, ferramentaMarcarItemBarema, pendente); !r.Erro ||
		r.Conteudo != baremaEntradaRuim {
		t.Fatalf("agente voltando item para pendente = %+v, quero recusa %q", r, baremaEntradaRuim)
	}
	if c.contar(t, recebido, itemA) != 1 {
		t.Fatal("o agente voltou o item recebido para pendente")
	}
	if r := c.ferramenta(t, &execucao{tenant: c.tenant}, ferramentaMarcarItemBarema, `{"itemId":"x","status":"feito"}`); !r.Erro {
		t.Fatalf("entrada ruim = %+v, quero recusa", r)
	}
}

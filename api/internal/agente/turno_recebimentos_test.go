package agente

import (
	"encoding/json"
	"slices"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

// Spec 038-E: consultar_recebimentos está entre as ferramentas do agente com o nome do contrato.
func TestConsultarRecebimentos_Registrada(t *testing.T) {
	i := slices.IndexFunc(ferramentas, func(f ia.Ferramenta) bool { return f.Nome == "consultar_recebimentos" })
	if i < 0 || nomeConhecido("consultar_recebimentos") != "consultar_recebimentos" {
		t.Fatal("consultar_recebimentos não registrada no agente")
	}
	if !json.Valid(ferramentas[i].Esquema) {
		t.Errorf("esquema inválido: %s", ferramentas[i].Esquema)
	}
}

// Spec 038-E: o agente lê só os recebimentos do escritório da conversa, no formato da rota; o tenant B não vê o A.
func TestConsultarRecebimentos_SoDoEscritorio(t *testing.T) {
	c := novoCenario(t)
	conv := c.receber(t, "5511900380001", "oi")
	outro := semearRecebimentos(t, c)
	type lista struct {
		Total int
		Itens []struct{ ID, Tipo, Status, NumeroBeneficio string }
	}
	ler := func(tenant pgtype.UUID, entrada string) lista {
		t.Helper()
		r := c.ferramenta(t, &execucao{tenant: tenant, conv: conv}, ferramentaRecebimentos, entrada)
		var l lista
		if err := json.Unmarshal([]byte(r.Conteudo), &l); r.Erro || err != nil {
			t.Fatalf("consultar %s = %+v", entrada, r)
		}
		return l
	}
	if l := ler(c.tenant, `{}`); l.Total != 2 || len(l.Itens) != 2 || slices.ContainsFunc(l.Itens, func(i struct{ ID, Tipo, Status, NumeroBeneficio string }) bool {
		return i.NumeroBeneficio == "999" || i.ID == "" || i.Status != "aguardando"
	}) {
		t.Errorf("escritório A = %+v, quero só os 2 dele", l)
	}
	if l := ler(c.tenant, `{"tipo":"judicial"}`); l.Total != 1 || l.Itens[0].Tipo != "judicial" {
		t.Errorf("filtro judicial = %+v", l)
	}
	if l := ler(outro, `{}`); l.Total != 1 || l.Itens[0].NumeroBeneficio != "999" {
		t.Errorf("escritório B = %+v, quero só o dele", l)
	}
	if r := c.ferramenta(t, &execucao{tenant: c.tenant, conv: conv}, ferramentaRecebimentos, `{"status":"x"}`); !r.Erro {
		t.Errorf("filtro inválido = %+v, quero recusa", r)
	}
}

// semearRecebimentos grava 2 recebimentos no escritório da conversa e 1 num outro escritório, que devolve.
func semearRecebimentos(t *testing.T, c *cenario) pgtype.UUID {
	t.Helper()
	ctx := t.Context()
	var outro pgtype.UUID
	if err := c.pool.QueryRow(ctx, `INSERT INTO tenants (nome) VALUES ('Outro') RETURNING id`).Scan(&outro); err != nil {
		t.Fatal(err)
	}
	inserir := `WITH cl AS (INSERT INTO clientes (tenant_id, nome) VALUES ($1, 'Cliente') RETURNING id)
		INSERT INTO recebimentos (tenant_id, tipo, cliente_id, numero_beneficio) SELECT $1, $2, id, $3 FROM cl`
	for _, v := range [][3]any{{c.tenant, "administrativo", "111"}, {c.tenant, "judicial", nil}, {outro, "administrativo", "999"}} {
		if _, err := c.pool.Exec(ctx, inserir, v[0], v[1], v[2]); err != nil {
			t.Fatal(err)
		}
	}
	return outro
}

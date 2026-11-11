package db_test

import (
	"math/big"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/minutas/internal/db"
)

func centavos(n int64) pgtype.Numeric { return pgtype.Numeric{Int: big.NewInt(n), Exp: 0, Valid: true} }

func instante(s string) pgtype.Timestamptz {
	v, err := time.Parse(time.RFC3339, s)
	if err != nil {
		panic(err)
	}
	return pgtype.Timestamptz{Time: v, Valid: true}
}

// minutaEm cria uma minuta de quem, no modo e estado dados, com a data de criação e o custo total.
func (c cenarioLote) minutaEm(t *testing.T, e escritorio, quem pgtype.UUID, modo, estado, criada string, custo float64) pgtype.UUID {
	t.Helper()
	m := novaMinuta(t, c.q, escritorio{tenant: e.tenant, usuario: quem, contato: e.contato}, novaChave())
	c.exec(t, `UPDATE minutas SET modo = $2, estado = $3, criada_em = $4, custo_centavos = $5 WHERE id = $1`,
		m.ID, modo, estado, criada, custo)
	return m.ID
}

// mensagemEm põe na minuta uma resposta do chat com custo, criada no instante dado.
func (c cenarioLote) mensagemEm(t *testing.T, tenant, minuta pgtype.UUID, criada string, custo float64) {
	t.Helper()
	c.exec(t, `WITH cv AS (INSERT INTO conversas_minuta (tenant_id, minuta_id) VALUES ($1, $2)
			ON CONFLICT (tenant_id, minuta_id) DO UPDATE SET minuta_id = EXCLUDED.minuta_id RETURNING id)
		INSERT INTO mensagens_conversa_minuta (tenant_id, conversa_id, papel, estado, texto, custo_centavos, criada_em)
		SELECT $1, id, 'assistente', 'respondida', 'r', $4, $3 FROM cv`, tenant, minuta, criada, custo)
}

// semearPainel monta outubro de 2026 em A (dois usuários) e uma minuta em B; devolve o esperado por usuário.
func semearPainel(t *testing.T, c cenarioLote) map[pgtype.UUID]db.PainelUsoRow {
	t.Helper()
	a := c.a
	m1 := c.minutaEm(t, a, a.usuario, "minuta", "pronta", "2026-10-10T00:00:00Z", 1)
	c.exec(t, `INSERT INTO versoes_minuta (tenant_id, minuta_id, numero, conteudo, criada_em)
		VALUES ($1, $2, 1, '{}', '2026-10-10T00:01:00Z')`, a.tenant, m1)
	chat := c.minutaEm(t, a, a.usuario, "chat", "pronta", "2026-10-11T00:00:00Z", 0.5)
	c.mensagemEm(t, a.tenant, chat, "2026-10-11T00:05:00Z", 0.3)
	c.minutaEm(t, a, a.usuario, "analise", "descartada", "2026-10-12T00:00:00Z", 0.25)
	setembro := c.minutaEm(t, a, a.usuario, "minuta", "pronta", "2026-09-20T00:00:00Z", 9)
	c.exec(t, `UPDATE minutas SET exportada_em = '2026-10-05T00:00:00Z' WHERE id = $1`, setembro)
	c.mensagemEm(t, a.tenant, setembro, "2026-10-06T00:00:00Z", 0.4)
	c.mensagemEm(t, a.tenant, setembro, "2026-09-21T00:00:00Z", 0.7)
	c.minutaEm(t, a, a.usuario, "minuta", "pronta", "2026-11-01T00:00:00Z", 5)
	rev := novaRevisao(t, c.q, a)
	c.exec(t, `UPDATE revisoes_peca SET custo_centavos = 0.1, criado_em = '2026-10-15T00:00:00Z' WHERE id = $1`, rev.ID)
	c.minutaEm(t, a, c.colega, "minuta", "gerando", "2026-10-20T00:00:00Z", 3)
	c.minutaEm(t, c.b, c.b.usuario, "minuta", "pronta", "2026-10-20T00:00:00Z", 7)
	return map[pgtype.UUID]db.PainelUsoRow{
		a.usuario: {UsuarioID: a.usuario, Minutas: 1, Chats: 1, Analises: 1, Descartadas: 1, Exportadas: 1, Revisoes: 1,
			CustoCentavos: decimal(t, "2.25"), TempoSomaSeg: 60, TempoMinutas: 1},
		c.colega: {UsuarioID: c.colega, Minutas: 1, CustoCentavos: decimal(t, "3")},
	}
}

func decimal(t *testing.T, s string) pgtype.Numeric {
	t.Helper()
	var n pgtype.Numeric
	if err := n.Scan(s); err != nil {
		t.Fatal(err)
	}
	return n
}

func mesmoUso(t *testing.T, tem, quer db.PainelUsoRow) {
	t.Helper()
	tc, _ := tem.CustoCentavos.Float64Value()
	qc, _ := quer.CustoCentavos.Float64Value()
	tem.CustoCentavos, quer.CustoCentavos = pgtype.Numeric{}, pgtype.Numeric{}
	if tem != quer || tc.Float64 != qc.Float64 {
		t.Errorf("uso de %v: %+v custo %v, queria %+v custo %v", quer.UsuarioID, tem, tc.Float64, quer, qc.Float64)
	}
}

func TestPainelUso_MesFiltroETenant(t *testing.T) {
	c := prepararCenarioLote(t)
	ctx := t.Context()
	esperado := semearPainel(t, c)
	outubro := db.PainelUsoParams{TenantID: c.a.tenant, Inicio: instante("2026-10-01T00:00:00Z"),
		Fim: instante("2026-11-01T00:00:00Z")}
	linhas, err := c.q.PainelUso(ctx, outubro)
	if err != nil || len(linhas) != 2 {
		t.Fatalf("uma linha por pessoa com uso: %+v %v", linhas, err)
	}
	if linhas[0].UsuarioID != c.colega {
		t.Errorf("do maior custo para o menor: %+v", linhas)
	}
	for _, l := range linhas {
		mesmoUso(t, l, esperado[l.UsuarioID])
	}
	soUm := outubro
	soUm.UsuarioID = c.a.usuario
	if linhas, err := c.q.PainelUso(ctx, soUm); err != nil || len(linhas) != 1 {
		t.Fatalf("filtro por usuário: %+v %v", linhas, err)
	} else {
		mesmoUso(t, linhas[0], esperado[c.a.usuario])
	}
	deB := outubro
	deB.TenantID = c.b.tenant
	linhas, err = c.q.PainelUso(ctx, deB)
	if err != nil || len(linhas) != 1 || linhas[0].UsuarioID != c.b.usuario {
		t.Fatalf("B só vê o próprio uso: %+v %v", linhas, err)
	}
	deB.UsuarioID = c.a.usuario
	if linhas, err := c.q.PainelUso(ctx, deB); err != nil || len(linhas) != 0 {
		t.Errorf("B filtrando usuário de A não vê nada: %+v %v", linhas, err)
	}
	novembro := db.PainelUsoParams{TenantID: c.a.tenant, Inicio: outubro.Fim, Fim: instante("2026-12-01T00:00:00Z")}
	if linhas, err := c.q.PainelUso(ctx, novembro); err != nil || len(linhas) != 1 || linhas[0].Minutas != 1 {
		t.Errorf("o início do mês seguinte entra no mês seguinte: %+v %v", linhas, err)
	}
}

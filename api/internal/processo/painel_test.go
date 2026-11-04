package processo

import (
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

// Spec 042, cenários 3, 6 e 7: período, fuso de São Paulo e isolamento entre escritórios.
// Os prazos não seguem o período: o vencido conta em "hoje" e em "7" também.

func TestPainel_PeriodoFusoEIsolamento(t *testing.T) {
	pool := testebanco.Pool(t)
	a, b := novoTenant(t, pool), novoTenant(t, pool)
	agora := time.Date(2026, 6, 15, 15, 0, 0, 0, time.UTC)
	prepararCenario(t, pool, a, agora)
	gravarMovimento(t, pool, b, "00000000000008050001", agora, "b-1")

	for _, c := range []struct {
		periodo                          string
		hoje, sete, lidas, conferir, nao int
		vencidos, vencemHoje, ouAmanha   int
		dias, tjba, trt                  int
	}{
		{"hoje", 1, 1, 1, 0, 0, 1, 1, 2, 1, 1, 0},
		{"7", 1, 2, 1, 1, 1, 1, 1, 2, 2, 2, 0},
		{"tudo", 1, 2, 1, 1, 2, 1, 1, 2, 3, 2, 1},
	} {
		p, err := LerPainel(t.Context(), pool, a, c.periodo, agora)
		if err != nil {
			t.Fatalf("periodo %s: %v", c.periodo, err)
		}
		if !painelBate(p, c.hoje, c.sete, c.lidas, c.conferir, c.nao, c.vencidos, c.vencemHoje, c.ouAmanha, c.dias, c.tjba, c.trt) {
			t.Errorf("periodo %s = %+v dias %d", c.periodo, p, len(p.PorDia))
		}
	}
	tudo, err := LerPainel(t.Context(), pool, a, "tudo", agora)
	if err != nil {
		t.Fatal(err)
	}
	if tudo.Prazos.Abertos != 3 || tudo.Prazos.Proximos7 != 2 || tudo.Processos.EmAndamento != 3 || tudo.Processos.Parados != 1 {
		t.Errorf("totais = prazos %+v processos %+v", tudo.Prazos, tudo.Processos)
	}
	doB, err := LerPainel(t.Context(), pool, b, "tudo", agora)
	if err != nil {
		t.Fatal(err)
	}
	if doB.Chegaram.Hoje != 1 || doB.Prazos.Abertos != 0 || doB.Processos.EmAndamento != 1 {
		t.Errorf("escritório B viu dado do A: %+v", doB)
	}
}

func TestPrazosEmAberto_OrdemEIsolamento(t *testing.T) {
	pool := testebanco.Pool(t)
	a, b := novoTenant(t, pool), novoTenant(t, pool)
	agora := time.Date(2026, 6, 15, 15, 0, 0, 0, time.UTC)
	prepararCenario(t, pool, a, agora)
	gravarMovimento(t, pool, b, "00000000000008050001", agora, "b-prazo")
	marcarPrazo(t, pool, b, "b-prazo", "2026-06-01")

	itens, err := ListarPrazosEmAberto(t.Context(), pool, a)
	if err != nil {
		t.Fatal(err)
	}
	if len(itens) != 3 || itens[0].DataLimite != "2026-06-01" || itens[2].DataLimite != "2026-06-16" {
		t.Fatalf("ordem = %+v", itens)
	}
	doB, err := ListarPrazosEmAberto(t.Context(), pool, b)
	if err != nil {
		t.Fatal(err)
	}
	if len(doB) != 1 || doB[0].DataLimite != "2026-06-01" {
		t.Fatalf("B = %+v", doB)
	}
}

func TestJanelaEFiltro_RejeitamValorDeFora(t *testing.T) {
	hoje := time.Date(2026, 6, 15, 0, 0, 0, 0, time.UTC)
	if _, _, err := janelaDoPainel("90", hoje); !errors.Is(err, errFiltroInvalido) {
		t.Fatalf("periodo 90: %v", err)
	}
	pedido, err := http.NewRequestWithContext(t.Context(), http.MethodGet, "/v1/movimentacoes?leitura=lidas&prazo=vencido", nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = filtroDaCaixa(pedido); !errors.Is(err, errFiltroInvalido) {
		t.Fatalf("filtro: %v", err)
	}
}

func painelBate(p Painel, hoje, sete, lidas, conferir, nao, vencidos, vencemHoje, ouAmanha, dias, tjba, trt int) bool {
	return p.Chegaram.Hoje == hoje && p.Chegaram.SeteDias == sete && p.Leitura.Analisadas == lidas &&
		p.Leitura.AConferir == conferir && p.Leitura.NaoLidas == nao && p.Prazos.Vencidos == vencidos &&
		p.Prazos.VencemHoje == vencemHoje && p.Prazos.VencemHojeOuAmanha == ouAmanha &&
		len(p.PorDia) == dias && fatia(p, "TJBA") == tjba && fatia(p, "TRT5") == trt
}

func fatia(p Painel, nome string) int {
	for _, f := range p.PorTribunal {
		if f.Tribunal == nome {
			return f.Total
		}
	}
	return 0
}

// prepararCenario: 15/06 15:00 UTC é hoje em São Paulo; 15/06 02:00 UTC ainda é 14/06 lá; 01/06 fica fora de 7 dias.
func prepararCenario(t *testing.T, pool *pgxpool.Pool, tenant pgtype.UUID, agora time.Time) {
	t.Helper()
	hoje := gravarMovimento(t, pool, tenant, "00000000000008050001", agora, "hoje")
	ontem := gravarMovimento(t, pool, tenant, "00000000000008050001", agora.Add(-13*time.Hour), "ontem")
	_ = gravarMovimento(t, pool, tenant, "00000000000005050001", agora.AddDate(0, 0, -14), "velha")
	marcarLida(t, pool, tenant, hoje)
	marcarAConferir(t, pool, tenant, ontem)
	marcarPrazo(t, pool, tenant, "hoje", "2026-06-15")
	marcarPrazo(t, pool, tenant, "ontem", "2026-06-16")
	marcarPrazo(t, pool, tenant, "velha", "2026-06-01")
	if _, err := pool.Exec(t.Context(),
		`INSERT INTO processos (tenant_id, numero_cnj, criado_em) VALUES ($1, '00000000000004010001', $2)`,
		tenant, agora.AddDate(0, 0, -45)); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(t.Context(),
		`INSERT INTO processos (tenant_id, numero_cnj, situacao, criado_em) VALUES ($1, '00000000000007000001', 'suspenso', $2)`,
		tenant, agora.AddDate(0, 0, -45)); err != nil {
		t.Fatal(err)
	}
}

func gravarMovimento(t *testing.T, pool *pgxpool.Pool, tenant pgtype.UUID, cnj string, recebido time.Time, email string) pgtype.UUID {
	t.Helper()
	var processo pgtype.UUID
	err := pool.QueryRow(t.Context(), `INSERT INTO processos (tenant_id, numero_cnj) VALUES ($1, $2)
		ON CONFLICT (tenant_id, numero_cnj) DO UPDATE SET numero_cnj = EXCLUDED.numero_cnj RETURNING id`, tenant, cnj).Scan(&processo)
	if err != nil {
		t.Fatal(err)
	}
	var id pgtype.UUID
	err = pool.QueryRow(t.Context(), `INSERT INTO movimentacoes (tenant_id, processo_id, origem, email_id_externo,
		remetente, assunto, recebido_em, data_movimento, texto)
		VALUES ($1, $2, 'email', $3, 'a@b', 'assunto', $4, ($4 AT TIME ZONE 'America/Sao_Paulo')::date, 'texto')
		RETURNING id`, tenant, processo, email, recebido).Scan(&id)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func marcarLida(t *testing.T, pool *pgxpool.Pool, tenant, mov pgtype.UUID) {
	t.Helper()
	_, err := pool.Exec(t.Context(), `INSERT INTO leituras_movimentacao (tenant_id, movimentacao_id, situacao, tipo,
		resumo_equipe, resumo_cliente) VALUES ($1, $2, 'lida', 'intimacao', 'equipe', 'cliente')`, tenant, mov)
	if err != nil {
		t.Fatal(err)
	}
}

func marcarAConferir(t *testing.T, pool *pgxpool.Pool, tenant, mov pgtype.UUID) {
	t.Helper()
	_, err := pool.Exec(t.Context(), `INSERT INTO leituras_movimentacao (tenant_id, movimentacao_id, situacao)
		VALUES ($1, $2, 'a_conferir')`, tenant, mov)
	if err != nil {
		t.Fatal(err)
	}
}

func marcarPrazo(t *testing.T, pool *pgxpool.Pool, tenant pgtype.UUID, email, limite string) {
	t.Helper()
	_, err := pool.Exec(t.Context(), `INSERT INTO prazos (tenant_id, movimentacao_id, dias, corrido, data_limite)
		SELECT m.tenant_id, m.id, 5, true, $3::date FROM movimentacoes m
		WHERE m.tenant_id = $1 AND m.email_id_externo = $2`, tenant, email, limite)
	if err != nil {
		t.Fatal(err)
	}
}

// Em produção conta só a peça em rascunho começada de uma movimentação, e só do escritório (042 cenário 8, 034 cenário 25).
func TestPainel_EmProducaoEIsolamento(t *testing.T) {
	pool := testebanco.Pool(t)
	a, b := novoTenant(t, pool), novoTenant(t, pool)
	agora := time.Date(2026, 6, 15, 15, 0, 0, 0, time.UTC)
	mov := gravarMovimento(t, pool, a, "00000000000008050001", agora, "a-1")
	movB := gravarMovimento(t, pool, b, "00000000000008050001", agora, "b-1")
	gravarPeca(t, pool, a, &mov, "rascunho")
	gravarPeca(t, pool, a, &mov, "finalizado")
	gravarPeca(t, pool, a, nil, "rascunho")
	gravarPeca(t, pool, b, &movB, "rascunho")
	gravarPeca(t, pool, b, &movB, "rascunho")
	p, err := LerPainel(t.Context(), pool, a, "tudo", agora)
	if err != nil {
		t.Fatal(err)
	}
	if p.Processos.EmProducao != 1 {
		t.Errorf("em produção do A = %d, quer 1", p.Processos.EmProducao)
	}
}

func gravarPeca(t *testing.T, pool *pgxpool.Pool, tenant pgtype.UUID, mov *pgtype.UUID, status string) {
	t.Helper()
	_, err := pool.Exec(t.Context(), `INSERT INTO documentos_producao (tenant_id, tipo, nome, movimentacao_id, conteudo, status)
		VALUES ($1, 'peticao', 'Manifestação', $2, 'texto', $3)`, tenant, mov, status)
	if err != nil {
		t.Fatal(err)
	}
}

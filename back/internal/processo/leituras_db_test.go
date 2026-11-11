package processo

import (
	"errors"
	"math/big"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/back/internal/processo/internal/db"
)

// Spec 026, partes B, E e F no banco: uma leitura e um prazo por movimentação, a equipe vence o agente, cada aviso
// sai uma vez.

func texto(s string) pgtype.Text { return pgtype.Text{String: s, Valid: true} }

func gravarLeituraDoAgente(t *testing.T, q *db.Queries, tenant, mov pgtype.UUID, resumo string) error {
	t.Helper()
	_, err := q.GravarLeitura(t.Context(), db.GravarLeituraParams{
		TenantID: tenant, MovimentacaoID: mov, Situacao: "lida", Tipo: texto("despacho"),
		ResumoEquipe: texto(resumo), ResumoCliente: texto(resumo), Modelo: texto("modelo-teste"),
		TokensEntrada: 10, TokensSaida: 5, CustoCentavos: pgtype.Numeric{Int: big.NewInt(3), Valid: true},
	})
	return err
}

func TestGravarLeitura_UmaPorMovimentacaoEAEquipeVence(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	e := novoEscritorioDeTeste(t, pool)
	mov := e.lancar(t, pool, dia(2026, 10, 1), "Intimação para manifestar em 15 dias")

	if err := gravarLeituraDoAgente(t, q, e.tenant, mov, "primeira"); err != nil {
		t.Fatal(err)
	}
	if err := gravarLeituraDoAgente(t, q, e.tenant, mov, "segunda"); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("job repetido devia reaproveitar a leitura: %v", err)
	}
	corrigida, err := q.CorrigirLeitura(t.Context(), db.CorrigirLeituraParams{
		TenantID: e.tenant, MovimentacaoID: mov, Tipo: texto("intimacao"), ResumoEquipe: texto("da equipe"),
		ResumoCliente: texto("da equipe"), EditadaPor: e.usuario,
	})
	if err != nil || corrigida.Tipo.String != "intimacao" {
		t.Fatalf("correção da equipe: %+v, %v", corrigida, err)
	}
	if err := gravarLeituraDoAgente(t, q, e.tenant, mov, "terceira"); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("leitura nova não sobrescreve a da equipe: %v", err)
	}
	v, err := q.VerMovimentacao(t.Context(), db.VerMovimentacaoParams{TenantID: e.tenant, ID: mov})
	if err != nil || v.ResumoEquipe.String != "da equipe" || !v.LeituraEditada {
		t.Fatalf("a leitura da equipe devia ficar: %+v, %v", v, err)
	}
}

func TestPrazo_UmPorMovimentacaoEAEquipeVenceOLeitor(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	e := novoEscritorioDeTeste(t, pool)
	mov := e.lancar(t, pool, dia(2026, 10, 1), "Prazo de 15 dias")
	definir := func(dias int32, limite pgtype.Date) db.DefinirPrazoRow {
		t.Helper()
		p, err := q.DefinirPrazo(t.Context(), db.DefinirPrazoParams{
			TenantID: e.tenant, MovimentacaoID: mov, Dias: dias, DataLimite: limite, CriadoPor: e.usuario,
		})
		if err != nil {
			t.Fatal(err)
		}
		return p
	}
	primeiro := definir(15, dia(2026, 10, 22))
	if corrigido := definir(10, dia(2026, 10, 15)); corrigido.ID != primeiro.ID || corrigido.Dias != 10 {
		t.Fatalf("corrigir devia manter um prazo só: %+v e %+v", primeiro, corrigido)
	}
	n, err := q.GravarPrazoDoLeitor(t.Context(), db.GravarPrazoDoLeitorParams{
		TenantID: e.tenant, MovimentacaoID: mov, Dias: 5, DataLimite: dia(2026, 10, 8),
	})
	if err != nil || len(n) != 0 {
		t.Fatalf("o Leitor não sobrescreve o prazo da equipe: %v, %v", n, err)
	}

	cumprir := func() db.CumprirPrazoRow {
		t.Helper()
		c, err := q.CumprirPrazo(t.Context(), db.CumprirPrazoParams{TenantID: e.tenant, ID: primeiro.ID})
		if err != nil || c.ProcessoID != e.processo {
			t.Fatalf("cumprir: %+v, %v", c, err)
		}
		return c
	}
	if a, b := cumprir(), cumprir(); a.CumpridoEm != b.CumpridoEm {
		t.Fatalf("cumprir de novo não muda a data: %v e %v", a.CumpridoEm, b.CumpridoEm)
	}
}

func TestAvisosDePrazoEParado_SaemUmaVez(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	e := novoEscritorioDeTeste(t, pool)
	mov := e.lancar(t, pool, dia(2025, 1, 2), "Prazo de 5 dias")
	if _, err := q.DefinirPrazo(t.Context(), db.DefinirPrazoParams{
		TenantID: e.tenant, MovimentacaoID: mov, Dias: 5, DataLimite: dia(2025, 1, 10), CriadoPor: e.usuario,
	}); err != nil {
		t.Fatal(err)
	}
	hoje, ate := dia(2025, 1, 6), dia(2025, 1, 10)
	contar := func(f func() (int, error)) int {
		t.Helper()
		n, err := f()
		if err != nil {
			t.Fatal(err)
		}
		return n
	}
	antes := func() (int, error) {
		r, err := q.AvisarPrazosAntes(t.Context(), db.AvisarPrazosAntesParams{Hoje: hoje, Ate: ate})
		return len(doTenant(r, e.tenant, func(l db.AvisarPrazosAntesRow) pgtype.UUID { return l.TenantID })), err
	}
	noDia := func() (int, error) {
		r, err := q.AvisarPrazosNoDia(t.Context(), dia(2025, 1, 10))
		return len(doTenant(r, e.tenant, func(l db.AvisarPrazosNoDiaRow) pgtype.UUID { return l.TenantID })), err
	}
	if contar(antes) != 1 || contar(antes) != 0 {
		t.Fatal("o aviso de antes devia sair uma vez")
	}
	if contar(noDia) != 1 || contar(noDia) != 0 {
		t.Fatal("o aviso do dia devia sair uma vez")
	}

	// Parado desde 02/01/2025: avisa uma vez enquanto continuar parado.
	parados := func() (int, error) {
		r, err := q.AvisarParados(t.Context(), dia(2026, 10, 28))
		return len(doTenant(r, e.tenant, func(l db.AvisarParadosRow) pgtype.UUID { return l.TenantID })), err
	}
	if contar(parados) != 1 || contar(parados) != 0 {
		t.Fatal("o aviso de parado devia sair uma vez enquanto continuar parado")
	}
}

func doTenant[T any](linhas []T, tenant pgtype.UUID, de func(T) pgtype.UUID) []T {
	var deste []T
	for _, l := range linhas {
		if de(l) == tenant {
			deste = append(deste, l)
		}
	}
	return deste
}

func TestMarcarAvisadas_ConcorrentesMarcamUmaVez(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	e := novoEscritorioDeTeste(t, pool)
	mov := e.lancar(t, pool, dia(2026, 10, 1), "Despacho")
	if err := gravarLeituraDoAgente(t, q, e.tenant, mov, "saiu um despacho"); err != nil {
		t.Fatal(err)
	}
	pendentes, err := q.LeiturasParaAvisar(t.Context(), db.LeiturasParaAvisarParams{TenantID: e.tenant, ProcessoID: e.processo})
	if err != nil || len(pendentes) != 1 {
		t.Fatalf("pendentes: %d, %v", len(pendentes), err)
	}
	ids := []pgtype.UUID{pendentes[0].ID}

	const jobs = 6
	marcadas := make([]int, jobs)
	var wg sync.WaitGroup
	for i := range jobs {
		wg.Go(func() {
			r, err := q.MarcarAvisadas(t.Context(), db.MarcarAvisadasParams{TenantID: e.tenant, Ids: ids})
			if err != nil {
				t.Error(err)
			}
			marcadas[i] = len(r)
		})
	}
	wg.Wait()
	total := 0
	for _, n := range marcadas {
		total += n
	}
	if total != 1 {
		t.Fatalf("%d jobs marcaram a mesma leitura; devia ser 1", total)
	}
	if err := q.DesmarcarAvisadas(t.Context(), db.DesmarcarAvisadasParams{TenantID: e.tenant, Ids: ids}); err != nil {
		t.Fatal(err)
	}
	if p, _ := q.LeiturasParaAvisar(t.Context(), db.LeiturasParaAvisarParams{TenantID: e.tenant, ProcessoID: e.processo}); len(p) != 1 {
		t.Fatal("desmarcar devia devolver a leitura aos pendentes")
	}
}

func TestLigarPeloAgente_SoProcessoSemCliente(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	e := novoEscritorioDeTeste(t, pool)
	ligar := func(contato pgtype.UUID, por string) int64 {
		t.Helper()
		n, err := q.LigarPeloAgente(t.Context(), db.LigarPeloAgenteParams{TenantID: e.tenant, ID: e.processo, ContatoID: contato, LigadoPor: por})
		if err != nil {
			t.Fatal(err)
		}
		return n
	}
	if ligar(contatoDeTeste(t, pool, e.tenant, "Maria"), "equipe") != 0 {
		t.Fatal("o agente só liga como agente_cpf ou agente_nome")
	}
	if ligar(contatoDeTeste(t, pool, e.tenant, "Maria"), "agente_nome") != 1 {
		t.Fatal("processo sem cliente devia ser ligado")
	}
	if ligar(contatoDeTeste(t, pool, e.tenant, "João"), "agente_cpf") != 0 {
		t.Fatal("o agente não troca o cliente de processo já ligado")
	}
}

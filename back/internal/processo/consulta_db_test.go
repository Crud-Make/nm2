package processo

import (
	"errors"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/back/internal/processo/internal/db"
)

// Spec 026, cenários 15, 18, 20 e 23: o que a consulta do cliente lê e o isolamento entre escritórios.

func TestConsultaDoCliente_TresUltimasSemSegredo(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	e := novoEscritorioDeTeste(t, pool)
	cliente := contatoDeTeste(t, pool, e.tenant, "Maria")
	if _, err := q.LigarPeloAgente(t.Context(), db.LigarPeloAgenteParams{
		TenantID: e.tenant, ID: e.processo, ContatoID: cliente, LigadoPor: "agente_cpf",
	}); err != nil {
		t.Fatal(err)
	}
	for d := 1; d <= 3; d++ {
		e.lancar(t, pool, dia(2026, 10, d), "antiga")
	}
	e.lancar(t, pool, dia(2026, 10, 4), strings.Repeat("x", 3000))
	lida := e.lancar(t, pool, dia(2026, 10, 5), "texto cru")
	if err := gravarLeituraDoAgente(t, q, e.tenant, lida, "saiu um despacho"); err != nil {
		t.Fatal(err)
	}

	segredo, err := q.CadastrarProcesso(t.Context(), db.CadastrarProcessoParams{
		TenantID: e.tenant, NumeroCnj: cnjAleatorio(t), ContatoID: cliente, Situacao: "ativo", SegredoJustica: true, CriadoPor: e.usuario,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := q.LancarMovimentacao(t.Context(), db.LancarMovimentacaoParams{
		TenantID: e.tenant, ProcessoID: segredo, DataMovimento: dia(2026, 10, 6), Texto: "sigiloso", CriadoPor: e.usuario,
	}); err != nil {
		t.Fatal(err)
	}

	ps, err := q.ProcessosDoContato(t.Context(), db.ProcessosDoContatoParams{TenantID: e.tenant, ContatoID: cliente})
	if err != nil || len(ps) != 2 || !ps[0].SegredoJustica {
		t.Fatalf("processos do contato, o de movimentação mais recente primeiro: %+v, %v", ps, err)
	}
	movs, err := q.UltimasMovimentacoesDosProcessos(t.Context(), db.UltimasMovimentacoesDosProcessosParams{
		TenantID: e.tenant, Ids: []pgtype.UUID{e.processo, segredo},
	})
	if err != nil || len(movs) != 3 {
		t.Fatalf("3 movimentações e nada do processo em segredo: %+v, %v", movs, err)
	}
	if movs[0].Texto != "saiu um despacho" || movs[0].Tipo != "despacho" {
		t.Fatalf("a lida vai pelo resumo ao cliente: %+v", movs[0])
	}
	if len(movs[1].Texto) != 2000 || movs[1].Tipo != "" {
		t.Fatalf("sem leitura vão até 2.000 caracteres do texto: %d", len(movs[1].Texto))
	}
}

func TestIsolamento026_EscritorioANaoLeNemMudaDoB(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	a, b := novoEscritorioDeTeste(t, pool), novoEscritorioDeTeste(t, pool)
	movB := b.lancar(t, pool, dia(2026, 10, 1), "Prazo de 15 dias")
	if err := gravarLeituraDoAgente(t, q, b.tenant, movB, "resumo do B"); err != nil {
		t.Fatal(err)
	}
	prazoB, err := q.DefinirPrazo(t.Context(), db.DefinirPrazoParams{
		TenantID: b.tenant, MovimentacaoID: movB, Dias: 15, DataLimite: dia(2026, 10, 22), CriadoPor: b.usuario,
	})
	if err != nil {
		t.Fatal(err)
	}
	clienteB := contatoDeTeste(t, pool, b.tenant, "Cliente do B")
	if _, err := q.LigarProcesso(t.Context(), db.LigarProcessoParams{TenantID: b.tenant, ID: b.processo, ContatoID: clienteB}); err != nil {
		t.Fatal(err)
	}

	semLinha := func(nome string, err error) {
		t.Helper()
		if !errors.Is(err, pgx.ErrNoRows) {
			t.Errorf("%s: A alcançou dado do B: %v", nome, err)
		}
	}
	hoje := dia(2026, 10, 28)
	_, err = q.VerProcesso(t.Context(), db.VerProcessoParams{TenantID: a.tenant, ID: b.processo, Hoje: hoje})
	semLinha("VerProcesso", err)
	_, err = q.VerMovimentacao(t.Context(), db.VerMovimentacaoParams{TenantID: a.tenant, ID: movB})
	semLinha("VerMovimentacao", err)
	_, err = q.MovimentacaoParaLer(t.Context(), db.MovimentacaoParaLerParams{TenantID: a.tenant, ID: movB})
	semLinha("MovimentacaoParaLer", err)
	_, err = q.ProcessoParaAvisar(t.Context(), db.ProcessoParaAvisarParams{TenantID: a.tenant, ID: b.processo})
	semLinha("ProcessoParaAvisar", err)
	_, err = q.EditarProcesso(t.Context(), db.EditarProcessoParams{TenantID: a.tenant, ID: b.processo, SegredoJustica: pgtype.Bool{Bool: true, Valid: true}})
	semLinha("EditarProcesso", err)
	_, err = q.LancarMovimentacao(t.Context(), db.LancarMovimentacaoParams{TenantID: a.tenant, ProcessoID: b.processo, DataMovimento: hoje, Texto: "x", CriadoPor: a.usuario})
	semLinha("LancarMovimentacao", err)
	_, err = q.CorrigirLeitura(t.Context(), db.CorrigirLeituraParams{TenantID: a.tenant, MovimentacaoID: movB, Tipo: texto("outro"), ResumoEquipe: texto("A"), ResumoCliente: texto("A"), EditadaPor: a.usuario})
	semLinha("CorrigirLeitura", err)
	_, err = q.DefinirPrazo(t.Context(), db.DefinirPrazoParams{TenantID: a.tenant, MovimentacaoID: movB, Dias: 1, DataLimite: hoje, CriadoPor: a.usuario})
	semLinha("DefinirPrazo", err)
	_, err = q.CumprirPrazo(t.Context(), db.CumprirPrazoParams{TenantID: a.tenant, ID: prazoB.ID})
	semLinha("CumprirPrazo", err)

	vazio := func(nome string, n int, err error) {
		t.Helper()
		if err != nil || n != 0 {
			t.Errorf("%s: A viu %d linhas do B: %v", nome, n, err)
		}
	}
	lista, err := q.ListarProcessos(t.Context(), db.ListarProcessosParams{TenantID: a.tenant, Hoje: hoje, Limite: 100,
		CursorEm: pgtype.Timestamptz{InfinityModifier: pgtype.Infinity, Valid: true}, CursorID: uuidMaximo()})
	if err != nil || len(lista) != 1 || lista[0].ID != a.processo {
		t.Errorf("ListarProcessos: A devia ver só o próprio: %+v, %v", lista, err)
	}
	linha, err := q.LinhaDoTempo(t.Context(), db.LinhaDoTempoParams{TenantID: a.tenant, ProcessoID: b.processo})
	vazio("LinhaDoTempo", len(linha), err)
	pend, err := q.LeiturasParaAvisar(t.Context(), db.LeiturasParaAvisarParams{TenantID: a.tenant, ProcessoID: b.processo})
	vazio("LeiturasParaAvisar", len(pend), err)
	ps, err := q.ProcessosDoContato(t.Context(), db.ProcessosDoContatoParams{TenantID: a.tenant, ContatoID: clienteB})
	vazio("ProcessosDoContato", len(ps), err)
	movs, err := q.UltimasMovimentacoesDosProcessos(t.Context(), db.UltimasMovimentacoesDosProcessosParams{TenantID: a.tenant, Ids: []pgtype.UUID{b.processo}})
	vazio("UltimasMovimentacoesDosProcessos", len(movs), err)
	leituraB, err := q.MovimentacaoParaLer(t.Context(), db.MovimentacaoParaLerParams{TenantID: b.tenant, ID: movB})
	if err != nil {
		t.Fatal(err)
	}
	marcadas, err := q.MarcarAvisadas(t.Context(), db.MarcarAvisadasParams{TenantID: a.tenant, Ids: []pgtype.UUID{leituraB.LeituraID}})
	vazio("MarcarAvisadas", len(marcadas), err)
	n, err := q.GravarPrazoDoLeitor(t.Context(), db.GravarPrazoDoLeitorParams{TenantID: a.tenant, MovimentacaoID: movB, Dias: 1, DataLimite: hoje})
	if err == nil || len(n) != 0 {
		t.Errorf("GravarPrazoDoLeitor: a FK composta devia recusar movimentação do B: %v, %v", n, err)
	}
	if err := gravarLeituraDoAgente(t, q, a.tenant, movB, "A"); err == nil {
		t.Error("GravarLeitura: a FK composta devia recusar movimentação do B")
	}
	if _, err := q.LigarPeloAgente(t.Context(), db.LigarPeloAgenteParams{TenantID: a.tenant, ID: a.processo, ContatoID: clienteB, LigadoPor: "agente_cpf"}); err == nil {
		t.Error("LigarPeloAgente: a FK composta devia recusar contato do B")
	}
}

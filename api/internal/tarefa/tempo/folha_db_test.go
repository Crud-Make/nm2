package tempo

import (
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// Spec 055-G, item 51: a folha da semana de São Paulo, só a própria para o atendente, sem as tarefas do espaço privado
// que quem pede não vê; e o tenant B não alcança nada do A.
func TestFolhaDaSemanaPapelEEspacoPrivado(t *testing.T) {
	pool := testebanco.Pool(t)
	ctx := t.Context()
	c := novoClickNM(t, pool)
	d := equipeDoPool(pool)
	publica := naEntrada(t, pool, c, db.CriarTarefaParams{Descricao: "Pública"})
	lista, aFazer := listaPrivada(t, pool, c)
	sigilo := naEntrada(t, pool, c, db.CriarTarefaParams{Descricao: "Sigilo"})
	paraLista(t, pool, c, sigilo, lista, aFazer)
	bia, caio := atendenteNovo(t, pool, c.escritorio), atendenteNovo(t, pool, c.escritorio)
	// terça 03/11/2026 às 23h30 em São Paulo já é quarta em UTC: conta na terça.
	terca := time.Date(2026, 11, 4, 2, 30, 0, 0, time.UTC)
	for _, k := range []struct {
		tarefa    pgtype.UUID
		faturavel bool
	}{{publica, true}, {sigilo, false}} {
		n := NovoTempo{Inicio: terca, Fim: terca.Add(time.Hour), DuracaoSeg: 3600, Faturavel: k.faturavel, Usuario: bia.UsuarioID}
		if _, err := LancarTempo(ctx, pool, d, c.quem(), k.tarefa, n); err != nil {
			t.Fatal(err)
		}
	}
	conferirFolhas(t, pool, c, bia, caio)
	domingo := time.Date(2026, 11, 8, 0, 0, 0, 0, time.UTC)
	outro := novoEscritorio(t, pool)
	if _, err := VerFolha(ctx, pool, d, c.quem(), outro.usuario, domingo); !errors.Is(err, ErrPessoaDaFolha) {
		t.Fatalf("pessoa de outro escritório = %v", err)
	}
	if v, _ := VerFolha(ctx, pool, d, c.quem(), bia.UsuarioID, domingo.AddDate(0, 0, 1)); v.TotalSeg != 0 {
		t.Fatalf("a semana seguinte não tem o lançamento: %+v", v)
	}
}

// conferirFolhas: o gestor vê as duas tarefas de Bia; Bia só a pública; Caio não vê a de Bia.
func conferirFolhas(t *testing.T, pool *pgxpool.Pool, c clicknm, bia, caio sessao.Identidade) {
	t.Helper()
	ctx, d := t.Context(), equipeDoPool(pool)
	domingo := time.Date(2026, 11, 8, 0, 0, 0, 0, time.UTC)
	f, err := VerFolha(ctx, pool, d, c.quem(), bia.UsuarioID, domingo)
	if err != nil || f.Semana != "2026-11-02" || f.Dias[6] != "2026-11-08" || len(f.Linhas) != 2 {
		t.Fatalf("folha do gestor = %+v, %v", f, err)
	}
	if f.TotaisPorDia[1] != 7200 || f.TotalSeg != 7200 || f.TotalFaturavelSeg != 3600 || f.Usuario.Nome != "Bia" {
		t.Fatalf("totais = %+v", f)
	}
	propria, err := VerFolha(ctx, pool, d, bia, pgtype.UUID{}, domingo)
	if err != nil || len(propria.Linhas) != 1 || propria.Linhas[0].Tarefa.Descricao != "Pública" || propria.TotalSeg != 3600 {
		t.Fatalf("a própria folha sem o espaço privado = %+v, %v", propria, err)
	}
	if _, err := VerFolha(ctx, pool, d, caio, bia.UsuarioID, domingo); !errors.Is(err, ErrSoGestorTempo) {
		t.Fatalf("atendente vê a de outra pessoa = %v", err)
	}
}

func TestTempoTenantBNaoAlcancaA(t *testing.T) {
	pool := testebanco.Pool(t)
	ctx := t.Context()
	c := novoClickNM(t, pool)
	d := equipeDoPool(pool)
	tarefaID := naEntrada(t, pool, c, db.CriarTarefaParams{})
	l, err := LancarTempo(ctx, pool, d, c.quem(), tarefaID, NovoTempo{Inicio: time.Now().Add(-time.Hour), Fim: time.Now(), DuracaoSeg: 3600})
	if err != nil {
		t.Fatal(err)
	}
	b := novoEscritorio(t, pool)
	quemB := sessao.Identidade{TenantID: b.tenant, UsuarioID: b.usuario, Papel: sessao.Admin}
	if _, err := ListarTempo(ctx, pool, d, quemB, tarefaID); !errors.Is(err, tarefa.ErrNaoEncontrada) {
		t.Fatalf("listar do A = %v", err)
	}
	if _, err := IniciarCronometro(ctx, pool, d, quemB, tarefaID); !errors.Is(err, tarefa.ErrNaoEncontrada) {
		t.Fatalf("cronômetro na tarefa do A = %v", err)
	}
	if err := ApagarTempo(ctx, pool, quemB, uuidDe(t, l.ID)); !errors.Is(err, ErrTempoNaoEncontrado) {
		t.Fatalf("apagar o do A = %v", err)
	}
	if _, err := GravarEstimativas(ctx, pool, quemB, tarefaID, nil); !errors.Is(err, tarefa.ErrNaoEncontrada) {
		t.Fatalf("estimativas do A = %v", err)
	}
	f, err := VerFolha(ctx, pool, d, quemB, pgtype.UUID{}, time.Now())
	if err != nil || f.TotalSeg != 0 {
		t.Fatalf("a folha do B não tem o tempo do A: %+v, %v", f, err)
	}
}

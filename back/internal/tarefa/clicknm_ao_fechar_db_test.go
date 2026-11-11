package tarefa

import (
	"slices"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/back/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

// Spec 055-B, itens 13 e 21, contra o Postgres: ao fechar, o aviso de dependência, o desbloqueio e a recorrência
// (uma só por ciclo, mesmo chamando de novo).

func fechar(t *testing.T, pool *pgxpool.Pool, quem sessao.Identidade, tarefa pgtype.UUID) []string {
	t.Helper()
	var avisos []string
	err := eventos.EmTransacao(t.Context(), pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(t.Context(), `UPDATE tarefas SET status = 'concluida', concluida_em = now() WHERE tenant_id = $1 AND id = $2`,
			quem.TenantID, tarefa); err != nil {
			return err
		}
		var err error
		avisos, err = aoFecharTarefa(t.Context(), tx, quem, tarefa)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return avisos
}

func comRecorrencia(t *testing.T, pool *pgxpool.Pool, c clicknm, tarefa pgtype.UUID, regra string, prazo time.Time) {
	t.Helper()
	if _, err := pool.Exec(t.Context(), `UPDATE tarefas SET recorrencia = $3::jsonb, prazo = $4 WHERE tenant_id = $1 AND id = $2`,
		c.tenant, tarefa, regra, prazo); err != nil {
		t.Fatal(err)
	}
}

func TestAoFecharDependenciaEDesbloqueio(t *testing.T) {
	pool := testebanco.Pool(t)
	ctx := t.Context()
	c := novoClickNM(t, pool)
	a, b, x := naEntrada(t, pool, c, db.CriarTarefaParams{}), naEntrada(t, pool, c, db.CriarTarefaParams{}), naEntrada(t, pool, c, db.CriarTarefaParams{})
	for _, d := range []Dependencia{{Espera: a, EsperaPor: b}, {Espera: x, EsperaPor: a}} {
		if _, err := LigarDependencia(ctx, pool, c.quem(), d.Espera, Dependencia{Espera: d.Espera, EsperaPor: d.EsperaPor, Campo: "esperaPorId"}); err != nil {
			t.Fatal(err)
		}
	}
	if avisos := fechar(t, pool, c.quem(), a); !slices.Equal(avisos, []string{avisoDependenciaAberta}) {
		t.Fatalf("fechar a com b aberta = %v, quer dependencia_aberta", avisos)
	}
	if n := testebanco.Eventos(t, pool, c.tenant, "tarefa.desbloqueada.v1"); n != 1 {
		t.Fatalf("x esperava só por a: %d desbloqueios, quer 1", n)
	}
	if avisos := fechar(t, pool, c.quem(), b); len(avisos) != 0 {
		t.Fatalf("b não espera por ninguém: %v", avisos)
	}
}

func TestRecorrenciaNovaUmaPorCiclo(t *testing.T) {
	pool := testebanco.Pool(t)
	c := novoClickNM(t, pool)
	st := statusPorNome(t, pool, c, noLista, c.lista)
	tarefa := naEntrada(t, pool, c, db.CriarTarefaParams{ResponsavelID: c.usuario})
	if err := db.New(pool).TrocarResponsaveis(t.Context(), db.TrocarResponsaveisParams{TenantID: c.tenant, TarefaID: tarefa, UsuarioIds: []pgtype.UUID{c.usuario}}); err != nil {
		t.Fatal(err)
	}
	prazo := time.Date(2030, 3, 4, 9, 0, 0, 0, FusoSP)
	comRecorrencia(t, pool, c, tarefa, `{"tipo":"semanal","intervalo":1,"acao":"nova","copiar":["responsaveis"]}`, prazo)
	fechar(t, pool, c.quem(), tarefa)
	fechar(t, pool, c.quem(), tarefa)
	var n int
	var nova db.Tarefa
	err := pool.QueryRow(t.Context(), `SELECT count(*) OVER (), id, status_id, prazo, motivo, responsavel_id FROM tarefas
		WHERE tenant_id = $1 AND origem = 'recorrencia' AND chave_origem = $2::text`, c.tenant, tarefa).
		Scan(&n, &nova.ID, &nova.StatusID, &nova.Prazo, &nova.Motivo, &nova.ResponsavelID)
	if err != nil || n != 1 {
		t.Fatalf("o ciclo devia gerar uma só: %d %v", n, err)
	}
	if nova.StatusID.String() != st["A fazer"] || !nova.Prazo.Time.Equal(prazo.AddDate(0, 0, 7)) || nova.Motivo.String != "Repete toda semana" {
		t.Fatalf("a nova nasce no A fazer, uma semana depois, com o motivo: %+v", nova)
	}
	if nova.ResponsavelID != c.usuario {
		t.Fatalf("copiar responsaveis devia levar o responsável: %v", nova.ResponsavelID)
	}
}

func TestRecorrenciaReabre(t *testing.T) {
	pool := testebanco.Pool(t)
	c := novoClickNM(t, pool)
	tarefa := naEntrada(t, pool, c, db.CriarTarefaParams{})
	prazo := time.Date(2030, 1, 31, 9, 0, 0, 0, FusoSP)
	comRecorrencia(t, pool, c, tarefa, `{"tipo":"mensal","intervalo":1,"acao":"reabrir"}`, prazo)
	fechar(t, pool, c.quem(), tarefa)
	t2, err := Ver(t.Context(), pool, c.tenant, tarefa)
	if err != nil {
		t.Fatal(err)
	}
	if t2.Status != "pendente" || t2.Prazo == nil || !t2.Prazo.Equal(time.Date(2030, 2, 28, 9, 0, 0, 0, FusoSP)) {
		t.Fatalf("reabrir volta a pendente com o prazo do mês seguinte: %s %v", t2.Status, t2.Prazo)
	}
	if linhasDeHistorico(t, pool, c.tenant, tarefa, "prazo") != 1 {
		t.Fatal("reabrir grava o prazo novo no histórico")
	}
}

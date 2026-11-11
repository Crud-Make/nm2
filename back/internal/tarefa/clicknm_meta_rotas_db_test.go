package tarefa

import (
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

// Spec 055-H contra o Postgres: o alvo Tarefas muda ao concluir e conta só o que a pessoa vê, a privada só para os
// donos, quem mexe (403), o histórico na atualização, o 422 com o campo e o tenant B (404).

func txt(s string) *string { return &s }

func numero(f float64) *float64 { return &f }

func metaPelaRegra(t *testing.T, pool *pgxpool.Pool, quem sessao.Identidade, e EntradaMeta) Meta {
	t.Helper()
	m, err := CriarMeta(t.Context(), pool, equipeDoPool(pool), quem, e)
	if err != nil {
		t.Fatalf("criar meta: %v", err)
	}
	return m
}

func alvoPelaRegra(t *testing.T, pool *pgxpool.Pool, quem sessao.Identidade, meta string, e EntradaAlvoMeta) AlvoMeta {
	t.Helper()
	a, err := CriarAlvoMeta(t.Context(), pool, quem, uuidDe(t, meta), e)
	if err != nil {
		t.Fatalf("criar alvo: %v", err)
	}
	return a
}

func TestAlvoTarefasMudaAoConcluirEContaSoOQueAPessoaVe(t *testing.T) {
	pool := testebanco.Pool(t)
	ctx := t.Context()
	c := novoClickNM(t, pool)
	a := naEntrada(t, pool, c, db.CriarTarefaParams{Descricao: "A"})
	naEntrada(t, pool, c, db.CriarTarefaParams{Descricao: "B"})
	m := metaPelaRegra(t, pool, c.quem(), EntradaMeta{Nome: txt("Entregas")})
	alvo := alvoPelaRegra(t, pool, c.quem(), m.ID, EntradaAlvoMeta{Nome: txt("Lista"), Tipo: txt(alvoTarefas), ListaID: &c.lista})
	if alvo.Progresso != 0 || *alvo.TarefasTotal != 2 {
		t.Fatalf("antes = %+v, quer 0 de 2", alvo)
	}
	if _, err := MudarStatus(ctx, pool, c.quem(), a, "concluida"); err != nil {
		t.Fatal(err)
	}
	v, err := VerMeta(ctx, pool, equipeDoPool(pool), c.quem(), uuidDe(t, m.ID))
	if err != nil || v.Progresso != 0.5 || *v.Alvos[0].TarefasConcluidas != 1 || v.Alvos[0].Historico == nil {
		t.Fatalf("depois de concluir = %+v, %v; quer 1 de 2 e o histórico vazio", v, err)
	}
	// O espaço vira privado: o atendente de fora dele não vê as tarefas (0 de 0); o admin continua vendo.
	if _, err := pool.Exec(ctx, `UPDATE espacos SET privado = true WHERE tenant_id = $1 AND id = $2`, c.tenant, c.espaco); err != nil {
		t.Fatal(err)
	}
	fora := pessoa(t, pool, c.tenant, sessao.Atendente)
	v, err = VerMeta(ctx, pool, equipeDoPool(pool), fora, uuidDe(t, m.ID))
	if err != nil || *v.Alvos[0].TarefasTotal != 0 || v.Progresso != 0 {
		t.Fatalf("quem não vê o espaço = %+v, %v; quer 0 de 0", v.Alvos, err)
	}
}

func TestMetaPrivadaSoParaDonosQuemCriouEAdmin(t *testing.T) {
	pool := testebanco.Pool(t)
	ctx := t.Context()
	c := novoClickNM(t, pool)
	d := equipeDoPool(pool)
	criador := pessoa(t, pool, c.tenant, sessao.Atendente)
	dono := pessoa(t, pool, c.tenant, sessao.Atendente)
	gestor := pessoa(t, pool, c.tenant, sessao.Gestor)
	verdade := true
	m := metaPelaRegra(t, pool, criador, EntradaMeta{Nome: txt("Sigilo"), Privada: &verdade, DonoIDs: &[]pgtype.UUID{dono.UsuarioID}})
	id := uuidDe(t, m.ID)
	for _, quem := range []sessao.Identidade{criador, dono, c.quem()} {
		if _, err := VerMeta(ctx, pool, d, quem, id); err != nil {
			t.Fatalf("%s vê a privada: %v", quem.Papel, err)
		}
	}
	if _, err := VerMeta(ctx, pool, d, gestor, id); !errors.Is(err, ErrMetaNaoEncontrada) {
		t.Fatalf("gestor sem ser dono = %v, quer 404", err)
	}
	if ms, err := ListarMetas(ctx, pool, d, gestor, FiltroMetas{}); err != nil || len(ms) != 0 {
		t.Fatalf("lista do gestor = %d, %v; quer vazia", len(ms), err)
	}
	if ms, err := ListarMetas(ctx, pool, d, dono, FiltroMetas{}); err != nil || len(ms) != 1 || len(ms[0].Donos) != 1 {
		t.Fatalf("lista do dono = %+v, %v", ms, err)
	}
}

func TestSoDonoQuemCriouGestorEAdminMexemNaMeta(t *testing.T) {
	pool := testebanco.Pool(t)
	ctx := t.Context()
	c := novoClickNM(t, pool)
	d := equipeDoPool(pool)
	criador := pessoa(t, pool, c.tenant, sessao.Atendente)
	outro := pessoa(t, pool, c.tenant, sessao.Atendente)
	gestor := pessoa(t, pool, c.tenant, sessao.Gestor)
	m := metaPelaRegra(t, pool, criador, EntradaMeta{Nome: txt("Receita")})
	if len(m.Donos) != 1 || m.Donos[0].ID != criador.UsuarioID.String() || m.Numero < 1 {
		t.Fatalf("sem donoIds o dono é quem cria: %+v", m)
	}
	id := uuidDe(t, m.ID)
	if _, err := EditarMeta(ctx, pool, d, outro, id, EdicaoMeta{Nome: txt("X")}); !errors.Is(err, ErrSoDonoDaMeta) {
		t.Fatalf("outro edita = %v, quer 403", err)
	}
	if err := ApagarMeta(ctx, pool, outro, id); !errors.Is(err, ErrSoDonoDaMeta) {
		t.Fatalf("outro apaga = %v, quer 403", err)
	}
	if _, err := CriarAlvoMeta(ctx, pool, outro, id, EntradaAlvoMeta{Nome: txt("A"), Tipo: txt(alvoSimNao)}); !errors.Is(err, ErrSoDonoDaMeta) {
		t.Fatalf("outro cria alvo = %v, quer 403", err)
	}
	verdade := true
	e, err := EditarMeta(ctx, pool, d, gestor, id, EdicaoMeta{Nome: txt("Receita 2026"), Arquivada: &verdade})
	if err != nil || e.Nome != "Receita 2026" || e.ArquivadaEm == nil {
		t.Fatalf("gestor edita e arquiva = %+v, %v", e, err)
	}
	if ms, _ := ListarMetas(ctx, pool, d, gestor, FiltroMetas{}); len(ms) != 0 {
		t.Fatal("a arquivada sai da lista das ativas")
	}
	if err := ApagarMeta(ctx, pool, criador, id); err != nil {
		t.Fatalf("quem criou apaga = %v", err)
	}
}

func TestAtualizarAlvoGravaHistoricoEProgresso(t *testing.T) {
	pool := testebanco.Pool(t)
	ctx := t.Context()
	c := novoClickNM(t, pool)
	m := metaPelaRegra(t, pool, c.quem(), EntradaMeta{Nome: txt("Reduzir custo")})
	alvo := alvoPelaRegra(t, pool, c.quem(), m.ID, EntradaAlvoMeta{Nome: txt("Custo"), Tipo: txt(alvoMoeda), Inicio: numero(100), Alvo: numero(60)})
	if *alvo.Atual != 100 || *alvo.Unidade != moedaPadraoMeta || alvo.Progresso != 0 {
		t.Fatalf("padrões da moeda = %+v", alvo)
	}
	id := uuidDe(t, alvo.ID)
	a, err := AtualizarAlvoMeta(ctx, pool, c.quem(), id, AtualizacaoAlvoMeta{Atual: numero(80), Nota: txt("cortou o aluguel")})
	if err != nil || a.Progresso != 0.5 || a.Historico == nil || len(*a.Historico) != 1 || (*a.Historico)[0].Nota != "cortou o aluguel" {
		t.Fatalf("atualizar = %+v, %v; quer 0,5 e uma linha no histórico", a, err)
	}
	if (*a.Historico)[0].Usuario.Nome != "Dra. Ana" {
		t.Fatalf("histórico com quem atualizou: %+v", (*a.Historico)[0])
	}
	verdade := true
	if _, err := AtualizarAlvoMeta(ctx, pool, c.quem(), id, AtualizacaoAlvoMeta{Feito: &verdade}); campoDoErro(err) != "feito" {
		t.Fatalf("feito na moeda = %v, quer 422 em feito", err)
	}
}

func TestMetaRecusaReferenciaDeForaComOCampo(t *testing.T) {
	pool := testebanco.Pool(t)
	ctx := t.Context()
	a, b := novoClickNM(t, pool), novoClickNM(t, pool)
	d := equipeDoPool(pool)
	if _, err := CriarMeta(ctx, pool, d, a.quem(), EntradaMeta{Nome: txt("M"), DonoIDs: &[]pgtype.UUID{b.usuario}}); campoDoErro(err) != "donoIds" {
		t.Fatalf("dono do B = %v, quer 422 em donoIds", err)
	}
	pastaB, err := CriarPastaMetas(ctx, pool, b.quem(), "Pasta B", pgtype.UUID{})
	if err != nil {
		t.Fatal(err)
	}
	idPastaB := uuidDe(t, pastaB.ID)
	if _, err := CriarMeta(ctx, pool, d, a.quem(), EntradaMeta{Nome: txt("M"), PastaID: &idPastaB}); campoDoErro(err) != "pastaId" {
		t.Fatalf("pasta do B = %v, quer 422 em pastaId", err)
	}
	m := metaPelaRegra(t, pool, a.quem(), EntradaMeta{Nome: txt("M")})
	tarefaB := naEntrada(t, pool, b, db.CriarTarefaParams{Descricao: "do B"})
	_, err = CriarAlvoMeta(ctx, pool, a.quem(), uuidDe(t, m.ID), EntradaAlvoMeta{Nome: txt("T"), Tipo: txt(alvoTarefas), ListaID: &b.lista})
	if campoDoErro(err) != "listaId" {
		t.Fatalf("lista do B = %v, quer 422 em listaId", err)
	}
	_, err = CriarAlvoMeta(ctx, pool, a.quem(), uuidDe(t, m.ID), EntradaAlvoMeta{Nome: txt("T"), Tipo: txt(alvoTarefas), TarefaIDs: &[]pgtype.UUID{tarefaB}})
	if campoDoErro(err) != "tarefaIds" {
		t.Fatalf("tarefa do B = %v, quer 422 em tarefaIds", err)
	}
	// Tenant B: a meta, o alvo e a pasta de A dão 404.
	if _, err := VerMeta(ctx, pool, d, b.quem(), uuidDe(t, m.ID)); !errors.Is(err, ErrMetaNaoEncontrada) {
		t.Fatalf("B vê a meta de A = %v", err)
	}
	if err := ApagarPastaMetas(ctx, pool, a.quem(), idPastaB); !errors.Is(err, ErrPastaMetaSumiu) {
		t.Fatalf("A apaga a pasta de B = %v", err)
	}
}

func TestLimiteDeAlvosEIdempotencia(t *testing.T) {
	pool := testebanco.Pool(t)
	ctx := t.Context()
	c := novoClickNM(t, pool)
	var chave pgtype.UUID
	if err := chave.Scan("0192f0c4-0000-7000-8000-000000000001"); err != nil {
		t.Fatal(err)
	}
	m := metaPelaRegra(t, pool, c.quem(), EntradaMeta{Nome: txt("M"), Chave: chave})
	if de := metaPelaRegra(t, pool, c.quem(), EntradaMeta{Nome: txt("M"), Chave: chave}); de.ID != m.ID {
		t.Fatal("a mesma chave devolve a meta já criada")
	}
	outro := pessoa(t, pool, c.tenant, sessao.Gestor)
	if _, err := CriarMeta(ctx, pool, equipeDoPool(pool), outro, EntradaMeta{Nome: txt("M"), Chave: chave}); !errors.Is(err, errChaveMetaDeOutro) {
		t.Fatalf("chave de outra pessoa = %v, quer 422", err)
	}
	for i := range maxAlvosMeta {
		a := alvoPelaRegra(t, pool, c.quem(), m.ID, EntradaAlvoMeta{Nome: txt("A"), Tipo: txt(alvoSimNao)})
		if a.Ordem != int32(i) {
			t.Fatalf("ordem %d, quer %d", a.Ordem, i)
		}
	}
	if _, err := CriarAlvoMeta(ctx, pool, c.quem(), uuidDe(t, m.ID), EntradaAlvoMeta{Nome: txt("A"), Tipo: txt(alvoSimNao)}); !errors.Is(err, errLimiteAlvosMeta) {
		t.Fatalf("51º alvo = %v, quer 422", err)
	}
}

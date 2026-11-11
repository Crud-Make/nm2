package tarefa

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
)

// Spec 055-B, parte B1, contra o Postgres: campos novos, listas, histórico, subtarefa, fechar com aviso e o privado.

func novaB1(t *testing.T, pool *pgxpool.Pool, c clicknm, n Nova) Tarefa {
	t.Helper()
	if n.Prioridade == "" {
		n.Prioridade = "media"
	}
	tf, err := Criar(t.Context(), pool, equipeDoPool(pool), c.quem(), n)
	if err != nil {
		t.Fatalf("criar %q: %v", n.Descricao, err)
	}
	return tf
}

func outroUsuario(t *testing.T, pool *pgxpool.Pool, tenant pgtype.UUID) pgtype.UUID {
	t.Helper()
	var id pgtype.UUID
	if err := pool.QueryRow(t.Context(), `INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
		VALUES ($1, 'o' || uuidv7() || '@teste.br', 'Caio', 'atendente', 'x') RETURNING id`, tenant).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

func historico(t *testing.T, pool *pgxpool.Pool, tenant, tarefa pgtype.UUID) map[string]string {
	t.Helper()
	rows, err := pool.Query(t.Context(), `SELECT campo, fonte FROM tarefas_historico WHERE tenant_id = $1 AND tarefa_id = $2`, tenant, tarefa)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	m := map[string]string{}
	for rows.Next() {
		var campo, fonte string
		if err := rows.Scan(&campo, &fonte); err != nil {
			t.Fatal(err)
		}
		m[campo] = fonte
	}
	return m
}

func TestTarefaNovaComCamposDoClickNM(t *testing.T) {
	pool := testebanco.Pool(t)
	c := novoClickNM(t, pool)
	caio := outroUsuario(t, pool, c.tenant)
	tag, err := CriarTag(t.Context(), pool, c.quem(), c.espaco, "Urgente", "#ff0000")
	if err != nil {
		t.Fatal(err)
	}
	st := statusPorNome(t, pool, c, noLista, c.lista)
	n := Nova{Descricao: "Petição", NovaClickNM: NovaClickNM{ListaID: c.lista, StatusID: uuidDe(t, st["Em andamento"]),
		EstimativaMin: pgtype.Int4{Int32: 90, Valid: true}, Pontos: pgtype.Int4{Int32: 3, Valid: true},
		DescricaoRica: []byte(`{"blocos":[{"id":"b1","tipo":"paragrafo","texto":"oi"}]}`),
		Listas:        Listas{ResponsavelIDs: []pgtype.UUID{caio, c.usuario}, ObservadorIDs: []pgtype.UUID{c.usuario}, TagIDs: []pgtype.UUID{uuidDe(t, tag.ID)}}}}
	n.ResponsavelID = caio
	tf := novaB1(t, pool, c, n)
	if tf.Responsavel == nil || tf.Responsavel.ID != caio.String() || len(tf.Responsaveis) != 2 || tf.Responsaveis[0].ID != caio.String() {
		t.Errorf("responsáveis = %+v / %+v, quero Caio primeiro e dois na lista", tf.Responsavel, tf.Responsaveis)
	}
	if len(tf.Observadores) != 1 || len(tf.Tags) != 1 || tf.Tags[0].Nome != "Urgente" || tf.StatusID != st["Em andamento"] {
		t.Errorf("observadores %v, tags %v, status %s", tf.Observadores, tf.Tags, tf.StatusID)
	}
	conferirCamposNovos(t, tf)
}

func conferirCamposNovos(t *testing.T, tf Tarefa) {
	t.Helper()
	if tf.EstimativaMin == nil || *tf.EstimativaMin != 90 || tf.Pontos == nil || *tf.Pontos != 3 || !tf.PrazoComHora || len(tf.DescricaoRica) == 0 {
		t.Errorf("campos = %+v", tf)
	}
}

func TestTagDeOutroEspacoE422(t *testing.T) {
	pool := testebanco.Pool(t)
	c := novoClickNM(t, pool)
	outro, _, _ := privado(t, pool, c)
	tagFora, err := CriarTag(t.Context(), pool, c.quem(), outro, "Sigilo", "#000000")
	if err != nil {
		t.Fatal(err)
	}
	_, err = Criar(t.Context(), pool, equipeDoPool(pool), c.quem(), Nova{Descricao: "x", Prioridade: "media",
		NovaClickNM: NovaClickNM{ListaID: c.lista, Listas: Listas{TagIDs: []pgtype.UUID{uuidDe(t, tagFora.ID)}}}})
	regra(t, err, tituloTags)
}

func TestCorpoDaTarefaRecusaInicioDepoisDoPrazoETipoSemTarefa(t *testing.T) {
	casos := map[string]string{
		`{"descricao":"x","prazo":"2026-01-01T10:00:00Z","inicio":"2026-01-02T10:00:00Z"}`:            tituloInicioPrazo,
		`{"descricao":"x","tipo":"reuniao","tipoId":"0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c10"}`:          tituloTipoID,
		`{"descricao":"x","estimativaMin":0}`:                                                         tituloEstimativa,
		`{"descricao":"x","pontos":1001}`:                                                             tituloPontos,
		`{"descricao":"x","descricaoRica":{"blocos":[{"id":"","tipo":"paragrafo","texto":"a"}]}}`:     tituloDescricaoRica,
		`{"descricao":"x","descricaoRica":{"blocos":[{"id":"a","tipo":"tabela","texto":"a"}]}}`:       tituloDescricaoRica,
		`{"descricao":"x","recorrencia":{"tipo":"diaria","intervalo":1,"acao":"nova","dias":[1]}}`:    tituloRecorrencia,
		`{"descricao":"x","recorrencia":{"tipo":"mensal","intervalo":0,"acao":"nova"}}`:               tituloRecorrencia,
		`{"descricao":"x","recorrencia":{"tipo":"semanal","intervalo":1,"acao":"nova","dias":[1,1]}}`: tituloRecorrencia,
	}
	for corpo, titulo := range casos {
		var c corpoCriar
		if err := estrito([]byte(corpo), &c); err != nil {
			t.Fatalf("%s: %v", corpo, err)
		}
		if _, st, e := c.nova(); st != 422 || e != titulo {
			t.Errorf("%s = %d %q, quero 422 %q", corpo, st, e, titulo)
		}
	}
	var c corpoCriar
	if err := estrito([]byte(`{"descricao":"x","descricaoRica":{"blocos":[],"extra":1}}`), &c); err == nil {
		t.Error("campo fora do contrato na descrição rica passou")
	}
}

func TestEditarGravaHistoricoPorCampoEListas(t *testing.T) {
	pool := testebanco.Pool(t)
	c := novoClickNM(t, pool)
	caio := outroUsuario(t, pool, c.tenant)
	tf := novaB1(t, pool, c, Nova{Descricao: "Audiência", ResponsavelID: c.usuario})
	id := uuidDe(t, tf.ID)
	e := Edicao{Listas: Listas{ResponsavelIDs: []pgtype.UUID{caio, c.usuario}}}
	e.Campos.Prioridade = pgtype.Text{String: "alta", Valid: true}
	e.Campos.MudarResponsavel, e.Campos.ResponsavelID = true, caio
	e.Campos.MudarArquivada, e.Campos.Arquivada = true, true
	got, err := Editar(t.Context(), pool, equipeDoPool(pool), c.quem(), id, e)
	if err != nil {
		t.Fatal(err)
	}
	if got.Responsavel.ID != caio.String() || got.ArquivadaEm == nil || len(got.Responsaveis) != 2 {
		t.Errorf("editada = %+v", got)
	}
	h := historico(t, pool, c.tenant, id)
	for _, campo := range []string{"prioridade", "responsaveis", "arquivadaEm"} {
		if h[campo] != string(FontePessoa) {
			t.Errorf("histórico de %s = %q, quero pessoa (%v)", campo, h[campo], h)
		}
	}
	if _, ok := h["descricao"]; ok {
		t.Errorf("campo que não mudou entrou no histórico: %v", h)
	}
	if n := contarEventos(t, pool, c.tenant, EventoAtualizada); n != 1 {
		t.Errorf("tarefa.atualizada.v1 = %d, quero 1", n)
	}
	// o responsavelId da 045 troca só o principal e mantém os outros
	e = Edicao{}
	e.Campos.MudarResponsavel, e.Campos.ResponsavelID = true, c.usuario
	got, err = Editar(t.Context(), pool, equipeDoPool(pool), c.quem(), id, e)
	if err != nil || got.Responsaveis[0].ID != c.usuario.String() || len(got.Responsaveis) != 1 {
		t.Errorf("trocar o principal = %+v %v, quero só a Ana (Caio era o principal)", got.Responsaveis, err)
	}
	// início depois do prazo vale também contra o que já está gravado
	e = Edicao{}
	e.Campos.MudarPrazo, e.Campos.Prazo = true, pgtype.Timestamptz{Time: time.Now(), Valid: true}
	e.Campos.MudarInicio, e.Campos.Inicio = true, pgtype.Timestamptz{Time: time.Now().Add(time.Hour), Valid: true}
	_, err = Editar(t.Context(), pool, equipeDoPool(pool), c.quem(), id, e)
	regra(t, err, tituloInicioPrazo)
}

func TestSubtarefaNiveisCicloEAvisoAoFechar(t *testing.T) {
	pool := testebanco.Pool(t)
	c := novoClickNM(t, pool)
	st := statusPorNome(t, pool, c, noLista, c.lista)
	pai := novaB1(t, pool, c, Nova{Descricao: "Nível 1", NovaClickNM: NovaClickNM{ListaID: c.lista, StatusID: uuidDe(t, st["Em andamento"])}})
	ids := []pgtype.UUID{uuidDe(t, pai.ID)}
	for i := 2; i <= maxNiveis; i++ {
		f := novaB1(t, pool, c, Nova{Descricao: "Nível", NovaClickNM: NovaClickNM{TarefaPaiID: ids[len(ids)-1]}})
		if f.ListaID != c.lista.String() || f.StatusID != st["A fazer"] || f.TarefaPaiID != ids[len(ids)-1].String() {
			t.Fatalf("subtarefa nível %d = lista %s status %s, quero a lista da pai no A fazer", i, f.ListaID, f.StatusID)
		}
		ids = append(ids, uuidDe(t, f.ID))
	}
	_, err := Criar(t.Context(), pool, equipeDoPool(pool), c.quem(), Nova{Descricao: "8", Prioridade: "media", NovaClickNM: NovaClickNM{TarefaPaiID: ids[6]}})
	regra(t, err, tituloNiveis)
	e := Edicao{}
	e.Campos.MudarPai, e.Campos.TarefaPaiID = true, ids[3]
	_, err = Editar(t.Context(), pool, equipeDoPool(pool), c.quem(), ids[1], e)
	regra(t, err, tituloCiclo)
	e.Campos.TarefaPaiID = ids[1]
	_, err = Editar(t.Context(), pool, equipeDoPool(pool), c.quem(), ids[1], e)
	regra(t, err, tituloCiclo)
	fechada, err := MudarStatus(t.Context(), pool, c.quem(), ids[5], "concluida")
	if err != nil || !slices.Contains(fechada.Avisos, avisoSubtarefasAbertas) {
		t.Errorf("fechar com filha aberta = %v %v, quero o aviso", fechada.Avisos, err)
	}
	item, err := MudarLugar(t.Context(), pool, c.quem(), ids[6], uuidDe(t, st["Concluído"]), pgtype.UUID{})
	if err != nil || len(item.Avisos) != 0 {
		t.Errorf("fechar a folha = %v %v, quero sem aviso", item.Avisos, err)
	}
	if h := historico(t, pool, c.tenant, ids[6]); h["statusId"] != string(FontePessoa) {
		t.Errorf("histórico do lugar = %v, quero statusId", h)
	}
}

func TestPrivadoETenantNaTarefaCompleta(t *testing.T) {
	pool := testebanco.Pool(t)
	c := novoClickNM(t, pool)
	_, lista, _ := privado(t, pool, c)
	tf := novaB1(t, pool, c, Nova{Descricao: "Sigilosa", NovaClickNM: NovaClickNM{ListaID: lista}})
	id := uuidDe(t, tf.ID)
	fora := atendenteNovo(t, pool, c.escritorio)
	if _, err := VerTarefaCompleta(t.Context(), pool, fora, id); !errors.Is(err, ErrNaoEncontrada) {
		t.Errorf("ficha do privado para não membro = %v, quero 404", err)
	}
	if _, err := MudarStatus(t.Context(), pool, fora, id, "concluida"); !errors.Is(err, ErrNaoEncontrada) {
		t.Errorf("status no privado = %v, quero 404", err)
	}
	if _, err := CriarChecklist(t.Context(), pool, fora, id, "Passos", nil); !errors.Is(err, ErrNaoEncontrada) {
		t.Errorf("checklist no privado = %v, quero 404", err)
	}
	p, err := Listar(t.Context(), pool, fora, Filtros{}, 1)
	if err != nil || p.Total != 0 {
		t.Errorf("GET /v1/tarefas do não membro = %d %v, quero 0", p.Total, err)
	}
	b := novoClickNM(t, pool)
	doB := sessao.Identidade{TenantID: b.tenant, UsuarioID: b.usuario, Papel: sessao.Admin}
	if _, err := VerTarefaCompleta(t.Context(), pool, doB, id); !errors.Is(err, ErrNaoEncontrada) {
		t.Errorf("ficha de outro tenant = %v, quero 404", err)
	}
	if _, err := DuplicarTarefa(t.Context(), pool, doB, id, true, true, ""); !errors.Is(err, ErrNaoEncontrada) {
		t.Errorf("duplicar de outro tenant = %v, quero 404", err)
	}
	if f, err := VerTarefaCompleta(t.Context(), pool, c.quem(), id); err != nil || f.ID != tf.ID || len(f.TempoEmStatus) != 1 {
		t.Errorf("ficha do dono = %+v %v", f.TempoEmStatus, err)
	}
}

package main

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/historico"
	"github.com/Crud-Make/nm2/api/internal/plataforma/cifra"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

// clienteDaTarefa cria o cliente (travado ou não) e o liga à tarefa.
func clienteDaTarefa(t *testing.T, pool *pgxpool.Pool, tenant, tarefa pgtype.UUID, autorizado bool) pgtype.UUID {
	t.Helper()
	var cliente pgtype.UUID
	err := pool.QueryRow(t.Context(), `WITH c AS (INSERT INTO clientes (tenant_id, nome, processamento_autorizado)
		VALUES ($1, 'Cliente', $3) RETURNING id)
		UPDATE tarefas SET cliente_id = c.id FROM c WHERE tarefas.tenant_id = $1 AND tarefas.id = $2 RETURNING c.id`,
		tenant, tarefa, autorizado).Scan(&cliente)
	if err != nil {
		t.Fatal(err)
	}
	return cliente
}

// outraTarefaImportada põe mais uma tarefa do ClickUp na lista e na importação da primeira.
func outraTarefaImportada(t *testing.T, pool *pgxpool.Pool, tenant, primeira pgtype.UUID, id string) pgtype.UUID {
	t.Helper()
	var tarefa pgtype.UUID
	err := pool.QueryRow(t.Context(), `WITH ta AS (INSERT INTO tarefas (tenant_id, descricao, origem, chave_origem, motivo,
			lista_id, status, prioridade)
		SELECT $1, 'Outra ' || $3::text, 'importacao', $3::text, 'Importada do ClickUp', lista_id, 'em_andamento', 'alta'
		FROM tarefas WHERE tenant_id = $1 AND id = $2 RETURNING id),
		ma AS (INSERT INTO importacoes_mapa (tenant_id, fonte, tipo, id_externo, id_interno, importacao_id)
			SELECT $1, 'clickup', 'tarefa', $3::text, ta.id, m.importacao_id FROM ta, importacoes_mapa m
			WHERE m.tenant_id = $1 AND m.id_interno = $2)
		SELECT id FROM ta`, tenant, primeira, id).Scan(&tarefa)
	if err != nil {
		t.Fatal(err)
	}
	return tarefa
}

func moduloAtualDeTeste(t *testing.T, pool *pgxpool.Pool) *historico.Modulo {
	t.Helper()
	chave := make([]byte, 32)
	_, _ = rand.Read(chave)
	c, err := cifra.New(base64.StdEncoding.EncodeToString(chave))
	if err != nil {
		t.Fatal(err)
	}
	return historico.New(pool, c, t.TempDir(), fontesDoHistorico(pool, nil),
		func(context.Context, pgtype.UUID) (bool, error) { return true, nil },
		func(context.Context, sessao.Identidade, historico.Auditoria) {})
}

// Spec 094, Fase 2: na base atual nenhuma tarefa de hoje tem área identificada, então quem não é admin recebe a
// recusa (nunca um número) em contar, agrupar, listar e valores; o admin vê tudo, até a de cliente travado, e o
// admin de outro escritório não vê nenhuma.
func TestBaseAtualRespeitaClienteTravado(t *testing.T) {
	pool := testebanco.Pool(t)
	ctx := t.Context()
	tenant, usuario := escritorioDoClickUp(t, pool)
	travada := tarefaImportada(t, pool, tenant, usuario, "cu-travada")
	livre := outraTarefaImportada(t, pool, tenant, travada, "cu-livre")
	outraTarefaImportada(t, pool, tenant, travada, "cu-sem-cliente")
	clienteDaTarefa(t, pool, tenant, travada, false)
	clienteDaTarefa(t, pool, tenant, livre, true)
	m := moduloAtualDeTeste(t, pool)
	equipe := sessao.Identidade{TenantID: tenant, UsuarioID: usuario, Papel: sessao.Atendente, Areas: []string{"juridico"}}
	admin := sessao.Identidade{TenantID: tenant, UsuarioID: usuario, Papel: sessao.Admin}
	atual := historico.Consulta{Entidade: historico.EntidadeTarefa, Base: historico.BaseAtual}
	conferirRecusaAtual(t, m, equipe)
	conferirAdminAtual(t, m, admin)

	outro, outroUsuario := escritorioDoClickUp(t, pool)
	alheio := sessao.Identidade{TenantID: outro, UsuarioID: outroUsuario, Papel: sessao.Admin}
	if c, err := m.Contar(ctx, alheio, atual); err != nil || c.Total != 0 {
		t.Errorf("admin de outro escritório: %d, %v; quer 0 (isolamento de tenant)", c.Total, err)
	}
}

// conferirRecusaAtual: quem não é admin recebe ErrBaseAtualRestrita e nenhum número em contar, agrupar, listar e valores.
func conferirRecusaAtual(t *testing.T, m *historico.Modulo, equipe sessao.Identidade) {
	t.Helper()
	ctx := t.Context()
	atual := historico.Consulta{Entidade: historico.EntidadeTarefa, Base: historico.BaseAtual}
	agrupada := atual
	agrupada.AgruparPor = "espaco"
	cont, errC := m.Contar(ctx, equipe, atual)
	grup, errG := m.Contar(ctx, equipe, agrupada)
	pag, errL := m.Listar(ctx, equipe, atual)
	val, errV := m.ValoresDosFiltros(ctx, equipe, historico.EntidadeTarefa, historico.BaseAtual, pgtype.UUID{})
	for nome, err := range map[string]error{"contar": errC, "agrupar": errG, "listar": errL, "valores": errV} {
		if !errors.Is(err, historico.ErrBaseAtualRestrita) || !errors.Is(err, historico.ErrConsultaInvalida) {
			t.Errorf("atendente, %s: %v; quer ErrBaseAtualRestrita", nome, err)
		}
	}
	if cont.Total != 0 || grup.Grupos != nil || pag.Itens != nil || val.Dimensoes != nil || cont.Assinatura != "" {
		t.Errorf("a recusa devolveu dado: %+v %+v %+v %+v", cont, grup, pag, val)
	}
}

// conferirAdminAtual: o admin vê as 3 tarefas, a de cliente travado inclusive, em contar, agrupar e nas duas páginas.
func conferirAdminAtual(t *testing.T, m *historico.Modulo, admin sessao.Identidade) {
	t.Helper()
	ctx := t.Context()
	atual := historico.Consulta{Entidade: historico.EntidadeTarefa, Base: historico.BaseAtual}
	agrupada := atual
	agrupada.AgruparPor = "espaco"
	cont, err := m.Contar(ctx, admin, agrupada)
	if err != nil {
		t.Fatal(err)
	}
	soma := 0
	for _, g := range cont.Grupos {
		soma += g.Total
	}
	pagina := atual
	pagina.Tamanho = 2
	primeira, err := m.Listar(ctx, admin, pagina)
	if err != nil || primeira.ProximoCursor == "" {
		t.Fatalf("admin, primeira página: %v, cursor %q", err, primeira.ProximoCursor)
	}
	pagina.Cursor = primeira.ProximoCursor
	segunda, err := m.Listar(ctx, admin, pagina)
	if err != nil {
		t.Fatal(err)
	}
	vê := map[string]bool{}
	for _, it := range append(primeira.Itens, segunda.Itens...) {
		vê[it.IDExterno] = true
	}
	if cont.Total != 3 || soma != 3 || primeira.Total != 3 || len(vê) != 3 || !vê["cu-travada"] {
		t.Errorf("admin: contar %d, agrupar %d, listar %d, viu %v; quer as 3 com a travada", cont.Total, soma,
			primeira.Total, vê)
	}
}

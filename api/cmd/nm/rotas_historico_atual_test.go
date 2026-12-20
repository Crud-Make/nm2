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

// Spec 094, Fase 2: na base atual, a tarefa de hoje de cliente com processamento travado fica só para o admin
// (contar, agrupar e listar), e travar um cliente no meio da paginação invalida o cursor (409).
func TestBaseAtualRespeitaClienteTravado(t *testing.T) {
	pool := testebanco.Pool(t)
	ctx := t.Context()
	tenant, usuario := escritorioDoClickUp(t, pool)
	travada := tarefaImportada(t, pool, tenant, usuario, "cu-travada")
	livre := outraTarefaImportada(t, pool, tenant, travada, "cu-livre")
	outraTarefaImportada(t, pool, tenant, travada, "cu-sem-cliente")
	clienteDaTarefa(t, pool, tenant, travada, false)
	clienteLivre := clienteDaTarefa(t, pool, tenant, livre, true)
	m := moduloAtualDeTeste(t, pool)
	equipe := sessao.Identidade{TenantID: tenant, UsuarioID: usuario, Papel: sessao.Atendente, Areas: []string{"juridico"}}
	admin := sessao.Identidade{TenantID: tenant, UsuarioID: usuario, Papel: sessao.Admin}
	atual := historico.Consulta{Entidade: historico.EntidadeTarefa, Base: historico.BaseAtual}

	for _, caso := range []struct {
		nome  string
		quem  sessao.Identidade
		total int
	}{{"atendente", equipe, 2}, {"admin", admin, 3}} {
		agrupada := atual
		agrupada.AgruparPor = "espaco"
		cont, err := m.Contar(ctx, caso.quem, agrupada)
		if err != nil {
			t.Fatal(err)
		}
		soma := 0
		for _, g := range cont.Grupos {
			soma += g.Total
		}
		pag, err := m.Listar(ctx, caso.quem, atual)
		if err != nil {
			t.Fatal(err)
		}
		vê := false
		for _, it := range pag.Itens {
			vê = vê || it.IDExterno == "cu-travada"
		}
		if cont.Total != caso.total || soma != caso.total || pag.Total != caso.total || vê != (caso.nome == "admin") {
			t.Errorf("%s: contar %d, agrupar %d, listar %d, vê a travada %v; quer %d", caso.nome, cont.Total, soma,
				pag.Total, vê, caso.total)
		}
	}

	pagina := atual
	pagina.Tamanho = 1
	primeira, err := m.Listar(ctx, equipe, pagina)
	if err != nil || primeira.ProximoCursor == "" {
		t.Fatalf("primeira página: %v, cursor %q", err, primeira.ProximoCursor)
	}
	gravarTeste(t, pool, `UPDATE clientes SET processamento_autorizado = false WHERE tenant_id = $1 AND id = $2`,
		tenant, clienteLivre)
	pagina.Cursor = primeira.ProximoCursor
	if _, err := m.Listar(ctx, equipe, pagina); !errors.Is(err, historico.ErrPermissoesMudaram) {
		t.Fatalf("travar no meio da paginação: %v, quer ErrPermissoesMudaram (409)", err)
	}
}

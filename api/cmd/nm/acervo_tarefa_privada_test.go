package main

import (
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/agente/acervo"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

// atendente cria mais uma pessoa do escritório e devolve a identidade dela como atendente.
func atendente(t *testing.T, pool *pgxpool.Pool, tenant pgtype.UUID) sessao.Identidade {
	t.Helper()
	quem := sessao.Identidade{TenantID: tenant, Papel: sessao.Atendente}
	if err := pool.QueryRow(t.Context(), `INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
		VALUES ($1, uuidv7()::text || '@x.com', 'Bruno', 'atendente', 'h') RETURNING id`, tenant).Scan(&quem.UsuarioID); err != nil {
		t.Fatal(err)
	}
	return quem
}

// Espaço privado (055-A1) na ver_tarefa_clickup: admin, gestor e membro leem a tarefa do NM; o atendente de fora e o
// admin de outro escritório recebem o mesmo erro do ID que não existe. O texto do acervo segue o controle dele.
func TestVerTarefa_EspacoPrivado(t *testing.T) {
	pool := testebanco.Pool(t)
	tenant, ana := escritorioDoClickUp(t, pool)
	tarefaImportada(t, pool, tenant, ana, "86adx58y4")
	membro, fora := atendente(t, pool, tenant), atendente(t, pool, tenant)
	outro, _ := escritorioDoClickUp(t, pool)
	ler := verTarefaClickUp(pool)
	if v, err := ler(t.Context(), fora, "86adx58y4"); err != nil || len(v.(tarefaPorID).NoNM) != 1 {
		t.Fatalf("espaço aberto: %+v, %v", v, err)
	}
	gravarTeste(t, pool, `UPDATE espacos SET privado = true WHERE tenant_id = $1`, tenant)
	gravarTeste(t, pool, `INSERT INTO espacos_membros (tenant_id, espaco_id, usuario_id) SELECT $1, id, $2 FROM espacos WHERE tenant_id = $1 AND privado`,
		tenant, membro.UsuarioID)
	casos := []struct {
		nome string
		quem sessao.Identidade
		ve   bool
	}{
		{"admin", sessao.Identidade{TenantID: tenant, Papel: sessao.Admin}, true},
		{"gestor", sessao.Identidade{TenantID: tenant, Papel: sessao.Gestor}, true},
		{"membro", membro, true},
		{"atendente de fora", fora, false},
		{"outro escritório", sessao.Identidade{TenantID: outro, Papel: sessao.Admin}, false},
	}
	for _, c := range casos {
		v, err := ler(t.Context(), c.quem, "86adx58y4")
		if c.ve && (err != nil || len(v.(tarefaPorID).NoNM) != 1) || !c.ve && !errors.Is(err, acervo.ErrTarefaNaoEncontrada) {
			t.Errorf("%s: %+v, %v", c.nome, v, err)
		}
	}
	fonteComTrechos(t, pool, tenant, ana, "Drive · 006.md", "", "86adx58y4", "[Tarefa 86adx58y4] CNIS\n#### CNIS\nPedir.")
	v, err := ler(t.Context(), fora, "86adx58y4")
	if r, _ := v.(tarefaPorID); err != nil || len(r.NoNM) != 0 || len(r.NoAcervo) != 1 || r.NoAcervo[0].Registro == nil || len(r.Avisos) != 1 {
		t.Errorf("com texto no acervo, o de fora leu %+v, %v; quer só o acervo", v, err)
	}
}

// A tarefa sem lista (importada pelo Markdown, sem mapa) não tem espaço e continua à vista de todo o escritório.
func TestVerTarefa_SemListaSegueVisivel(t *testing.T) {
	pool := testebanco.Pool(t)
	tenant, _ := escritorioDoClickUp(t, pool)
	gravarTeste(t, pool, `INSERT INTO tarefas (tenant_id, descricao, origem, chave_origem, motivo)
		VALUES ($1, 'Sem lista', 'importacao', 'clickup:86semlista', 'Importada')`, tenant)
	v, err := verTarefaClickUp(pool)(t.Context(), atendente(t, pool, tenant), "86semlista")
	if r, _ := v.(tarefaPorID); err != nil || len(r.NoNM) != 1 || r.NoNM[0].Titulo != "Sem lista" {
		t.Fatalf("sem lista: %+v, %v", v, err)
	}
}

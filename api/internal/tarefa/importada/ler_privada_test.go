package importada

import (
	"errors"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/agente/acervo"
	"github.com/Crud-Make/nm2/api/internal/conhecimento"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/api/internal/tarefa/importada/importadateste"
)

// Espaço privado (055-A1) na ver_tarefa_clickup: admin, gestor e membro leem a tarefa do NM; o atendente de fora e o
// admin de outro escritório recebem o mesmo erro do ID que não existe. O texto do acervo segue o controle dele.
func TestVerTarefa_EspacoPrivado(t *testing.T) {
	pool := testebanco.Pool(t)
	tenant, ana := importadateste.EscritorioDoClickUp(t, pool)
	id := importadateste.TarefaImportada(t, pool, tenant, ana, "86adx58y4")
	membro, fora := importadateste.Atendente(t, pool, tenant), importadateste.Atendente(t, pool, tenant)
	outro, _ := importadateste.EscritorioDoClickUp(t, pool)
	if v, err := Ler(t.Context(), pool, fora, "86adx58y4"); err != nil || len(v.NoNM) != 1 {
		t.Fatalf("espaço aberto: %+v, %v", v, err)
	}
	importadateste.Gravar(t, pool, `UPDATE espacos SET privado = true WHERE tenant_id = $1`, tenant)
	importadateste.Gravar(t, pool, `INSERT INTO espacos_membros (tenant_id, espaco_id, usuario_id) SELECT $1, id, $2 FROM espacos WHERE tenant_id = $1 AND privado`,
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
		v, err := Ler(t.Context(), pool, c.quem, "86adx58y4")
		if c.ve && (err != nil || len(v.NoNM) != 1 || alvoDe(v) != "tarefa "+id.String()) || !c.ve && !errors.Is(err, acervo.ErrTarefaNaoEncontrada) {
			t.Errorf("%s: %+v, %v", c.nome, v, err)
		}
	}
	importadateste.FonteComTrechos(t, pool, tenant, ana, "Drive · 006.md", "", "86adx58y4", "[Tarefa 86adx58y4] CNIS\n#### CNIS\nPedir.")
	v, err := Ler(t.Context(), pool, fora, "86adx58y4")
	if err != nil || len(v.NoNM) != 0 || len(v.NoAcervo) != 1 || v.NoAcervo[0].Registro == nil || len(v.Avisos) != 1 || alvoDe(v) != "tarefa 86adx58y4" {
		t.Errorf("com texto no acervo, o de fora leu %+v, %v; quer só o acervo", v, err)
	}
}

// alvoDe é o que o registro do Caco guarda da leitura (spec 116, item 13): o ID do NM ou, sem a tarefa nele, o do ClickUp.
func alvoDe(v PorID) string {
	tipo, id := v.AlvoDaConsulta()
	return tipo + " " + id
}

// A tarefa sem lista (importada pelo Markdown, sem mapa) não tem espaço e continua à vista de todo o escritório.
func TestVerTarefa_SemListaSegueVisivel(t *testing.T) {
	pool := testebanco.Pool(t)
	tenant, _ := importadateste.EscritorioDoClickUp(t, pool)
	importadateste.Gravar(t, pool, `INSERT INTO tarefas (tenant_id, descricao, origem, chave_origem, motivo)
		VALUES ($1, 'Sem lista', 'importacao', 'clickup:86semlista', 'Importada')`, tenant)
	v, err := Ler(t.Context(), pool, importadateste.Atendente(t, pool, tenant), "86semlista")
	if err != nil || len(v.NoNM) != 1 || v.NoNM[0].Titulo != "Sem lista" {
		t.Fatalf("sem lista: %+v, %v", v, err)
	}
}

// Cliente com processamento travado (spec 094, decisão 1): a tarefa dele, pelo ID do ClickUp ou do NM, só a direção lê; nem o
// texto do acervo sai para os outros. Autorizado de novo, todos voltam a ler.
func TestVerTarefa_ClienteTravado(t *testing.T) {
	pool := testebanco.Pool(t)
	tenant, ana := importadateste.EscritorioDoClickUp(t, pool)
	id := importadateste.TarefaImportada(t, pool, tenant, ana, "86adx58y4")
	importadateste.FonteComTrechos(t, pool, tenant, ana, "Drive · 006.md", "", "86adx58y4", "[Tarefa 86adx58y4] CNIS\n#### CNIS\nPedir.")
	importadateste.Gravar(t, pool, `WITH c AS (INSERT INTO clientes (tenant_id, nome, processamento_autorizado) VALUES ($1, 'Rosa Lima', false) RETURNING id)
		UPDATE tarefas SET cliente_id = (SELECT id FROM c) WHERE tenant_id = $1 AND id = $2`, tenant, id)
	admin, gestor := sessao.Identidade{TenantID: tenant, Papel: sessao.Admin}, sessao.Identidade{TenantID: tenant, Papel: sessao.Gestor}
	for _, termo := range []string{"86adx58y4", id.String()} {
		if v, err := Ler(t.Context(), pool, admin, termo); err != nil || len(v.NoNM) != 1 {
			t.Errorf("%s: a direção leu %+v, %v", termo, v, err)
		}
		for _, quem := range []sessao.Identidade{gestor, importadateste.Atendente(t, pool, tenant)} {
			if v, err := Ler(t.Context(), pool, quem, termo); !errors.Is(err, acervo.ErrTarefaTravada) || len(v.NoNM)+len(v.NoAcervo) != 0 {
				t.Errorf("%s: %s leu %+v, %v", termo, quem.Papel, v, err)
			}
		}
	}
	// a tarefa em espaço privado: quem não a vê no NM também não lê o texto dela pelo acervo (spec 116, item 1)
	importadateste.Gravar(t, pool, `UPDATE espacos SET privado = true WHERE tenant_id = $1`, tenant)
	if v, err := Ler(t.Context(), pool, importadateste.Atendente(t, pool, tenant), "86adx58y4"); !errors.Is(err, acervo.ErrTarefaTravada) || len(v.NoAcervo) != 0 {
		t.Errorf("quem não vê a tarefa leu %+v, %v", v, err)
	}
	importadateste.Gravar(t, pool, `UPDATE clientes SET processamento_autorizado = true WHERE tenant_id = $1`, tenant)
	if v, err := Ler(t.Context(), pool, gestor, "86adx58y4"); err != nil || len(v.NoNM) != 1 {
		t.Errorf("autorizado de novo: %+v, %v", v, err)
	}
}

// Tarefa que não está no NM e só tem texto numa fonte da pasta de cliente travado: fora da direção é sem acesso (spec 116, item 1a).
func TestVerTarefa_SoNaFonteDoClienteTravado(t *testing.T) {
	pool := testebanco.Pool(t)
	tenant, ana := importadateste.EscritorioDoClickUp(t, pool)
	importadateste.FonteComTrechos(t, pool, tenant, ana, "ClickUp · rosa.md", "", "86adx58y4", "[Tarefa 86adx58y4] CNIS\n#### CNIS\nPedir.")
	importadateste.Gravar(t, pool, `WITH c AS (INSERT INTO clientes (tenant_id, nome, processamento_autorizado) VALUES ($1, 'Rosa Lima', false) RETURNING id)
		UPDATE fontes_conhecimento SET cliente_id = (SELECT id FROM c) WHERE tenant_id = $1`, tenant)
	gestor := sessao.Identidade{TenantID: tenant, Papel: sessao.Gestor}
	if v, err := Ler(t.Context(), pool, gestor, "86adx58y4"); !errors.Is(err, acervo.ErrTarefaSemAcesso) || len(v.NoAcervo) != 0 {
		t.Errorf("fora da direção leu %+v, %v", v, err)
	}
	admin := sessao.Identidade{TenantID: tenant, Papel: sessao.Admin}
	if v, err := Ler(conhecimento.ComDirecao(t.Context()), pool, admin, "86adx58y4"); err != nil || len(v.NoAcervo) != 1 {
		t.Errorf("a direção leu %+v, %v", v, err)
	}
}

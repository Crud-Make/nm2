package conhecimento

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente"
	"github.com/Crud-Make/nm2/api/internal/controladoria"
	"github.com/Crud-Make/nm2/api/internal/plataforma/embedding"
)

// Fonte restrita à direção: só a busca com ComDirecao a recebe; o atendimento nunca, mesmo vinculada; a listagem a
// esconde de quem não é direção.
func TestFonteRestritaSoParaDirecao(t *testing.T) {
	b := novaBase(t)
	ctx, tenant := t.Context(), b.a.TenantID
	texto := "Estratégia da tarefa 86adx58y4: só a direção decide os honorários."
	fonte := b.indexada(t, b.a, "Manual estratégico", tipoDocumento, texto)
	if _, err := b.s.MarcarRestrita(ctx, tenant, fonte, true); err != nil {
		t.Fatal(err)
	}
	if err := b.s.DefinirFontesDoAgente(ctx, tenant, agente.PapelAtendimento, []pgtype.UUID{fonte}); err != nil {
		t.Fatal(err)
	}
	casos := []struct {
		nome, papel string
		direcao     bool
		quer        int
	}{
		{"equipe", "", false, 0},
		{"direcao", "", true, 1},
		{"atendimento", agente.PapelAtendimento, false, 0},
	}
	for _, c := range casos {
		bctx := ctx
		if c.direcao {
			bctx = ComDirecao(ctx)
		}
		r, err := b.s.Buscar(bctx, tenant, c.papel, "86adx58y4", 5, true)
		if err != nil || len(r.Itens) != c.quer {
			t.Errorf("%s: itens = %+v (%v), quer %d", c.nome, r.Itens, err, c.quer)
		}
	}
	if fs, err := b.s.Listar(ctx, tenant, false, false, nil); err != nil || len(fs) != 0 {
		t.Errorf("equipe vê a fonte restrita: %+v %v", fs, err)
	}
	if fs, err := b.s.Listar(ctx, tenant, false, true, nil); err != nil || len(fs) != 1 || !fs[0].RestritaDirecao {
		t.Errorf("direção não vê a fonte restrita: %+v %v", fs, err)
	}
	if _, err := b.s.MarcarRestrita(ctx, b.b.TenantID, fonte, false); err == nil {
		t.Error("outro escritório desmarcou a fonte")
	}
}

// Fonte com áreas: só volta a quem é dessas áreas (ComAreas) e à direção; sem área e o atendimento nunca a recebem.
func TestFontePorArea(t *testing.T) {
	b := novaBase(t)
	ctx, tenant := t.Context(), b.a.TenantID
	jur := b.indexada(t, b.a, "Manual do jurídico", tipoDocumento, "Rotina da tarefa 86adx58j1 do jurídico.")
	com := b.indexada(t, b.a, "Manual do comercial", tipoDocumento, "Rotina da tarefa 86adx58j1 do comercial.")
	if _, err := b.s.MarcarAreas(ctx, tenant, jur, []string{"juridico"}); err != nil {
		t.Fatal(err)
	}
	if _, err := b.s.MarcarAreas(ctx, tenant, com, []string{"comercial"}); err != nil {
		t.Fatal(err)
	}
	if err := b.s.DefinirFontesDoAgente(ctx, tenant, agente.PapelAtendimento, []pgtype.UUID{jur, com}); err != nil {
		t.Fatal(err)
	}
	casos := []struct {
		nome, papel string
		ctx         context.Context
		quer        []string
	}{
		{"juridico", "", ComAreas(ctx, []string{"juridico"}), []string{"Manual do jurídico"}},
		{"sem area", "", ctx, nil},
		{"direcao", "", ComDirecao(ctx), []string{"Manual do comercial", "Manual do jurídico"}},
		{"atendimento", agente.PapelAtendimento, ComAreas(ctx, []string{"juridico", "comercial"}), nil},
	}
	for _, c := range casos {
		r, err := b.s.Buscar(c.ctx, tenant, c.papel, "86adx58j1", 5, true)
		var fontes []string
		for _, it := range r.Itens {
			fontes = append(fontes, it.Fonte)
		}
		slices.Sort(fontes)
		if err != nil || !slices.Equal(fontes, c.quer) {
			t.Errorf("%s: fontes = %v (%v), quer %v", c.nome, fontes, err, c.quer)
		}
	}
	if fs, err := b.s.Listar(ctx, tenant, false, false, []string{"comercial"}); err != nil || len(fs) != 1 || fs[0].Nome != "Manual do comercial" {
		t.Errorf("comercial lista: %+v %v", fs, err)
	}
	if _, err := b.s.MarcarAreas(ctx, b.b.TenantID, jur, nil); err == nil {
		t.Error("outro escritório trocou as áreas")
	}
}

// Spec 116, item 1a: fora da direção, nenhuma busca traz a fonte do cliente travado nem a tarefa do ClickUp dele, por pergunta,
// por reformulação ou pelo ID; o resto da base segue, e autorizado de novo todos leem.
func TestBuscar_ClienteTravadoSoParaADirecao(t *testing.T) {
	b := novaBase(t)
	ctx, tenant := t.Context(), b.a.TenantID
	b.indexada(t, b.a, "Exportação.md", tipoDocumento, tarefaEVizinha)
	daPasta := b.indexada(t, b.a, "Ficha", tipoDocumento, "Honorários da Maria: ver a tarefa 86adx58y4.")
	if _, err := b.pool.Exec(ctx, `WITH c AS (INSERT INTO clientes (tenant_id, nome, processamento_autorizado) VALUES ($1, 'Maria Fictícia', false) RETURNING id),
		ta AS (INSERT INTO tarefas (tenant_id, descricao, origem, chave_origem, motivo, cliente_id)
			SELECT $1, 'Aposentadoria', 'importacao', 'clickup:86adx58y4', 'Importada', id FROM c)
		UPDATE fontes_conhecimento SET cliente_id = (SELECT id FROM c) WHERE id = $2`, tenant, daPasta); err != nil {
		t.Fatal(err)
	}
	equipe := ComAreas(ctx, []string{"juridico"})
	conferir := func(quando string, quem context.Context, veMaria, veJoao bool, perguntas ...string) {
		t.Helper()
		for _, p := range perguntas {
			comOutras, ref := ComReformulacao(quem, false)
			ref.Entregar("", "", []string{"honorários combinados"})
			for _, c := range []context.Context{quem, comOutras} {
				r, err := b.s.BuscarComDocumentos(c, tenant, pgtype.UUID{}, p, 10)
				tem := func(nome string) bool {
					return slices.ContainsFunc(r.Itens, func(i Trecho) bool { return strings.Contains(i.Conteudo, nome) })
				}
				if err != nil || tem("Maria") != veMaria || tem("João") != veJoao {
					t.Errorf("%s, %q: %+v (%v)", quando, p, r.Itens, err)
				}
			}
		}
	}
	conferir("equipe", equipe, false, true, "honorários", "86adx58y4 honorários")
	conferir("direção", ComDirecao(ctx), true, true, "honorários")
	conferir("direção pelo ID", ComDirecao(ctx), true, false, "86adx58y4")
	b.falso.err = embedding.ErrSemChave // só por palavra
	conferir("equipe sem o provedor", equipe, false, true, "honorários")
	b.falso.err = nil
	if _, err := b.pool.Exec(ctx, "UPDATE clientes SET processamento_autorizado = true WHERE tenant_id = $1", tenant); err != nil {
		t.Fatal(err)
	}
	conferir("autorizado de novo", equipe, true, true, "honorários")
}

type bancoFora struct{ controladoria.Banco }

func (bancoFora) Query(context.Context, string, ...any) (pgx.Rows, error) {
	return nil, errors.New("banco fora")
}

// Sem saber quem está travado a busca falha, em vez de devolver tudo; a direção não depende da trava.
func TestLerTravados_BancoFora(t *testing.T) {
	if _, err := LerTravados(t.Context(), bancoFora{}, pgtype.UUID{}, false); err == nil {
		t.Error("a trava não lida passou por ninguém travado")
	}
	if _, err := LerTravados(t.Context(), bancoFora{}, pgtype.UUID{}, true); err != nil {
		t.Errorf("a direção leu a trava: %v", err)
	}
}

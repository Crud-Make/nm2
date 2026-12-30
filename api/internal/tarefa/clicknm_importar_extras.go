package tarefa

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/tarefa/clickup"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// Valores dos campos e checklists da tarefa importada (spec 055-K). O valor passa pela mesma conferência da 055-C;
// o inválido vai para o relatório e a tarefa entra.

// Limites do NM para o título da tarefa, o nome do checklist e o texto do item.
const (
	maxNomeTarefa    = 500
	maxNomeChecklist = 200
	maxTextoItem     = 500
)

// apontarPerdas põe no relatório o que a tarefa perde ao entrar: o texto que não coube e a equipe sem par. Roda também para a que não mudou e não é gravada de
// novo: a linha fica enquanto durar a perda (spec 102, cenários 17, 21 e 23).
func (l *loteTarefas) apontarPerdas(t clickup.Tarefa) {
	linha := func(tipo, id, nome string) falhaImportacao {
		return falhaImportacao{Tipo: tipo, IDExterno: id, Nome: nome, TarefaIDExterno: t.ID}
	}
	if _, cortada := descricaoDoMarkdown(t.DescricaoMarkdown); cortada {
		f := linha("descricao", t.ID, t.Nome)
		f.Motivo = "descrição cortada no limite da descrição em blocos"
		apontarEntrou(l.e, f)
	}
	apontarCorte(l.e, linha("tarefa", t.ID, t.Nome), t.Nome, maxNomeTarefa)
	for i := range t.Equipes {
		apontarEquipe(l.e, linha("tarefa", t.ID, t.Nome), &t.Equipes[i])
	}
	for _, ck := range t.Checklists {
		apontarCorte(l.e, linha("checklist", ck.ID, ck.Nome), ck.Nome, maxNomeChecklist)
		for _, it := range ck.Itens {
			apontarCorte(l.e, linha("item_checklist", it.ID, it.Nome), it.Nome, maxTextoItem)
			apontarEquipe(l.e, linha("item_checklist", it.ID, it.Nome), it.Equipe)
		}
	}
	for _, cf := range t.Campos {
		c := l.campos[cf.ID]
		if limite := limiteDoValor[c.Tipo]; limite > 0 && !ehNulo(cf.Valor) {
			v, _ := textoImportado(cf, l.ids)
			texto, _ := v.(string)
			apontarCorte(l.e, linha("valor", t.ID+"/"+cf.ID, c.Nome), texto, limite)
		}
	}
}

// gravarValores grava os valores dos campos com par; relação e arquivos esperam as tarefas e os anexos existirem.
func (l *loteTarefas) gravarValores(ctx context.Context, tx pgx.Tx, tarefa pgtype.UUID, t clickup.Tarefa) error {
	for _, cf := range t.Campos {
		c, ok := l.campos[cf.ID]
		if !ok || c.Tipo == TipoCampoRelacao || c.Tipo == TipoCampoArquivos {
			continue
		}
		l.pessoas(pessoasDoCampo(cf)) // só para apontar quem não tem par (cenário 22)
		if err := l.e.gravarValorImportado(ctx, tx, tarefa, t.ID, cf, c, l.ids); err != nil {
			return err
		}
	}
	return nil
}

// gravarValorImportado converte, confere e grava o valor com a linha de histórico "campo:<id>" (fonte sistema).
func (e *execucao) gravarValorImportado(ctx context.Context, tx pgx.Tx, tarefa pgtype.UUID, externo string, cf clickup.Campo, c CampoPersonalizado, ids idsImportados) error {
	if Calculado(c) {
		return nil
	}
	falha := falhaImportacao{Tipo: "valor", IDExterno: externo + "/" + cf.ID, Nome: c.Nome, Motivo: tituloValorCampo}
	entrada, ok := valorDoClickUp(cf, ids)
	if !ok {
		e.relatorio.falhou(falha)
		return nil
	}
	if entrada == nil {
		return nil
	}
	novo, err := valorConferido(ctx, tx, e.donosDaEquipe(), e.quemImporta(), tarefa, c, valorCabido(entrada, limiteDoValor[c.Tipo]))
	if _, recusado := errors.AsType[*ErrRegraClickNM](err); recusado {
		e.relatorio.falhou(falha)
		return nil
	}
	if err != nil || novo == nil {
		return err
	}
	q, campo := db.New(tx), mustUUID(c.ID)
	atual, err := valorGravado(ctx, q, e.tenant, tarefa, campo)
	if err != nil || mesmoJSON(atual, novo) {
		return err
	}
	if _, err := q.GravarValorCampo(ctx, db.GravarValorCampoParams{TenantID: e.tenant, TarefaID: tarefa, CampoID: campo, Valor: novo}); err != nil {
		return fmt.Errorf("gravar valor importado: %w", err)
	}
	m := Mudanca{Campo: PrefixoCampo + c.ID, Antes: bruto(valorSemCredencial(e.cliente, c, atual)), Depois: bruto(novo)}
	return GravarHistorico(ctx, tx, e.tenant, tarefa, pgtype.UUID{}, FonteSistema, m)
}

// gravarChecklists importa os checklists na ordem do ClickUp, até 50 por tarefa.
func (l *loteTarefas) gravarChecklists(ctx context.Context, tx pgx.Tx, tarefa pgtype.UUID, cks []clickup.Checklist) error {
	cks = slices.SortedStableFunc(slices.Values(cks), func(a, b clickup.Checklist) int { return cmp.Compare(a.Ordem, b.Ordem) })
	q, chave := db.New(tx), ""
	for i, ck := range cks {
		if i == maxChecklists {
			l.e.relatorio.falhou(falhaImportacao{Tipo: "checklist", IDExterno: ck.ID, Nome: ck.Nome, Motivo: tituloMuitos})
			continue
		}
		var err error
		if chave, err = ChaveEntre(chave, ""); err != nil {
			return fmt.Errorf("chave do checklist: %w", err)
		}
		r, err := q.ImportarChecklist(ctx, db.ImportarChecklistParams{TenantID: l.e.tenant, Fonte: FonteClickUp, IDExterno: ck.ID,
			Nome: textoCabido(ck.Nome, maxNomeChecklist, "Checklist"), TarefaID: tarefa, Ordem: chave, ImportacaoID: l.e.id})
		if err != nil {
			return fmt.Errorf("importar checklist: %w", err)
		}
		l.e.contar("checklist", r.Criado)
		if err := l.gravarItens(ctx, q, r.ID, ck.Itens); err != nil {
			return err
		}
	}
	return nil
}

// gravarItens importa os itens com o feito e o pai; o NM tem um nível só, então o neto pende do item de cima.
func (l *loteTarefas) gravarItens(ctx context.Context, q *db.Queries, checklist pgtype.UUID, itens []clickup.ItemChecklist) error {
	pais := map[string]string{}
	for _, it := range itens {
		pais[it.ID] = it.Pai
	}
	itens = slices.SortedStableFunc(slices.Values(itens), func(a, b clickup.ItemChecklist) int {
		return cmp.Or(cmp.Compare(nivel(pais, a.ID), nivel(pais, b.ID)), cmp.Compare(a.Ordem, b.Ordem))
	})
	feitos, chave := map[string]pgtype.UUID{}, ""
	for i, it := range itens {
		if i == maxItensPorLista {
			l.e.relatorio.falhou(falhaImportacao{Tipo: "item_checklist", IDExterno: it.ID, Nome: it.Nome, Motivo: tituloMuitos})
			continue
		}
		var err error
		if chave, err = ChaveEntre(chave, ""); err != nil {
			return fmt.Errorf("chave do item: %w", err)
		}
		p := db.ImportarItemChecklistParams{TenantID: l.e.tenant, Fonte: FonteClickUp, IDExterno: it.ID, Texto: textoCabido(it.Nome, maxTextoItem, "Item"),
			Feito: it.Feito, ChecklistID: checklist, Ordem: chave, ImportacaoID: l.e.id}
		if raiz := raizDoItem(pais, it.ID); raiz != it.ID {
			p.PaiID = feitos[raiz]
		}
		p.ResponsavelID = primeiroDe(l.pessoas(responsaveisDoItem(it)))
		r, err := q.ImportarItemChecklist(ctx, p)
		if err != nil {
			return fmt.Errorf("importar item do checklist: %w", err)
		}
		feitos[it.ID] = r.ID
		l.e.contar("item_checklist", r.Criado)
	}
	return nil
}

// raizDoItem sobe pelos pais até o item de cima (o pai de fora do checklist conta como raiz).
func raizDoItem(pais map[string]string, id string) string {
	for range len(pais) {
		pai, ok := pais[id]
		if pai == "" || !ok {
			return id
		}
		if _, dentro := pais[pai]; !dentro {
			return id
		}
		id = pai
	}
	return id
}

// nivel põe os itens de cima antes dos filhos, para o pai já ter id quando o filho entra.
func nivel(pais map[string]string, id string) int {
	if raizDoItem(pais, id) == id {
		return 0
	}
	return 1
}

// textoLimpo tira o NUL, que o Postgres não guarda, e o espaço das pontas.
func textoLimpo(s string) string { return strings.TrimSpace(strings.ReplaceAll(s, "\x00", "")) }

// textoCabido limpa o texto e o corta no limite; vazio vira o padrão.
func textoCabido(s string, maximo int, padrao string) string {
	s = textoLimpo(s)
	if s == "" {
		return padrao
	}
	s, _ = CortarRunas(s, maximo)
	return s
}

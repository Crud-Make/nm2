package tarefa

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/tarefa/clickup"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// Fase "metas" (spec 055-H, "Importação do ClickUp"): o primeiro passo lê os goals do workspace e grava as pastas de
// goals; cada passo seguinte lê um goal (com os key results) e o grava com os donos e os alvos, numa transação com um
// savepoint por item. O mapa (meta_pasta, meta e meta_alvo) faz a rodada repetida atualizar em vez de duplicar.

const (
	tipoMapaMetaPasta = "meta_pasta"
	tipoMapaMeta      = "meta"
	tipoMapaMetaAlvo  = "meta_alvo"
)

// Limites das colunas de metas_pastas e metas (0144).
const (
	maxNomeMetaPasta = 80
	maxNomeMeta      = 120
	maxDescricaoMeta = 2000
)

// metasDoClickUp são os goals lidos da lista: as pastas e os ids de todos os goals, em ordem.
type metasDoClickUp struct {
	pastas []clickup.PastaDeMetas
	ids    []string
}

// importarMetas é o rodar da fase: as pastas no primeiro passo, depois um goal por passo; acaba no último goal.
// Com espaços escolhidos não há metas: elas são do workspace inteiro (spec 102, cenário 2).
func importarMetas(ctx context.Context, e *execucao) (bool, error) {
	if len(e.espacoIDs) > 0 {
		return true, nil
	}
	if e.metas == nil {
		recusou, err := e.lerMetas(ctx)
		if recusou || err != nil {
			return recusou, err
		}
	}
	if !e.cursor.Pastas {
		e.somarTotal(tipoMapaMetaPasta, len(e.metas.pastas))
		e.somarTotal(tipoMapaMeta, len(e.metas.ids))
		err := e.gravar(ctx, cursorImportacao{Fase: faseMetas, Pastas: true}, e.gravarPastasDeMetas(ctx))
		return err == nil && len(e.metas.ids) == 0, err
	}
	i, _ := slices.BinarySearch(e.metas.ids, e.cursor.Meta)
	if i < len(e.metas.ids) && e.metas.ids[i] == e.cursor.Meta {
		i++
	}
	if i == len(e.metas.ids) {
		return true, nil
	}
	id := e.metas.ids[i]
	m, err := e.cliente.Meta(ctx, id)
	if r, ok := errors.AsType[*clickup.ErrResposta](err); ok {
		e.relatorio.falhou(falhaImportacao{Tipo: tipoMapaMeta, IDExterno: id,
			Motivo: fmt.Sprintf("o ClickUp recusou a meta (%d)", r.Status)})
		err = e.gravar(ctx, cursorImportacao{Fase: faseMetas, Pastas: true, Meta: id}, nil)
		return err == nil && i+1 == len(e.metas.ids), err
	}
	if err != nil {
		return false, fmt.Errorf("meta do ClickUp: %w", err)
	}
	ligados, err := e.ligadosDaMeta(ctx, m)
	if err != nil {
		return false, err
	}
	err = e.gravarGoal(ctx, id, m, ligados)
	return err == nil && i+1 == len(e.metas.ids), err
}

// gravarGoal grava a meta e avança o cursor; o total dos alvos entra no progresso gravado junto e, a gravação
// falhando, sai, para a retentativa não somar duas vezes.
func (e *execucao) gravarGoal(ctx context.Context, id string, m clickup.Meta, ligados ligadosDaMeta) error {
	e.relatorio.anotarMeta(id, m.Nome, m.TinhaCredencial)
	e.somarTotal(tipoMapaMetaAlvo, len(m.Alvos))
	err := e.gravar(ctx, cursorImportacao{Fase: faseMetas, Pastas: true, Meta: id}, func(tx pgx.Tx) error {
		return e.gravarMeta(ctx, tx, m, ligados)
	})
	if err != nil {
		e.somarTotal(tipoMapaMetaAlvo, -len(m.Alvos))
	}
	return err
}

// lerMetas lê a lista de goals; o ClickUp recusando (plano sem goals, sem acesso) vai para o relatório e a fase acaba.
func (e *execucao) lerMetas(ctx context.Context) (recusou bool, err error) {
	soltas, pastas, err := e.cliente.Metas(ctx, e.workspaceID)
	if r, ok := errors.AsType[*clickup.ErrResposta](err); ok {
		e.relatorio.falhou(falhaImportacao{Tipo: tipoMapaMeta, IDExterno: e.workspaceID,
			Motivo: fmt.Sprintf("o ClickUp recusou as metas (%d)", r.Status)})
		return true, nil
	}
	if err != nil {
		return false, fmt.Errorf("metas do ClickUp: %w", err)
	}
	e.metas = &metasDoClickUp{pastas: pastas}
	for _, m := range soltas {
		e.metas.ids = append(e.metas.ids, string(m.ID))
	}
	for _, p := range pastas {
		for _, m := range p.Metas {
			e.metas.ids = append(e.metas.ids, string(m.ID))
		}
	}
	slices.SortFunc(e.metas.ids, cmp.Compare[string])
	e.metas.ids = slices.Compact(e.metas.ids)
	return false, nil
}

// gravarPastasDeMetas grava cada pasta de goals num savepoint, na ordem da lista.
func (e *execucao) gravarPastasDeMetas(ctx context.Context) func(tx pgx.Tx) error {
	return func(tx pgx.Tx) error {
		var ordem int32
		for _, p := range e.metas.pastas {
			e.relatorio.anotarMeta(string(p.ID), p.Nome, p.TinhaCredencial)
			f := falhaImportacao{Tipo: tipoMapaMetaPasta, IDExterno: string(p.ID), Nome: p.Nome}
			if _, err := e.item(ctx, tx, f, func(q *db.Queries) error {
				r, err := q.ImportarMetaPasta(ctx, db.ImportarMetaPastaParams{TenantID: e.tenant, Fonte: FonteClickUp,
					IDExterno: string(p.ID), Nome: textoCabido(p.Nome, maxNomeMetaPasta, "(sem nome)"),
					Ordem: ordem, ImportacaoID: e.id})
				if err != nil {
					return fmt.Errorf("importar pasta de metas: %w", err)
				}
				e.contar(tipoMapaMetaPasta, r.Criado)
				apontarCorte(e, f, p.Nome, maxNomeMetaPasta)
				return nil
			}); err != nil {
				return err
			}
			ordem++
		}
		return nil
	}
}

// gravarMeta grava a meta, troca os donos pelos do ClickUp que têm par na equipe e grava os alvos.
func (e *execucao) gravarMeta(ctx context.Context, tx pgx.Tx, m clickup.Meta, ligados ligadosDaMeta) error {
	var meta pgtype.UUID
	f := falhaImportacao{Tipo: tipoMapaMeta, IDExterno: string(m.ID), Nome: m.Nome}
	ok, err := e.item(ctx, tx, f, func(q *db.Queries) error {
		r, err := q.ImportarMeta(ctx, e.paramsMeta(m, ligados.pasta))
		if err != nil {
			return fmt.Errorf("importar meta: %w", err)
		}
		if err := q.TrocarDonosMeta(ctx, db.TrocarDonosMetaParams{TenantID: e.tenant, MetaID: r.ID,
			UsuarioIds: e.donosDaMeta(m)}); err != nil {
			return fmt.Errorf("donos da meta: %w", err)
		}
		meta = r.ID
		e.contar(tipoMapaMeta, r.Criado)
		apontarCorte(e, f, m.Nome, maxNomeMeta)
		apontarCorte(e, f, m.Descricao, maxDescricaoMeta)
		return nil
	})
	if err != nil || !ok {
		return err
	}
	var ordem int32
	for _, a := range m.Alvos {
		if err := e.gravarAlvo(ctx, tx, meta, ordem, a, ligados); err != nil {
			return err
		}
		ordem++
	}
	return nil
}

func (e *execucao) paramsMeta(m clickup.Meta, pastas map[string]pgtype.UUID) db.ImportarMetaParams {
	p := db.ImportarMetaParams{TenantID: e.tenant, Fonte: FonteClickUp, IDExterno: string(m.ID),
		PastaID: pastas[string(m.PastaID)], Nome: textoCabido(m.Nome, maxNomeMeta, "(sem nome)"),
		Descricao: textoCabido(m.Descricao, maxDescricaoMeta, ""), Cor: corDaMeta(m.Cor), Privada: m.Privada, Arquivada: m.Arquivada,
		CriadoPor: e.criadaPor, ImportacaoID: e.id}
	if m.Prazo != nil && *m.Prazo > 0 {
		dia := m.Prazo.Hora().In(FusoSP)
		p.Prazo = pgtype.Date{Time: time.Date(dia.Year(), dia.Month(), dia.Day(), 0, 0, 0, 0, time.UTC), Valid: true}
	}
	return p
}

// donosDaMeta são os usuários dos donos com e-mail na equipe; quem não tem par vai para o relatório.
func (e *execucao) donosDaMeta(m clickup.Meta) []pgtype.UUID {
	donos := []pgtype.UUID{}
	for _, d := range m.Donos {
		u, ok := e.equipe[emailChave(d.Email)]
		switch {
		case !ok:
			e.relatorio.semPar(pessoaSemPar{Nome: d.Nome, Email: d.Email})
		case !slices.Contains(donos, u):
			donos = append(donos, u)
		}
	}
	return donos
}

// corDaMeta é a cor do ClickUp em #rrggbb minúsculo; fora do formato, a meta fica sem cor.
func corDaMeta(cor string) pgtype.Text {
	c := strings.ToLower(strings.TrimSpace(cor))
	return pgtype.Text{String: c, Valid: PadraoCor.MatchString(c)}
}

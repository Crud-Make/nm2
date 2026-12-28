package tarefa

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"slices"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/tarefa/clickup"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// Fase "ligacoes" (spec 055-K): com todas as tarefas já no NM, relê as páginas e grava o pai que faltou, as
// dependências (o ciclo vai para o relatório), as tarefas ligadas (relação) e os valores dos campos de relação.

// importarLigacoes é o rodar da fase de ligações.
func importarLigacoes(ctx context.Context, e *execucao) (bool, error) {
	p, fim, err := e.proximaPagina(ctx)
	if err != nil || fim {
		return fim, err
	}
	citadas, err := e.citadasLivres(ctx, p.tarefas)
	if err != nil {
		return false, err
	}
	return false, e.gravar(ctx, p.proximo, func(tx pgx.Tx) error {
		l, err := e.carregarLote(ctx, tx, p)
		if err != nil {
			return err
		}
		maps.Copy(l.tarefas, citadas)
		for _, t := range p.tarefas {
			id, ok := l.tarefas[t.ID]
			if !ok {
				continue // não entrou na fase de tarefas: já está no relatório
			}
			f := falhaImportacao{Tipo: "ligacao", IDExterno: t.ID, Nome: t.Nome, Motivo: "as ligações da tarefa não puderam ser gravadas"}
			if err := e.porItem(ctx, tx, f, func(tx pgx.Tx) error { return l.ligar(ctx, tx, id, t) }); err != nil {
				return err
			}
		}
		return nil
	})
}

// temLigacao diz se há o que ligar na tarefa: pai, dependência, tarefa ligada ou campo que cita tarefa.
func temLigacao(t clickup.Tarefa) bool {
	return t.Pai != "" || len(t.Dependencias) > 0 || len(t.Ligadas) > 0 ||
		slices.ContainsFunc(t.Campos, func(c clickup.Campo) bool { return len(citadasNoValor(c)) > 0 })
}

// citadasLivres são as tarefas do NM que as dependências, ligações e relações citam. A bloqueada (ou a que não deu para
// conferir) fica de fora: o vínculo com ela não é gravado, sem falha (spec 102, cenário 9). Chame fora de transação.
func (e *execucao) citadasLivres(ctx context.Context, ts []clickup.Tarefa) (map[string]pgtype.UUID, error) {
	var externos []string
	for _, t := range ts {
		for _, d := range t.Dependencias {
			if d.TarefaID == t.ID {
				externos = append(externos, d.DependeDe)
			}
		}
		for _, lg := range t.Ligadas {
			if lg.TarefaID == t.ID {
				externos = append(externos, lg.LigadaA)
			}
		}
		for _, c := range t.Campos {
			externos = append(externos, citadasNoValor(c)...)
		}
	}
	m, err := e.doMapa(ctx, db.New(e.banco), tipoMapaTarefa, externos)
	if err != nil {
		return nil, err
	}
	for ext := range m {
		motivo, err := e.motivoDaCitada(ctx, ext)
		if err != nil {
			return nil, err
		}
		if motivo != "" {
			delete(m, ext)
		}
	}
	return m, nil
}

// citadasNoValor são os ids de tarefa de um campo tasks ([{id}]); outro tipo não cita tarefa.
func citadasNoValor(c clickup.Campo) []string {
	if c.Tipo != "tasks" {
		return nil
	}
	var refs []struct {
		ID string `json:"id"`
	}
	if json.Unmarshal(c.Valor, &refs) != nil {
		return nil
	}
	ids := make([]string, 0, len(refs))
	for _, r := range refs {
		ids = append(ids, r.ID)
	}
	return ids
}

// ligar grava o pai, as dependências, as relações e os valores de relação de uma tarefa.
func (l *loteTarefas) ligar(ctx context.Context, tx pgx.Tx, id pgtype.UUID, t clickup.Tarefa) error {
	if err := l.ligarPai(ctx, tx, id, t); err != nil {
		return err
	}
	for _, d := range t.Dependencias {
		if err := l.ligarDependencia(ctx, tx, t, d); err != nil {
			return err
		}
	}
	for _, lg := range t.Ligadas {
		if err := l.relacionar(ctx, tx, t, lg); err != nil {
			return err
		}
	}
	for _, cf := range t.Campos {
		if c, ok := l.campos[cf.ID]; ok && c.Tipo == tipoCampoRelacao {
			if err := l.e.gravarValorImportado(ctx, tx, id, t.ID, cf, c, l.ids); err != nil {
				return err
			}
		}
	}
	return nil
}

// ligarPai acerta o pai que só existiu depois da tarefa (subtarefa antes da de cima na paginação).
func (l *loteTarefas) ligarPai(ctx context.Context, tx pgx.Tx, id pgtype.UUID, t clickup.Tarefa) error {
	pai, ok := l.tarefas[t.Pai]
	if !ok {
		return nil
	}
	antes, err := travarLinha(ctx, tx, l.e.tenant, id)
	if err != nil || antes.TarefaPaiID == pai {
		return err
	}
	q := db.New(tx)
	if _, err := q.EditarTarefa(ctx, db.EditarTarefaParams{MudarPai: true, TarefaPaiID: pai, TenantID: l.e.tenant, ID: id}); err != nil {
		return fmt.Errorf("ligar pai importado: %w", err)
	}
	m := Mudanca{Campo: "tarefaPaiId", Antes: antes.TarefaPaiID, Depois: pai}
	return gravarHistorico(ctx, tx, l.e.tenant, id, pgtype.UUID{}, FonteSistema, m)
}

// ligarDependencia grava "espera por" uma vez, pelo lado do task_id; o ciclo vai para o relatório, não é erro.
func (l *loteTarefas) ligarDependencia(ctx context.Context, tx pgx.Tx, t clickup.Tarefa, d clickup.Dependencia) error {
	espera, esperaPor, ok := esperaDaDependencia(d)
	if !ok || d.TarefaID != t.ID {
		return nil
	}
	dep := Dependencia{Espera: l.tarefas[espera], EsperaPor: l.tarefas[esperaPor]}
	if !dep.Espera.Valid || !dep.EsperaPor.Valid || dep.Espera == dep.EsperaPor {
		return nil
	}
	q := db.New(tx)
	if err := travarArvore(ctx, q, l.e.tenant); err != nil {
		return err
	}
	if _, err := travarTarefa(ctx, q, l.e.tenant, dep.Espera); err != nil {
		return err
	}
	ciclo, err := q.DependenciaFariaCiclo(ctx, db.DependenciaFariaCicloParams{TenantID: l.e.tenant, TarefaID: dep.Espera, EsperaPorID: dep.EsperaPor})
	if err != nil {
		return fmt.Errorf("conferir ciclo: %w", err)
	}
	if ciclo {
		l.e.relatorio.falhou(falhaImportacao{Tipo: "dependencia", IDExterno: espera + ">" + esperaPor, Nome: t.Nome, Motivo: "a dependência fecharia um ciclo"})
		return nil
	}
	n, err := q.CriarDependencia(ctx, db.CriarDependenciaParams{TenantID: l.e.tenant, TarefaID: dep.Espera, EsperaPorID: dep.EsperaPor})
	if err != nil {
		return fmt.Errorf("criar dependência importada: %w", err)
	}
	l.e.contar("dependencia", n > 0)
	if n == 0 {
		return nil
	}
	return l.historicoDasPontas(ctx, tx, dep.Espera, dep.EsperaPor, campoEsperaPor, campoBloqueia)
}

// relacionar grava a tarefa ligada uma vez, pelo lado do task_id.
func (l *loteTarefas) relacionar(ctx context.Context, tx pgx.Tx, t clickup.Tarefa, lg clickup.Ligacao) error {
	a, b := l.tarefas[lg.TarefaID], l.tarefas[lg.LigadaA]
	if lg.TarefaID != t.ID || !a.Valid || !b.Valid || a == b {
		return nil
	}
	n, err := db.New(tx).CriarRelacao(ctx, db.CriarRelacaoParams{TenantID: l.e.tenant, TarefaID: a, OutraID: b})
	if err != nil {
		return fmt.Errorf("criar relação importada: %w", err)
	}
	l.e.contar("relacao", n > 0)
	if n == 0 {
		return nil
	}
	return l.historicoDasPontas(ctx, tx, a, b, campoRelacionadas, campoRelacionadas)
}

// historicoDasPontas grava a ligação nova nas duas tarefas, com a outra ponta no depois.
func (l *loteTarefas) historicoDasPontas(ctx context.Context, tx pgx.Tx, a, b pgtype.UUID, campoA, campoB string) error {
	refA, err := refDe(ctx, tx, l.e.tenant, a)
	if err != nil {
		return err
	}
	refB, err := refDe(ctx, tx, l.e.tenant, b)
	if err != nil {
		return err
	}
	if err := gravarHistorico(ctx, tx, l.e.tenant, a, pgtype.UUID{}, FonteSistema, mudancaDaLigacao(campoA, refB, true)); err != nil {
		return err
	}
	return gravarHistorico(ctx, tx, l.e.tenant, b, pgtype.UUID{}, FonteSistema, mudancaDaLigacao(campoB, refA, true))
}

package tarefa

import (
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
		if err := l.carregarTarefas(ctx, db.New(tx), citadas); err != nil {
			return err
		}
		for _, t := range p.tarefas {
			id, ok := l.tarefas[t.ID]
			if !ok {
				continue // não entrou na fase de tarefas (já está no relatório) ou foi apagada no NM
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

// citadasLivres são os ids das tarefas do mapa que as dependências, ligações e relações citam. A bloqueada (ou a que não deu
// para conferir) fica de fora: o vínculo com ela não é gravado, sem falha (spec 102, cenário 9). Chame fora de transação.
func (e *execucao) citadasLivres(ctx context.Context, ts []clickup.Tarefa) ([]string, error) {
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
	var livres []string
	for ext := range m {
		motivo, err := e.motivoDaCitada(ctx, ext)
		if err != nil {
			return nil, err
		}
		if motivo == "" {
			livres = append(livres, ext)
		}
	}
	return livres, nil
}

// citadasNoValor são os ids de tarefa de um campo tasks ([{id}]); outro tipo não cita tarefa.
func citadasNoValor(c clickup.Campo) []string {
	if c.Tipo != "tasks" {
		return nil
	}
	return citadosNoValor(c.Valor)
}

// ligar grava o que falta de uma tarefa: o pai e os valores de relação que a fase de tarefas deixou pendentes, se o NM
// não mexeu neles e não há conflito aberto, e as dependências e relações novas (spec 102, cenário 10).
func (l *loteTarefas) ligar(ctx context.Context, tx pgx.Tx, id pgtype.UUID, t clickup.Tarefa) error {
	if t.Pai == "" && len(t.Dependencias) == 0 && len(t.Ligadas) == 0 && !slices.ContainsFunc(t.Campos, func(c clickup.Campo) bool { return c.Tipo == "tasks" }) {
		return nil
	}
	q := db.New(tx)
	// a árvore antes da linha, como em travarParaMudar
	if err := travarArvore(ctx, q, l.e.tenant); err != nil {
		return err
	}
	antes, err := travarLinha(ctx, tx, l.e.tenant, id)
	if errors.Is(err, ErrNaoEncontrada) {
		return nil // apagada no NM no meio da rodada
	}
	if err != nil {
		return err
	}
	lados, err := ladosDasTarefas(ctx, q, l.e.tenant, t.ID)
	if err != nil {
		return err
	}
	lado, ok := lados[t.ID]
	if !ok {
		return nil
	}
	if lado.podeCompletar(pendentePai, campoPai) {
		if err := l.ligarPai(ctx, tx, antes, lado, t); err != nil {
			return err
		}
	}
	if lado.podeCompletar(pendenteRelacoes, campoPersonaliz) {
		if err := l.gravarRelacoes(ctx, tx, id, lado, t); err != nil {
			return err
		}
	}
	return l.ligarOutras(ctx, tx, lado, t)
}

// ligarPai acerta o pai que só existiu depois da tarefa (subtarefa antes da de cima na paginação).
func (l *loteTarefas) ligarPai(ctx context.Context, tx pgx.Tx, antes db.Tarefa, lado *ladoDaTarefa, t clickup.Tarefa) error {
	pai, ok := l.tarefas[t.Pai]
	if !ok {
		return nil
	}
	q := db.New(tx)
	if antes.TarefaPaiID != pai {
		if laco, err := l.fariaLaco(ctx, q, antes.ID, pai); err != nil || laco {
			if laco {
				l.e.relatorio.falhou(falhaImportacao{Tipo: "pai", IDExterno: t.ID, Nome: t.Nome, Motivo: "a tarefa de cima está abaixo dela no NM"})
			}
			return err
		}
		if _, err := q.EditarTarefa(ctx, db.EditarTarefaParams{MudarPai: true, TarefaPaiID: pai, TenantID: l.e.tenant, ID: antes.ID}); err != nil {
			return fmt.Errorf("ligar pai importado: %w", err)
		}
		m := Mudanca{Campo: "tarefaPaiId", Antes: antes.TarefaPaiID, Depois: pai}
		if err := gravarHistorico(ctx, tx, l.e.tenant, antes.ID, pgtype.UUID{}, FonteSistema, m); err != nil {
			return err
		}
	}
	return lado.completou(ctx, q, l.e, t.ID, pendentePai, campoPai, true)
}

// gravarRelacoes grava os campos de relação; a pendência fica enquanto alguma tarefa citada não estiver no NM.
func (l *loteTarefas) gravarRelacoes(ctx context.Context, tx pgx.Tx, id pgtype.UUID, lado *ladoDaTarefa, t clickup.Tarefa) error {
	todas := true
	for _, cf := range t.Campos {
		c, ok := l.campos[cf.ID]
		if !ok || c.Tipo != tipoCampoRelacao {
			continue
		}
		if err := l.e.gravarValorImportado(ctx, tx, id, t.ID, cf, c, l.ids); err != nil {
			return err
		}
		todas = todas && todosNoMapa(citadosNoValor(cf.Valor), l.tarefas)
	}
	return lado.completou(ctx, db.New(tx), l.e, t.ID, pendenteRelacoes, campoPersonaliz, todas)
}

func todosNoMapa(externos []string, m map[string]pgtype.UUID) bool {
	return !slices.ContainsFunc(externos, func(e string) bool { _, ok := m[e]; return !ok })
}

// ligarOutras acrescenta as dependências e as tarefas ligadas e anota na base as feitas: a que alguém desfez no NM não
// volta, a menos que saia e entre de novo no ClickUp.
func (l *loteTarefas) ligarOutras(ctx context.Context, tx pgx.Tx, lado *ladoDaTarefa, t clickup.Tarefa) error {
	var feitas []string
	uma := func(chave string, ligar func() (bool, error)) error {
		ligada := lado.tem(extraLigadas, chave)
		var err error
		if !ligada {
			ligada, err = ligar()
		}
		if ligada {
			feitas = append(feitas, chave)
		}
		return err
	}
	for _, d := range t.Dependencias {
		if err := uma("d:"+d.TarefaID+">"+d.DependeDe, func() (bool, error) { return l.ligarDependencia(ctx, tx, t, d) }); err != nil {
			return err
		}
	}
	for _, lg := range t.Ligadas {
		if err := uma("r:"+lg.TarefaID+">"+lg.LigadaA, func() (bool, error) { return l.relacionar(ctx, tx, t, lg) }); err != nil {
			return err
		}
	}
	juntas := strings.Join(feitas, " ")
	if lado.origem == nil || lado.origem[extraLigadas] == juntas {
		return nil
	}
	lado.origem[extraLigadas] = juntas
	return l.e.gravarBase(ctx, db.New(tx), t.ID, lado.origem, lado.nm)
}

// ligarDependencia grava "espera por" uma vez, pelo lado do task_id; o ciclo vai para o relatório, não é erro.
// Devolve se a dependência está no NM.
func (l *loteTarefas) ligarDependencia(ctx context.Context, tx pgx.Tx, t clickup.Tarefa, d clickup.Dependencia) (bool, error) {
	espera, esperaPor, ok := esperaDaDependencia(d)
	if !ok || d.TarefaID != t.ID {
		return false, nil
	}
	dep := Dependencia{Espera: l.tarefas[espera], EsperaPor: l.tarefas[esperaPor]}
	if !dep.Espera.Valid || !dep.EsperaPor.Valid || dep.Espera == dep.EsperaPor {
		return false, nil
	}
	q := db.New(tx)
	if _, err := travarTarefa(ctx, q, l.e.tenant, dep.Espera); err != nil {
		return false, err
	}
	ciclo, err := q.DependenciaFariaCiclo(ctx, db.DependenciaFariaCicloParams{TenantID: l.e.tenant, TarefaID: dep.Espera, EsperaPorID: dep.EsperaPor})
	if err != nil {
		return false, fmt.Errorf("conferir ciclo: %w", err)
	}
	if ciclo {
		l.e.relatorio.falhou(falhaImportacao{Tipo: "dependencia", IDExterno: espera + ">" + esperaPor, Nome: t.Nome, Motivo: "a dependência fecharia um ciclo"})
		return false, nil
	}
	n, err := q.CriarDependencia(ctx, db.CriarDependenciaParams{TenantID: l.e.tenant, TarefaID: dep.Espera, EsperaPorID: dep.EsperaPor})
	if err != nil {
		return false, fmt.Errorf("criar dependência importada: %w", err)
	}
	l.e.contar("dependencia", n > 0)
	if n == 0 {
		return true, nil
	}
	return true, l.historicoDasPontas(ctx, tx, dep.Espera, dep.EsperaPor, campoEsperaPor, campoBloqueia)
}

// relacionar grava a tarefa ligada uma vez, pelo lado do task_id; devolve se ela está no NM.
func (l *loteTarefas) relacionar(ctx context.Context, tx pgx.Tx, t clickup.Tarefa, lg clickup.Ligacao) (bool, error) {
	a, b := l.tarefas[lg.TarefaID], l.tarefas[lg.LigadaA]
	if lg.TarefaID != t.ID || !a.Valid || !b.Valid || a == b {
		return false, nil
	}
	n, err := db.New(tx).CriarRelacao(ctx, db.CriarRelacaoParams{TenantID: l.e.tenant, TarefaID: a, OutraID: b})
	if err != nil {
		return false, fmt.Errorf("criar relação importada: %w", err)
	}
	l.e.contar("relacao", n > 0)
	if n == 0 {
		return true, nil
	}
	return true, l.historicoDasPontas(ctx, tx, a, b, campoRelacionadas, campoRelacionadas)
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

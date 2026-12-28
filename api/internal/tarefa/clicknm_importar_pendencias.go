package tarefa

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/tarefa/clickup"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// O que a fase de tarefas deixa para as de ligações e comentários, anotado na base (spec 102, cenário 10).

// pendentes é o que só as fases de ligações e comentários podem gravar: o pai que falta, a relação e os arquivos.
func (l *loteTarefas) pendentes(t clickup.Tarefa, pai pgtype.UUID) []string {
	var ps []string
	if t.Pai != "" && (!pai.Valid || pai != l.tarefas[t.Pai]) {
		ps = append(ps, pendentePai)
	}
	for _, p := range []struct{ tipo, nome string }{{tipoCampoRelacao, pendenteRelacoes}, {tipoCampoArquivos, pendenteArquivos}} {
		if slices.ContainsFunc(t.Campos, func(c clickup.Campo) bool { return l.campos[c.ID].Tipo == p.tipo && !ehNulo(c.Valor) }) {
			ps = append(ps, p.nome)
		}
	}
	return ps
}

// paiDe é a tarefa de cima já importada; a que vem depois na paginação, ou que no NM ainda está abaixo desta, a fase de
// ligações acerta, e até lá fica o pai que a tarefa já tinha.
func (l *loteTarefas) paiDe(ctx context.Context, q *db.Queries, t clickup.Tarefa, antes db.Tarefa) (pgtype.UUID, error) {
	if t.Pai == "" {
		return pgtype.UUID{}, nil
	}
	pai, ok := l.tarefas[t.Pai]
	if !ok {
		return antes.TarefaPaiID, nil
	}
	laco, err := l.fariaLaco(ctx, q, antes.ID, pai)
	if err != nil || laco {
		return antes.TarefaPaiID, err
	}
	return pai, nil
}

// fariaLaco diz se o pai é a própria tarefa ou está abaixo dela no NM; a tarefa nova não tem nada abaixo.
func (l *loteTarefas) fariaLaco(ctx context.Context, q *db.Queries, tarefa, pai pgtype.UUID) (bool, error) {
	if !tarefa.Valid {
		return false, nil
	}
	laco, err := q.EhDescendente(ctx, db.EhDescendenteParams{TenantID: l.e.tenant, TarefaID: pai, AncestralID: tarefa})
	if err != nil {
		return false, fmt.Errorf("conferir o pai: %w", err)
	}
	return laco, nil
}

// podeCompletar diz se a fase seguinte ainda deve gravar o que ficou pendente: sem conflito aberto e com o campo do NM
// como o importador o deixou.
func (l *ladoDaTarefa) podeCompletar(pendente, campo string) bool {
	return l.viva && !l.emConflito && l.nm[campo] == l.atual[campo] && l.tem(extraPendente, pendente)
}

// completou põe na base o campo que a fase seguinte acabou de gravar, e só ele: a edição do NM em outro campo, feita
// entre as fases, continua sendo mudança. A origem fica a da fase de tarefas: o que mudou no ClickUp de lá para cá a
// próxima rodada vê. resolvido tira a pendência.
func (l *ladoDaTarefa) completou(ctx context.Context, q *db.Queries, e *execucao, externo, pendente, campo string, resolvido bool) error {
	agora, err := ladosDasTarefas(ctx, q, e.tenant, externo)
	if err != nil {
		return err
	}
	l.atual = agora[externo].atual
	l.nm[campo] = l.atual[campo]
	if resolvido {
		l.origem[extraPendente] = strings.Join(slices.DeleteFunc(strings.Fields(l.origem[extraPendente]),
			func(p string) bool { return p == pendente }), " ")
	}
	return e.gravarBase(ctx, q, externo, l.origem, l.nm)
}

// tem diz se a lista guardada no extra da base contém o item.
func (l *ladoDaTarefa) tem(extra, item string) bool {
	return slices.Contains(strings.Fields(l.origem[extra]), item)
}

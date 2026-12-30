package tarefa

import (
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

// Fase "tempo" (spec 055-G, "Importação"): o tempo lançado do workspace em janelas de 30 dias, desde a criação da
// tarefa mais antiga importada (cursor.Desde, anotado na fase de tarefas), com assignee = todos os membros. A pessoa
// casa pelo e-mail (sem par vai para o relatório); cada janela grava numa transação, um savepoint por lançamento, e o
// mapa (tipo tempo) evita duplicar. Na rodada incremental começa 30 dias antes do marco (spec 102, cenário 3).

const tipoMapaTempo = "tempo"

// Limites do lançamento parado em tempo_lancamentos (0139): duração, notas e tags.
const (
	minDuracaoTempoSeg = 60
	maxDuracaoTempoSeg = 24 * 60 * 60
	maxNotasTempo      = 1000
	maxTagsTempo       = 10
	maxTagTempo        = 40

	motivoTagsDemais = "entrou só com as 10 primeiras etiquetas: as outras estão no ClickUp"
)

// inicioDoClickUp é o piso quando o cursor não sabe a tarefa mais antiga (importação que já passara das tarefas).
var inicioDoClickUp = time.Date(2017, 1, 1, 0, 0, 0, 0, time.UTC)

// importarTempo é o rodar da fase: uma janela por chamada; acaba quando a janela chega a agora.
func importarTempo(ctx context.Context, e *execucao) (bool, error) {
	de, temTarefa, err := e.inicioDoTempo(ctx)
	if err != nil || !temTarefa {
		return !temTarefa, err
	}
	agora := time.Now().UTC()
	ate := de.Add(clickup.JanelaTempo)
	if !ate.Before(agora) {
		ate = agora
	}
	ls, err := e.lerTempo(ctx, de, ate)
	if r, ok := errors.AsType[*clickup.ErrResposta](err); ok {
		e.relatorio.falhou(falhaImportacao{Tipo: tipoMapaTempo, IDExterno: e.workspaceID,
			Motivo: fmt.Sprintf("o ClickUp recusou o tempo lançado (%d)", r.Status)})
		return true, nil
	}
	if err != nil {
		return false, fmt.Errorf("tempo lançado: %w", err)
	}
	tarefas, err := e.tarefasDoTempo(ctx, ls)
	if err != nil {
		return false, err
	}
	if len(e.espacoIDs) > 0 { // o tempo vem do workspace inteiro: o de fora dos espaços escolhidos não é falha
		ls = slices.DeleteFunc(ls, func(l clickup.LancamentoTempo) bool { return !tarefas[l.Tarefa.ID].Valid })
	}
	if ls, err = e.tempoLivre(ctx, ls, tarefas); err != nil {
		return false, err
	}
	e.somarTotal(tipoMapaTempo, len(ls))
	err = e.gravar(ctx, cursorImportacao{Fase: faseTempo, Desde: ate.UnixMilli() + 1}, func(tx pgx.Tx) error {
		for _, l := range ls {
			if err := e.gravarTempo(ctx, tx, tarefas, l); err != nil {
				return err
			}
		}
		return nil
	})
	return err == nil && ate.Equal(agora), err
}

// tempoLivre tira o tempo das tarefas bloqueadas, sem falha; a que está fora do alcance do token sai do mapa e o tempo dela
// vai para o relatório como o de tarefa não importada. O da presa em outro espaço espera.
func (e *execucao) tempoLivre(ctx context.Context, ls []clickup.LancamentoTempo, tarefas map[string]pgtype.UUID) ([]clickup.LancamentoTempo, error) {
	var livres []clickup.LancamentoTempo
	var ids []string
	for _, l := range ls {
		motivo := ""
		if l.Tarefa.ID != "" {
			var err error
			if motivo, err = e.motivoDaCitada(ctx, l.Tarefa.ID); err != nil {
				return nil, err
			}
		}
		if motivo == citadaFora {
			delete(tarefas, l.Tarefa.ID)
			motivo = ""
		}
		if motivo == "" {
			livres, ids = append(livres, l), append(ids, l.Tarefa.ID)
		}
	}
	presas, err := tarefasPresas(ctx, e, db.New(e.banco), ids)
	return slices.DeleteFunc(livres, func(l clickup.LancamentoTempo) bool { return slices.Contains(presas, l.Tarefa.ID) }), err
}

// inicioDoTempo é o começo da próxima janela; sem tarefa importada nesta importação não há o que ler.
func (e *execucao) inicioDoTempo(ctx context.Context) (time.Time, bool, error) {
	if e.cursor.Desde > 0 {
		return time.UnixMilli(e.cursor.Desde).UTC(), true, nil
	}
	if !e.marco.IsZero() {
		return e.marco.Add(-clickup.JanelaTempo), true, nil
	}
	_, err := db.New(e.banco).ProximoDoMapa(ctx, db.ProximoDoMapaParams{TenantID: e.tenant, Fonte: FonteClickUp,
		Tipo: "tarefa", ImportacaoID: e.id})
	if errors.Is(err, pgx.ErrNoRows) {
		return time.Time{}, false, nil
	}
	if err != nil {
		return time.Time{}, false, fmt.Errorf("tarefa importada: %w", err)
	}
	return inicioDoClickUp, true, nil
}

// lerTempo lê a janela com assignee = todos os membros do workspace (lidos uma vez por rodada).
func (e *execucao) lerTempo(ctx context.Context, de, ate time.Time) ([]clickup.LancamentoTempo, error) {
	ms, err := e.membrosDoWorkspace(ctx)
	if err != nil {
		return nil, err
	}
	ids := make([]string, 0, len(ms))
	for _, m := range ms {
		ids = append(ids, string(m.Usuario.ID))
	}
	return e.cliente.TimeEntries(ctx, e.workspaceID, ids, de, ate)
}

// tarefasDoTempo devolve a tarefa do NM de cada tarefa do ClickUp citada na janela; com espaços escolhidos, só as deles
// (o mapa é do escritório inteiro e pode ter as de outra importação).
func (e *execucao) tarefasDoTempo(ctx context.Context, ls []clickup.LancamentoTempo) (map[string]pgtype.UUID, error) {
	var ids []string
	for _, l := range ls {
		if l.Tarefa.ID != "" {
			ids = append(ids, l.Tarefa.ID)
		}
	}
	if len(ids) == 0 {
		return map[string]pgtype.UUID{}, nil
	}
	if len(e.espacoIDs) == 0 {
		return e.doMapa(ctx, db.New(e.banco), "tarefa", ids)
	}
	linhas, err := db.New(e.banco).TarefasDoMapaNosEspacos(ctx, db.TarefasDoMapaNosEspacosParams{TenantID: e.tenant,
		Fonte: FonteClickUp, EspacoIds: e.espacoIDs, IdsExternos: ids})
	if err != nil {
		return nil, fmt.Errorf("tarefas do tempo nos espaços escolhidos: %w", err)
	}
	m := make(map[string]pgtype.UUID, len(linhas))
	for _, l := range linhas {
		m[l.IDExterno] = l.IDInterno
	}
	return m, nil
}

// gravarTempo grava o lançamento parado de pessoa com par; o resto vai para o relatório.
func (e *execucao) gravarTempo(ctx context.Context, tx pgx.Tx, tarefas map[string]pgtype.UUID, l clickup.LancamentoTempo) error {
	f := falhaImportacao{Tipo: tipoMapaTempo, IDExterno: string(l.ID), Motivo: "o lançamento não pôde ser gravado"}
	tarefa, importada := tarefas[l.Tarefa.ID]
	usuario, comPar := e.equipe[emailChave(l.Usuario.Email)]
	p, invalido := paramsTempo(l)
	switch {
	case l.Rodando():
		f.Motivo = "cronômetro ainda rodando no ClickUp"
	case l.Tarefa.ID == "":
		f.Motivo = "lançamento sem tarefa"
	case !importada:
		f.Motivo = "a tarefa do lançamento não foi importada"
	case !comPar:
		e.relatorio.semPar(pessoaSemPar{Nome: l.Usuario.Nome, Email: l.Usuario.Email})
		return nil
	case invalido != "":
		f.Motivo = invalido
	default:
		e.relatorio.anotarTempo(l)
		p.TenantID, p.Fonte, p.TarefaID, p.UsuarioID, p.ImportacaoID = e.tenant, FonteClickUp, tarefa, usuario, e.id
		return e.porItem(ctx, tx, f, func(tx pgx.Tx) error {
			r, err := db.New(tx).ImportarTempo(ctx, p)
			if err != nil {
				return fmt.Errorf("importar tempo: %w", err)
			}
			e.contar(tipoMapaTempo, r.Criado)
			f.TarefaIDExterno = l.Tarefa.ID
			apontarCorte(e, f, l.Descricao, maxNotasTempo)
			for _, g := range l.Tags {
				apontarCorte(e, f, g.Nome, maxTagTempo)
			}
			if len(p.Tags) == maxTagsTempo && len(l.Tags) > maxTagsTempo {
				f.Motivo = motivoTagsDemais
				apontarEntrou(e, f)
			}
			return nil
		})
	}
	e.relatorio.falhou(f)
	return nil
}

// paramsTempo converte o lançamento: duração em segundos (de 1 min a 24 h), fim pelo end ou início + duração, notas e
// tags cortadas nos limites da tabela. invalido é o motivo para o relatório.
func paramsTempo(l clickup.LancamentoTempo) (p db.ImportarTempoParams, invalido string) {
	seg := (int64(l.Duracao) + 500) / 1000
	switch {
	case seg < minDuracaoTempoSeg:
		return p, "lançamento com menos de 1 minuto"
	case seg > maxDuracaoTempoSeg:
		return p, "lançamento acima de 24 horas"
	}
	inicio := l.Inicio.Hora()
	fim := l.Fim.Hora()
	if l.Fim <= l.Inicio {
		fim = inicio.Add(time.Duration(seg) * time.Second)
	}
	notas, _ := CortarRunas(strings.TrimSpace(l.Descricao), maxNotasTempo)
	p = db.ImportarTempoParams{IDExterno: string(l.ID), Inicio: pgtype.Timestamptz{Time: inicio, Valid: true},
		Fim: pgtype.Timestamptz{Time: fim, Valid: true}, DuracaoSeg: int32(seg), Faturavel: l.Faturavel,
		Notas: pgtype.Text{String: notas, Valid: notas != ""}, Tags: tagsImportadas(l.Tags)}
	return p, ""
}

// tagsImportadas são os nomes sem repetição, cada um até 40 caracteres, no máximo 10; nunca nil.
func tagsImportadas(ts []clickup.TagTempo) []string {
	tags := []string{}
	for _, t := range ts {
		nome, _ := CortarRunas(strings.TrimSpace(t.Nome), maxTagTempo)
		if nome != "" && !slices.Contains(tags, nome) && len(tags) < maxTagsTempo {
			tags = append(tags, nome)
		}
	}
	return tags
}

// desdeDoTempo é o começo do tempo depois desta página: a tarefa mais antiga lida ou, no incremental, 30 dias antes do
// marco. A mais antiga das que só mudaram não conta (seria enganosa); a da lista lida inteira conta.
func (e *execucao) desdeDoTempo(p paginaImportacao) int64 {
	desde := p.proximo.Desde
	if !e.marco.IsZero() && desde == 0 {
		desde = e.marco.Add(-clickup.JanelaTempo).UnixMilli()
	}
	if !e.mudadasDesde(p.lista).IsZero() {
		return desde
	}
	return maisAntiga(desde, p.tarefas)
}

// maisAntiga é a menor data de criação (ms) entre desde e as tarefas da página; zero conta como sem data.
func maisAntiga(desde int64, ts []clickup.Tarefa) int64 {
	for _, t := range ts {
		if c := int64(t.Criada); c > 0 && (desde == 0 || c < desde) {
			desde = c
		}
	}
	return desde
}

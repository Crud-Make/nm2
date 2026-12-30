package tarefa

import (
	"context"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/tarefa/clickup"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

const (
	maxNomeAlvo    = 120
	maxUnidadeAlvo = 20
	moedaPadrao    = "BRL"
)

var padraoMoedaISO = regexp.MustCompile(`^[A-Z]{3}$`)

// ligadosDaMeta é o que o mapa já tem para a meta: a pasta e as tarefas e listas citadas pelos alvos.
type ligadosDaMeta struct {
	pasta   map[string]pgtype.UUID
	tarefas map[string]pgtype.UUID
	listas  map[string]pgtype.UUID
	// bloqueadas são as tarefas e listas citadas que não podem entrar (spec 102, cenário 9).
	bloqueadas map[string]bool
}

// ligadosDaMeta lê do mapa, antes da transação, a pasta da meta e as tarefas e listas dos alvos de tarefas.
func (e *execucao) ligadosDaMeta(ctx context.Context, m clickup.Meta) (ligadosDaMeta, error) {
	var l ligadosDaMeta
	var tarefas, listas []string
	for _, a := range m.Alvos {
		for _, t := range a.Tarefas {
			tarefas = append(tarefas, string(t))
		}
		listas = append(listas, a.ListasLigadas()...)
	}
	q := db.New(e.banco)
	var err error
	if l.pasta, err = e.doMapa(ctx, q, tipoMapaMetaPasta, []string{string(m.PastaID)}); err != nil {
		return l, err
	}
	if l.tarefas, err = e.doMapa(ctx, q, "tarefa", tarefas); err != nil {
		return l, err
	}
	if l.listas, err = e.doMapa(ctx, q, "lista", listas); err != nil {
		return l, err
	}
	return l, e.tirarBloqueadas(ctx, &l, tarefas, listas)
}

// tirarBloqueadas deixa na meta só as tarefas e listas que podem entrar.
func (e *execucao) tirarBloqueadas(ctx context.Context, l *ligadosDaMeta, tarefas, listas []string) error {
	l.bloqueadas = map[string]bool{}
	for _, id := range tarefas {
		motivo, err := e.motivoDaCitada(ctx, id)
		if err != nil {
			return err
		}
		if motivo != "" {
			delete(l.tarefas, id)
		}
		l.bloqueadas[id] = motivo != "" && motivo != citadaFora
	}
	for _, id := range listas {
		if !e.daRodada(id) {
			delete(l.listas, id)
			l.bloqueadas[id] = slices.Contains(e.aReler, id)
		}
	}
	return nil
}

// citaBloqueada diz se o alvo cita tarefa ou lista bloqueada: sem o que ligar, ele fica de fora sem falha.
func (l ligadosDaMeta) citaBloqueada(a clickup.AlvoDeMeta) bool {
	return slices.ContainsFunc(a.Tarefas, func(id clickup.ID) bool { return l.bloqueadas[string(id)] }) ||
		slices.ContainsFunc(a.ListasLigadas(), func(id string) bool { return l.bloqueadas[id] })
}

// gravarAlvo converte o key result e o grava num savepoint; tipo sem par ou tarefas não importadas vão ao relatório.
func (e *execucao) gravarAlvo(ctx context.Context, tx pgx.Tx, meta pgtype.UUID, ordem int32, a clickup.AlvoDeMeta, l ligadosDaMeta) error {
	f := falhaImportacao{Tipo: tipoMapaMetaAlvo, IDExterno: string(a.ID), Nome: a.Nome}
	p, tarefas, invalido := paramsAlvo(a, l)
	if invalido != "" && l.citaBloqueada(a) {
		return nil
	}
	if invalido != "" {
		f.Motivo = invalido
		e.relatorio.falhou(f)
		return nil
	}
	p.TenantID, p.Fonte, p.IDExterno, p.MetaID, p.Ordem, p.ImportacaoID = e.tenant, FonteClickUp, string(a.ID), meta, ordem, e.id
	_, err := e.item(ctx, tx, f, func(q *db.Queries) error {
		r, err := q.ImportarMetaAlvo(ctx, p)
		if err != nil {
			return fmt.Errorf("importar alvo da meta: %w", err)
		}
		if p.Tipo == AlvoTarefas && !p.ListaID.Valid {
			if err := q.TrocarTarefasDoAlvo(ctx, db.TrocarTarefasDoAlvoParams{TenantID: e.tenant, AlvoID: r.ID,
				TarefaIds: tarefas}); err != nil {
				return fmt.Errorf("tarefas do alvo: %w", err)
			}
		}
		e.contar(tipoMapaMetaAlvo, r.Criado)
		apontarCorte(e, f, a.Nome, maxNomeAlvo)
		if p.Tipo == AlvoNumero {
			apontarCorte(e, f, a.Unidade, maxUnidadeAlvo)
		}
		return nil
	})
	return err
}

// paramsAlvo converte o key result: number e percentage viram número, currency moeda (unidade ISO, padrão BRL),
// boolean sim/não; automatic e list viram Tarefas, pelas tarefas ou pela lista do mapa. invalido é o motivo.
func paramsAlvo(a clickup.AlvoDeMeta, l ligadosDaMeta) (p db.ImportarMetaAlvoParams, tarefas []pgtype.UUID, invalido string) {
	p.Nome = textoCabido(a.Nome, maxNomeAlvo, "(sem nome)")
	switch a.Tipo {
	case "number", "percentage":
		p.Tipo = AlvoNumero
		unidade, _ := CortarRunas(strings.TrimSpace(a.Unidade), maxUnidadeAlvo)
		if unidade == "" && a.Tipo == "percentage" {
			unidade = "%"
		}
		p.Unidade = pgtype.Text{String: unidade, Valid: unidade != ""}
		p.Inicio, p.Alvo, p.Atual = numerico(float64(a.Inicio)), numerico(float64(a.Fim)), numerico(a.ValorAtual())
	case "currency":
		p.Tipo = AlvoMoeda
		unidade := strings.ToUpper(strings.TrimSpace(a.Unidade))
		if !padraoMoedaISO.MatchString(unidade) {
			unidade = moedaPadrao
		}
		p.Unidade = pgtype.Text{String: unidade, Valid: true}
		p.Inicio, p.Alvo, p.Atual = numerico(float64(a.Inicio)), numerico(float64(a.Fim)), numerico(a.ValorAtual())
	case "boolean":
		p.Tipo, p.Feito = AlvoSimNao, pgtype.Bool{Bool: a.Concluido, Valid: true}
	case "automatic", "list":
		p.Tipo = AlvoTarefas
		return alvoDeTarefas(p, a, l)
	default:
		return p, nil, "tipo de alvo sem par no NM (" + a.Tipo + ")"
	}
	return p, nil, ""
}

// alvoDeTarefas liga o alvo à lista (o list primeiro) ou às tarefas importadas (o automatic primeiro).
func alvoDeTarefas(p db.ImportarMetaAlvoParams, a clickup.AlvoDeMeta, l ligadosDaMeta) (db.ImportarMetaAlvoParams, []pgtype.UUID, string) {
	var lista pgtype.UUID
	for _, id := range a.ListasLigadas() {
		if v, ok := l.listas[id]; ok {
			lista = v
			break
		}
	}
	tarefas := []pgtype.UUID{}
	for _, id := range a.Tarefas {
		if v, ok := l.tarefas[string(id)]; ok {
			tarefas = append(tarefas, v)
		}
	}
	switch {
	case lista.Valid && (a.Tipo == "list" || len(tarefas) == 0):
		p.ListaID = lista
		return p, nil, ""
	case len(tarefas) > 0:
		return p, tarefas, ""
	}
	return p, nil, "as tarefas e a lista do alvo não foram importadas"
}

// numerico passa o float do ClickUp para numeric pelo texto (sem perder casas por arredondamento binário).
func numerico(v float64) pgtype.Numeric {
	var n pgtype.Numeric
	if err := n.Scan(strconv.FormatFloat(v, 'f', -1, 64)); err != nil {
		return pgtype.Numeric{}
	}
	return n
}

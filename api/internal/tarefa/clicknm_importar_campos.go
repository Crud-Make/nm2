package tarefa

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/tarefa/clickup"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// motivoFormulaTexto é o texto do relatório da fórmula que não cabe na 055-C.
const motivoFormulaTexto = "a fórmula não cabe no NM: virou texto com o último valor"

// importarCampos importa os campos de uma lista por chamada, na ordem do mapa. O campo nasce no espaço da primeira
// lista em que aparece; visto numa lista de outro espaço (o campo do workspace no ClickUp), passa a ser do escritório.
// Cada lista em que ele aparece o recebe em campos_listas, e no fim da fase sai o acréscimo que repete o herdado.
func importarCampos(ctx context.Context, e *execucao) (bool, error) {
	lista, err := db.New(e.banco).ProximoDoMapa(ctx, db.ProximoDoMapaParams{
		TenantID: e.tenant, Fonte: FonteClickUp, Tipo: tipoMapaLista, ImportacaoID: e.id, Depois: e.cursor.Lista,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return true, e.gravar(ctx, e.cursor, func(tx pgx.Tx) error {
			_, err := db.New(tx).LimparAcrescimosHerdadosDaImportacao(ctx, db.LimparAcrescimosHerdadosDaImportacaoParams{
				TenantID: e.tenant, Fonte: FonteClickUp,
			})
			if err != nil {
				return fmt.Errorf("limpar acréscimos herdados: %w", err)
			}
			return nil
		})
	}
	if err != nil {
		return false, fmt.Errorf("próxima lista dos campos: %w", err)
	}
	campos, err := e.cliente.Campos(ctx, lista.IDExterno)
	if r, ok := errors.AsType[*clickup.ErrResposta](err); ok && r.Status == http.StatusNotFound {
		campos, err = nil, nil // a lista foi apagada no ClickUp: a fase de tarefas avisa
	}
	if err != nil {
		return false, fmt.Errorf("ler campos: %w", err)
	}
	e.somarTotal(tipoMapaCampo, len(campos))
	proximo := cursorImportacao{Fase: faseCampos, Lista: lista.IDExterno}
	return false, e.gravar(ctx, proximo, func(tx pgx.Tx) error { return e.gravarCampos(ctx, tx, lista.IDInterno, campos) })
}

// gravarCampos grava primeiro os campos comuns e depois as fórmulas, que citam os já gravados.
func (e *execucao) gravarCampos(ctx context.Context, tx pgx.Tx, lista pgtype.UUID, campos []clickup.Campo) error {
	l, err := db.New(tx).BuscarLista(ctx, db.BuscarListaParams{TenantID: e.tenant, ID: lista})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("lista dos campos: %w", err)
	}
	onde := lugarDoCampo{lista: lista, espaco: l.EspacoID}
	var formulas []clickup.Campo
	for _, c := range campos {
		tipo, ok := tipoDoCampoClickUp[c.Tipo]
		switch {
		case !ok:
			e.relatorio.campoSemTipo(campoSemPar{Nome: c.Nome, Tipo: c.Tipo})
		case tipo == tipoCampoFormula:
			formulas = append(formulas, c)
		default:
			if err := e.gravarCampo(ctx, tx, onde, c, tipo); err != nil {
				return err
			}
		}
	}
	for _, c := range formulas {
		if err := e.gravarFormula(ctx, tx, onde, c, campos); err != nil {
			return err
		}
	}
	return nil
}

// gravarFormula grava a fórmula que cabe na 055-C; a que não cabe vira texto e entra no relatório.
func (e *execucao) gravarFormula(ctx context.Context, tx pgx.Tx, onde lugarDoCampo, c clickup.Campo, campos []clickup.Campo) error {
	var bruto configClickUp
	if err := json.Unmarshal(c.ConfigBruta, &bruto); err != nil {
		bruto.Formula = ""
	}
	citaveisDaLista, err := e.citaveis(ctx, db.New(tx), campos)
	if err != nil {
		return err
	}
	expr, ok := expressaoDaFormula(bruto.Formula, func(ref string) (pgtype.UUID, bool) {
		id, achou := citaveisDaLista[ref]
		return id, achou
	})
	if !ok {
		e.relatorio.falhou(falhaImportacao{Tipo: tipoMapaCampo, IDExterno: c.ID, Nome: c.Nome, Motivo: motivoFormulaTexto})
		return e.gravarCampo(ctx, tx, onde, c, tipoCampoTexto)
	}
	return e.gravarCampoConfig(ctx, tx, onde, c, tipoCampoFormula, ConfigCampo{Expressao: expr})
}

// citaveis indexa pelo id e pelo nome do ClickUp os campos da lista já importados com tipo que a fórmula aceita.
func (e *execucao) citaveis(ctx context.Context, q *db.Queries, campos []clickup.Campo) (map[string]pgtype.UUID, error) {
	var ids []string
	for _, c := range campos {
		if citaveis[tipoDoCampoClickUp[c.Tipo]] {
			ids = append(ids, c.ID)
		}
	}
	mapa, err := e.doMapa(ctx, q, tipoMapaCampo, ids)
	if err != nil {
		return nil, err
	}
	refs := make(map[string]pgtype.UUID, 2*len(mapa))
	for _, c := range campos {
		if id, ok := mapa[c.ID]; ok {
			refs[c.ID], refs[c.Nome] = id, id
		}
	}
	return refs, nil
}

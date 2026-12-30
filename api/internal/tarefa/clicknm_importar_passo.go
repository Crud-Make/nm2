package tarefa

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// errImportacaoParada diz que a importação deixou de estar ativa (outro estado) no meio do job.
var errImportacaoParada = errors.New("importação não está mais ativa")

// errTokenApagado diz que o gestor apagou o token com a importação rodando: para como falhou/token_invalido.
var errTokenApagado = errors.New("token da importação apagado")

// gravar roda passo numa transação com a linha da importação travada e, nela, grava o cursor seguinte, o progresso e o
// relatório; só depois do commit avança e.cursor. passo nil só avança o cursor; passo pode abrir savepoint (tx.Begin).
func (e *execucao) gravar(ctx context.Context, proximo cursorImportacao, passo func(tx pgx.Tx) error) error {
	err := pgx.BeginFunc(ctx, e.banco, func(tx pgx.Tx) error {
		q := db.New(tx)
		linha, err := q.TravarImportacao(ctx, db.TravarImportacaoParams{TenantID: e.tenant, ID: e.id})
		if errors.Is(err, pgx.ErrNoRows) {
			return errImportacaoParada
		}
		if err != nil {
			return fmt.Errorf("travar importação: %w", err)
		}
		if linha.TokenCifrado == nil {
			return errTokenApagado
		}
		if passo != nil {
			if err := passo(tx); err != nil {
				return err
			}
		}
		if err := e.gravarBloqueios(ctx, q); err != nil {
			return err
		}
		return e.gravarEstado(ctx, q, proximo)
	})
	if err != nil {
		return err
	}
	e.cursor, e.bloqueios, e.limparBloqueios = proximo, nil, false
	return nil
}

func (e *execucao) gravarEstado(ctx context.Context, q *db.Queries, proximo cursorImportacao) error {
	e.progresso.Fase = proximo.Fase
	proximo.Impede, proximo.Inteiras, proximo.Reler = e.relatorio.impede, e.inteiras, e.aReler
	proximo.Lugares, proximo.Nomes, proximo.Previa = e.lugares, e.nomes, e.previa
	proximo.Credenciais, proximo.Travadas = e.relatorio.credenciaisAlem, e.travadas
	if proximo.Fase == faseFim {
		proximo.Inteiras = e.inteirasDaProxima()
	}
	cursor, err := json.Marshal(proximo)
	if err != nil {
		return fmt.Errorf("cursor da importação: %w", err)
	}
	progresso, err := json.Marshal(e.progresso)
	if err != nil {
		return fmt.Errorf("progresso da importação: %w", err)
	}
	relatorio, err := json.Marshal(e.relatorio)
	if err != nil {
		return fmt.Errorf("relatório da importação: %w", err)
	}
	if _, err := q.GravarCursorImportacao(ctx, db.GravarCursorImportacaoParams{
		Cursor: cursor, Progresso: progresso, TenantID: e.tenant, ID: e.id,
	}); err != nil {
		return fmt.Errorf("gravar cursor da importação: %w", err)
	}
	if _, err := q.GravarRelatorioImportacao(ctx, db.GravarRelatorioImportacaoParams{
		Relatorio: relatorio, TenantID: e.tenant, ID: e.id,
	}); err != nil {
		return fmt.Errorf("gravar relatório da importação: %w", err)
	}
	return nil
}

// doMapa devolve o id interno de cada id externo do tipo já importado; o que não volta ainda não existe no NM.
func (e *execucao) doMapa(ctx context.Context, q *db.Queries, tipo string, externos []string) (map[string]pgtype.UUID, error) {
	linhas, err := q.MapaDosExternos(ctx, db.MapaDosExternosParams{
		TenantID: e.tenant, Fonte: FonteClickUp, Tipo: tipo, IdsExternos: externos,
	})
	if err != nil {
		return nil, fmt.Errorf("mapa de %s: %w", tipo, err)
	}
	m := make(map[string]pgtype.UUID, len(linhas))
	for _, l := range linhas {
		m[l.IDExterno] = l.IDInterno
	}
	return m, nil
}

// mapear grava (ou atualiza) os pares externo → interno dos tipos sem Importar* própria (status, opcao, anexo).
func (e *execucao) mapear(ctx context.Context, q *db.Queries, tipo string, externos []string, internos []pgtype.UUID) error {
	if err := q.GravarMapa(ctx, db.GravarMapaParams{
		TenantID: e.tenant, Fonte: FonteClickUp, Tipo: tipo, ImportacaoID: e.id,
		IdsExternos: externos, IdsInternos: internos,
	}); err != nil {
		return fmt.Errorf("gravar mapa de %s: %w", tipo, err)
	}
	return nil
}

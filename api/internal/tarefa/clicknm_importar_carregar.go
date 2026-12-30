package tarefa

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/tarefa/clickup"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// carregar põe a importação em rodando e monta a execução: cursor, progresso e relatório gravados, o token decifrado
// e a equipe por e-mail. Mesmo com erro devolve a execução com tenant e id, para o desfecho marcar a falha.
func (i *ImportadorClickUp) carregar(ctx context.Context, a ImportarClickUpArgs) (*execucao, error) {
	e := &execucao{banco: i.banco, arquivos: i.arquivos, relatorio: novoRelatorio(), pasta: i.pasta}
	if e.tenant.Scan(a.TenantID) != nil || e.id.Scan(a.ImportacaoID) != nil {
		return e, errImportacaoParada
	}
	q := db.New(i.banco)
	linha, err := q.TravarImportacao(ctx, db.TravarImportacaoParams{TenantID: e.tenant, ID: e.id})
	if errors.Is(err, pgx.ErrNoRows) {
		return e, errImportacaoParada
	}
	if err != nil {
		return e, fmt.Errorf("carregar importação: %w", err)
	}
	if linha.TokenCifrado == nil {
		return e, errTokenApagado
	}
	token, err := i.cifra.Decifrar(linha.TokenCifrado, e.tenant.Bytes[:])
	if err != nil {
		return e, errTokenApagado
	}
	e.workspaceID, e.criadaPor = linha.WorkspaceID, linha.CriadaPor
	if e.cliente, err = clickup.NovoMascarado(i.cliente(string(token)), i.mascara); err != nil {
		return e, fmt.Errorf("carregar importação: %w", err)
	}
	e.espacoIDs, e.confirmada = linha.EspacoIds, linha.Confirmada
	if linha.SincronizadaAte.Valid {
		e.marco = linha.SincronizadaAte.Time.Add(-folgaDoMarco)
	}
	e.indexar = linha.IndexarNoCaco
	if err := lerEstado(linha, e); err != nil {
		return e, err
	}
	e.equipe, err = equipePorEmail(ctx, q, e.tenant)
	return e, err
}

// lerEstado decodifica o cursor, o progresso e o relatório gravados (nulos numa importação que ainda não rodou).
func lerEstado(linha db.TravarImportacaoRow, e *execucao) error {
	for _, par := range []struct {
		bruto   []byte
		destino any
	}{{linha.Cursor, &e.cursor}, {linha.Progresso, &e.progresso}, {linha.Relatorio, e.relatorio}} {
		if len(par.bruto) == 0 || string(par.bruto) == "null" {
			continue
		}
		if err := json.Unmarshal(par.bruto, par.destino); err != nil {
			return fmt.Errorf("estado da importação: %w", err)
		}
	}
	e.relatorio.impede, e.inteiras, e.aReler = e.cursor.Impede, e.cursor.Inteiras, e.cursor.Reler
	e.relatorio.credenciaisAlem, e.travadas = e.cursor.Credenciais, e.cursor.Travadas
	e.lugares, e.nomes, e.previa = e.cursor.Lugares, e.cursor.Nomes, e.cursor.Previa
	return nil
}

func equipePorEmail(ctx context.Context, q *db.Queries, tenant pgtype.UUID) (map[string]pgtype.UUID, error) {
	linhas, err := q.EquipeComEmail(ctx, tenant)
	if err != nil {
		return nil, fmt.Errorf("equipe da importação: %w", err)
	}
	equipe := make(map[string]pgtype.UUID, len(linhas))
	for _, l := range linhas {
		equipe[l.Email] = l.ID
	}
	return equipe, nil
}

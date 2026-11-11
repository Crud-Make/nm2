package tarefa

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

// gravar insere a tarefa e publica tarefa.criada.v1 na mesma transação; a chave repetida devolve a existente sem
// publicar de novo (cenários 6 e 17).
func gravar(ctx context.Context, tx pgx.Tx, p db.CriarTarefaParams) (pgtype.UUID, bool, error) {
	r, err := db.New(tx).CriarTarefa(ctx, p)
	if v, ok := errors.AsType[*ErrVinculo](vinculoDaFK(err)); ok {
		return pgtype.UUID{}, false, v
	}
	if err != nil {
		return pgtype.UUID{}, false, fmt.Errorf("criar tarefa: %w", err)
	}
	if !r.Criada {
		return r.ID, false, nil
	}
	dados := dadosDoFato(r.ID, fonteDaCriacao(p.Origem, p.CriadaPor), "origem", p.Origem).ComID("responsavelId", p.ResponsavelID).
		ComID("clienteId", p.ClienteID).ComID("processoId", p.ProcessoID).ComID("audienciaId", p.AudienciaID).
		ComID("movimentacaoId", p.MovimentacaoID)
	err = eventos.Publicar(ctx, tx, p.TenantID, eventos.Evento{Nome: EventoCriada, Chave: r.ID.String(), Dados: dados})
	if err != nil {
		return pgtype.UUID{}, false, fmt.Errorf("publicar tarefa criada: %w", err)
	}
	if err := entrarNaEntrada(ctx, tx, p.TenantID, r.ID); err != nil {
		return pgtype.UUID{}, false, err
	}
	// o responsavel_id é o primeiro da lista (spec 055-B): toda criação, de pessoa ou de agente, grava os dois juntos
	if p.ResponsavelID.Valid {
		l := Listas{ResponsavelIDs: []pgtype.UUID{p.ResponsavelID}}
		if err := aplicarListas(ctx, tx, p.TenantID, r.ID, l); err != nil {
			return pgtype.UUID{}, false, err
		}
	}
	return r.ID, true, nil
}

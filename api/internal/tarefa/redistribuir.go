package tarefa

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Situacao é o que a proposta de distribuição (spec 111) guarda da tarefa e confere de novo no aceite.
type Situacao struct {
	TarefaID     pgtype.UUID   `json:"tarefaId"`
	Estado       string        `json:"estado"` // status, status da lista e arquivada
	Prazo        *time.Time    `json:"prazo,omitempty"`
	Responsaveis []pgtype.UUID `json:"responsaveis"`
}

// Mudou diz o que é diferente em agora; vazio quando nada mudou.
func (s Situacao) Mudou(agora Situacao) string {
	switch {
	case !slices.Equal(s.Responsaveis, agora.Responsaveis):
		return "o responsável mudou"
	case s.Estado != agora.Estado:
		return "o estado mudou"
	case (s.Prazo == nil) != (agora.Prazo == nil) || s.Prazo != nil && !s.Prazo.Equal(*agora.Prazo):
		return "o prazo mudou"
	}
	return ""
}

// SituacaoDasTarefas lê as tarefas dadas; a inexistente, a de outro escritório e a de espaço privado que quem lê não vê
// ficam de fora.
func SituacaoDasTarefas(ctx context.Context, b Banco, quem sessao.Identidade, ids []pgtype.UUID) (map[pgtype.UUID]Situacao, error) {
	linhas, err := b.Query(ctx, `SELECT t.id, concat_ws('|', t.status, t.status_id, t.arquivada_em), t.prazo,
		ARRAY(SELECT x.u FROM (SELECT t.responsavel_id AS u UNION SELECT r.usuario_id FROM tarefas_responsaveis r
		      WHERE r.tenant_id = t.tenant_id AND r.tarefa_id = t.id) x WHERE x.u IS NOT NULL ORDER BY x.u)::uuid[]
		FROM tarefas t WHERE t.tenant_id = $1 AND t.id = ANY($2::uuid[])`, quem.TenantID, ids)
	if err != nil {
		return nil, fmt.Errorf("situação das tarefas: %w", err)
	}
	ss, err := pgx.CollectRows(linhas, pgx.RowToStructByPos[Situacao])
	if err != nil {
		return nil, fmt.Errorf("situação das tarefas: %w", err)
	}
	ocultas, err := Ocultas(ctx, b, quem, ids)
	if err != nil {
		return nil, err
	}
	out := make(map[pgtype.UUID]Situacao, len(ss))
	for _, s := range ss {
		if !ocultas[s.TarefaID] {
			out[s.TarefaID] = s
		}
	}
	return out, nil
}

// TravarSituacao trava as tarefas (sempre na mesma ordem) e só depois lê: ninguém as muda até o fim da transação.
func TravarSituacao(ctx context.Context, tx pgx.Tx, quem sessao.Identidade, ids []pgtype.UUID) (map[pgtype.UUID]Situacao, error) {
	if _, err := tx.Exec(ctx, `SELECT 1 FROM tarefas WHERE tenant_id = $1 AND id = ANY($2::uuid[]) ORDER BY id FOR UPDATE`,
		quem.TenantID, ids); err != nil {
		return nil, fmt.Errorf("travar tarefas: %w", err)
	}
	return SituacaoDasTarefas(ctx, tx, quem, ids)
}

// PassarPara põe novo como único responsável pela mesma edição do lote da tela: confere o acesso de quem aceitou e
// grava o de e o para no histórico da tarefa.
func PassarPara(ctx context.Context, b Transacional, d Donos, quem sessao.Identidade, id, novo pgtype.UUID) error {
	_, err := Editar(ctx, b, d, quem, id, edicaoDoLote(PedidoLote{Acao: "responsaveis", ResponsavelIDs: []pgtype.UUID{novo}}))
	return err
}

package tarefa

import (
	"context"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

// CriarNaTransacao grava a tarefa de pessoa (ou do agente agindo pela rota, criadaPor vazio) na transação de quem
// chama: o agendamento da entrevista e a tarefa nascem juntos ou nenhum (spec 048, "Falha parcial").
func CriarNaTransacao(ctx context.Context, tx pgx.Tx, tenant, criadaPor pgtype.UUID, n Nova) (pgtype.UUID, error) {
	n.Descricao = strings.TrimSpace(n.Descricao)
	if n.Prioridade == "" {
		n.Prioridade = "media"
	}
	if descricaoInvalida(n.Descricao) != "" || !prioridades[n.Prioridade] {
		return pgtype.UUID{}, ErrPedidoInvalido
	}
	id, _, err := gravar(ctx, tx, db.CriarTarefaParams{
		TenantID: tenant, Descricao: n.Descricao, ResponsavelID: n.ResponsavelID, Prioridade: n.Prioridade,
		Prazo: n.Prazo, Origem: OrigemPessoa, CriadaPor: criadaPor,
	})
	return id, err
}

package gatilho

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/Crud-Make/nm2/back/internal/plataforma/eventos"
)

// Assinante leva o evento do barramento ao gatilho (spec 043, cenário 5); roda na transação de quem publicou.
func Assinante(g Gatilho) eventos.NaTransacao {
	return func(ctx context.Context, tx pgx.Tx, r eventos.Recebido) error {
		f := Fato{
			Chave: r.Chave, AlvoTipo: AlvoDe(g), ConversaID: r.Dados.ID("conversaId"), TarefaID: r.Dados.ID("tarefaId"),
			Fonte: r.Dados["fonte"], FonteID: r.Dados.ID("fonteId"), MensagemID: r.Dados.ID("mensagemId"),
		}
		return Emitir(ctx, tx, r.TenantID, g, f)
	}
}

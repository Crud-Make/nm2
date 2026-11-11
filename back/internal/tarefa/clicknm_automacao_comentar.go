package tarefa

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/eventos"
)

// ComentarPelaAutomacao grava o comentário da regra sem autor (a automação não é usuário); o texto começa por
// "(Automação: <regra>)", como o comentário importado sem par diz de quem veio, e o evento sai com fonte automacao.
func ComentarPelaAutomacao(ctx context.Context, b Transacional, tenant, id pgtype.UUID, regra, texto string) error {
	quem := identidadeDoAgente(tenant)
	n := NovoComentario{Texto: "(Automação: " + regra + ") " + texto}
	return eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		// a linha travada antes de conferir: a tarefa apagada no meio é ErrNaoEncontrada (sem_tarefa), não erro de FK
		if _, err := travarLinha(ctx, tx, tenant, id); err != nil {
			return err
		}
		acesso, err := tarefaVisivel(ctx, tx, quem, id)
		if err != nil {
			return err
		}
		comentario, err := gravarComentario(ctx, tx, quem, id, n)
		if err != nil {
			return err
		}
		return publicarComentario(ctx, tx, quem, acesso, id, comentario, avisosAMexer{})
	})
}

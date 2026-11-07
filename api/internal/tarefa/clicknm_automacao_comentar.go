package tarefa

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/eventos"
)

// ComentarPelaAutomacao grava o comentário da regra sem autor (a automação não é usuário); o texto começa por
// "(Automação: <regra>)", como o comentário importado sem par diz de quem veio, e o evento sai com fonte automacao.
func ComentarPelaAutomacao(ctx context.Context, b Transacional, tenant, id pgtype.UUID, regra, texto string) error {
	quem := identidadeDoAgente(tenant)
	acesso, err := tarefaVisivel(ctx, b, quem, id)
	if err != nil {
		return err
	}
	n := NovoComentario{Texto: "(Automação: " + regra + ") " + texto}
	return eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		comentario, err := gravarComentario(ctx, tx, quem, id, n)
		if err != nil {
			return err
		}
		return publicarComentario(ctx, tx, quem, acesso, id, comentario, avisosAMexer{})
	})
}

package tarefa

import (
	"context"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/aviso"
)

// refComentario é o ref_tipo dos avisos de comentário: o ref_id é o comentário (um aviso por comentário e tipo).
const refComentario = "tarefa_comentario"

// avisoDoComentario é o que os avisos de menção e atribuição precisam: a tarefa, o comentário e os nomes da equipe.
type avisoDoComentario struct {
	tarefa, comentario pgtype.UUID
	nomes              map[pgtype.UUID]string
}

// avisarComentario abre (ou troca, quando a lista de nomes mudou) o aviso de menção e o de atribuição na Central;
// o título leva os nomes da equipe para a troca não duplicar o aviso aberto (spec 013, aviso.Trocar).
func avisarComentario(ctx context.Context, tx pgx.Tx, tenant pgtype.UUID, a avisoDoComentario, mencionados []pgtype.UUID, atribuido pgtype.UUID) error {
	if len(mencionados) == 0 && !atribuido.Valid {
		return nil
	}
	t, err := Ver(ctx, tx, tenant, a.tarefa)
	if err != nil {
		return err
	}
	novo := aviso.Novo{TenantID: tenant, Gravidade: aviso.Informacao, Corpo: t.Descricao, RefTipo: refComentario, RefID: a.comentario}
	if len(mencionados) > 0 {
		novo.Tipo, novo.Titulo = aviso.TarefaMencao, "Menção num comentário: "+a.nomesDe(mencionados)
		if err := aviso.Trocar(ctx, tx, novo); err != nil {
			return fmt.Errorf("avisar menção: %w", err)
		}
	}
	if atribuido.Valid {
		novo.Tipo, novo.Titulo = aviso.TarefaComentarioAtribuido, "Comentário atribuído a "+a.nomesDe([]pgtype.UUID{atribuido})
		if err := aviso.Trocar(ctx, tx, novo); err != nil {
			return fmt.Errorf("avisar atribuição: %w", err)
		}
	}
	return nil
}

func (a avisoDoComentario) nomesDe(ids []pgtype.UUID) string {
	nomes := make([]string, 0, len(ids))
	for _, id := range ids {
		nomes = append(nomes, a.nomes[id])
	}
	return strings.Join(nomes, ", ")
}

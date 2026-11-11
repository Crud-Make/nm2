package tarefa

import (
	"context"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/aviso"
	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

// corpoAvisoComentario é neutro: a Central é do escritório inteiro e a tarefa pode ser de espaço privado.
const corpoAvisoComentario = "Abra a tarefa para ler o comentário."

// avisosAMexer diz quais avisos de comentário a escrita muda: menção (mencionados) e atribuição (atribuído ou resolvido).
type avisosAMexer struct {
	mencao, atribuicao bool
}

// avisarComentario refaz o aviso de menção e o de atribuição da tarefa na Central (um de cada, ref = a tarefa) com os
// nomes de todos os comentários dela, para a menção nova não apagar a anterior; o título muda, o aviso.Trocar resolve o
// aberto e abre o novo, e sem nome nenhum o aviso é resolvido.
func avisarComentario(ctx context.Context, tx pgx.Tx, tenant, tarefa pgtype.UUID, m avisosAMexer) error {
	if !m.mencao && !m.atribuicao {
		return nil
	}
	ls, err := db.New(tx).NomesDosAvisosDeComentario(ctx, db.NomesDosAvisosDeComentarioParams{TenantID: tenant, TarefaID: tarefa})
	if err != nil {
		return fmt.Errorf("nomes dos avisos de comentário: %w", err)
	}
	nomes := map[string][]string{}
	for _, l := range ls {
		nomes[l.Tipo] = append(nomes[l.Tipo], l.Nome)
	}
	if m.mencao {
		if err := trocarAvisoDoComentario(ctx, tx, tenant, tarefa, aviso.TarefaMencao, "Menção num comentário: ", nomes["mencao"]); err != nil {
			return fmt.Errorf("avisar menção: %w", err)
		}
	}
	if m.atribuicao {
		if err := trocarAvisoDoComentario(ctx, tx, tenant, tarefa, aviso.TarefaComentarioAtribuido, "Comentário atribuído a ", nomes["atribuido"]); err != nil {
			return fmt.Errorf("avisar atribuição: %w", err)
		}
	}
	return nil
}

func trocarAvisoDoComentario(ctx context.Context, tx pgx.Tx, tenant, tarefa pgtype.UUID, tipo aviso.Tipo, titulo string, nomes []string) error {
	if len(nomes) == 0 {
		return aviso.Resolver(ctx, tx, tenant, tipo, tarefa)
	}
	return aviso.Trocar(ctx, tx, aviso.Novo{TenantID: tenant, Tipo: tipo, Gravidade: aviso.Informacao,
		Titulo: titulo + strings.Join(nomes, ", "), Corpo: corpoAvisoComentario, RefTipo: "tarefa", RefID: tarefa})
}

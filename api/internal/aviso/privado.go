package aviso

import (
	"context"
	"fmt"
	"slices"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/aviso/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// CorpoTarefaPrivada é o corpo neutro do aviso de tarefa que nem todo leitor vê: a Central é do escritório inteiro.
const CorpoTarefaPrivada = "Abra a tarefa para ver os detalhes."

// deTarefa diz se o aviso aponta para uma tarefa e pode levar o texto dela.
func deTarefa(l db.Aviso) bool {
	return l.RefTipo.String == "tarefa" || slices.Contains(naTarefa, Tipo(l.Tipo)) || slices.Contains(noClickNM, Tipo(l.Tipo))
}

// mascarar troca, só na leitura, o corpo do aviso de tarefa que a pessoa não vê (espaço privado, 055-A1) ou que não
// existe mais; o aviso continua na lista. Gestor e admin leem tudo.
func mascarar(ctx context.Context, q *db.Queries, quem sessao.Identidade, linhas []db.Aviso) error {
	if quem.Papel.Alcanca(sessao.Gestor) {
		return nil
	}
	var refs []pgtype.UUID
	for _, l := range linhas {
		if deTarefa(l) && l.RefID.Valid {
			refs = append(refs, l.RefID)
		}
	}
	var visiveis []pgtype.UUID
	if len(refs) > 0 {
		var err error
		visiveis, err = q.TarefasVisiveis(ctx, db.TarefasVisiveisParams{TenantID: quem.TenantID, Ids: refs, UsuarioID: quem.UsuarioID})
		if err != nil {
			return fmt.Errorf("tarefas visíveis dos avisos: %w", err)
		}
	}
	for i, l := range linhas {
		if deTarefa(l) && l.Corpo != "" && !slices.Contains(visiveis, l.RefID) {
			linhas[i].Corpo = CorpoTarefaPrivada
		}
	}
	return nil
}

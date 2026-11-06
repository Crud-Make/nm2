package tarefa

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// semAcesso é o que a Atividade mostra no lugar da tarefa ou lista que a pessoa não vê (055-A1): nem nome nem id.
var semAcesso = json.RawMessage(`{"semAcesso":true}`)

// camposComRef são os campos do histórico cujo valor cita outra tarefa ou uma lista.
var camposComRef = map[string]bool{campoEsperaPor: true, campoBloqueia: true, campoRelacionadas: true,
	"tarefaPaiId": true, "listaId": true}

// mascararRefs troca, nas linhas de histórico da página, a tarefa ou lista que a pessoa não vê; os ids da página são
// conferidos numa query só.
func mascararRefs(ctx context.Context, b Banco, quem sessao.Identidade, ls []db.AtividadeDaTarefaRow) error {
	if podeVerPrivado(quem.Papel) {
		return nil
	}
	var ids []pgtype.UUID
	for _, l := range ls {
		if camposComRef[l.Campo.String] {
			ids = append(ids, idsDaRef(l.Antes, l.Depois)...)
		}
	}
	vistos, err := refsVisiveis(ctx, b, quem, ids)
	if err != nil {
		return err
	}
	for i := range ls {
		if camposComRef[ls[i].Campo.String] {
			ls[i].Antes, ls[i].Depois = mascarar(ls[i].Antes, vistos), mascarar(ls[i].Depois, vistos)
		}
	}
	return nil
}

// refsVisiveis diz quais das tarefas e listas a pessoa vê, numa query só; admin e gestor veem todo espaço do tenant.
func refsVisiveis(ctx context.Context, b Banco, quem sessao.Identidade, ids []pgtype.UUID) (map[pgtype.UUID]bool, error) {
	vistos := map[pgtype.UUID]bool{}
	if len(ids) == 0 {
		return vistos, nil
	}
	rs, err := db.New(b).AcessoDasRefs(ctx, db.AcessoDasRefsParams{UsuarioID: quem.UsuarioID, TenantID: quem.TenantID, Ids: ids})
	if err != nil {
		return nil, fmt.Errorf("acesso das referências: %w", err)
	}
	for _, r := range rs {
		vistos[r.ID] = vistos[r.ID] || visivel(quem, r.EspacoPrivado, r.Membro)
	}
	return vistos, nil
}

func idsDaRef(vs ...[]byte) []pgtype.UUID {
	var ids []pgtype.UUID
	for _, v := range vs {
		if id, ok := idDaRef(v); ok {
			ids = append(ids, id)
		}
	}
	return ids
}

// idDaRef lê o id do valor: o {id, descricao} das ligações ou o id cru da lista e da tarefa de cima.
func idDaRef(v []byte) (pgtype.UUID, bool) {
	var id pgtype.UUID
	var s string
	if json.Unmarshal(v, &s) != nil {
		var r refTarefa
		if json.Unmarshal(v, &r) != nil {
			return id, false
		}
		s = r.ID
	}
	return id, id.Scan(s) == nil
}

func mascarar(v []byte, vistos map[pgtype.UUID]bool) []byte {
	if id, ok := idDaRef(v); ok && !vistos[id] {
		return semAcesso
	}
	return v
}

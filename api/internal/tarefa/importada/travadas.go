package importada

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// esconderTravadas troca por semAcesso, como a mascararHistorico faz com a de espaço privado, a tarefa de cliente travado que a
// mudança ou o campo cita e quem pede não pode ver (spec 116, item 11).
func (l *leitor) esconderTravadas(ctx context.Context, hs []db.HistoricoRecenteRow) error {
	if len(l.travados) == 0 {
		return nil
	}
	var ids []pgtype.UUID
	for _, h := range hs {
		for _, s := range idGravado.FindAllString(h.Antes+" "+h.Depois, -1) {
			var id pgtype.UUID
			if id.Scan(s) == nil {
				ids = append(ids, id)
			}
		}
	}
	achadas, err := db.New(l.pool).TarefasDosClientes(ctx, db.TarefasDosClientesParams{TenantID: l.quem.TenantID, Ids: ids, Clientes: l.travados})
	if err != nil {
		return fmt.Errorf("tarefas de cliente travado: %w", err)
	}
	travadas := make(map[string]bool, len(achadas))
	for _, id := range achadas {
		travadas[id.String()] = true
	}
	for i := range hs {
		hs[i].Antes, hs[i].Depois = semTravadas(hs[i].Antes, travadas), semTravadas(hs[i].Depois, travadas)
	}
	return nil
}

// semTravadas troca cada tarefa travada do valor gravado: o id ou o {id, descricao} das ligações, sozinho ou na lista.
func semTravadas(bruto string, travadas map[string]bool) string {
	var v any
	if len(travadas) == 0 || json.Unmarshal([]byte(bruto), &v) != nil {
		return bruto
	}
	itens, ehLista := v.([]any)
	if !ehLista {
		itens = []any{v}
	}
	achou := false
	for i, item := range itens {
		id, _ := item.(string)
		if o, ok := item.(map[string]any); ok {
			id, _ = o["id"].(string)
		}
		if travadas[id] {
			itens[i], achou = map[string]any{"semAcesso": true}, true
		}
	}
	if !achou {
		return bruto
	}
	if !ehLista {
		v = itens[0]
	}
	novo, _ := json.Marshal(v) // veio de JSON
	return string(novo)
}

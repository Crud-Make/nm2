package tarefa

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// semAcesso é o que a Atividade mostra no lugar da tarefa ou lista que a pessoa não vê (055-A1): nem nome nem id.
var semAcesso = json.RawMessage(`{"semAcesso":true}`)

// camposComRef são os campos do histórico cujo valor cita outra tarefa ou uma lista.
var camposComRef = map[string]bool{campoEsperaPor: true, campoBloqueia: true, campoRelacionadas: true,
	"tarefaPaiId": true, "listaId": true}

// MascararRefs troca a tarefa ou lista invisível no histórico (também no campo de relação), numa query só: na página da
// Atividade e na leitura do Caco (tarefa/importada).
func MascararRefs(ctx context.Context, b Banco, quem sessao.Identidade, ls []db.AtividadeDaTarefaRow) error {
	if PodeVerPrivado(quem.Papel) {
		return nil
	}
	relacoes, err := camposDeRelacao(ctx, b, quem.TenantID, ls)
	if err != nil {
		return err
	}
	comRef := func(campo string) bool { return camposComRef[campo] || relacoes[campo] }
	var ids []pgtype.UUID
	for _, l := range ls {
		if comRef(l.Campo.String) {
			ids = append(ids, idsDaRef(l.Antes, l.Depois)...)
		}
	}
	vistos, err := refsVisiveis(ctx, b, quem, ids)
	if err != nil {
		return err
	}
	for i := range ls {
		if comRef(ls[i].Campo.String) {
			ls[i].Antes, ls[i].Depois = mascarar(ls[i].Antes, vistos), mascarar(ls[i].Depois, vistos)
		}
	}
	return nil
}

// camposDeRelacao diz quais linhas "campo:<id>" da página são de campo do tipo relação, numa query só.
func camposDeRelacao(ctx context.Context, b Banco, tenant pgtype.UUID, ls []db.AtividadeDaTarefaRow) (map[string]bool, error) {
	var ids []pgtype.UUID
	for _, l := range ls {
		var id pgtype.UUID
		if s, ok := strings.CutPrefix(l.Campo.String, PrefixoCampo); ok && id.Scan(s) == nil {
			ids = append(ids, id)
		}
	}
	relacoes := map[string]bool{}
	if len(ids) == 0 {
		return relacoes, nil
	}
	rs, err := db.New(b).CamposDeRelacao(ctx, db.CamposDeRelacaoParams{TenantID: tenant, Ids: ids})
	if err != nil {
		return nil, fmt.Errorf("campos de relação: %w", err)
	}
	for _, id := range rs {
		relacoes[PrefixoCampo+id.String()] = true
	}
	return relacoes, nil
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
		ids = append(ids, idsDoValor(v)...)
	}
	return ids
}

// idsDoValor lê os ids do valor: a lista de ids da relação ou o id de uma referência só.
func idsDoValor(v []byte) []pgtype.UUID {
	var lista []json.RawMessage
	if json.Unmarshal(v, &lista) != nil {
		lista = []json.RawMessage{v}
	}
	var ids []pgtype.UUID
	for _, item := range lista {
		if id, ok := idDaRef(item); ok {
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

// mascarar troca a referência invisível por semAcesso; na lista da relação, item a item.
func mascarar(v []byte, vistos map[pgtype.UUID]bool) []byte {
	var lista []json.RawMessage
	if json.Unmarshal(v, &lista) != nil {
		return mascararUm(v, vistos)
	}
	for i := range lista {
		lista[i] = mascararUm(lista[i], vistos)
	}
	j, err := json.Marshal(lista)
	if err != nil {
		return semAcesso
	}
	return j
}

func mascararUm(v []byte, vistos map[pgtype.UUID]bool) []byte {
	if id, ok := idDaRef(v); ok && !vistos[id] {
		return semAcesso
	}
	return v
}

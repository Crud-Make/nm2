package tarefa

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// valorConferido devolve o JSON a gravar (nil = limpar) ou o 422 com o campoId: o formato pelo tipo e, nos ids, o que o
// banco confere (pessoas da equipe, anexos da própria tarefa, tarefas visíveis da listaId).
func valorConferido(ctx context.Context, b Banco, d Donos, quem sessao.Identidade, tarefa pgtype.UUID, c CampoPersonalizado, bruto []byte) ([]byte, error) {
	if calculado(c) {
		return nil, regraCampo(c.ID, tituloCampoCalculado)
	}
	if ehNulo(bruto) {
		return nil, nil
	}
	conferir, ok := conferidores[c.Tipo]
	if !ok {
		return nil, regraCampo(c.ID, tituloValorCampo)
	}
	v, ok := conferir(c.Config, bruto)
	if !ok {
		return nil, regraCampo(c.ID, tituloValorCampo)
	}
	if v == nil {
		return nil, nil
	}
	if ids, eIDs := v.([]pgtype.UUID); eIDs {
		if ok, err := idsDoBanco(ctx, b, d, quem, tarefa, c, ids); err != nil || !ok {
			return nil, erroOu(err, regraCampo(c.ID, tituloValorCampo))
		}
	}
	j, err := json.Marshal(v)
	if err != nil {
		return nil, fmt.Errorf("valor do campo: %w", err)
	}
	return j, nil
}

// erroOu devolve o erro de banco se houver; senão, a recusa.
func erroOu(err, recusa error) error {
	if err != nil {
		return err
	}
	return recusa
}

// idsDoBanco: todo id dado tem que voltar da conferência do tipo.
func idsDoBanco(ctx context.Context, b Banco, d Donos, quem sessao.Identidade, tarefa pgtype.UUID, c CampoPersonalizado, ids []pgtype.UUID) (bool, error) {
	switch c.Tipo {
	case tipoCampoPessoas:
		nomes, err := d.Nomes(ctx, quem.TenantID, ids)
		if err != nil {
			return false, fmt.Errorf("pessoas do campo: %w", err)
		}
		return todosEm(ids, func(id pgtype.UUID) bool { _, ok := nomes[id]; return ok }), nil
	case tipoCampoArquivos:
		achados, err := db.New(b).AnexosDaTarefaEntre(ctx, db.AnexosDaTarefaEntreParams{TenantID: quem.TenantID, TarefaID: tarefa, Ids: ids})
		if err != nil {
			return false, fmt.Errorf("anexos do campo: %w", err)
		}
		return len(achados) == len(ids), nil
	}
	return relacaoValida(ctx, b, quem, c.Config.ListaID, ids)
}

// relacaoValida: cada tarefa existe no tenant, a pessoa a vê (espaço privado, 055-A1) e, com listaId, é dessa lista.
func relacaoValida(ctx context.Context, b Banco, quem sessao.Identidade, listaID *string, ids []pgtype.UUID) (bool, error) {
	ls, err := db.New(b).AcessoDasTarefas(ctx, db.AcessoDasTarefasParams{UsuarioID: quem.UsuarioID, TenantID: quem.TenantID, Ids: ids})
	if err != nil {
		return false, fmt.Errorf("tarefas da relação: %w", err)
	}
	if len(ls) != len(ids) {
		return false, nil
	}
	for _, l := range ls {
		if !visivel(quem, l.EspacoPrivado, l.Membro) || (listaID != nil && idOuVazio(l.ListaID) != *listaID) {
			return false, nil
		}
	}
	return true, nil
}

func todosEm(ids []pgtype.UUID, tem func(pgtype.UUID) bool) bool {
	for _, id := range ids {
		if !tem(id) {
			return false
		}
	}
	return true
}

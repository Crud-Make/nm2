package tarefa

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// CamposEmVigor devolve os campos da lista com a origem, na ordem; quem chama já conferiu a visibilidade da lista.
func CamposEmVigor(ctx context.Context, q *db.Queries, quem sessao.Identidade, listaID pgtype.UUID) ([]CampoEmVigor, error) {
	saida := []CampoEmVigor{}
	if !listaID.Valid {
		return saida, nil
	}
	linhas, err := q.CamposEmVigorDaLista(ctx, db.CamposEmVigorDaListaParams{TenantID: quem.TenantID, ListaID: listaID})
	if err != nil {
		return nil, fmt.Errorf("campos em vigor: %w", err)
	}
	for _, l := range linhas {
		c, err := CampoDe(db.Campo{
			ID: l.ID, Nome: l.Nome, Tipo: l.Tipo, Config: l.Config, Descricao: l.Descricao, Obrigatorio: l.Obrigatorio,
			EspacoID: l.EspacoID, PastaID: l.PastaID, ListaID: l.ListaID,
		})
		if err != nil {
			return nil, err
		}
		saida = append(saida, CampoEmVigor{CampoPersonalizado: c, Origem: l.Origem})
	}
	return saida, nil
}

// ListarCamposDaLista devolve os campos em vigor na lista que a pessoa vê (a de espaço privado sem acesso é 404).
func ListarCamposDaLista(ctx context.Context, b Banco, quem sessao.Identidade, listaID pgtype.UUID) ([]CampoEmVigor, error) {
	q := db.New(b)
	if _, err := ListaVisivel(ctx, q, quem, listaID); err != nil {
		return nil, err
	}
	cs, err := CamposEmVigor(ctx, q, quem, listaID)
	if err != nil {
		return nil, err
	}
	return cs, semDonoInvisivel(ctx, b, quem, cs)
}

// semDonoInvisivel tira o id do dono (espaço, pasta ou lista) que fica em espaço privado que a pessoa não vê.
func semDonoInvisivel(ctx context.Context, b Banco, quem sessao.Identidade, cs []CampoEmVigor) error {
	if PodeVerPrivado(quem.Papel) {
		return nil
	}
	var ids []pgtype.UUID
	for _, c := range cs {
		if c.Dono.ID != "" {
			ids = append(ids, mustUUID(c.Dono.ID))
		}
	}
	vistos, err := refsVisiveis(ctx, b, quem, ids)
	if err != nil {
		return err
	}
	for i := range cs {
		if cs[i].Dono.ID != "" && !vistos[mustUUID(cs[i].Dono.ID)] {
			cs[i].Dono.ID = ""
		}
	}
	return nil
}

func ListarCamposDaListaHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := NoDoCaminho(w, r)
		if !ok {
			return
		}
		quem, _ := sessao.Ler(r.Context())
		cs, err := ListarCamposDaLista(r.Context(), b, quem, id)
		if err != nil {
			FalharClickNM(w, r, "listar campos da lista", err)
			return
		}
		Responder(w, http.StatusOK, map[string]any{"itens": cs})
	}
}

// BuscarCampo carrega o campo do tenant (o de outro é 404); naLixeira diz se o da lixeira também vale.
func BuscarCampo(ctx context.Context, q *db.Queries, tenant, id pgtype.UUID, naLixeira bool) (db.Campo, error) {
	c, err := q.BuscarCampo(ctx, db.BuscarCampoParams{TenantID: tenant, ID: id})
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && c.ApagadoEm.Valid && !naLixeira) {
		return c, ErrNoNaoEncontrado
	}
	if err != nil {
		return c, fmt.Errorf("buscar campo: %w", err)
	}
	return c, nil
}

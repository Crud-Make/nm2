package tarefa

import (
	"context"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// origemAdicionado é a origem do campo acrescentado à lista ("Adicionar existente"), o único que sai da lista.
const origemAdicionado = "adicionado"

// emVigorNaLista confere a lista (404 sem acesso) e devolve o campo em vigor nela, se estiver.
func emVigorNaLista(ctx context.Context, q *db.Queries, quem sessao.Identidade, lista, campo pgtype.UUID) (*CampoEmVigor, error) {
	if _, err := listaVisivel(ctx, q, quem, lista); err != nil {
		return nil, err
	}
	cs, err := camposEmVigor(ctx, q, quem, lista)
	if err != nil {
		return nil, err
	}
	for i := range cs {
		if cs[i].ID == campo.String() {
			return &cs[i], nil
		}
	}
	return nil, nil
}

// AcrescentarCampoNaLista põe o campo (fora da lixeira) na lista; o que já vale nela volta como está.
func AcrescentarCampoNaLista(ctx context.Context, b Banco, quem sessao.Identidade, lista, campo pgtype.UUID) (CampoEmVigor, error) {
	q := db.New(b)
	if _, err := buscarCampo(ctx, q, quem.TenantID, campo, false); err != nil {
		return CampoEmVigor{}, err
	}
	c, err := emVigorNaLista(ctx, q, quem, lista, campo)
	if err != nil || c != nil {
		return emVigorOuVazio(c), err
	}
	_, err = q.AdicionarCampoNaLista(ctx, db.AdicionarCampoNaListaParams{TenantID: quem.TenantID, CampoID: campo, ListaID: lista})
	if err != nil {
		return CampoEmVigor{}, fmt.Errorf("acrescentar campo na lista: %w", err)
	}
	c, err = emVigorNaLista(ctx, q, quem, lista, campo)
	if err == nil && c == nil {
		err = ErrNoNaoEncontrado // apagado ao mesmo tempo
	}
	return emVigorOuVazio(c), err
}

func emVigorOuVazio(c *CampoEmVigor) CampoEmVigor {
	if c == nil {
		return CampoEmVigor{}
	}
	return *c
}

// TirarCampoDaLista tira o campo acrescentado; o herdado do espaço, da pasta ou da própria lista é 422. Os valores
// ficam guardados.
func TirarCampoDaLista(ctx context.Context, b Banco, quem sessao.Identidade, lista, campo pgtype.UUID) error {
	q := db.New(b)
	if _, err := buscarCampo(ctx, q, quem.TenantID, campo, true); err != nil {
		return err
	}
	c, err := emVigorNaLista(ctx, q, quem, lista, campo)
	if err != nil {
		return err
	}
	if c != nil && c.Origem != origemAdicionado {
		return regra422("O campo é herdado e não sai desta lista")
	}
	_, err = q.TirarCampoDaLista(ctx, db.TirarCampoDaListaParams{TenantID: quem.TenantID, CampoID: campo, ListaID: lista})
	if err != nil {
		return fmt.Errorf("tirar campo da lista: %w", err)
	}
	return nil
}

// listaECampoDoCaminho lê o {id} da lista e o {campoId}; inválido é 404, como o inexistente.
func listaECampoDoCaminho(w http.ResponseWriter, r *http.Request) (pgtype.UUID, pgtype.UUID, bool) {
	lista, ok := noDoCaminho(w, r)
	var campo pgtype.UUID
	if ok && campo.Scan(r.PathValue("campoId")) != nil {
		sessao.Problema(w, http.StatusNotFound, tituloNoNaoEncontrado)
		return lista, campo, false
	}
	return lista, campo, ok
}

func acrescentarCampoHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		lista, campo, ok := listaECampoDoCaminho(w, r)
		if !ok {
			return
		}
		quem, _ := sessao.Ler(r.Context())
		c, err := AcrescentarCampoNaLista(r.Context(), b, quem, lista, campo)
		if err != nil {
			falharClickNM(w, r, "acrescentar campo na lista", err)
			return
		}
		responder(w, http.StatusOK, c)
	}
}

func tirarCampoHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		lista, campo, ok := listaECampoDoCaminho(w, r)
		if !ok {
			return
		}
		quem, _ := sessao.Ler(r.Context())
		if err := TirarCampoDaLista(r.Context(), b, quem, lista, campo); err != nil {
			falharClickNM(w, r, "tirar campo da lista", err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

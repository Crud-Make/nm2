package tarefa

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// ErrCampoComValores vira o 409 com a contagem: o campo tem valores e o pedido não veio com confirmar=true.
type ErrCampoComValores struct{ Valores int64 }

func (e *ErrCampoComValores) Error() string { return "campo com valores" }

// buscarCampo carrega o campo do tenant (o de outro é 404); naLixeira diz se o da lixeira também vale.
func buscarCampo(ctx context.Context, q *db.Queries, tenant, id pgtype.UUID, naLixeira bool) (db.Campo, error) {
	c, err := q.BuscarCampo(ctx, db.BuscarCampoParams{TenantID: tenant, ID: id})
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && c.ApagadoEm.Valid && !naLixeira) {
		return c, ErrNoNaoEncontrado
	}
	if err != nil {
		return c, fmt.Errorf("buscar campo: %w", err)
	}
	return c, nil
}

// ApagarCampo põe o campo na lixeira guardando os valores; com valores e sem confirmar, ErrCampoComValores. O que já
// está na lixeira passa sem mudar.
func ApagarCampo(ctx context.Context, b Banco, quem sessao.Identidade, id pgtype.UUID, confirmar bool) error {
	q := db.New(b)
	c, err := buscarCampo(ctx, q, quem.TenantID, id, true)
	if err != nil || c.ApagadoEm.Valid {
		return err
	}
	n, err := q.ApagarCampo(ctx, db.ApagarCampoParams{TenantID: quem.TenantID, ID: id, Confirmar: confirmar})
	if err != nil {
		return fmt.Errorf("apagar campo: %w", err)
	}
	if n > 0 {
		return nil
	}
	valores, err := q.ContarValoresDoCampo(ctx, db.ContarValoresDoCampoParams{TenantID: quem.TenantID, CampoID: id})
	if err != nil {
		return fmt.Errorf("contar valores do campo: %w", err)
	}
	if valores > 0 {
		return &ErrCampoComValores{Valores: valores}
	}
	return nil
}

// RestaurarCampo tira o campo da lixeira, com os valores; o que não está na lixeira volta como está.
func RestaurarCampo(ctx context.Context, b Banco, quem sessao.Identidade, id pgtype.UUID) (CampoPersonalizado, error) {
	q := db.New(b)
	c, err := buscarCampo(ctx, q, quem.TenantID, id, true)
	if err != nil {
		return CampoPersonalizado{}, err
	}
	if c.ApagadoEm.Valid {
		c, err = q.RestaurarCampo(ctx, db.RestaurarCampoParams{TenantID: quem.TenantID, ID: id})
		if semLinha(err) {
			c, err = buscarCampo(ctx, q, quem.TenantID, id, true)
		}
		if err != nil {
			return CampoPersonalizado{}, erroDoNome(err, "restaurar campo")
		}
	}
	return campoDe(c)
}

func apagarCampoHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := noDoCaminho(w, r)
		if !ok {
			return
		}
		confirmar := r.URL.Query().Get("confirmar")
		if confirmar != "" && confirmar != "true" && confirmar != "false" {
			sessao.Problema(w, http.StatusBadRequest, "confirmar deve ser true ou false")
			return
		}
		quem, _ := sessao.Ler(r.Context())
		err := ApagarCampo(r.Context(), b, quem, id, confirmar == "true")
		if e, ok := errors.AsType[*ErrCampoComValores](err); ok {
			problemaValores(w, e.Valores)
			return
		}
		if err != nil {
			falharClickNM(w, r, "apagar campo", err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

// problemaValores é o 409 do apagar com a contagem de tarefas com valor.
func problemaValores(w http.ResponseWriter, valores int64) {
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(http.StatusConflict)
	_ = json.NewEncoder(w).Encode(map[string]any{ // cliente que já foi embora
		"type": "about:blank", "title": "O campo tem valores; confirme para apagar", "status": http.StatusConflict,
		"valores": valores,
	})
}

// O POST é idempotente pela semântica (restaurar de novo devolve o mesmo campo); a Idempotency-Key só tem o formato
// conferido, sem tabela.
func restaurarCampoHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if _, ok := chaveValidaOuRecusa(w, r); !ok {
			return
		}
		id, ok := noDoCaminho(w, r)
		if !ok {
			return
		}
		quem, _ := sessao.Ler(r.Context())
		c, err := RestaurarCampo(r.Context(), b, quem, id)
		if err != nil {
			falharClickNM(w, r, "restaurar campo", err)
			return
		}
		responder(w, http.StatusOK, c)
	}
}

package controladoria

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/controladoria/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Pastas de clientes da Controladoria (spec 092): agrupamento com nome livre.
const (
	corpoMaxGrupo            = 512
	nomeGrupoMax             = 80
	tituloGrupoNaoEncontrado = "Pasta não encontrada"
	tituloGrupoNomeVazio     = "Nome da pasta é obrigatório"
	tituloGrupoNomeLongo     = "Nome da pasta passa de 80 caracteres"
	tituloGrupoRepetido      = "Já existe uma pasta com esse nome"
)

var (
	// ErrGrupoNaoEncontrado vira 422 no cliente (pasta de outro escritório) e 404 na própria pasta.
	ErrGrupoNaoEncontrado = errors.New("pasta de clientes não encontrada")
	// ErrGrupoRepetido vira 409: nome já usado no escritório, sem diferença de maiúscula.
	ErrGrupoRepetido = errors.New("pasta de clientes repetida")
)

// GrupoCliente é uma pasta de clientes; Clientes só vem na lista.
type GrupoCliente struct {
	ID       string `json:"id"`
	Nome     string `json:"nome"`
	Clientes *int64 `json:"clientes,omitempty"`
}

// erroDeChave traduz a FK composta do cliente: pasta ou responsável de outro tenant.
func erroDeChave(err error) error {
	pg, ok := errors.AsType[*pgconn.PgError](err)
	switch {
	case !ok || pg.Code != "23503":
		return err
	case pg.ConstraintName == "clientes_grupo_fk":
		return ErrGrupoNaoEncontrado
	default:
		return ErrResponsavelForaDaEquipe
	}
}

// ListarGrupos devolve as pastas do tenant em ordem de nome, com a contagem de clientes.
func ListarGrupos(ctx context.Context, b Banco, tenantID pgtype.UUID) ([]GrupoCliente, error) {
	linhas, err := db.New(b).ListarGruposClientes(ctx, tenantID)
	if err != nil {
		return nil, fmt.Errorf("listar pastas de clientes: %w", err)
	}
	grupos := make([]GrupoCliente, 0, len(linhas))
	for _, l := range linhas {
		grupos = append(grupos, GrupoCliente{ID: l.ID.String(), Nome: l.Nome, Clientes: &l.Clientes})
	}
	return grupos, nil
}

// CriarGrupo grava a pasta; o índice único do nome decide a repetição (decisão 003).
func CriarGrupo(ctx context.Context, b Banco, tenantID pgtype.UUID, nome string) (GrupoCliente, error) {
	g, err := db.New(b).CriarGrupoCliente(ctx, db.CriarGrupoClienteParams{TenantID: tenantID, Nome: nome})
	if err = erroDeNome(err); err != nil {
		return GrupoCliente{}, err
	}
	zero := int64(0)
	return GrupoCliente{ID: g.ID.String(), Nome: g.Nome, Clientes: &zero}, nil
}

// RenomearGrupo troca o nome; sem linha é pasta de outro escritório ou inexistente.
func RenomearGrupo(ctx context.Context, b Banco, tenantID, id pgtype.UUID, nome string) (GrupoCliente, error) {
	g, err := db.New(b).RenomearGrupoCliente(ctx, db.RenomearGrupoClienteParams{TenantID: tenantID, ID: id, Nome: nome})
	if errors.Is(err, pgx.ErrNoRows) {
		return GrupoCliente{}, ErrGrupoNaoEncontrado
	}
	if err = erroDeNome(err); err != nil {
		return GrupoCliente{}, err
	}
	return GrupoCliente{ID: g.ID.String(), Nome: g.Nome}, nil
}

// ApagarGrupo apaga a pasta; os clientes dela ficam sem pasta (ON DELETE SET NULL).
func ApagarGrupo(ctx context.Context, b Banco, tenantID, id pgtype.UUID) error {
	n, err := db.New(b).ApagarGrupoCliente(ctx, db.ApagarGrupoClienteParams{TenantID: tenantID, ID: id})
	if err != nil {
		return fmt.Errorf("apagar pasta de clientes: %w", err)
	}
	if n == 0 {
		return ErrGrupoNaoEncontrado
	}
	return nil
}

func erroDeNome(err error) error {
	if pg, ok := errors.AsType[*pgconn.PgError](err); ok && pg.Code == "23505" {
		return ErrGrupoRepetido
	}
	if err != nil {
		return fmt.Errorf("gravar pasta de clientes: %w", err)
	}
	return nil
}

// nomeDoCorpo lê {nome}; false = já respondeu 400, 413 ou 422.
func nomeDoCorpo(w http.ResponseWriter, r *http.Request) (string, bool) {
	var c struct {
		Nome string `json:"nome"`
	}
	if err := lerCorpo(r, &c); err != nil {
		recusarCorpo(w, err, tituloDadosInvalidos)
		return "", false
	}
	nome := strings.TrimSpace(c.Nome)
	switch {
	case nome == "":
		sessao.Problema(w, http.StatusUnprocessableEntity, tituloGrupoNomeVazio)
	case utf8.RuneCountInString(nome) > nomeGrupoMax:
		sessao.Problema(w, http.StatusUnprocessableEntity, tituloGrupoNomeLongo)
	default:
		return nome, true
	}
	return "", false
}

// responderGrupo traduz os erros da pasta para o HTTP.
func responderGrupo(w http.ResponseWriter, r *http.Request, status int, corpo any, err error) {
	switch {
	case errors.Is(err, ErrGrupoNaoEncontrado):
		sessao.Problema(w, http.StatusNotFound, tituloGrupoNaoEncontrado)
	case errors.Is(err, ErrGrupoRepetido):
		sessao.Problema(w, http.StatusConflict, tituloGrupoRepetido)
	case err != nil:
		falhar(w, r, "pasta de clientes", err)
	case corpo == nil:
		w.WriteHeader(status)
	default:
		responder(w, status, corpo)
	}
}

func listarGruposHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		tenant, _ := sessao.TenantID(r.Context())
		grupos, err := ListarGrupos(r.Context(), b, tenant)
		responderGrupo(w, r, http.StatusOK, map[string]any{"itens": grupos}, err)
	}
}

func criarGrupoHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		nome, ok := nomeDoCorpo(w, r)
		if !ok {
			return
		}
		tenant, _ := sessao.TenantID(r.Context())
		g, err := CriarGrupo(r.Context(), b, tenant, nome)
		responderGrupo(w, r, http.StatusCreated, g, err)
	}
}

func renomearGrupoHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := idsDoCaminho(r, "id")
		if !ok {
			sessao.Problema(w, http.StatusNotFound, tituloGrupoNaoEncontrado)
			return
		}
		nome, ok := nomeDoCorpo(w, r)
		if !ok {
			return
		}
		tenant, _ := sessao.TenantID(r.Context())
		g, err := RenomearGrupo(r.Context(), b, tenant, ids[0], nome)
		responderGrupo(w, r, http.StatusOK, g, err)
	}
}

func apagarGrupoHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := idsDoCaminho(r, "id")
		if !ok {
			sessao.Problema(w, http.StatusNotFound, tituloGrupoNaoEncontrado)
			return
		}
		tenant, _ := sessao.TenantID(r.Context())
		responderGrupo(w, r, http.StatusNoContent, nil, ApagarGrupo(r.Context(), b, tenant, ids[0]))
	}
}

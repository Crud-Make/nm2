package meta

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// corpoPastaMetas é o corpo do POST e do PATCH da pasta de metas.
type corpoPastaMetas struct {
	Nome  *string `json:"nome"`
	Ordem *int32  `json:"ordem"`
}

func pastaMetasDe(p db.MetasPasta) PastaMetas {
	return PastaMetas{ID: p.ID.String(), Nome: p.Nome, Ordem: p.Ordem, CriadoEm: p.CriadoEm.Time}
}

// ListarPastasMetas devolve as pastas do escritório pela ordem (até 200).
func ListarPastasMetas(ctx context.Context, b tarefa.Banco, quem sessao.Identidade) ([]PastaMetas, error) {
	ps, err := db.New(b).ListarMetasPastas(ctx, db.ListarMetasPastasParams{TenantID: quem.TenantID, Limite: maxListaMetas})
	if err != nil {
		return nil, fmt.Errorf("listar pastas de metas: %w", err)
	}
	out := make([]PastaMetas, 0, len(ps))
	for _, p := range ps {
		out = append(out, pastaMetasDe(p))
	}
	return out, nil
}

// CriarPastaMetas cria a pasta no fim da ordem; a mesma chave devolve a já criada.
func CriarPastaMetas(ctx context.Context, b tarefa.Banco, quem sessao.Identidade, nome string, chave pgtype.UUID) (PastaMetas, error) {
	q := db.New(b)
	ordem, err := q.ProximaOrdemMetaPasta(ctx, quem.TenantID)
	if err != nil {
		return PastaMetas{}, fmt.Errorf("ordem da pasta de metas: %w", err)
	}
	p, err := q.CriarMetaPasta(ctx, db.CriarMetaPastaParams{TenantID: quem.TenantID, Nome: nome, Ordem: ordem, Chave: chave})
	if errors.Is(err, pgx.ErrNoRows) && chave.Valid {
		p, err = q.MetaPastaPorChave(ctx, db.MetaPastaPorChaveParams{TenantID: quem.TenantID, Chave: chave})
	}
	if err != nil {
		return PastaMetas{}, fmt.Errorf("criar pasta de metas: %w", err)
	}
	return pastaMetasDe(p), nil
}

// EditarPastaMetas muda o nome ou a ordem da pasta.
func EditarPastaMetas(ctx context.Context, b tarefa.Banco, quem sessao.Identidade, id pgtype.UUID, c corpoPastaMetas) (PastaMetas, error) {
	p, err := db.New(b).EditarMetaPasta(ctx, db.EditarMetaPastaParams{
		TenantID: quem.TenantID, ID: id, Nome: tarefa.TextoDe(c.Nome), Ordem: inteiroDe(c.Ordem),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return PastaMetas{}, ErrPastaMetaSumiu
	}
	if err != nil {
		return PastaMetas{}, fmt.Errorf("editar pasta de metas: %w", err)
	}
	return pastaMetasDe(p), nil
}

// ApagarPastaMetas apaga a pasta; as metas dela ficam sem pasta (FK ON DELETE SET NULL).
func ApagarPastaMetas(ctx context.Context, b tarefa.Banco, quem sessao.Identidade, id pgtype.UUID) error {
	n, err := db.New(b).ApagarMetaPasta(ctx, db.ApagarMetaPastaParams{TenantID: quem.TenantID, ID: id})
	if err != nil {
		return fmt.Errorf("apagar pasta de metas: %w", err)
	}
	if n == 0 {
		return ErrPastaMetaSumiu
	}
	return nil
}

func inteiroDe(v *int32) pgtype.Int4 {
	if v == nil {
		return pgtype.Int4{}
	}
	return pgtype.Int4{Int32: *v, Valid: true}
}

// lerCorpoPastaMetas lê e confere o corpo: no POST o nome é obrigatório e a ordem não vem.
func lerCorpoPastaMetas(w http.ResponseWriter, r *http.Request, criar bool) (corpoPastaMetas, bool) {
	var c corpoPastaMetas
	err := tarefa.LerCorpo(r, &c)
	if err != nil || (criar && (c.Nome == nil || c.Ordem != nil)) || (c.Nome == nil && c.Ordem == nil) {
		tarefa.RecusarCorpo(w, err)
		return c, false
	}
	if conferirTextoMeta(c.Nome, "nome", 1, 80) != nil || (c.Ordem != nil && *c.Ordem < 0) {
		sessao.Problema(w, http.StatusUnprocessableEntity, "Nome ou ordem da pasta inválidos")
		return c, false
	}
	return c, true
}

func listarPastasMetasHTTP(b tarefa.Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		quem, _ := sessao.Ler(r.Context())
		ps, err := ListarPastasMetas(r.Context(), b, quem)
		responderMeta(w, r, "listar pastas de metas", http.StatusOK, map[string]any{"itens": ps}, err)
	}
}

func criarPastaMetasHTTP(b tarefa.Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		chave, ok := tarefa.ChaveValidaOuRecusa(w, r)
		if !ok {
			return
		}
		c, ok := lerCorpoPastaMetas(w, r, true)
		if !ok {
			return
		}
		quem, _ := sessao.Ler(r.Context())
		p, err := CriarPastaMetas(r.Context(), b, quem, *c.Nome, chave)
		responderMeta(w, r, "criar pasta de metas", http.StatusCreated, p, err)
	}
}

func editarPastaMetasHTTP(b tarefa.Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := idMetaDoCaminho(w, r, tituloPastaSumiu)
		if !ok {
			return
		}
		quem, _ := sessao.Ler(r.Context())
		if err := pastaMetasExiste(r.Context(), b, quem, id); err != nil {
			falharMeta(w, r, "ver pasta de metas", err)
			return
		}
		c, ok := lerCorpoPastaMetas(w, r, false)
		if !ok {
			return
		}
		p, err := EditarPastaMetas(r.Context(), b, quem, id, c)
		responderMeta(w, r, "editar pasta de metas", http.StatusOK, p, err)
	}
}

func apagarPastaMetasHTTP(b tarefa.Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := idMetaDoCaminho(w, r, tituloPastaSumiu)
		if !ok {
			return
		}
		quem, _ := sessao.Ler(r.Context())
		responderMeta(w, r, "apagar pasta de metas", http.StatusNoContent, nil, ApagarPastaMetas(r.Context(), b, quem, id))
	}
}

// pastaMetasExiste é o 404 da pasta de outro tenant antes de ler o corpo.
func pastaMetasExiste(ctx context.Context, b tarefa.Banco, quem sessao.Identidade, id pgtype.UUID) error {
	_, err := db.New(b).BuscarMetaPasta(ctx, db.BuscarMetaPastaParams{TenantID: quem.TenantID, ID: id})
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrPastaMetaSumiu
	}
	if err != nil {
		return fmt.Errorf("buscar pasta de metas: %w", err)
	}
	return nil
}

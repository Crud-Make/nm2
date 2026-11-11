package processo

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/back/internal/aviso"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/processo/internal/db"
)

// Edicao muda só o que veio; Area e ParteContraria vazias apagam.
type Edicao struct {
	Area           *string
	ParteContraria *string
	Situacao       *string
	SegredoJustica *bool
}

// Editar grava a edição da equipe; suspenso ou arquivado deixa de estar parado e o aviso fecha junto (cenário 10).
func Editar(ctx context.Context, pool *pgxpool.Pool, tenantID, id pgtype.UUID, e Edicao) (Processo, error) {
	err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		_, err := db.New(tx).EditarProcesso(ctx, db.EditarProcessoParams{
			MudaArea: e.Area != nil, Area: textoOuNulo(valor(e.Area)),
			MudaParteContraria: e.ParteContraria != nil, ParteContraria: textoOuNulo(valor(e.ParteContraria)),
			Situacao:       pgtype.Text{String: valor(e.Situacao), Valid: e.Situacao != nil},
			SegredoJustica: pgtype.Bool{Bool: e.SegredoJustica != nil && *e.SegredoJustica, Valid: e.SegredoJustica != nil},
			TenantID:       tenantID, ID: id,
		})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNaoEncontrada
		}
		if err != nil {
			return fmt.Errorf("editar processo: %w", err)
		}
		if e.Situacao != nil && *e.Situacao != Ativo {
			return aviso.Resolver(ctx, tx, tenantID, aviso.ProcessoParado, id)
		}
		return nil
	})
	if err != nil {
		return Processo{}, err
	}
	return VerProcesso(ctx, pool, tenantID, id)
}

func valor[T any](p *T) T {
	var zero T
	if p == nil {
		return zero
	}
	return *p
}

func (e Edicao) valida() bool {
	return (e.Situacao == nil || situacaoValida(*e.Situacao)) &&
		utf8.RuneCountInString(valor(e.Area)) <= 80 && utf8.RuneCountInString(valor(e.ParteContraria)) <= 200
}

func editarHTTP(pool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := processoDaRota(w, r, pool)
		if !ok {
			return
		}
		var e struct {
			Area           *string `json:"area"`
			ParteContraria *string `json:"parteContraria"`
			Situacao       *string `json:"situacao"`
			SegredoJustica *bool   `json:"segredoJustica"`
		}
		if err := lerCorpo(r, &e); err != nil {
			recusarCorpo(w, err, tituloDadosInvalido)
			return
		}
		edicao := Edicao(e)
		if !edicao.valida() {
			sessao.Problema(w, http.StatusBadRequest, tituloDadosInvalido)
			return
		}
		tenant, _ := sessao.TenantID(r.Context())
		p, err := Editar(r.Context(), pool, tenant, id, edicao)
		if errors.Is(err, ErrNaoEncontrada) {
			sessao.Problema(w, http.StatusNotFound, "Processo não encontrado")
			return
		}
		if err != nil {
			falhar(w, r, "editar processo", err)
			return
		}
		responder(w, p.paraJSON())
	}
}

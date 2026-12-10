package funil

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/funil/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// ErrEtapaNaoEncontrada vira 404.
var ErrEtapaNaoEncontrada = errors.New("etapa não encontrada")

var padraoCor = regexp.MustCompile(`^#[0-9a-f]{6}$`)

// DadosEtapa é o corpo do POST e do PATCH; campo nil não muda.
type DadosEtapa struct {
	Nome *string `json:"nome"`
	Cor  *string `json:"cor"`
}

func (d DadosEtapa) params() (nome, cor pgtype.Text, err error) {
	if d.Nome != nil {
		n := strings.TrimSpace(*d.Nome)
		if n == "" || utf8.RuneCountInString(n) > 40 || strings.ContainsRune(n, 0) {
			return nome, cor, ErrAjusteInvalido
		}
		nome = pgtype.Text{String: n, Valid: true}
	}
	if d.Cor != nil {
		if !padraoCor.MatchString(*d.Cor) {
			return nome, cor, ErrAjusteInvalido
		}
		cor = pgtype.Text{String: *d.Cor, Valid: true}
	}
	return nome, cor, nil
}

// CriarEtapa põe a etapa nova no fim, antes de fechamento.
func CriarEtapa(ctx context.Context, b Transacional, tenant pgtype.UUID, d DadosEtapa) (Etapa, error) {
	nome, cor, err := d.params()
	if err != nil || !nome.Valid {
		return Etapa{}, ErrAjusteInvalido
	}
	var out Etapa
	err = eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		q := db.New(tx)
		if err := q.SemearEtapas(ctx, tenant); err != nil {
			return fmt.Errorf("semear etapas: %w", err)
		}
		if total, err := q.ContarEtapas(ctx, tenant); err != nil || total >= maxEtapas {
			return errors.Join(ErrAjusteInvalido, err)
		}
		pos, err := q.PosicaoNovaEtapa(ctx, tenant)
		if err != nil {
			return fmt.Errorf("posição da etapa: %w", err)
		}
		if err := q.EmpurrarEtapas(ctx, db.EmpurrarEtapasParams{TenantID: tenant, Desde: pos}); err != nil {
			return fmt.Errorf("empurrar etapas: %w", err)
		}
		l, err := q.CriarEtapa(ctx, db.CriarEtapaParams{TenantID: tenant, Rotulo: nome.String, Ordem: pos, Cor: cor})
		if err != nil {
			return fmt.Errorf("criar etapa: %w", err)
		}
		out = etapaDe(db.ListarEtapasRow(l))
		return nil
	})
	return out, err
}

// EditarEtapa muda nome e cor.
func EditarEtapa(ctx context.Context, b Banco, tenant, id pgtype.UUID, d DadosEtapa) (Etapa, error) {
	nome, cor, err := d.params()
	if err != nil {
		return Etapa{}, err
	}
	l, err := db.New(b).EditarEtapa(ctx, db.EditarEtapaParams{Rotulo: nome, Cor: cor, TenantID: tenant, ID: id})
	if errors.Is(err, pgx.ErrNoRows) {
		return Etapa{}, ErrEtapaNaoEncontrada
	}
	if err != nil {
		return Etapa{}, fmt.Errorf("editar etapa: %w", err)
	}
	return etapaDe(db.ListarEtapasRow(l)), nil
}

func criarEtapaHTTP(b Transacional) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var d DadosEtapa
		if err := lerCorpo(r, &d); err != nil {
			recusarCorpo(w, err)
			return
		}
		tenant, _ := sessao.TenantID(r.Context())
		e, err := CriarEtapa(r.Context(), b, tenant, d)
		responderEtapa(w, r, http.StatusCreated, e, err)
	}
}

func editarEtapaHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var id pgtype.UUID
		if id.Scan(r.PathValue("id")) != nil {
			sessao.Problema(w, http.StatusNotFound, "Etapa não encontrada")
			return
		}
		var d DadosEtapa
		if err := lerCorpo(r, &d); err != nil {
			recusarCorpo(w, err)
			return
		}
		tenant, _ := sessao.TenantID(r.Context())
		e, err := EditarEtapa(r.Context(), b, tenant, id, d)
		responderEtapa(w, r, http.StatusOK, e, err)
	}
}

func responderEtapa(w http.ResponseWriter, r *http.Request, status int, corpo any, err error) {
	switch {
	case err == nil && corpo == nil:
		w.WriteHeader(status)
	case err == nil:
		responder(w, status, corpo)
	case errors.Is(err, ErrEtapaNaoEncontrada):
		sessao.Problema(w, http.StatusNotFound, "Etapa não encontrada")
	case errors.Is(err, ErrEtapaComContatos):
		sessao.Problema(w, http.StatusConflict, "A etapa tem contatos: diga para qual etapa movê-los")
	case errors.Is(err, ErrAjusteInvalido):
		sessao.Problema(w, http.StatusUnprocessableEntity, "Etapa inválida")
	default:
		falhar(w, r, "etapa", err)
	}
}

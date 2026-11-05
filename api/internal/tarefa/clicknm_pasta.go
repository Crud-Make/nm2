package tarefa

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// corpoPasta é o corpo do POST e do PATCH de pasta.
type corpoPasta struct {
	Nome    *string  `json:"nome"`
	Cor     *string  `json:"cor"`
	Posicao *Posicao `json:"posicao"`
	// Chave é a Idempotency-Key do POST (nula = sem repetição protegida).
	Chave pgtype.UUID `json:"-"`
}

// CriarPasta cria a pasta no fim do espaço; ela herda os status dele. A mesma chave devolve a já criada sem avisar de
// novo.
func CriarPasta(ctx context.Context, b Transacional, quem sessao.Identidade, espaco pgtype.UUID, c corpoPasta) (PastaClickNM, error) {
	var id pgtype.UUID
	err := eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		q := db.New(tx)
		if _, err := espacoVisivel(ctx, q, quem, espaco); err != nil {
			return err
		}
		ordem, err := ordemNoFimPasta(ctx, q, quem.TenantID, espaco)
		if err != nil {
			return err
		}
		id, err = q.CriarPasta(ctx, db.CriarPastaParams{
			TenantID: quem.TenantID, EspacoID: espaco, Nome: *c.Nome, Cor: textoDe(c.Cor), Ordem: ordem, Chave: c.Chave,
		})
		if errors.Is(err, pgx.ErrNoRows) && c.Chave.Valid {
			var p db.PastaPorChaveRow
			p, err = q.PastaPorChave(ctx, db.PastaPorChaveParams{TenantID: quem.TenantID, Chave: c.Chave})
			id, espaco = p.ID, p.EspacoID
			return err
		}
		if err != nil {
			return fmt.Errorf("criar pasta: %w", err)
		}
		return avisarClickNM(ctx, q, quem.TenantID, espaco, pgtype.UUID{})
	})
	if err != nil {
		return PastaClickNM{}, err
	}
	return pastaUnica(ctx, db.New(b), quem, espaco, id)
}

// EditarPasta muda nome, cor e a posição dentro do espaço.
func EditarPasta(ctx context.Context, b Transacional, quem sessao.Identidade, id pgtype.UUID, c corpoPasta) (PastaClickNM, error) {
	var espaco pgtype.UUID
	err := eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		q := db.New(tx)
		p, err := pastaVisivel(ctx, q, quem, id)
		if err != nil {
			return err
		}
		espaco = p.EspacoID
		e := db.EditarPastaParams{TenantID: quem.TenantID, ID: id, Nome: textoDe(c.Nome), Cor: textoDe(c.Cor)}
		if c.Posicao != nil {
			ordem, err := ordemPasta(ctx, q, quem.TenantID, espaco, id, *c.Posicao)
			if err != nil {
				return err
			}
			e.Ordem = pgtype.Text{String: ordem, Valid: true}
		}
		if _, err := q.EditarPasta(ctx, e); err != nil {
			return fmt.Errorf("editar pasta: %w", err)
		}
		return avisarClickNM(ctx, q, quem.TenantID, espaco, pgtype.UUID{})
	})
	if err != nil {
		return PastaClickNM{}, err
	}
	return pastaUnica(ctx, db.New(b), quem, espaco, id)
}

func pastaUnica(ctx context.Context, q *db.Queries, quem sessao.Identidade, espaco, id pgtype.UUID) (PastaClickNM, error) {
	e, err := espacoUnico(ctx, q, quem, espaco)
	if err != nil {
		return PastaClickNM{}, err
	}
	for _, p := range e.Pastas {
		if p.ID == id.String() {
			return p, nil
		}
	}
	return PastaClickNM{}, ErrNoNaoEncontrado
}

func lerCorpoPasta(w http.ResponseWriter, r *http.Request, criar bool) (corpoPasta, bool) {
	var c corpoPasta
	err := lerCorpo(r, &c)
	if err != nil || (criar && (c.Nome == nil || c.Posicao != nil)) || (!criar && c.Nome == nil && c.Cor == nil && c.Posicao == nil) {
		recusarCorpo(w, err)
		return c, false
	}
	if t := conferirNomeCor(c.Nome, c.Cor); t != "" {
		sessao.Problema(w, http.StatusUnprocessableEntity, t)
		return c, false
	}
	return c, true
}

func criarPastaHTTP(b Transacional) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		espaco, ok := noDoCaminho(w, r)
		if !ok {
			return
		}
		chave, ok := chaveValidaOuRecusa(w, r)
		if !ok {
			return
		}
		c, ok := lerCorpoPasta(w, r, true)
		if !ok {
			return
		}
		c.Chave = chave
		quem, _ := sessao.Ler(r.Context())
		p, err := CriarPasta(r.Context(), b, quem, espaco, c)
		if err != nil {
			falharClickNM(w, r, "criar pasta", err)
			return
		}
		responder(w, http.StatusCreated, p)
	}
}

func editarPastaHTTP(b Transacional) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := noDoCaminho(w, r)
		if !ok {
			return
		}
		c, ok := lerCorpoPasta(w, r, false)
		if !ok {
			return
		}
		quem, _ := sessao.Ler(r.Context())
		p, err := EditarPasta(r.Context(), b, quem, id, c)
		if err != nil {
			falharClickNM(w, r, "editar pasta", err)
			return
		}
		responder(w, http.StatusOK, p)
	}
}

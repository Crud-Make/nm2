package tarefa

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

// corpoPasta é o corpo do POST e do PATCH de pasta.
type corpoPasta struct {
	Nome    *string  `json:"nome"`
	Cor     *string  `json:"cor"`
	Posicao *Posicao `json:"posicao"`
	// ModeloEstruturaID aplica o template de estrutura (spec 055-A2); só no POST.
	ModeloEstruturaID *string `json:"modeloEstruturaId"`
	// Chave é a Idempotency-Key do POST (nula = sem repetição protegida).
	Chave pgtype.UUID `json:"-"`
}

// CriarPasta cria a pasta no fim do espaço; ela herda os status dele. A mesma chave devolve a já criada sem avisar de
// novo.
func CriarPasta(ctx context.Context, b Transacional, quem sessao.Identidade, espaco pgtype.UUID, c corpoPasta) (PastaClickNM, error) {
	if c.ModeloEstruturaID != nil {
		_, id, err := criarDoModelo(ctx, b, quem, novoDoModelo{tipo: noPasta, espaco: espaco, modelo: *c.ModeloEstruturaID,
			nome: *c.Nome, cor: c.Cor, chave: c.Chave})
		if err != nil {
			return PastaClickNM{}, err
		}
		return pastaUnica(ctx, db.New(b), quem, espaco, id)
	}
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
	if err != nil || (criar && (c.Nome == nil || c.Posicao != nil)) || (!criar && c.ModeloEstruturaID != nil) ||
		(!criar && c.Nome == nil && c.Cor == nil && c.Posicao == nil) {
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
		espaco, ok := noVisivel(w, r, b, noEspaco)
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

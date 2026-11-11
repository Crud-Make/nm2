package tarefa

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

const tituloPastaOutroEspaco = "A pasta precisa ser do mesmo espaço"

// corpoLista é o corpo do POST e do PATCH de lista; PastaID cru distingue ausente de null (tira da pasta).
type corpoLista struct {
	EspacoID *string         `json:"espacoId"`
	PastaID  json.RawMessage `json:"pastaId"`
	Nome     *string         `json:"nome"`
	Cor      *string         `json:"cor"`
	Posicao  *Posicao        `json:"posicao"`
	// ModeloEstruturaID aplica o template de estrutura (spec 055-A2); só no POST.
	ModeloEstruturaID *string `json:"modeloEstruturaId"`
	// Chave é a Idempotency-Key do POST (nula = sem repetição protegida).
	Chave pgtype.UUID `json:"-"`
}

// pasta lê o pastaId: veio (mudar), o id (inválido = raiz do espaço, no null) e se o formato é bom.
func (c corpoLista) pasta() (bool, pgtype.UUID, bool) {
	var id pgtype.UUID
	if c.PastaID == nil {
		return false, id, true
	}
	var s *string
	if json.Unmarshal(c.PastaID, &s) != nil || (s != nil && id.Scan(*s) != nil) {
		return true, id, false
	}
	return true, id, true
}

// pastaDoEspaco confere que a pasta é do espaço: de outro espaço é 422, invisível é 404.
func pastaDoEspaco(ctx context.Context, q *db.Queries, quem sessao.Identidade, espaco, pasta pgtype.UUID) error {
	if !pasta.Valid {
		return nil
	}
	p, err := pastaVisivel(ctx, q, quem, pasta)
	if err != nil {
		return err
	}
	if p.EspacoID != espaco {
		return regra422(tituloPastaOutroEspaco)
	}
	return nil
}

// CriarLista cria a lista no fim do espaço ou da pasta; ela herda os status. A mesma chave devolve a já criada sem
// avisar de novo.
func CriarLista(ctx context.Context, b Transacional, quem sessao.Identidade, espaco, pasta pgtype.UUID, c corpoLista) (ListaClickNM, error) {
	if c.ModeloEstruturaID != nil {
		_, id, err := criarDoModelo(ctx, b, quem, novoDoModelo{tipo: noLista, espaco: espaco, pasta: pasta,
			modelo: *c.ModeloEstruturaID, nome: *c.Nome, cor: c.Cor, chave: c.Chave})
		if err != nil {
			return ListaClickNM{}, err
		}
		return listaUnica(ctx, db.New(b), quem, espaco, id)
	}
	var id pgtype.UUID
	err := eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		q := db.New(tx)
		if _, err := espacoVisivel(ctx, q, quem, espaco); err != nil {
			return err
		}
		if err := pastaDoEspaco(ctx, q, quem, espaco, pasta); err != nil {
			return err
		}
		ordem, err := ordemNoFimLista(ctx, q, quem.TenantID, espaco, pasta)
		if err != nil {
			return err
		}
		id, err = q.CriarLista(ctx, db.CriarListaParams{
			TenantID: quem.TenantID, EspacoID: espaco, PastaID: pasta, Nome: *c.Nome, Cor: textoDe(c.Cor), Ordem: ordem,
			Chave: c.Chave,
		})
		if errors.Is(err, pgx.ErrNoRows) && c.Chave.Valid {
			var l db.ListaPorChaveRow
			l, err = q.ListaPorChave(ctx, db.ListaPorChaveParams{TenantID: quem.TenantID, Chave: c.Chave})
			id, espaco = l.ID, l.EspacoID
			return err
		}
		if err != nil {
			return fmt.Errorf("criar lista: %w", err)
		}
		return avisarClickNM(ctx, q, quem.TenantID, espaco, id)
	})
	if err != nil {
		return ListaClickNM{}, err
	}
	return listaUnica(ctx, db.New(b), quem, espaco, id)
}

func listaUnica(ctx context.Context, q *db.Queries, quem sessao.Identidade, espaco, id pgtype.UUID) (ListaClickNM, error) {
	e, err := espacoUnico(ctx, q, quem, espaco)
	if err != nil {
		return ListaClickNM{}, err
	}
	return acharLista(e, id.String())
}

func criarListaHTTP(b Transacional) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		chave, ok := chaveValidaOuRecusa(w, r)
		if !ok {
			return
		}
		var c corpoLista
		var espaco pgtype.UUID
		err := lerCorpo(r, &c)
		mudar, pasta, okPasta := c.pasta()
		if err != nil || c.EspacoID == nil || espaco.Scan(*c.EspacoID) != nil || c.Nome == nil || c.Posicao != nil ||
			!okPasta || (mudar && !pasta.Valid) {
			recusarCorpo(w, err)
			return
		}
		if t := conferirNomeCor(c.Nome, c.Cor); t != "" {
			sessao.Problema(w, http.StatusUnprocessableEntity, t)
			return
		}
		c.Chave = chave
		quem, _ := sessao.Ler(r.Context())
		l, err := CriarLista(r.Context(), b, quem, espaco, pasta, c)
		if err != nil {
			falharClickNM(w, r, "criar lista", err)
			return
		}
		responder(w, http.StatusCreated, l)
	}
}

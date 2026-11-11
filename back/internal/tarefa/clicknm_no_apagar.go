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

// Títulos do 422 e do 409 do apagar.
const (
	tituloEspacoPadraoApagar = "O espaço padrão não pode ser apagado"
	tituloEntradaApagar      = "A lista Entrada não pode ser apagada"
	tituloPastaComEntrada    = "A pasta tem a lista Entrada; mova-a antes de apagar a pasta"
	tituloNoComConteudo      = "O item tem conteúdo; confirme para apagar tudo junto"
)

// ErrNoComConteudo é o 409 do apagar sem confirmar: as contagens do que está dentro.
type ErrNoComConteudo struct {
	Pastas, Listas, Tarefas int64
}

func (e *ErrNoComConteudo) Error() string { return tituloNoComConteudo }

// ApagarNo põe o nó na lixeira (spec 055-A2, item 8): o vazio direto, o com conteúdo só com confirmar, em cascata e
// com o mesmo apagado_em (o Restaurar devolve junto). O espaço padrão e a lista Entrada não apagam (422); o que já
// está na lixeira volta sem erro.
func ApagarNo(ctx context.Context, b Transacional, quem sessao.Identidade, tipo string, id pgtype.UUID, confirmar bool) error {
	return eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		q := db.New(tx)
		n, err := carregarNoA2(ctx, q, quem, tipo, id, true)
		if err != nil || n.apagadoEm.Valid {
			return err
		}
		switch {
		case n.padrao:
			return regra422(tituloEspacoPadraoApagar)
		case n.entrada:
			return regra422(tituloEntradaApagar)
		}
		if n.tipo == noPasta {
			tem, err := q.PastaTemEntrada(ctx, db.PastaTemEntradaParams{TenantID: quem.TenantID, PastaID: n.id})
			if err != nil {
				return fmt.Errorf("pasta tem entrada: %w", err)
			}
			if tem {
				return regra422(tituloPastaComEntrada)
			}
		}
		apagou, err := gravarApagado(ctx, q, quem.TenantID, n, confirmar)
		if err != nil {
			return err
		}
		if !apagou {
			return conteudoDoNo(ctx, q, quem.TenantID, n)
		}
		return avisarClickNM(ctx, q, quem.TenantID, n.espacoID, pgtype.UUID{})
	})
}

// gravarApagado chama o apagar do tipo; sem linha (já filtrados a lixeira e o padrão) é conteúdo sem confirmar.
func gravarApagado(ctx context.Context, q *db.Queries, tenant pgtype.UUID, n noA2, confirmar bool) (bool, error) {
	var err error
	switch n.tipo {
	case noEspaco:
		_, err = q.ApagarEspaco(ctx, db.ApagarEspacoParams{TenantID: tenant, ID: n.id, Confirmar: confirmar})
	case noPasta:
		_, err = q.ApagarPasta(ctx, db.ApagarPastaParams{TenantID: tenant, ID: n.id, Confirmar: confirmar})
	default:
		_, err = q.ApagarLista(ctx, db.ApagarListaParams{TenantID: tenant, ID: n.id, Confirmar: confirmar})
	}
	if semLinha(err) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("apagar %s: %w", n.tipo, err)
	}
	return true, nil
}

// conteudoDoNo monta o 409 com o que está dentro.
func conteudoDoNo(ctx context.Context, q *db.Queries, tenant pgtype.UUID, n noA2) error {
	p := db.ContarConteudoDoNoParams{TenantID: tenant}
	switch n.tipo {
	case noEspaco:
		p.EspacoID = n.id
	case noPasta:
		p.PastaID = n.id
	default:
		p.ListaID = n.id
	}
	c, err := q.ContarConteudoDoNo(ctx, p)
	if err != nil {
		return fmt.Errorf("contar conteúdo: %w", err)
	}
	return &ErrNoComConteudo{Pastas: c.Pastas, Listas: c.Listas, Tarefas: c.Tarefas}
}

func apagarNoHTTP(b Transacional) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		tipo, id, ok := donoDoCaminho(w, r)
		if !ok {
			return
		}
		quem, _ := sessao.Ler(r.Context())
		err := ApagarNo(r.Context(), b, quem, tipo, id, r.URL.Query().Get("confirmar") == "true")
		if e, ok := errors.AsType[*ErrNoComConteudo](err); ok {
			w.Header().Set("Content-Type", "application/problem+json")
			w.WriteHeader(http.StatusConflict)
			corpo := map[string]any{"type": "about:blank", "title": e.Error(), "status": http.StatusConflict,
				"pastas": e.Pastas, "listas": e.Listas, "tarefas": e.Tarefas}
			_ = json.NewEncoder(w).Encode(corpo) // cliente que já foi embora
			return
		}
		if err != nil {
			falharClickNM(w, r, "apagar nó", err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

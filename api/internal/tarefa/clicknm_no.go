package tarefa

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// Helpers compartilhados do ClickNM (hierarquia e status): carregar o nó com a regra do espaço privado, o aviso de
// tempo real e o mapa de erro para HTTP.

// ErrNoNaoEncontrado vira 404: o nó não existe, é de outro tenant ou é de espaço privado de que a pessoa não é membro.
var ErrNoNaoEncontrado = errors.New("item do ClickNM não encontrado")

const tituloNoNaoEncontrado = "Item não encontrado"

// ErrRegraClickNM é a recusa de regra com o status (422 ou 409) e o título do problema.
type ErrRegraClickNM struct {
	Status int
	Titulo string
}

func (e *ErrRegraClickNM) Error() string { return e.Titulo }

func regra422(titulo string) error {
	return &ErrRegraClickNM{Status: http.StatusUnprocessableEntity, Titulo: titulo}
}

// podeVerPrivado: admin e gestor veem todos os espaços; os outros só os públicos e os de que são membros.
func podeVerPrivado(p sessao.Papel) bool { return p == sessao.Gestor || p == sessao.Admin }

func visivel(quem sessao.Identidade, privado, membro bool) bool {
	return !privado || membro || podeVerPrivado(quem.Papel)
}

// espacoVisivel carrega o espaço ou ErrNoNaoEncontrado (privado sem acesso também, para não revelar que existe).
func espacoVisivel(ctx context.Context, q *db.Queries, quem sessao.Identidade, id pgtype.UUID) (db.BuscarEspacoRow, error) {
	e, err := q.BuscarEspaco(ctx, db.BuscarEspacoParams{UsuarioID: quem.UsuarioID, TenantID: quem.TenantID, ID: id})
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && !visivel(quem, e.Privado, e.Membro)) {
		return e, ErrNoNaoEncontrado
	}
	if err != nil {
		return e, fmt.Errorf("buscar espaço: %w", err)
	}
	return e, nil
}

// pastaVisivel carrega a pasta com a regra do espaço dono.
func pastaVisivel(ctx context.Context, q *db.Queries, quem sessao.Identidade, id pgtype.UUID) (db.BuscarPastaRow, error) {
	p, err := q.BuscarPasta(ctx, db.BuscarPastaParams{UsuarioID: quem.UsuarioID, TenantID: quem.TenantID, ID: id})
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && !visivel(quem, p.EspacoPrivado, p.Membro)) {
		return p, ErrNoNaoEncontrado
	}
	if err != nil {
		return p, fmt.Errorf("buscar pasta: %w", err)
	}
	return p, nil
}

// listaVisivel carrega a lista com a regra do espaço dono.
func listaVisivel(ctx context.Context, q *db.Queries, quem sessao.Identidade, id pgtype.UUID) (db.BuscarListaRow, error) {
	l, err := q.BuscarLista(ctx, db.BuscarListaParams{UsuarioID: quem.UsuarioID, TenantID: quem.TenantID, ID: id})
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && !visivel(quem, l.EspacoPrivado, l.Membro)) {
		return l, ErrNoNaoEncontrado
	}
	if err != nil {
		return l, fmt.Errorf("buscar lista: %w", err)
	}
	return l, nil
}

// avisarClickNM manda o clicknm.mudou.v1 na transação de quem escreveu: sai no commit, junto com a mudança.
func avisarClickNM(ctx context.Context, q *db.Queries, tenant, espacoID, listaID pgtype.UUID) error {
	err := q.AvisarClickNM(ctx, db.AvisarClickNMParams{TenantID: tenant, EspacoID: espacoID, ListaID: listaID})
	if err != nil {
		return fmt.Errorf("avisar clicknm: %w", err)
	}
	return nil
}

// noDoCaminho lê o {id}; inválido é 404, como o inexistente.
func noDoCaminho(w http.ResponseWriter, r *http.Request) (pgtype.UUID, bool) {
	var id pgtype.UUID
	if id.Scan(r.PathValue("id")) != nil {
		sessao.Problema(w, http.StatusNotFound, tituloNoNaoEncontrado)
		return id, false
	}
	return id, true
}

// falharClickNM responde ao erro do caso de uso: regra com o status dela, 404 do nó, 422 de referência de outro
// tenant (FK composta) e 500 sem detalhe no resto.
func falharClickNM(w http.ResponseWriter, r *http.Request, onde string, err error) {
	if e, ok := errors.AsType[*ErrRegraClickNM](err); ok {
		sessao.Problema(w, e.Status, e.Titulo)
		return
	}
	if errors.Is(err, ErrNoNaoEncontrado) {
		sessao.Problema(w, http.StatusNotFound, tituloNoNaoEncontrado)
		return
	}
	if pe, ok := errors.AsType[*pgconn.PgError](err); ok && pe.Code == "23503" {
		sessao.Problema(w, http.StatusUnprocessableEntity, "Referência inválida")
		return
	}
	slog.ErrorContext(r.Context(), "clicknm: "+onde, "erro", err)
	sessao.Problema(w, http.StatusInternalServerError, "erro interno")
}

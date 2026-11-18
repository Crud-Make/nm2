package conversa

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/conversa/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// MudancaResposta traz só os campos pedidos; nil = fica como está.
type MudancaResposta struct {
	Titulo, Texto, Atalho *string
}

// EditarRespostaRapida troca os campos pedidos (regras 9, 10, 11, 12 e 14). Sem campo ou tudo igual é
// ErrRespostaSemMudanca.
func EditarRespostaRapida(ctx context.Context, b Banco, quem sessao.Identidade, id pgtype.UUID, m MudancaResposta) (RespostaRapida, error) {
	q := db.New(b)
	atual, err := respostaQueMexe(ctx, q, quem, id)
	if err != nil {
		return RespostaRapida{}, err
	}
	nova, mudou := atual, false
	for _, c := range []struct {
		pedido  *string
		destino *string
		maximo  int
	}{{m.Titulo, &nova.Titulo, tituloRespostaMax}, {m.Texto, &nova.Texto, textoRespostaMax}, {m.Atalho, &nova.Atalho, atalhoRespostaMax}} {
		if c.pedido == nil {
			continue
		}
		v := *c.pedido
		if !campoValido(&v, c.maximo) {
			return RespostaRapida{}, ErrRespostaInvalida
		}
		mudou = mudou || v != *c.destino
		*c.destino = v
	}
	if !mudou {
		return RespostaRapida{}, ErrRespostaSemMudanca
	}
	l, err := q.EditarRespostaRapida(ctx, db.EditarRespostaRapidaParams{TenantID: quem.TenantID, ID: id,
		UsuarioID: quem.UsuarioID, Gestor: quem.Papel.Alcanca(sessao.Gestor), Titulo: campoPedido(m.Titulo, nova.Titulo),
		Texto: campoPedido(m.Texto, nova.Texto), Atalho: campoPedido(m.Atalho, nova.Atalho)})
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return RespostaRapida{}, ErrRespostaNaoEncontrada // apagada entre a leitura e a edição
	case atalhoRepetido(err):
		return RespostaRapida{}, ErrAtalhoRepetido
	case err != nil:
		return RespostaRapida{}, fmt.Errorf("editar resposta rápida: %w", err)
	}
	return paraResposta(l), nil
}

// respostaQueMexe devolve a resposta que quem pode editar ou apagar: a pessoal dela, ou a compartilhada se for
// gestor/admin. O resto é ErrRespostaNaoEncontrada, sem revelar que existe (regra 14).
func respostaQueMexe(ctx context.Context, q *db.Queries, quem sessao.Identidade, id pgtype.UUID) (RespostaRapida, error) {
	l, err := q.RespostaRapida(ctx, db.RespostaRapidaParams{TenantID: quem.TenantID, ID: id, UsuarioID: quem.UsuarioID})
	if errors.Is(err, pgx.ErrNoRows) {
		return RespostaRapida{}, ErrRespostaNaoEncontrada
	}
	if err != nil {
		return RespostaRapida{}, fmt.Errorf("ler resposta rápida: %w", err)
	}
	if !l.DonoID.Valid && !quem.Papel.Alcanca(sessao.Gestor) {
		return RespostaRapida{}, ErrRespostaNaoEncontrada // contrato sem 403 no PATCH e no DELETE
	}
	return paraResposta(l), nil
}

// campoPedido manda ao banco só o campo pedido; nulo fica como está.
func campoPedido(pedido *string, valor string) pgtype.Text {
	return pgtype.Text{String: valor, Valid: pedido != nil}
}

// editarRespostaHTTP é o PATCH /v1/respostas-rapidas/{id}; o id é conferido antes de ler o corpo.
func editarRespostaHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := respostaDaRota(r)
		if err != nil {
			recusarResposta(w, r, err)
			return
		}
		quem, _ := sessao.Ler(r.Context())
		if _, err := respostaQueMexe(r.Context(), db.New(b), quem, id); err != nil {
			recusarResposta(w, r, err)
			return
		}
		var m MudancaResposta
		if !lerJSON(w, r, corpoMaxResposta, &m) {
			return
		}
		editada, err := EditarRespostaRapida(r.Context(), b, quem, id, m)
		if err != nil {
			recusarResposta(w, r, err)
			return
		}
		responder(w, http.StatusOK, editada.JSON())
	}
}

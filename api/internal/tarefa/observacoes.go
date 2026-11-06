package tarefa

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

const tituloTexto = "Observação deve ter de 1 a 2000 caracteres"

// Observacao é o schema ObservacaoTarefa; só se insere e lê (cenário 5).
type Observacao struct {
	ID       string       `json:"id"`
	Texto    string       `json:"texto"`
	Autor    *Responsavel `json:"autor"`
	CriadaEm time.Time    `json:"criadaEm"`
}

func observacaoDe(r db.ListarObservacoesRow) Observacao {
	a := responsavel(r.AutorID, r.AutorNome)
	if a == nil {
		a = &Responsavel{} // autor removido da equipe: o schema exige o objeto
	}
	return Observacao{ID: r.ID.String(), Texto: r.Texto, Autor: a, CriadaEm: r.CriadaEm.Time}
}

// ListarObservacoes devolve as observações da tarefa, mais antigas primeiro: desde a 055-B são os comentários
// (tarefas_comentarios, com os mesmos ids). Tarefa de outro escritório ou de espaço privado sem acesso é ErrNaoEncontrada.
func ListarObservacoes(ctx context.Context, b Banco, quem sessao.Identidade, tarefa pgtype.UUID) ([]Observacao, error) {
	if _, err := tarefaVisivel(ctx, b, quem, tarefa); err != nil {
		return nil, err
	}
	linhas, err := db.New(b).ListarObservacoes(ctx, db.ListarObservacoesParams{TenantID: quem.TenantID, TarefaID: tarefa})
	if err != nil {
		return nil, fmt.Errorf("listar observações: %w", err)
	}
	obs := make([]Observacao, 0, len(linhas))
	for _, l := range linhas {
		obs = append(obs, observacaoDe(l))
	}
	return obs, nil
}

// CriarObservacao acrescenta a observação (um comentário de cima, sem menção) com o autor da sessão e publica
// tarefa.comentada.v1 na mesma transação, como o comentário; a FK composta recusa tarefa de outro escritório e o espaço
// privado vale como nas rotas do ClickNM.
func CriarObservacao(ctx context.Context, b Transacional, quem sessao.Identidade, tarefa pgtype.UUID, texto string) (Observacao, error) {
	if _, err := tarefaVisivel(ctx, b, quem, tarefa); err != nil {
		return Observacao{}, err
	}
	var r db.CriarObservacaoRow
	err := eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		var err error
		r, err = db.New(tx).CriarObservacao(ctx, db.CriarObservacaoParams{TenantID: quem.TenantID, TarefaID: tarefa, AutorID: quem.UsuarioID, Texto: texto})
		if pg, ok := errors.AsType[*pgconn.PgError](err); ok && pg.Code == "23503" {
			return ErrNaoEncontrada
		}
		if err != nil {
			return fmt.Errorf("criar observação: %w", err)
		}
		dados := eventos.Dados{"tarefaId": tarefa.String(), "comentarioId": r.ID.String()}
		ev := eventos.Evento{Nome: EventoComentada, Chave: r.ID.String(), Dados: dados}
		if err := eventos.Publicar(ctx, tx, quem.TenantID, ev); err != nil {
			return fmt.Errorf("publicar tarefa comentada: %w", err)
		}
		return nil
	})
	if err != nil {
		return Observacao{}, err
	}
	return observacaoDe(db.ListarObservacoesRow(r)), nil
}

func listarObservacoesHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := idDoCaminho(w, r)
		if !ok {
			return
		}
		quem, _ := sessao.Ler(r.Context())
		obs, err := ListarObservacoes(r.Context(), b, quem, id)
		if err != nil {
			falhar(w, r, "listar observações", err)
			return
		}
		responder(w, http.StatusOK, map[string][]Observacao{"itens": obs})
	}
}

func criarObservacaoHTTP(b Transacional) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := tarefaVisivelDoCaminho(w, r, b)
		if !ok {
			return
		}
		var c struct {
			Texto *string `json:"texto"`
		}
		if err := lerCorpo(r, &c); err != nil || c.Texto == nil {
			recusarCorpo(w, err)
			return
		}
		texto := strings.TrimSpace(*c.Texto)
		if n := utf8.RuneCountInString(texto); n < 1 || n > 2000 || temNUL(texto) {
			sessao.Problema(w, http.StatusUnprocessableEntity, tituloTexto)
			return
		}
		quem, _ := sessao.Ler(r.Context())
		o, err := CriarObservacao(r.Context(), b, quem, id, texto)
		if err != nil {
			falhar(w, r, "criar observação", err)
			return
		}
		responder(w, http.StatusCreated, o)
	}
}

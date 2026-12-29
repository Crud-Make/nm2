package meta

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// alvoParaMexer lê o alvo pela regra da meta privada (404) e confere quem mexe na meta dele (403).
func alvoParaMexer(ctx context.Context, q *db.Queries, quem sessao.Identidade, id pgtype.UUID) (db.MetasAlvo, error) {
	a, err := q.BuscarAlvo(ctx, db.BuscarAlvoParams{
		TenantID: quem.TenantID, ID: id, UsuarioID: quem.UsuarioID, VeMetasPrivadas: tarefa.VeMetasPrivadas(quem),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return a.MetasAlvo, ErrAlvoNaoEncontrado
	}
	if err != nil {
		return a.MetasAlvo, fmt.Errorf("buscar alvo: %w", err)
	}
	if !mexeNaMeta(quem, a.DoUsuario) {
		return a.MetasAlvo, ErrSoDonoDaMeta
	}
	return a.MetasAlvo, nil
}

// EditarAlvoMeta muda nome, ordem e os campos do tipo; em Tarefas, a lista tira as escolhidas e o contrário.
func EditarAlvoMeta(ctx context.Context, b tarefa.Transacional, quem sessao.Identidade, id pgtype.UUID, e EdicaoAlvoMeta) (tarefa.AlvoMeta, error) {
	var a db.MetasAlvo
	err := eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		q := db.New(tx)
		antes, err := alvoParaMexer(ctx, q, quem, id)
		if err != nil {
			return err
		}
		if err := e.conferir(antes.Tipo); err != nil {
			return err
		}
		p := db.EditarAlvoParams{
			TenantID: quem.TenantID, ID: id, Nome: tarefa.TextoDe(e.Nome), Ordem: inteiroDe(e.Ordem),
			Inicio: numericMeta(e.Inicio), Alvo: numericMeta(e.Alvo), Unidade: tarefa.TextoDe(e.Unidade),
			MudarLista: e.ListaID != nil || e.TarefaIDs != nil, ListaID: ouPadrao(e.ListaID, pgtype.UUID{}),
		}
		if a, err = q.EditarAlvo(ctx, p); err != nil {
			return campoDaFK(fmt.Errorf("editar alvo: %w", err), "listaId")
		}
		if e.TarefaIDs == nil {
			return nil
		}
		return trocarTarefasDoAlvo(ctx, q, quem.TenantID, id, *e.TarefaIDs)
	})
	if err != nil {
		return tarefa.AlvoMeta{}, err
	}
	return alvoMontado(ctx, db.New(b), quem, a, false)
}

// ApagarAlvoMeta apaga o alvo e o histórico dele.
func ApagarAlvoMeta(ctx context.Context, b tarefa.Banco, quem sessao.Identidade, id pgtype.UUID) error {
	q := db.New(b)
	if _, err := alvoParaMexer(ctx, q, quem, id); err != nil {
		return err
	}
	n, err := q.ApagarAlvo(ctx, db.ApagarAlvoParams{TenantID: quem.TenantID, ID: id})
	if err != nil {
		return fmt.Errorf("apagar alvo: %w", err)
	}
	if n == 0 {
		return ErrAlvoNaoEncontrado
	}
	return nil
}

// ApagarMeta apaga a meta com os alvos e o histórico.
func ApagarMeta(ctx context.Context, b tarefa.Banco, quem sessao.Identidade, id pgtype.UUID) error {
	q := db.New(b)
	if _, err := metaParaMexer(ctx, q, quem, id); err != nil {
		return err
	}
	n, err := q.ApagarMeta(ctx, db.ApagarMetaParams{TenantID: quem.TenantID, ID: id})
	if err != nil {
		return fmt.Errorf("apagar meta: %w", err)
	}
	if n == 0 {
		return ErrMetaNaoEncontrada
	}
	return nil
}

func editarAlvoMetaHTTP(b tarefa.Transacional) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := idMetaDoCaminho(w, r, tituloAlvoSumiu)
		if !ok {
			return
		}
		quem, _ := sessao.Ler(r.Context())
		if _, err := alvoParaMexer(r.Context(), db.New(b), quem, id); err != nil {
			falharMeta(w, r, "ver alvo", err)
			return
		}
		var e EdicaoAlvoMeta
		if err := tarefa.LerCorpo(r, &e); err != nil {
			tarefa.RecusarCorpo(w, err)
			return
		}
		a, err := EditarAlvoMeta(r.Context(), b, quem, id, e)
		responderMeta(w, r, "editar alvo", http.StatusOK, a, err)
	}
}

func apagarAlvoMetaHTTP(b tarefa.Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := idMetaDoCaminho(w, r, tituloAlvoSumiu)
		if !ok {
			return
		}
		quem, _ := sessao.Ler(r.Context())
		responderMeta(w, r, "apagar alvo", http.StatusNoContent, nil, ApagarAlvoMeta(r.Context(), b, quem, id))
	}
}

func apagarMetaHTTP(b tarefa.Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := idMetaDoCaminho(w, r, tituloMetaSumiu)
		if !ok {
			return
		}
		quem, _ := sessao.Ler(r.Context())
		responderMeta(w, r, "apagar meta", http.StatusNoContent, nil, ApagarMeta(r.Context(), b, quem, id))
	}
}

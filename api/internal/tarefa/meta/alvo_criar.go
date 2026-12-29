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

// CriarAlvoMeta cria o alvo no fim da meta (até 50, contados com a meta travada); a mesma chave na meta devolve o já
// criado. Lista ou tarefa de fora do escritório é 422 com o campo.
func CriarAlvoMeta(ctx context.Context, b tarefa.Transacional, quem sessao.Identidade, meta pgtype.UUID, e EntradaAlvoMeta) (tarefa.AlvoMeta, error) {
	if err := e.conferir(); err != nil {
		return tarefa.AlvoMeta{}, err
	}
	var a db.MetasAlvo
	err := eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		q := db.New(tx)
		if err := travarMetaParaMexer(ctx, q, quem, meta); err != nil {
			return err
		}
		if e.Chave.Valid {
			ja, err := q.AlvoPorChave(ctx, db.AlvoPorChaveParams{TenantID: quem.TenantID, MetaID: meta, Chave: e.Chave})
			if err == nil {
				a = ja
				return nil
			}
			if !errors.Is(err, pgx.ErrNoRows) {
				return fmt.Errorf("alvo pela chave: %w", err)
			}
		}
		var err error
		a, err = gravarAlvoNovo(ctx, q, quem.TenantID, meta, e)
		return err
	})
	if err != nil {
		return tarefa.AlvoMeta{}, err
	}
	return alvoMontado(ctx, db.New(b), quem, a, false)
}

// travarMetaParaMexer confere quem vê e quem mexe e trava a meta até o fim da transação.
func travarMetaParaMexer(ctx context.Context, q *db.Queries, quem sessao.Identidade, meta pgtype.UUID) error {
	if _, err := metaParaMexer(ctx, q, quem, meta); err != nil {
		return err
	}
	if _, err := q.TravarMeta(ctx, db.TravarMetaParams{TenantID: quem.TenantID, ID: meta}); err != nil {
		return metaSumiu(fmt.Errorf("travar meta: %w", err))
	}
	return nil
}

func gravarAlvoNovo(ctx context.Context, q *db.Queries, tenant, meta pgtype.UUID, e EntradaAlvoMeta) (db.MetasAlvo, error) {
	o, err := q.ProximaOrdemAlvo(ctx, db.ProximaOrdemAlvoParams{TenantID: tenant, MetaID: meta})
	if err != nil {
		return db.MetasAlvo{}, fmt.Errorf("ordem do alvo: %w", err)
	}
	if o.Total >= maxAlvosMeta {
		return db.MetasAlvo{}, errLimiteAlvosMeta
	}
	a, err := q.CriarAlvo(ctx, db.CriarAlvoParams{
		TenantID: tenant, MetaID: meta, Nome: *e.Nome, Tipo: *e.Tipo, Ordem: o.Ordem,
		Inicio: numericMeta(e.Inicio), Alvo: numericMeta(e.Alvo), Atual: numericMeta(e.Atual), Unidade: tarefa.TextoDe(e.Unidade),
		Feito: tarefa.BoolDe(e.Feito), ListaID: ouPadrao(e.ListaID, pgtype.UUID{}), Chave: e.Chave,
	})
	if err != nil {
		return a, campoDaFK(fmt.Errorf("criar alvo: %w", err), "listaId")
	}
	if e.TarefaIDs == nil {
		return a, nil
	}
	return a, trocarTarefasDoAlvo(ctx, q, tenant, a.ID, *e.TarefaIDs)
}

func trocarTarefasDoAlvo(ctx context.Context, q *db.Queries, tenant, alvo pgtype.UUID, ids []pgtype.UUID) error {
	err := q.TrocarTarefasDoAlvo(ctx, db.TrocarTarefasDoAlvoParams{TenantID: tenant, AlvoID: alvo, TarefaIds: ids})
	if err != nil {
		return campoDaFK(fmt.Errorf("tarefas do alvo: %w", err), "tarefaIds")
	}
	return nil
}

// alvoMontado monta um alvo só (resposta das escritas); comHistorico no atualizarAlvoMeta.
func alvoMontado(ctx context.Context, q *db.Queries, quem sessao.Identidade, a db.MetasAlvo, comHistorico bool) (tarefa.AlvoMeta, error) {
	as, err := tarefa.MontarAlvos(ctx, q, quem, []db.MetasAlvo{a}, comHistorico)
	if err != nil {
		return tarefa.AlvoMeta{}, err
	}
	return as[0], nil
}

func criarAlvoMetaHTTP(b tarefa.Transacional) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		meta, ok := idMetaDoCaminho(w, r, tituloMetaSumiu)
		if !ok {
			return
		}
		quem, _ := sessao.Ler(r.Context())
		if _, err := metaParaMexer(r.Context(), db.New(b), quem, meta); err != nil {
			falharMeta(w, r, "ver meta", err)
			return
		}
		chave, ok := tarefa.ChaveValidaOuRecusa(w, r)
		if !ok {
			return
		}
		var e EntradaAlvoMeta
		if err := tarefa.LerCorpo(r, &e); err != nil {
			tarefa.RecusarCorpo(w, err)
			return
		}
		e.Chave = chave
		a, err := CriarAlvoMeta(r.Context(), b, quem, meta, e)
		responderMeta(w, r, "criar alvo", http.StatusCreated, a, err)
	}
}

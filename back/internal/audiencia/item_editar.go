package audiencia

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/back/internal/audiencia/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// ErrItemNaoEncontrado vira 404: inexistente ou de outro escritório.
var ErrItemNaoEncontrado = errors.New("item do barema não encontrado")

// EdicaoItem é o PATCH do item: status vazio não marca; Observar false não mexe na observação.
type EdicaoItem struct {
	Status     string
	Observar   bool
	Observacao pgtype.Text
}

// EditarItem marca, desmarca ou anota numa transação; marcar o já concluído não troca quem marcou (cenários 7 e 32).
func EditarItem(ctx context.Context, pool *pgxpool.Pool, id sessao.Identidade, itemID pgtype.UUID, e EdicaoItem) (Item, error) {
	var marcado *db.MarcarItemBaremaRow
	var i db.VerItemBaremaRow
	err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		q := db.New(tx)
		if e.Status != "" {
			m, err := q.MarcarItemBarema(ctx, db.MarcarItemBaremaParams{Status: e.Status, ResponsavelID: id.UsuarioID, TenantID: id.TenantID, ID: itemID})
			if err == nil {
				marcado = &m
				if err := publicarConcluido(ctx, tx, id.TenantID, itemID, m.AudienciaID, e.Status); err != nil {
					return err
				}
			} else if !errors.Is(err, pgx.ErrNoRows) { // sem linha: já estava assim, ou não existe (VerItemBarema decide)
				return fmt.Errorf("marcar item do barema: %w", err)
			}
		}
		if e.Observar {
			if _, err := q.ObservarItemBarema(ctx, db.ObservarItemBaremaParams{Observacao: e.Observacao, TenantID: id.TenantID, ID: itemID}); err != nil && !errors.Is(err, pgx.ErrNoRows) {
				return fmt.Errorf("observar item do barema: %w", err)
			}
		}
		var err error
		i, err = q.VerItemBarema(ctx, db.VerItemBaremaParams{TenantID: id.TenantID, ID: itemID})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrItemNaoEncontrado
		}
		return err
	})
	if err != nil {
		return Item{}, err
	}
	if marcado != nil && e.Status == "concluido" { // depois do commit, só com a categoria (sem rótulo livre)
		slog.InfoContext(ctx, string(EventoItemConcluido), "tenant_id", id.TenantID.String(),
			"audiencia_id", marcado.AudienciaID.String(), "categoria", marcado.Categoria)
	}
	return item(i), nil
}

// publicarConcluido: desmarcar e marcar de novo é outra conclusão, então a chave leva o instante.
func publicarConcluido(ctx context.Context, tx pgx.Tx, tenant, itemID, audienciaID pgtype.UUID, status string) error {
	if status != "concluido" {
		return nil
	}
	return eventos.Publicar(ctx, tx, tenant, eventos.Evento{
		Nome: EventoItemConcluido, Chave: itemID.String() + "|" + time.Now().UTC().Format(time.RFC3339Nano),
		Dados: eventos.Dados{"audienciaId": audienciaID.String(), "itemId": itemID.String()},
	})
}

func editarItemHTTP(pool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		itemID, ok := idDoCaminho(w, r, tituloItemNaoEncontrado)
		if !ok {
			return
		}
		var c struct {
			Status     opcional `json:"status"`
			Observacao opcional `json:"observacao"`
		}
		if err := lerCorpo(r, &c); err != nil || utf8.RuneCountInString(c.Observacao.texto().String) > 1000 {
			recusarCorpo(w, err)
			return
		}
		e := EdicaoItem{Observar: c.Observacao.presente, Observacao: c.Observacao.texto()}
		if c.Status.presente {
			if c.Status.valor == nil || (*c.Status.valor != "pendente" && *c.Status.valor != "concluido") {
				sessao.Problema(w, http.StatusBadRequest, "Status do item inválido")
				return
			}
			e.Status = *c.Status.valor
		}
		id, _ := sessao.Ler(r.Context())
		i, err := EditarItem(r.Context(), pool, id, itemID, e)
		switch {
		case errors.Is(err, ErrItemNaoEncontrado):
			sessao.Problema(w, http.StatusNotFound, tituloItemNaoEncontrado)
		case err != nil:
			falhar(w, r, "editar item do barema", err)
		default:
			responder(w, http.StatusOK, i)
		}
	}
}

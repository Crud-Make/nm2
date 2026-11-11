package tarefa

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/aviso"
	"github.com/Crud-Make/nm2/back/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

type chaveSistema struct{}

// ComFonteSistema marca o contexto do job: o histórico e os eventos saem com fonte=sistema.
func ComFonteSistema(ctx context.Context) context.Context {
	return context.WithValue(ctx, chaveSistema{}, true)
}

func peloSistema(ctx context.Context) bool { v, _ := ctx.Value(chaveSistema{}).(bool); return v }

// IdentidadeDoSistema é como o job escreve no ClickNM: sem usuário, vendo todo espaço do tenant.
func IdentidadeDoSistema(tenant pgtype.UUID) sessao.Identidade { return identidadeDoAgente(tenant) }

// MoverAbertasDaSprint move, na transação, as abertas da lista de origem para a de destino pela escrita de lugar
// (histórico e tarefa.movida.v1); devolve quantas foram.
func MoverAbertasDaSprint(ctx context.Context, tx pgx.Tx, quem sessao.Identidade, deListaID, paraListaID pgtype.UUID) (int, error) {
	abertas, err := db.New(tx).TarefasAbertasDaSprint(ctx, db.TarefasAbertasDaSprintParams{TenantID: quem.TenantID, ListaID: deListaID})
	if err != nil {
		return 0, fmt.Errorf("abertas da sprint: %w", err)
	}
	for _, t := range abertas {
		if err := moverParaLista(ctx, tx, quem, t.ID, paraListaID); err != nil {
			return 0, err
		}
	}
	return len(abertas), nil
}

// ResultadoMoverAbertas é a resposta do mover-abertas.
type ResultadoMoverAbertas struct {
	Movidas        int    `json:"movidas"`
	DestinoListaID string `json:"destinoListaId,omitempty"`
}

// MoverAbertasSprintFechada responde ao aviso sprint_fechou: move (ou mantém) as abertas da sprint fechada para a
// atual da pasta e resolve o aviso dela; lembrar grava ao_fechar. Sprint não fechada é 409; sem atual na pasta, 409.
func MoverAbertasSprintFechada(ctx context.Context, b Transacional, quem sessao.Identidade, lista pgtype.UUID, mover, lembrar bool) (ResultadoMoverAbertas, error) {
	var r ResultadoMoverAbertas
	err := eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		q := db.New(tx)
		s, err := sprintVisivel(ctx, q, quem, lista)
		if err != nil {
			return err
		}
		if s.Estado != SprintFechada {
			return &ErrRegraClickNM{Status: http.StatusConflict, Titulo: "A sprint ainda não fechou"}
		}
		if err := aviso.Resolver(ctx, tx, quem.TenantID, aviso.SprintFechou, lista); err != nil {
			return fmt.Errorf("resolver aviso da sprint: %w", err)
		}
		if lembrar {
			if err := lembrarAoFechar(ctx, q, quem.TenantID, s.PastaID, mover); err != nil {
				return err
			}
		}
		if !mover {
			return nil
		}
		atual, err := q.SprintAtualDaPasta(ctx, db.SprintAtualDaPastaParams{TenantID: quem.TenantID, PastaID: s.PastaID})
		if errors.Is(err, pgx.ErrNoRows) {
			return &ErrRegraClickNM{Status: http.StatusConflict, Titulo: "A pasta não tem sprint atual"}
		}
		if err != nil {
			return fmt.Errorf("sprint atual: %w", err)
		}
		r.DestinoListaID = atual.ID.String()
		r.Movidas, err = MoverAbertasDaSprint(ctx, tx, quem, lista, atual.ID)
		return err
	})
	return r, err
}

func lembrarAoFechar(ctx context.Context, q *db.Queries, tenant, pasta pgtype.UUID, mover bool) error {
	escolha := "manter"
	if mover {
		escolha = "mover"
	}
	_, err := q.EditarSprintsConfig(ctx, db.EditarSprintsConfigParams{TenantID: tenant, PastaID: pasta,
		AoFechar: pgtype.Text{String: escolha, Valid: true}})
	if err != nil {
		return fmt.Errorf("lembrar ao fechar: %w", err)
	}
	return nil
}

// sprintVisivel lê a lista visível e os dados de sprint dela; lista comum é 422.
func sprintVisivel(ctx context.Context, q *db.Queries, quem sessao.Identidade, lista pgtype.UUID) (db.SprintDaListaRow, error) {
	if _, err := listaVisivel(ctx, q, quem, lista); err != nil {
		return db.SprintDaListaRow{}, err
	}
	s, err := q.SprintDaLista(ctx, db.SprintDaListaParams{TenantID: quem.TenantID, ListaID: lista})
	if errors.Is(err, pgx.ErrNoRows) {
		return s, regra422("A lista não é de sprint")
	}
	if err != nil {
		return s, fmt.Errorf("sprint da lista: %w", err)
	}
	return s, nil
}

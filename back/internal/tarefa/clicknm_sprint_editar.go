package tarefa

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

// EditarConfigSprints muda a config; vale para as sprints criadas daqui em diante.
func EditarConfigSprints(ctx context.Context, b db.DBTX, quem sessao.Identidade, pasta pgtype.UUID, e EntradaConfigSprints) (SprintsDaPasta, error) {
	q := db.New(b)
	if _, err := pastaDeSprints(ctx, q, quem, pasta); err != nil {
		return SprintsDaPasta{}, err
	}
	p := db.EditarSprintsConfigParams{TenantID: quem.TenantID, PastaID: pasta, Medida: textoDe(e.Medida), AoFechar: textoDe(e.AoFechar)}
	if e.DuracaoSemanas != nil {
		p.DuracaoSemanas = pgtype.Int2{Int16: int16(*e.DuracaoSemanas), Valid: true} //nolint:gosec // conferido 1–4
	}
	if e.DiaInicio != nil {
		p.DiaInicio = pgtype.Int2{Int16: int16(*e.DiaInicio), Valid: true} //nolint:gosec // conferido 0–6
	}
	if e.ModeloNome != nil {
		p.ModeloNome = pgtype.Text{String: strings.TrimSpace(*e.ModeloNome), Valid: true}
	}
	if e.PularNaoUteis != nil {
		p.PularNaoUteis = pgtype.Bool{Bool: *e.PularNaoUteis, Valid: true}
	}
	if e.PainelPorSprint != nil {
		p.PainelPorSprint = pgtype.Bool{Bool: *e.PainelPorSprint, Valid: true}
	}
	c, err := q.EditarSprintsConfig(ctx, p)
	if err != nil {
		return SprintsDaPasta{}, fmt.Errorf("editar config das sprints: %w", err)
	}
	return montarSprints(ctx, q, c)
}

// CriarProximaSprint cria a futura depois da última da pasta. A mesma Idempotency-Key (chave válida) devolve a sprint
// que ela já criou, também na corrida (o 23505 do índice desfaz a segunda).
func CriarProximaSprint(ctx context.Context, b Transacional, quem sessao.Identidade, pasta, chave pgtype.UUID) (Sprint, error) {
	q := db.New(b)
	if _, err := pastaDeSprints(ctx, q, quem, pasta); err != nil {
		return Sprint{}, err
	}
	id, ja, err := sprintDaChave(ctx, q, quem.TenantID, pasta, chave)
	if err != nil {
		return Sprint{}, err
	}
	if ja {
		return sprintPorLista(ctx, q, quem.TenantID, pasta, id)
	}
	err = eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		var err error
		if id, err = CriarSprintSeguinte(ctx, tx, quem.TenantID, pasta, SprintFutura); err != nil || !chave.Valid {
			return err
		}
		return db.New(tx).GravarChaveDaSprint(ctx, db.GravarChaveDaSprintParams{TenantID: quem.TenantID, ID: id,
			SprintChave: pgtype.Text{String: chave.String(), Valid: true}})
	})
	if pe, ok := errors.AsType[*pgconn.PgError](err); ok && pe.Code == "23505" && pe.ConstraintName == "uq_listas_sprint_chave" {
		if id, _, err = sprintDaChave(ctx, q, quem.TenantID, pasta, chave); err != nil {
			return Sprint{}, err
		}
	} else if err != nil {
		return Sprint{}, err
	}
	return sprintPorLista(ctx, q, quem.TenantID, pasta, id)
}

// sprintDaChave acha a sprint que a chave já criou na pasta; chave ausente ou nova devolve ok = false.
func sprintDaChave(ctx context.Context, q *db.Queries, tenant, pasta, chave pgtype.UUID) (pgtype.UUID, bool, error) {
	if !chave.Valid {
		return pgtype.UUID{}, false, nil
	}
	id, err := q.SprintDaChave(ctx, db.SprintDaChaveParams{TenantID: tenant, PastaID: pasta,
		SprintChave: pgtype.Text{String: chave.String(), Valid: true}})
	if errors.Is(err, pgx.ErrNoRows) {
		return pgtype.UUID{}, false, nil
	}
	if err != nil {
		return pgtype.UUID{}, false, fmt.Errorf("sprint da chave: %w", err)
	}
	return id, true, nil
}

// TravarPrevisao grava a previsão do momento; sprint fechada é 409.
func TravarPrevisao(ctx context.Context, b db.DBTX, quem sessao.Identidade, lista pgtype.UUID) (Sprint, error) {
	q := db.New(b)
	s, err := sprintVisivel(ctx, q, quem, lista)
	if err != nil {
		return Sprint{}, err
	}
	if s.Estado == SprintFechada {
		return Sprint{}, &ErrRegraClickNM{Status: http.StatusConflict, Titulo: "A sprint já fechou"}
	}
	if _, err := q.TravarPrevisaoSprint(ctx, db.TravarPrevisaoSprintParams{TenantID: quem.TenantID, ListaID: lista}); err != nil {
		return Sprint{}, fmt.Errorf("travar previsão: %w", err)
	}
	return sprintPorLista(ctx, q, quem.TenantID, s.PastaID, lista)
}

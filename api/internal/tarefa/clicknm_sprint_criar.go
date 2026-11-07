package tarefa

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// fusoSprints é o fuso do "hoje" das sprints (o job roda 00:10 em São Paulo).
var fusoSprints = func() *time.Location {
	l, err := time.LoadLocation("America/Sao_Paulo")
	if err != nil {
		return time.FixedZone("BRT", -3*60*60)
	}
	return l
}()

// HojeDasSprints é a data de hoje em São Paulo.
func HojeDasSprints() time.Time { return time.Now().In(fusoSprints) }

// CriarSprintSeguinte cria, na transação, a sprint depois da última da pasta (ou a primeira, de hoje) no estado dado,
// com as datas e o nome pela config. Número que já existe (job repetido) devolve a que já estava.
func CriarSprintSeguinte(ctx context.Context, tx pgx.Tx, tenant, pastaID pgtype.UUID, estado string) (pgtype.UUID, error) {
	q := db.New(tx)
	c, err := q.SprintsConfigDaPasta(ctx, db.SprintsConfigDaPastaParams{TenantID: tenant, PastaID: pastaID})
	if err != nil {
		return pgtype.UUID{}, fmt.Errorf("config das sprints: %w", err)
	}
	regra, numero := regraDaSprint(c), 1
	inicio, fim := DatasPrimeiraSprint(regra, HojeDasSprints())
	ultima, err := q.UltimaSprintDaPasta(ctx, db.UltimaSprintDaPastaParams{TenantID: tenant, PastaID: pastaID})
	switch {
	case err == nil:
		numero = int(ultima.Numero) + 1
		inicio, fim = DatasSprintSeguinte(regra, ultima.Fim.Time)
	case !errors.Is(err, pgx.ErrNoRows):
		return pgtype.UUID{}, fmt.Errorf("última sprint: %w", err)
	}
	ordem, err := ordemNoFimLista(ctx, q, tenant, c.EspacoID, pastaID)
	if err != nil {
		return pgtype.UUID{}, err
	}
	id, err := q.CriarSprint(ctx, db.CriarSprintParams{TenantID: tenant, EspacoID: c.EspacoID, PastaID: pastaID,
		Nome: NomeSprint(c.ModeloNome, numero, inicio, fim), Ordem: ordem, Numero: int32(numero), //nolint:gosec // até 4 dígitos
		Inicio: pgtype.Date{Time: inicio, Valid: true}, Fim: pgtype.Date{Time: fim, Valid: true}, Estado: estado})
	if errors.Is(err, pgx.ErrNoRows) {
		return ultimaSprintID(ctx, q, tenant, pastaID)
	}
	if err != nil {
		return pgtype.UUID{}, fmt.Errorf("criar sprint: %w", err)
	}
	if estado == SprintAtual {
		if err := TravarPrevisaoSeSolta(ctx, tx, tenant, id); err != nil {
			return pgtype.UUID{}, err
		}
	}
	return id, avisarClickNM(ctx, q, tenant, c.EspacoID, id)
}

func ultimaSprintID(ctx context.Context, q *db.Queries, tenant, pastaID pgtype.UUID) (pgtype.UUID, error) {
	u, err := q.UltimaSprintDaPasta(ctx, db.UltimaSprintDaPastaParams{TenantID: tenant, PastaID: pastaID})
	if err != nil {
		return pgtype.UUID{}, fmt.Errorf("sprint já criada: %w", err)
	}
	return u.ID, nil
}

// TravarPrevisaoSeSolta trava a previsão da sprint que virou atual, se ninguém travou antes.
func TravarPrevisaoSeSolta(ctx context.Context, tx pgx.Tx, tenant, listaID pgtype.UUID) error {
	q := db.New(tx)
	s, err := q.SprintDaLista(ctx, db.SprintDaListaParams{TenantID: tenant, ListaID: listaID})
	if err != nil {
		return fmt.Errorf("sprint da lista: %w", err)
	}
	if s.PrevisaoTravadaEm.Valid {
		return nil
	}
	if _, err := q.TravarPrevisaoSprint(ctx, db.TravarPrevisaoSprintParams{TenantID: tenant, ListaID: listaID}); err != nil {
		return fmt.Errorf("travar previsão: %w", err)
	}
	return nil
}

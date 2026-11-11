package tarefa

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

// diasNaLixeira é o prazo até o job tarefa.purgar_lixeira apagar de verdade (A DEFINIR 6).
const diasNaLixeira = 30

// prazoDaLixeira é o instante antes do qual o apagado já passou dos 30 dias.
func prazoDaLixeira(agora time.Time) time.Time { return agora.AddDate(0, 0, -diasNaLixeira) }

// RestaurarNo tira da lixeira o nó e o que apagou junto na cascata (spec 055-A2, item 8). O que não está na lixeira
// volta sem mudar; o apagado há mais de 30 dias é 404, como o que o job já apagou de verdade.
func RestaurarNo(ctx context.Context, b Transacional, quem sessao.Identidade, tipo string, id pgtype.UUID) (NoArquivado, error) {
	err := eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		q := db.New(tx)
		n, err := carregarNoA2(ctx, q, quem, tipo, id, true)
		if err != nil || !n.apagadoEm.Valid {
			return err
		}
		if n.apagadoEm.Time.Before(prazoDaLixeira(time.Now())) {
			return ErrNoNaoEncontrado
		}
		if err := gravarRestaurado(ctx, q, quem.TenantID, n); err != nil {
			return err
		}
		return avisarClickNM(ctx, q, quem.TenantID, n.espacoID, pgtype.UUID{})
	})
	return NoArquivado{ID: id.String()}, err
}

func gravarRestaurado(ctx context.Context, q *db.Queries, tenant pgtype.UUID, n noA2) error {
	var err error
	switch n.tipo {
	case noEspaco:
		_, err = q.RestaurarEspaco(ctx, db.RestaurarEspacoParams{TenantID: tenant, ID: n.id})
	case noPasta:
		_, err = q.RestaurarPasta(ctx, db.RestaurarPastaParams{TenantID: tenant, ID: n.id})
	default:
		_, err = q.RestaurarLista(ctx, db.RestaurarListaParams{TenantID: tenant, ID: n.id})
	}
	if semLinha(err) { // outro restaurar chegou antes
		return nil
	}
	if err != nil {
		return fmt.Errorf("restaurar %s: %w", n.tipo, err)
	}
	return nil
}

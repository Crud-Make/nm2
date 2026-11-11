package orquestrador

import (
	"context"
	"errors"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgtype"
)

// ErrMotivoLongo vira 400: o motivo passa de 300 caracteres.
var ErrMotivoLongo = errors.New("motivo acima de 300 caracteres")

// Recusar fecha a proposta sem executar; a mesma regra não propõe de novo para o mesmo fato (cenário 6, índice da 0074).
func (m *Modulo) Recusar(ctx context.Context, tenant, quem, id pgtype.UUID, motivo string) (Proposta, error) {
	if utf8.RuneCountInString(motivo) > 300 {
		return Proposta{}, ErrMotivoLongo
	}
	p, nome, err := m.buscar(ctx, tenant, id)
	if err != nil {
		return Proposta{}, err
	}
	if p.Status != statusAberta {
		return jaDecidida(p, nome, quem, statusRecusada)
	}
	return m.fechar(ctx, p, decisao{status: statusRecusada, quem: quem, motivo: motivo})
}

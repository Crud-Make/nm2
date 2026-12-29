package producao

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

// Limites do reescrever trecho (contrato reescreverTrechoProducao).
const (
	maxTrecho       = 20000
	maxInstrucao    = 2000
	prazoReescrever = 60 * time.Second
)

// ReescreverTrecho devolve o trecho reescrito pela instrução; nada é gravado (spec 090, item 3). Documento de outro
// escritório é ErrNaoEncontrado antes de chamar o modelo.
func (s *IAJuridica) ReescreverTrecho(ctx context.Context, tenant, id pgtype.UUID, trecho, instrucao string) (string, error) {
	if vazioOuLongo(trecho, maxTrecho) || vazioOuLongo(instrucao, maxInstrucao) {
		return "", ErrPedidoInvalido
	}
	d, err := VerDocumento(ctx, s.Banco, tenant, id)
	if err != nil {
		return "", err
	}
	if err := s.liberar(ctx, tenant); err != nil {
		return "", err
	}
	tarja := s.Tarja()
	c, err := s.escrever(ctx, tenant, "reescrever trecho", prazoReescrever, tarja,
		pedidoReescrever(d.Nome, trecho, strings.TrimSpace(instrucao), tarja))
	if err == nil && c.Parada == paradaNoLimite {
		// trocar o trecho pela metade apagaria o resto dele
		return "", &ErroIA{Motivo: motivoFalha, causa: errors.New("trecho incompleto: " + c.Parada)}
	}
	return c.Texto, err
}

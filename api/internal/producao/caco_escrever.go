package producao

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

// liberar confere a chave da plataforma (503) e o teto do mês (402) antes de chamar o modelo (spec 090, item 8).
func (s *IAJuridica) liberar(ctx context.Context, tenant pgtype.UUID) error {
	if s.Modelo == nil || s.TemChave == nil || !s.TemChave(ctx) {
		return &ErroIA{Motivo: motivoSemChave, causa: ia.ErrChaveRecusada}
	}
	if s.Teto.Estourado(ctx, tenant) {
		return ErrTetoIA
	}
	return nil
}

// escrever chama o modelo com prazo (e a busca oficial, se o pedido liga), soma o gasto e devolve o texto com os
// dados reais (Devolver da tarja) e as fontes. Prazo estourado volta embrulhando context.DeadlineExceeded (504);
// texto vazio é falha.
func (s *IAJuridica) escrever(ctx context.Context, tenant pgtype.UUID, onde string, prazo time.Duration, tarja Tarjador, ped ia.Pedido) (consultaOficial, error) {
	ctxIA, cancelar := context.WithTimeout(ctx, prazo)
	defer cancelar()
	c, err := conversarOficial(ctxIA, s.Modelo, tenant, onde, ped)
	s.Teto.Somar(context.WithoutCancel(ctx), tenant, c.Uso.CustoCentavos)
	slog.InfoContext(ctx, "caco produção: "+onde, "tenant_id", tenant.String(), "entrada", c.Uso.Entrada,
		"saida", c.Uso.Saida, "custo_centavos", c.Uso.CustoCentavos, "parada", c.Parada)
	if errors.Is(ctxIA.Err(), context.DeadlineExceeded) {
		return consultaOficial{}, &ErroIA{Motivo: motivoFalha, causa: errors.Join(context.DeadlineExceeded, err)}
	}
	if err != nil {
		return consultaOficial{}, &ErroIA{Motivo: motivoDoErro(err), causa: err}
	}
	c.Texto = strings.TrimSpace(tarja.Devolver(c.Texto))
	if c.Texto == "" {
		return consultaOficial{}, &ErroIA{Motivo: motivoFalha, causa: errors.New("resposta vazia")}
	}
	return c, nil
}

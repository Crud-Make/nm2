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

// escrever chama o modelo com prazo, soma o gasto e devolve o texto com os dados reais (Devolver da tarja).
// Prazo estourado volta embrulhando context.DeadlineExceeded (504); texto vazio é falha.
func (s *IAJuridica) escrever(ctx context.Context, tenant pgtype.UUID, onde string, prazo time.Duration, tarja Tarjador, ped ia.Pedido) (string, error) {
	ctxIA, cancelar := context.WithTimeout(ctx, prazo)
	defer cancelar()
	r, err := s.Modelo.Conversar(ctxIA, ped)
	s.Teto.Somar(context.WithoutCancel(ctx), tenant, r.Uso.CustoCentavos)
	slog.InfoContext(ctx, "caco produção: "+onde, "tenant_id", tenant.String(), "entrada", r.Uso.Entrada,
		"saida", r.Uso.Saida, "custo_centavos", r.Uso.CustoCentavos, "parada", r.Parada)
	if errors.Is(ctxIA.Err(), context.DeadlineExceeded) {
		return "", &ErroIA{Motivo: motivoFalha, causa: errors.Join(context.DeadlineExceeded, err)}
	}
	if err != nil {
		return "", &ErroIA{Motivo: motivoDoErro(err), causa: err}
	}
	texto := strings.TrimSpace(tarja.Devolver(r.Texto))
	if texto == "" {
		return "", &ErroIA{Motivo: motivoFalha, causa: errors.New("resposta vazia")}
	}
	return texto, nil
}

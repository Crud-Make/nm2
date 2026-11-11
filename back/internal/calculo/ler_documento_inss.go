package calculo

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/ia"
)

// Motivos da leitura que não respondeu (C6); são constantes do código, nunca o texto do provedor.
const (
	motivoSemChave      = "sem-chave"
	motivoChaveInvalida = "chave-invalida"
	motivoSemCredito    = "sem-credito"
	motivoLimite        = "limite"
	motivoFalha         = "falha"
	semCreditoProvedor  = "status 402" // ia.erroDoStatus põe o status no erro
	prazoLeitura        = 90 * time.Second
)

// Teto é o gasto de IA do mês do escritório (spec 023), montado no cmd/nm.
type Teto struct {
	Estourado func(ctx context.Context, tenant pgtype.UUID) bool
	Somar     func(ctx context.Context, tenant pgtype.UUID, centavos float64)
}

// Leitor lê documento do INSS pela IA (spec 035, itens 14 a 17). Não tem banco: nada do documento é guardado.
type Leitor struct {
	Modelo   ia.Modelo
	TemChave func(ctx context.Context) bool
	Teto     Teto
}

// Documento é o arquivo enviado: PDF inteiro ou foto.
type Documento struct {
	Tipo  string
	Dados []byte
}

// ErroLeitura é a leitura que a IA não fez, com o motivo traduzido (C6).
type ErroLeitura struct {
	Motivo string
	causa  error
}

func (e *ErroLeitura) Error() string { return "calculo: leitura " + e.Motivo + ": " + e.causa.Error() }
func (e *ErroLeitura) Unwrap() error { return e.causa }

// LerDocumentoINSS confere chave e teto, manda o documento ao modelo e devolve a proposta (C3-C5); nada é gravado.
func (l *Leitor) LerDocumentoINSS(ctx context.Context, tenant pgtype.UUID, d Documento) (Proposta, error) {
	if l.Modelo == nil || !l.TemChave(ctx) {
		return Proposta{}, &ErroLeitura{Motivo: motivoSemChave, causa: ia.ErrChaveRecusada}
	}
	if l.Teto.Estourado(ctx, tenant) {
		return Proposta{}, &ErroLeitura{Motivo: motivoSemCredito, causa: errors.New("teto do mês")}
	}
	ctxIA, cancelar := context.WithTimeout(ctx, prazoLeitura)
	defer cancelar()
	r, err := l.Modelo.Conversar(ctxIA, pedidoDeLeitura(d))
	l.Teto.Somar(context.WithoutCancel(ctx), tenant, r.Uso.CustoCentavos)
	// Só números de uso: o documento e o que a IA leu não vão ao log (spec 035, item 17).
	slog.InfoContext(ctx, "calculo: leitura de documento", "tenant_id", tenant.String(), "entrada", r.Uso.Entrada,
		"saida", r.Uso.Saida, "custo_centavos", r.Uso.CustoCentavos)
	if err != nil {
		return Proposta{}, &ErroLeitura{Motivo: motivoDaLeitura(err), causa: err}
	}
	p, err := lerProposta(r.Texto)
	if err != nil {
		return Proposta{}, &ErroLeitura{Motivo: motivoFalha, causa: err}
	}
	return p, nil
}

// motivoDaLeitura segue ia.ErrChaveRecusada (401, 402, 403) e ia.ErrIndisponivel (429, 5xx); o resto é falha.
func motivoDaLeitura(err error) string {
	switch {
	case errors.Is(err, ia.ErrChaveRecusada) && strings.Contains(err.Error(), semCreditoProvedor):
		return motivoSemCredito
	case errors.Is(err, ia.ErrChaveRecusada):
		return motivoChaveInvalida
	case errors.Is(err, context.DeadlineExceeded):
		return motivoFalha
	case errors.Is(err, ia.ErrIndisponivel):
		return motivoLimite
	default:
		return motivoFalha
	}
}

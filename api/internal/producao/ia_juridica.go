package producao

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

// Limites do NM ONE (spec 034, item 20: MAX_HISTORICO e MAX_ANEXO) e prazo do cenário 29.
const (
	maxHistorico = 12
	maxAnexo     = 24000
	prazoIA      = 30 * time.Second
)

// Motivos da falha (cenários 29-31), os mesmos que a tela mostra.
const (
	motivoSemChave      = "sem_chave"
	motivoSemCredito    = "sem_credito"
	motivoChaveInvalida = "chave_invalida"
	motivoLimite        = "limite"
	motivoFalha         = "falha"
	tituloPerguntaVazia = "Escreva sua pergunta."
	semCreditoProvedor  = "status 402" // ia.erroDoStatus põe o status no erro
)

// errPerguntaVazia vira 422 sem chamar a IA (item 20).
var errPerguntaVazia = errors.New("pergunta vazia")

// ErroIA carrega o motivo que a tela traduz em mensagem.
type ErroIA struct {
	Motivo string
	causa  error
}

func (e *ErroIA) Error() string { return "ia jurídica: " + e.Motivo + ": " + fmt.Sprint(e.causa) }
func (e *ErroIA) Unwrap() error { return e.causa }

// Tarjador é a anonimização da 019 (minutas.Tarja), entregue pelo main para o módulo não importar outro.
type Tarjador interface {
	Tarjar(texto string) string
	Devolver(texto string) string
}

// Teto é o gasto de IA do mês do escritório (spec 023), que mora no módulo agente.
type Teto struct {
	Estourado func(ctx context.Context, tenant pgtype.UUID) bool
	Somar     func(ctx context.Context, tenant pgtype.UUID, centavos float64)
}

// IAJuridica é a conversa da tela com a IA (034-C); nada da conversa é guardado, só o custo (A DEFINIR 11).
type IAJuridica struct {
	Modelo   ia.Modelo
	TemChave func(ctx context.Context) bool
	Teto     Teto
	Tarja    func() Tarjador
}

// MensagemIA é uma fala do histórico da tela.
type MensagemIA struct {
	Papel string `json:"papel"`
	Texto string `json:"texto"`
}

// Pergunta é o pedido da tela; o documento aberto não entra (A DEFINIR 12).
type Pergunta struct {
	Pergunta  string       `json:"pergunta"`
	Historico []MensagemIA `json:"historico"`
	Anexo     string       `json:"anexo"`
	AnexoNome string       `json:"anexoNome"`
}

// Perguntar confere a pergunta, a chave e o teto, anonimiza o anexo, chama a IA e devolve o texto real.
func (s *IAJuridica) Perguntar(ctx context.Context, tenant pgtype.UUID, p Pergunta) (string, error) {
	if strings.TrimSpace(p.Pergunta) == "" {
		return "", errPerguntaVazia
	}
	if s.Modelo == nil || !s.TemChave(ctx) {
		return "", &ErroIA{Motivo: motivoSemChave, causa: ia.ErrChaveRecusada}
	}
	if s.Teto.Estourado(ctx, tenant) {
		return "", &ErroIA{Motivo: motivoSemCredito, causa: errors.New("teto do mês")}
	}
	tarja := s.Tarja()
	ctxIA, cancelar := context.WithTimeout(ctx, prazoIA)
	defer cancelar()
	r, err := s.Modelo.Conversar(ctxIA, pedidoIAJuridica(p, tarja))
	s.Teto.Somar(ctx, tenant, r.Uso.CustoCentavos)
	slog.InfoContext(ctx, "ia jurídica: pergunta", "tenant_id", tenant.String(), "entrada", r.Uso.Entrada,
		"saida", r.Uso.Saida, "custo_centavos", r.Uso.CustoCentavos, "anexo", p.Anexo != "")
	if err != nil {
		return "", &ErroIA{Motivo: motivoDoErro(err), causa: err}
	}
	return tarja.Devolver(r.Texto), nil
}

// motivoDoErro segue ia.ErrChaveRecusada (401, 402, 403) e ia.ErrIndisponivel (429, 5xx); o resto é falha.
func motivoDoErro(err error) string {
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

package processo

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/ia"
)

// Motivos da IA que não respondeu (spec 055, cenários de falha), os mesmos do NM ONE (useProcessoIA.ts:5).
const (
	MotivoSemChave          = "sem_chave"
	MotivoSemCredito        = "sem_credito"
	MotivoChaveInvalida     = "chave_invalida"
	MotivoLimite            = "limite"
	MotivoRespostaInvalida  = "resposta_invalida"
	MotivoFalha             = "falha"
	semCreditoDoProvedor    = "status 402" // ia.erroDoStatus põe o status no erro
	prazoDoAssistente       = 60 * time.Second
	tituloDaIASemResposta   = "A IA não respondeu"
	errTextoRespostaSemJSON = "resposta sem JSON"
)

// Teto é o gasto de IA do mês do escritório (spec 023), montado no cmd/nm.
type Teto struct {
	Estourado func(ctx context.Context, tenant pgtype.UUID) bool
	Somar     func(ctx context.Context, tenant pgtype.UUID, centavos float64)
}

// Assistente é a IA que lê o processo ou a audiência e devolve um rascunho; nada é gravado, só o custo (spec 055).
type Assistente struct {
	Modelo   ia.Modelo
	TemChave func(ctx context.Context) bool
	Teto     Teto
}

// ErroIA é a análise que a IA não fez, com o motivo que a tela traduz.
type ErroIA struct {
	Motivo string
	causa  error
}

func (e *ErroIA) Error() string { return "ia do processo: " + e.Motivo + ": " + fmt.Sprint(e.causa) }
func (e *ErroIA) Unwrap() error { return e.causa }

// Pedido é a instrução fixa e o contexto do caso que vão à IA.
type Pedido struct {
	Onde      string // só para o log
	Instrucao string
	Contexto  string
	MaxTokens int
}

// PedirJSON confere chave e teto, chama a IA e lê o JSON da resposta em destino; o texto do caso não vai ao log.
func (a *Assistente) PedirJSON(ctx context.Context, tenant pgtype.UUID, p Pedido, destino any) error {
	if a.Modelo == nil || a.TemChave == nil || !a.TemChave(ctx) {
		return &ErroIA{Motivo: MotivoSemChave, causa: ia.ErrChaveRecusada}
	}
	if a.Teto.Estourado(ctx, tenant) {
		return &ErroIA{Motivo: MotivoSemCredito, causa: errors.New("teto do mês")}
	}
	ctxIA, cancelar := context.WithTimeout(ctx, prazoDoAssistente)
	defer cancelar()
	r, err := a.Modelo.Conversar(ctxIA, ia.Pedido{
		Modelo: ia.ModeloConversa, Estavel: p.Instrucao, MaxTokens: p.MaxTokens,
		Mensagens: []ia.Mensagem{{Papel: ia.PapelUsuario, Texto: p.Contexto}},
	})
	a.Teto.Somar(context.WithoutCancel(ctx), tenant, r.Uso.CustoCentavos)
	slog.InfoContext(ctx, "ia do processo: "+p.Onde, "tenant_id", tenant.String(), "entrada", r.Uso.Entrada,
		"saida", r.Uso.Saida, "custo_centavos", r.Uso.CustoCentavos)
	if err != nil {
		return &ErroIA{Motivo: motivoDoErro(err), causa: err}
	}
	if err := lerJSON(r.Texto, destino); err != nil {
		return &ErroIA{Motivo: MotivoRespostaInvalida, causa: err}
	}
	return nil
}

// lerJSON pega do primeiro "{" ao último "}": o modelo às vezes cerca o JSON de texto.
func lerJSON(texto string, destino any) error {
	ini, fim := strings.Index(texto, "{"), strings.LastIndex(texto, "}")
	if ini < 0 || fim < ini {
		return errors.New(errTextoRespostaSemJSON)
	}
	if err := json.Unmarshal([]byte(texto[ini:fim+1]), destino); err != nil {
		return fmt.Errorf("ler JSON da IA: %w", err)
	}
	return nil
}

// motivoDoErro segue ia.ErrChaveRecusada (401, 402, 403) e ia.ErrIndisponivel (429, 5xx); o resto é falha.
func motivoDoErro(err error) string {
	switch {
	case errors.Is(err, ia.ErrChaveRecusada) && strings.Contains(err.Error(), semCreditoDoProvedor):
		return MotivoSemCredito
	case errors.Is(err, ia.ErrChaveRecusada):
		return MotivoChaveInvalida
	case errors.Is(err, context.DeadlineExceeded):
		return MotivoFalha
	case errors.Is(err, ia.ErrIndisponivel):
		return MotivoLimite
	default:
		return MotivoFalha
	}
}

// ProblemaIA responde 503 com o motivo (contrato); o motivo é sempre uma constante do código.
func ProblemaIA(w http.ResponseWriter, motivo string) {
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(http.StatusServiceUnavailable)
	corpo := `{"status":503,"title":"` + tituloDaIASemResposta + `","motivo":` + strconv.Quote(motivo) + `}`
	_, _ = w.Write([]byte(corpo)) // cliente que já foi embora não é erro
}

// umDe devolve v quando está na lista, senão o padrão: a IA às vezes sai do enum pedido.
func umDe(v, padrao string, validos ...string) string {
	for _, x := range validos {
		if v == x {
			return v
		}
	}
	return padrao
}

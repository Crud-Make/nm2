package producao

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

// Limites do NM ONE (spec 034, item 20: MAX_HISTORICO e MAX_ANEXO) e prazo do cenário 29.
const (
	maxHistorico = 12
	maxAnexo     = 24000
	prazoIA      = 60 * time.Second // as buscas nos sites oficiais levam tempo (spec 093)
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

// TarjaDaPergunta abre a tarja do que a pessoa digita, que esconde também o nome cadastrado que os textos trazem, em qualquer
// caixa (minutas.TarjaDaPergunta; spec 115, item 12b).
type TarjaDaPergunta func(ctx context.Context, tenant pgtype.UUID, textos ...string) Tarjador

// IAJuridica é a conversa da tela com a IA (034-C); nada da conversa é guardado, só o custo (A DEFINIR 11).
// Banco e Nomes servem o Caco da Produção (spec 090): redigir lê a pasta e grava o rascunho.
type IAJuridica struct {
	Modelo        ia.Modelo
	TemChave      func(ctx context.Context) bool
	Teto          Teto
	Tarja         func() Tarjador // a dos documentos: redigir, reescrever e ajustar
	TarjaPergunta TarjaDaPergunta
	Banco         *pgxpool.Pool
	Nomes         Nomes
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

// RespostaIAJuridica é a resposta da tela: o texto real e os sites oficiais que a busca leu (spec 093, item 11).
type RespostaIAJuridica struct {
	Resposta                string     `json:"resposta"`
	Fontes                  []FonteWeb `json:"fontes"`
	PesquisaWebIndisponivel bool       `json:"pesquisaWebIndisponivel,omitempty"`
}

// Perguntar confere a pergunta, a chave e o teto, anonimiza pergunta, histórico e anexo, chama a IA com a busca nos
// sites oficiais e devolve o texto real com as fontes.
func (s *IAJuridica) Perguntar(ctx context.Context, tenant pgtype.UUID, p Pergunta) (RespostaIAJuridica, error) {
	if strings.TrimSpace(p.Pergunta) == "" {
		return RespostaIAJuridica{}, errPerguntaVazia
	}
	if s.Modelo == nil || !s.TemChave(ctx) {
		return RespostaIAJuridica{}, &ErroIA{Motivo: motivoSemChave, causa: ia.ErrChaveRecusada}
	}
	if s.Teto.Estourado(ctx, tenant) {
		return RespostaIAJuridica{}, &ErroIA{Motivo: motivoSemCredito, causa: errors.New("teto do mês")}
	}
	tarja := s.TarjaPergunta(ctx, tenant, digitado(p)...)
	ctxIA, cancelar := context.WithTimeout(ctx, prazoIA)
	defer cancelar()
	c, err := conversarOficial(ctxIA, s.Modelo, tenant, "ia jurídica", pedidoIAJuridica(p, tarja))
	s.Teto.Somar(context.WithoutCancel(ctx), tenant, c.Uso.CustoCentavos)
	slog.InfoContext(ctx, "ia jurídica: pergunta", "tenant_id", tenant.String(), "entrada", c.Uso.Entrada,
		"saida", c.Uso.Saida, "custo_centavos", c.Uso.CustoCentavos, "anexo", p.Anexo != "")
	if err != nil {
		return RespostaIAJuridica{}, &ErroIA{Motivo: motivoDoErro(err), causa: err}
	}
	return RespostaIAJuridica{Resposta: tarja.Devolver(c.Texto), Fontes: c.Fontes, PesquisaWebIndisponivel: c.Indisponivel}, nil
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

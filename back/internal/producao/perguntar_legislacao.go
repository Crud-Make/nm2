package producao

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/ia"
)

// Limites da Fundamentação (spec 034, itens 13 a 17).
const (
	minPergunta       = 4
	maxPergunta       = 1000
	maxArtigos        = 8
	maxTextoNaIA      = 2200
	prazoFundamentar  = 30 * time.Second
	maxTokensResposta = 1500
)

// Motivos de a IA não ter respondido (motivoIA do contrato; IaJuridicaTab.tsx:35 do NM ONE).
// MotivoSemChave cobre todo ia.ErrChaveRecusada: chave ausente, recusada (401, 403) ou sem crédito no
// provedor (402), que o pacote ia não separa. MotivoTeto é só o teto de gasto do tenant, antes de chamar a IA.
const (
	MotivoSemChave = "chave_invalida"
	MotivoTeto     = "sem_credito"
	MotivoLimite   = "limite"
	MotivoFalha    = "falha"
)

// RespostaNaoEncontrei é a resposta sem artigo, sem chamar a IA (item 16).
const RespostaNaoEncontrei = "Não encontrei nenhum artigo sobre isso na legislação carregada. Tente outras palavras, " +
	"ou verifique se a norma que você procura já foi carregada."

// ErrPerguntaCurta é a pergunta com menos de 4 caracteres (item 13).
var ErrPerguntaCurta = errors.New("pergunta com menos de 4 caracteres")

// MensagemPerguntaCurta é o texto da tela para ErrPerguntaCurta (legislacao-perguntar do NM ONE).
const MensagemPerguntaCurta = "Escreva a pergunta com um pouco mais de detalhe."

// ErrPerguntaLonga é a pergunta acima de 1.000 caracteres (contrato).
var ErrPerguntaLonga = errors.New("pergunta acima de 1.000 caracteres")

// Teto é o gasto de IA do mês do escritório (spec 023), que mora no módulo agente.
type Teto struct {
	Estourado func(ctx context.Context, tenant pgtype.UUID) bool
	Somar     func(ctx context.Context, tenant pgtype.UUID, centavos float64)
}

// Fundamentador responde à pergunta só com os artigos do banco (spec 034-B).
type Fundamentador struct {
	banco  Banco
	modelo ia.Modelo
	teto   Teto
	emb    Embedder
}

// NovoFundamentador monta o caso de uso; o modelo usa a chave da plataforma (spec 025).
func NovoFundamentador(b Banco, modelo ia.Modelo, teto Teto) *Fundamentador {
	return &Fundamentador{banco: b, modelo: modelo, teto: teto}
}

// Embedando liga a busca por sentido (spec 054, item 8); sem ele a Fundamentação busca só por palavra.
func (f *Fundamentador) Embedando(emb Embedder) *Fundamentador {
	f.emb = emb
	return f
}

// ArtigoEncontrado é o schema ArtigoLegislacao do contrato.
type ArtigoEncontrado struct {
	Norma  string `json:"norma"`
	Numero string `json:"numero"`
	Texto  string `json:"texto"`
}

// RespostaLegislacao é o schema RespostaLegislacao do contrato.
type RespostaLegislacao struct {
	EncontrouArtigos bool               `json:"encontrouArtigos"`
	Artigos          []ArtigoEncontrado `json:"artigos"`
	Resposta         string             `json:"resposta,omitempty"`
	MotivoIA         string             `json:"motivoIA,omitempty"`
}

// Perguntar busca até 8 artigos e pede a resposta à IA; a busca nunca se perde por causa da IA (item 17).
func (f *Fundamentador) Perguntar(ctx context.Context, tenant pgtype.UUID, pergunta, norma string) (RespostaLegislacao, error) {
	pergunta = strings.TrimSpace(pergunta)
	switch n := utf8.RuneCountInString(pergunta); {
	case n < minPergunta:
		return RespostaLegislacao{}, ErrPerguntaCurta
	case n > maxPergunta:
		return RespostaLegislacao{}, ErrPerguntaLonga
	}
	linhas, err := buscarArtigos(ctx, f.banco, f.emb, pergunta, norma, maxArtigos)
	if err != nil {
		return RespostaLegislacao{}, err
	}
	res := RespostaLegislacao{Artigos: make([]ArtigoEncontrado, 0, len(linhas))}
	for _, l := range linhas {
		res.Artigos = append(res.Artigos, ArtigoEncontrado{Norma: l.Norma, Numero: l.Numero, Texto: l.Texto})
	}
	if len(res.Artigos) == 0 {
		res.Resposta = RespostaNaoEncontrei
		slog.InfoContext(ctx, "legislacao.consultada.v1", "tenant_id", tenant.String(), "encontrou", false, "artigos", 0)
		return res, nil
	}
	res.EncontrouArtigos = true
	res.Resposta, res.MotivoIA = f.responder(ctx, tenant, pergunta, res.Artigos)
	slog.InfoContext(ctx, "legislacao.consultada.v1", "tenant_id", tenant.String(), "encontrou", true,
		"artigos", len(res.Artigos), "ia", res.MotivoIA == "")
	return res, nil
}

// responder confere o teto, chama a IA sem transação aberta e soma o gasto, inclusive da chamada que falhou.
func (f *Fundamentador) responder(ctx context.Context, tenant pgtype.UUID, pergunta string, artigos []ArtigoEncontrado) (string, string) {
	if f.teto.Estourado(ctx, tenant) {
		return "", MotivoTeto
	}
	ctxIA, cancelar := context.WithTimeout(ctx, prazoFundamentar)
	defer cancelar()
	r, err := f.modelo.Conversar(ctxIA, pedidoFundamentacao(pergunta, artigos))
	f.teto.Somar(context.WithoutCancel(ctx), tenant, r.Uso.CustoCentavos)
	// Registro de uso sem texto (spec 034, "Dados"): só tokens e custo.
	slog.InfoContext(ctx, "fundamentacao_uso_ia", "tenant_id", tenant.String(), "tokens_entrada", r.Uso.Entrada,
		"tokens_saida", r.Uso.Saida, "custo_centavos", r.Uso.CustoCentavos, "ok", err == nil)
	switch {
	case errors.Is(err, ia.ErrChaveRecusada):
		return "", MotivoSemChave
	case errors.Is(err, ia.ErrIndisponivel), errors.Is(err, context.DeadlineExceeded):
		return "", MotivoLimite
	case err != nil:
		slog.WarnContext(ctx, "producao: fundamentação sem resposta", "tenant_id", tenant.String(), "erro", err)
		return "", MotivoFalha
	case strings.TrimSpace(r.Texto) == "":
		return "", MotivoFalha
	}
	return strings.TrimSpace(r.Texto), ""
}

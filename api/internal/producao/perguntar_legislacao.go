package producao

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

// Limites da Fundamentação (spec 034, itens 13 a 17).
const (
	minPergunta       = 4
	maxPergunta       = 1000
	maxArtigos        = 8
	maxTextoNaIA      = 2200
	prazoFundamentar  = 60 * time.Second // as buscas nos sites oficiais levam tempo (spec 093)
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

// RespostaNaoEncontrei é a resposta sem artigo no banco quando a IA não pôde responder pelos sites oficiais (item 16;
// spec 093, item 12).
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
	tarja  TarjaDaPergunta
}

// NovoFundamentador monta o caso de uso; o modelo usa a chave da plataforma (spec 025).
func NovoFundamentador(b Banco, modelo ia.Modelo, teto Teto) *Fundamentador {
	return &Fundamentador{banco: b, modelo: modelo, teto: teto}
}

// Tarjando esconde o dado pessoal da pergunta antes da IA, da busca na web e do vetor (spec 093, item 9; spec 115, item 12b).
func (f *Fundamentador) Tarjando(t TarjaDaPergunta) *Fundamentador {
	f.tarja = t
	return f
}

// abrirTarja devolve a tarja desta pergunta; sem Tarjando (testes), o texto passa igual.
func (f *Fundamentador) abrirTarja(ctx context.Context, tenant pgtype.UUID, pergunta string) Tarjador {
	if f.tarja == nil {
		return semTarja{}
	}
	return f.tarja(ctx, tenant, pergunta)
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
	Fontes           []FonteWeb         `json:"fontes"`
	MotivoIA         string             `json:"motivoIA,omitempty"`
}

// Perguntar busca até 8 artigos e pede a resposta à IA com a busca nos sites oficiais; sem artigo no banco, a IA
// responde só pelos sites oficiais (spec 093, item 12). A busca nunca se perde por causa da IA (item 17).
func (f *Fundamentador) Perguntar(ctx context.Context, tenant pgtype.UUID, pergunta, norma string) (RespostaLegislacao, error) {
	pergunta = strings.TrimSpace(pergunta)
	switch n := utf8.RuneCountInString(pergunta); {
	case n < minPergunta:
		return RespostaLegislacao{}, ErrPerguntaCurta
	case n > maxPergunta:
		return RespostaLegislacao{}, ErrPerguntaLonga
	}
	tarja := f.abrirTarja(ctx, tenant, pergunta)
	linhas, err := buscarArtigos(ctx, f.banco, pergunta, norma, vetorDa(ctx, f.emb, tarja.Tarjar(pergunta)), maxArtigos)
	if err != nil {
		return RespostaLegislacao{}, err
	}
	res := RespostaLegislacao{Artigos: make([]ArtigoEncontrado, 0, len(linhas)), Fontes: []FonteWeb{}}
	for _, l := range linhas {
		res.Artigos = append(res.Artigos, ArtigoEncontrado{Norma: l.Norma, Numero: l.Numero, Texto: l.Texto})
	}
	res.EncontrouArtigos = len(res.Artigos) > 0
	res.Resposta, res.Fontes, res.MotivoIA = f.responder(ctx, tenant, tarja, pergunta, res.Artigos)
	if !res.EncontrouArtigos && res.MotivoIA != "" {
		// Sem artigo e sem IA (sem chave, teto, falha): o "não encontrei" de hoje (spec 034, item 16).
		res.Resposta, res.MotivoIA = RespostaNaoEncontrei, ""
	}
	slog.InfoContext(ctx, "legislacao.consultada.v1", "tenant_id", tenant.String(), "encontrou", res.EncontrouArtigos,
		"artigos", len(res.Artigos), "fontes", len(res.Fontes), "ia", res.MotivoIA == "")
	return res, nil
}

// responder confere o teto, chama a IA sem transação aberta e soma o gasto, inclusive da chamada que falhou.
func (f *Fundamentador) responder(ctx context.Context, tenant pgtype.UUID, tarja Tarjador, pergunta string, artigos []ArtigoEncontrado) (string, []FonteWeb, string) {
	semFontes := []FonteWeb{}
	if f.teto.Estourado(ctx, tenant) {
		return "", semFontes, MotivoTeto
	}
	ctxIA, cancelar := context.WithTimeout(ctx, prazoFundamentar)
	defer cancelar()
	c, err := conversarOficial(ctxIA, f.modelo, tenant, "fundamentação", pedidoFundamentacao(tarja.Tarjar(pergunta), artigos))
	f.teto.Somar(context.WithoutCancel(ctx), tenant, c.Uso.CustoCentavos)
	// Registro de uso sem texto (spec 034, "Dados"): só tokens e custo.
	slog.InfoContext(ctx, "fundamentacao_uso_ia", "tenant_id", tenant.String(), "tokens_entrada", c.Uso.Entrada,
		"tokens_saida", c.Uso.Saida, "custo_centavos", c.Uso.CustoCentavos, "ok", err == nil)
	switch {
	case errors.Is(err, ia.ErrChaveRecusada):
		return "", semFontes, MotivoSemChave
	case errors.Is(err, ia.ErrIndisponivel), errors.Is(err, context.DeadlineExceeded):
		return "", semFontes, MotivoLimite
	case err != nil:
		slog.WarnContext(ctx, "producao: fundamentação sem resposta", "tenant_id", tenant.String(), "erro", err)
		return "", semFontes, MotivoFalha
	case strings.TrimSpace(c.Texto) == "":
		return "", semFontes, MotivoFalha
	}
	return strings.TrimSpace(tarja.Devolver(c.Texto)), c.Fontes, ""
}

// semTarja é o Fundamentador sem Tarjando (testes): o texto passa igual.
type semTarja struct{}

func (semTarja) Tarjar(t string) string   { return t }
func (semTarja) Devolver(t string) string { return t }

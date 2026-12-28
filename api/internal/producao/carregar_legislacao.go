package producao

import (
	"context"
	"errors"
	"fmt"
	"html"
	"io"
	"log/slog"
	"net/http"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/plataforma/embedding"
	"github.com/Crud-Make/nm2/api/internal/producao/internal/db"
)

// Limites da carga (spec 034, item 18; legislacao-sincronizar/index.ts do NM ONE).
const (
	maxTextoArtigo       = 12000 // artigo gigante (art. 5º da CF) entra cortado
	minTextoArtigo       = 40    // "Art. 1º" solto no índice da lei não é artigo
	prazoDaFonte         = 60 * time.Second
	maximoDaFonte        = int64(32 << 20)
	userAgentDaCarga     = "Mozilla/5.0 (compatible; NM2-Fundamentacao/1.0)" // sem o Mozilla/5.0 o Planalto derruba a conexão
	hostDaFonte          = "www.planalto.gov.br"
	maxRedirecionamentos = 10
)

// ErrSemArtigos é a fonte que mudou de formato: nenhum artigo reconhecido, as normas antigas ficam (Riscos).
var ErrSemArtigos = errors.New("nenhum artigo reconhecido no texto da fonte")

var (
	reScriptStyle = regexp.MustCompile(`(?is)<(script|style)\b.*?</(script|style)>`)
	reQuebra      = regexp.MustCompile(`(?i)</?(p|br|div|tr)\b[^>]*>`)
	reTag         = regexp.MustCompile(`<[^>]+>`)
	reEspaco      = regexp.MustCompile(`[ \t\x{00A0}]+`)
	reLinhaVazia  = regexp.MustCompile(`\n\s*\n+`)
	reInicioArt   = regexp.MustCompile(`Art\.\s*\d`)
	reNumeroArt   = regexp.MustCompile(`^Art\.\s*(\d+(?:-[A-Z])?)`)
)

// Fonte baixa o HTML oficial da norma (planalto.gov.br).
type Fonte struct {
	Client *http.Client
}

// Artigo é um artigo separado do texto corrido da lei.
type Artigo struct {
	Numero string
	Ordem  int32
	Texto  string
}

// CarregarLegislacao baixa, separa, grava e embeda cada norma; uma norma que falha não para as outras.
// Com todas=false, só a norma ainda não carregada (carregada_em nulo) vai à fonte; as outras só completam o embedding.
func CarregarLegislacao(ctx context.Context, pool *pgxpool.Pool, f Fonte, emb Embedder, todas bool) error {
	q := db.New(pool)
	normas, err := q.NormasParaCarregar(ctx)
	if err != nil {
		return fmt.Errorf("normas para carregar: %w", err)
	}
	carregadas := map[pgtype.UUID]bool{}
	if !todas {
		estado, err := q.ListarNormas(ctx)
		if err != nil {
			return fmt.Errorf("estado das normas: %w", err)
		}
		for _, e := range estado {
			carregadas[e.ID] = e.CarregadaEm.Valid
		}
	}
	var falhas []error
	for _, n := range normas {
		if err := carregarNorma(ctx, pool, f, emb, n, !carregadas[n.ID]); err != nil {
			slog.WarnContext(ctx, "producao: carregar norma", "norma", n.Apelido, "erro", err)
			falhas = append(falhas, fmt.Errorf("norma %s: %w", n.Apelido, err))
		}
	}
	return errors.Join(falhas...)
}

// carregarNorma baixa (se baixar) e embeda; a falha fica na norma para o painel e os artigos anteriores ficam (spec 054,
// itens 2 e 7). Sem chave de embedding não é falha do job: os artigos ficam só com a busca por palavra.
func carregarNorma(ctx context.Context, pool *pgxpool.Pool, f Fonte, emb Embedder, n db.NormasParaCarregarRow, baixar bool) error {
	if baixar {
		pagina, err := f.baixar(ctx, n.UrlFonte)
		if err == nil {
			err = GravarNorma(ctx, pool, n.ID, FatiarArtigos(LimparHTML(pagina)))
		}
		if err != nil {
			registrarErroCarga(ctx, pool, n.ID, motivoDaFalha(err))
			return err
		}
	}
	err := EmbedarNorma(ctx, pool, emb, n.ID)
	switch {
	case errors.Is(err, embedding.ErrSemChave):
		registrarErroCarga(ctx, pool, n.ID, AvisoSemChaveEmbedding)
		return nil
	case err != nil:
		registrarErroCarga(ctx, pool, n.ID, motivoDaFalha(err))
		return err
	}
	return nil
}

// GravarNorma grava os artigos de uma norma numa transação; carregada_em só no fim (spec 034, "Corridas").
func GravarNorma(ctx context.Context, pool *pgxpool.Pool, id pgtype.UUID, artigos []Artigo) error {
	if len(artigos) == 0 {
		return ErrSemArtigos
	}
	return pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		q := db.New(tx)
		for _, a := range artigos {
			if err := q.GravarArtigo(ctx, db.GravarArtigoParams{NormaID: id, Numero: a.Numero, Ordem: a.Ordem, Texto: a.Texto, HashTexto: hashTexto(a.Texto)}); err != nil {
				return fmt.Errorf("gravar artigo: %w", err)
			}
		}
		if err := q.ApagarArtigosAlemDe(ctx, db.ApagarArtigosAlemDeParams{NormaID: id, Total: artigos[len(artigos)-1].Ordem + 1}); err != nil {
			return fmt.Errorf("apagar artigos que saíram: %w", err)
		}
		if err := q.MarcarNormaCarregada(ctx, id); err != nil {
			return fmt.Errorf("marcar norma carregada: %w", err)
		}
		return nil
	})
}

func (f Fonte) baixar(ctx context.Context, url string) (string, error) {
	ctx, cancelar := context.WithTimeout(ctx, prazoDaFonte)
	defer cancelar()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", fmt.Errorf("montar pedido à fonte: %w", err)
	}
	req.Header.Set("User-Agent", userAgentDaCarga)
	resp, err := f.Client.Do(req)
	if err != nil {
		return "", fmt.Errorf("baixar da fonte: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("fonte respondeu %d", resp.StatusCode)
	}
	corpo, err := io.ReadAll(io.LimitReader(resp.Body, maximoDaFonte))
	if err != nil {
		return "", fmt.Errorf("ler da fonte: %w", err)
	}
	return decodificar(corpo), nil
}

// decodificar aceita UTF-8; o resto é ISO-8859-1 (o Planalto), em que cada byte é a própria runa.
func decodificar(b []byte) string {
	if utf8.Valid(b) {
		return string(b)
	}
	r := make([]rune, len(b))
	for i, c := range b {
		r[i] = rune(c)
	}
	return string(r)
}

// LimparHTML tira tags, scripts e entidades e deixa uma linha por parágrafo.
func LimparHTML(s string) string {
	s = reScriptStyle.ReplaceAllString(s, " ")
	s = reQuebra.ReplaceAllString(s, "\n")
	s = html.UnescapeString(reTag.ReplaceAllString(s, " "))
	s = reEspaco.ReplaceAllString(s, " ")
	return strings.TrimSpace(reLinhaVazia.ReplaceAllString(s, "\n"))
}

// FatiarArtigos separa do "Art. N" até o próximo; a ordem é a posição na lei.
func FatiarArtigos(texto string) []Artigo {
	inicios := reInicioArt.FindAllStringIndex(texto, -1)
	var artigos []Artigo
	var ordem int32
	for i, ini := range inicios {
		fim := len(texto)
		if i+1 < len(inicios) {
			fim = inicios[i+1][0]
		}
		corpo := strings.TrimSpace(texto[ini[0]:fim])
		m := reNumeroArt.FindStringSubmatch(corpo)
		if m == nil || len(corpo) < minTextoArtigo {
			continue
		}
		artigos = append(artigos, Artigo{Numero: "Art. " + m[1], Ordem: ordem, Texto: cortar(corpo, maxTextoArtigo)})
		ordem++
	}
	return artigos
}

// cortar limita em caracteres (runas), nunca no meio de um caractere.
func cortar(s string, maximo int) string {
	if utf8.RuneCountInString(s) <= maximo {
		return s
	}
	return string([]rune(s)[:maximo])
}

// ClientePlanalto segue redirecionamento só dentro do host oficial da fonte.
func ClientePlanalto() *http.Client {
	return &http.Client{CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if req.URL.Scheme != "https" || req.URL.Host != hostDaFonte {
			return fmt.Errorf("redirecionamento para fora da fonte: %s", req.URL.Host)
		}
		if len(via) >= maxRedirecionamentos {
			return errors.New("redirecionamentos demais na fonte")
		}
		return nil
	}}
}

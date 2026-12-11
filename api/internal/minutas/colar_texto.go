package minutas

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/minutas/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Origens do documento do processo (spec 056, itens 15 e 16) e o mime do texto guardado em disco.
const (
	origemPDF   = "pdf"
	origemTexto = "texto"
	origemLink  = "link"
	mimeTexto   = "text/plain; charset=utf-8"
)

// Tetos do texto colado (x-limites e spec 056-C1): 600 mil caracteres, o teto do texto do processo.
const (
	corpoMaxTexto = 2621440
	textoMaximo   = 600000
	tituloMaximo  = 160
)

// errTextoVazio: só espaços ou com byte nulo não é documento.
var errTextoVazio = errors.New("texto vazio ou com byte nulo")

// documentoPronto é o texto que já entra lido: o colado ou o de uma página.
type documentoPronto struct {
	contato pgtype.UUID
	origem  string
	titulo  string
	url     string
	texto   string
}

// guardarTextoPronto grava o texto em disco como os outros arquivos e a linha já pronta; o mesmo texto no mesmo
// contato (sha256) devolve o documento que já existe.
func (a *Arquivos) guardarTextoPronto(ctx context.Context, quem sessao.Identidade, d documentoPronto) (db.ArquivoMinuta, error) {
	t, err := a.disco.gravar(quem.TenantID.String(), strings.NewReader(d.texto))
	if err != nil {
		return db.ArquivoMinuta{}, err
	}
	var arq db.ArquivoMinuta
	var fixado bool
	err = pgx.BeginFunc(ctx, a.pool, func(tx pgx.Tx) error {
		q := db.New(tx)
		if arq, err = q.CriarArquivo(ctx, paramsDocumento(quem, d, mimeTexto, t)); err != nil {
			return fmt.Errorf("gravar documento: %w", err)
		}
		if fixado, err = a.fixarNovo(t, arq); err != nil {
			return err
		}
		if arq.Estado != arqExtraindo {
			return nil
		}
		arq, err = q.MarcarExtracao(ctx, db.MarcarExtracaoParams{Estado: arqPronto, Texto: d.texto, TenantID: arq.TenantID, ID: arq.ID})
		if err != nil {
			return fmt.Errorf("marcar documento pronto: %w", err)
		}
		return nil
	})
	a.desfazerFixado(ctx, fixado, arq, err)
	a.disco.descartar(t)
	if violouFK(err) {
		return db.ArquivoMinuta{}, errContatoAlheio
	}
	return arq, err
}

// paramsDocumento monta a linha do documento do processo; o nome mostrado é o título.
func paramsDocumento(quem sessao.Identidade, d documentoPronto, mime string, t temporario) db.CriarArquivoParams {
	return db.CriarArquivoParams{
		TenantID: quem.TenantID, ContatoID: d.contato, Tipo: tipoProcesso, NomeArquivo: nomeArquivoSeguro(d.titulo),
		Mime: mime, Tamanho: t.tamanho, Sha256: t.soma, CriadoPor: quem.UsuarioID,
		Origem: pgtype.Text{String: d.origem, Valid: true}, Titulo: pgtype.Text{String: d.titulo, Valid: d.titulo != ""},
		Url: pgtype.Text{String: d.url, Valid: d.url != ""},
	}
}

// validarTextoColado aplica o teto e recusa o texto que é só espaço ou traz byte nulo.
func validarTextoColado(titulo, texto string) (string, error) {
	titulo = strings.TrimSpace(titulo)
	n := utf8.RuneCountInString(titulo)
	if n == 0 || n > tituloMaximo || utf8.RuneCountInString(texto) > textoMaximo {
		return "", errTextoForaDoTamanho
	}
	if strings.TrimSpace(texto) == "" || strings.ContainsRune(texto, 0) {
		return "", errTextoVazio
	}
	if temControle(titulo) {
		return "", errTituloInvalido
	}
	return titulo, nil
}

// Recusas do texto colado: título de 1 a 160 caracteres, texto até 600 mil, título sem caractere de controle.
var (
	errTextoForaDoTamanho = errors.New("texto fora do tamanho")
	errTituloInvalido     = errors.New("título com caractere de controle")
)

// colarTexto é o POST /v1/contatos/{id}/documentos-minuta/texto.
func (a *Arquivos) colarTexto(w http.ResponseWriter, r *http.Request) {
	_, contatoID, ok := a.contatoDaRota(w, r)
	if !ok {
		return
	}
	var c struct {
		Titulo            string      `json:"titulo"`
		Texto             string      `json:"texto"`
		ChaveIdempotencia pgtype.UUID `json:"chaveIdempotencia"`
		Origem            string      `json:"origem"` // natjus ou pncp: o resultado escolhido de uma fonte pública (066-J)
		URL               string      `json:"url"`
	}
	if !lerJSONEstrito(w, r, &c) || !chaveValida(w, c.ChaveIdempotencia) {
		return
	}
	origem, ok := origensTexto[c.Origem]
	if !ok || !urlDaFonteValida(c.URL) {
		recusarArquivo(w, "Origem inválida", "a origem é natjus ou pncp e o endereço é http(s) até 2048 caracteres")
		return
	}
	titulo, err := validarTextoColado(c.Titulo, c.Texto)
	switch {
	case errors.Is(err, errTextoVazio):
		recusarArquivo(w, "Texto vazio", "cole um texto com conteúdo; só espaços ou caractere nulo não valem")
		return
	case errors.Is(err, errTituloInvalido):
		recusarArquivo(w, "Título inválido", "o título não pode ter caractere de controle")
		return
	case err != nil:
		recusarArquivo(w, "Texto fora do tamanho", "o título vai de 1 a 160 caracteres e o texto até 600 mil")
		return
	}
	quem, _ := sessao.Ler(r.Context())
	arq, err := a.guardarTextoPronto(r.Context(), quem, documentoPronto{contato: contatoID, origem: origem, titulo: titulo, url: c.URL, texto: c.Texto})
	responderDocumento(w, r, arq, err)
}

// origensTexto: sem origem é o texto colado; natjus e pncp vêm das buscas de fonte pública (spec 066-J).
var origensTexto = map[string]string{"": origemTexto, "natjus": "natjus", "pncp": "pncp"}

// urlDaFonteValida: vazia, ou http(s) com host e até 2048 caracteres (só mostrada no "Veio de", nunca baixada).
func urlDaFonteValida(s string) bool {
	if s == "" {
		return true
	}
	u, err := url.Parse(s)
	return err == nil && len(s) <= 2048 && (u.Scheme == "http" || u.Scheme == "https") && u.Host != ""
}

// responderDocumento fecha as rotas de documento: 201, 404 do contato alheio ou 500 sem detalhe.
func responderDocumento(w http.ResponseWriter, r *http.Request, arq db.ArquivoMinuta, err error) {
	if errors.Is(err, errContatoAlheio) {
		sessao.Problema(w, http.StatusNotFound, "contato nao encontrado")
		return
	}
	if err != nil {
		erroInternoArquivo(w, r, "guardar documento", err)
		return
	}
	escreverJSONArquivos(w, http.StatusCreated, paraJSON(arq))
}

package minutas

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"path"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/riverqueue/river"

	"github.com/Crud-Make/nm2/back/internal/minutas/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// corpoMaxLink é o x-limites do POST .../documentos-minuta/link.
const corpoMaxLink = 8192

// errTituloDoLink: título da página (ou nome do arquivo no endereço) com NUL ou caractere de controle.
var errTituloDoLink = recusarLink("Título inválido", "o título da página tem caractere de controle")

// baixarLink baixa a página ou o PDF e guarda como documento do processo: página vira texto pronto na hora, PDF segue
// para a extração de hoje. Link recusado (rede interna, fora do ar, tipo, tamanho, sem texto) não grava nada.
func (a *Arquivos) baixarLink(ctx context.Context, fila *river.Client[pgx.Tx], quem sessao.Identidade, d documentoPronto) (db.ArquivoMinuta, error) {
	b, err := a.link.baixar(ctx, d.url)
	if err != nil {
		return db.ArquivoMinuta{}, err
	}
	if b.mime == mimePDF {
		return a.guardarPDFDoLink(ctx, fila, quem, d, b.corpo)
	}
	p := lerPaginaHTML(b.corpo)
	if p.texto == "" {
		return db.ArquivoMinuta{}, recusarLink("Página sem texto", "a página não tem texto")
	}
	if utf8.RuneCountInString(p.texto) > textoMaximo {
		return db.ArquivoMinuta{}, recusarLink("Link grande demais", "a página é grande demais")
	}
	d.titulo, d.texto = tituloDoLink(p.titulo, d.url), p.texto
	if temControle(d.titulo) {
		return db.ArquivoMinuta{}, errTituloDoLink
	}
	return a.guardarTextoPronto(ctx, quem, d)
}

func (a *Arquivos) guardarPDFDoLink(ctx context.Context, fila *river.Client[pgx.Tx], quem sessao.Identidade, d documentoPronto, pdf []byte) (db.ArquivoMinuta, error) {
	d.titulo = tituloDoLink("", d.url)
	if temControle(d.titulo) {
		return db.ArquivoMinuta{}, errTituloDoLink
	}
	t, err := a.disco.gravar(quem.TenantID.String(), bytes.NewReader(pdf))
	if err != nil {
		return db.ArquivoMinuta{}, err
	}
	return a.guardarArquivo(ctx, fila, paramsDocumento(quem, d, mimePDF, t), t, nil)
}

// tituloDoLink: o <title> da página; sem ele, o último pedaço do caminho ou o domínio.
func tituloDoLink(titulo, bruta string) string {
	if titulo == "" {
		u, _ := url.Parse(bruta) // já validada no download
		titulo = u.Hostname()
		if base := path.Base(u.Path); base != "." && base != "/" {
			titulo = base
		}
	}
	r := []rune(titulo)
	return string(r[:min(len(r), tituloMaximo)])
}

// baixarLinkHTTP é o POST /v1/contatos/{id}/documentos-minuta/link; o 422 diz o motivo e nada fica gravado.
func (a *Arquivos) baixarLinkHTTP(fila *river.Client[pgx.Tx]) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		_, contatoID, ok := a.contatoDaRota(w, r)
		if !ok {
			return
		}
		var c struct {
			URL               string      `json:"url"`
			ChaveIdempotencia pgtype.UUID `json:"chaveIdempotencia"`
		}
		if !lerJSONEstrito(w, r, &c) || !chaveValida(w, c.ChaveIdempotencia) {
			return
		}
		if c.URL = strings.TrimSpace(c.URL); c.URL == "" || len(c.URL) > 2048 {
			recusarArquivo(w, "Link não aceito", "informe um endereço de até 2048 caracteres")
			return
		}
		quem, _ := sessao.Ler(r.Context())
		arq, err := a.baixarLink(r.Context(), fila, quem, documentoPronto{contato: contatoID, origem: origemLink, url: c.URL})
		if recusa, ok := errors.AsType[*linkRecusadoError](err); ok {
			recusarArquivo(w, recusa.titulo, recusa.detalhe)
			return
		}
		responderDocumento(w, r, arq, err)
	}
}

// lerJSONEstrito é o lerJSON com additionalProperties: false do contrato.
func lerJSONEstrito(w http.ResponseWriter, r *http.Request, destino any) bool {
	d := json.NewDecoder(r.Body)
	d.DisallowUnknownFields()
	err := d.Decode(destino)
	if _, grande := errors.AsType[*http.MaxBytesError](err); grande {
		sessao.Problema(w, http.StatusRequestEntityTooLarge, "corpo grande demais")
		return false
	}
	if err != nil {
		sessao.Problema(w, http.StatusBadRequest, "json invalido")
		return false
	}
	return true
}

// chaveValida: a chaveIdempotencia é obrigatória e uuid; a repetição em si cai no sha256 do conteúdo.
func chaveValida(w http.ResponseWriter, chave pgtype.UUID) bool {
	if !chave.Valid {
		sessao.Problema(w, http.StatusBadRequest, "chaveIdempotencia obrigatoria")
	}
	return chave.Valid
}

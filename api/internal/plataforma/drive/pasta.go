package drive

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// TamanhoMaximo é o limite do upload da base de conhecimento (200 MB, conhecimento/fontes_http.go); acima disso o
// arquivo nem é baixado, e o binário sem tamanho é cortado na leitura.
const TamanhoMaximo = 25 << 20 // VPS de 2 GB: 200 MB em memória derrubou o servidor (16/12/2026)

// exportar diz como cada arquivo nativo do Google sai do Drive; o que não está aqui (formulário, desenho, mapa) é pulado
// (https://developers.google.com/workspace/drive/api/guides/ref-export-formats).
var exportar = map[string]string{
	"application/vnd.google-apps.document":     "text/markdown",
	"application/vnd.google-apps.spreadsheet":  "text/csv",
	"application/vnd.google-apps.presentation": "text/plain",
	"application/vnd.google-apps.drawing":      "image/png", // a base lê imagem (conhecimento/midia.go)
}

const tipoPasta = "application/vnd.google-apps.folder"

// Arquivo é um item do files.list (https://developers.google.com/workspace/drive/api/reference/rest/v3/files/list).
type Arquivo struct {
	ID           string    `json:"id"`
	Nome         string    `json:"name"`
	Mime         string    `json:"mimeType"`
	ModificadoEm time.Time `json:"modifiedTime"`
	Tamanho      string    `json:"size"` // int64 em string; ausente no Docs nativo
	Pais         []string  `json:"parents"`
	Lixeira      bool      `json:"trashed"`
	Atalho       struct {
		Alvo     string `json:"targetId"`
		AlvoMime string `json:"targetMimeType"`
	} `json:"shortcutDetails"`
}

// Nativo diz se é Docs, Planilhas ou Apresentações (vai por export).
func (a Arquivo) Nativo() bool { return strings.HasPrefix(a.Mime, "application/vnd.google-apps.") }

// MotivoDoPulo diz por que Importavel recusou o arquivo.
func (a Arquivo) MotivoDoPulo() string {
	if a.Nativo() {
		return "tipo do Google sem exportação (" + a.Mime + ")"
	}
	return "acima de 25 MB (" + a.Mime + ")"
}

// Importavel diz se o arquivo pode ir para a base: nativo exportável ou binário até 25 MB. Binário sem tamanho
// vai para o download, que corta em TamanhoMaximo.
func (a Arquivo) Importavel() bool {
	if a.Nativo() {
		return exportar[a.Mime] != ""
	}
	n, err := strconv.ParseInt(a.Tamanho, 10, 64)
	return err != nil || n <= TamanhoMaximo
}

// Pasta é a sessão da Drive API de um escritório.
type Pasta struct {
	http *http.Client
	api  string
}

// Endereco devolve o e-mail da conta (https://developers.google.com/workspace/drive/api/reference/rest/v3/about/get).
func (p *Pasta) Endereco(ctx context.Context) (string, error) {
	var r struct {
		User struct {
			EmailAddress string `json:"emailAddress"`
		} `json:"user"`
	}
	if err := p.json(ctx, "/about?fields=user(emailAddress)", &r); err != nil {
		return "", err
	}
	return r.User.EmailAddress, nil
}

// Alterados lista até limite arquivos (não pastas, fora da lixeira) modificados depois de desde, do mais antigo ao mais novo.
func (p *Pasta) Alterados(ctx context.Context, desde time.Time, limite int) ([]Arquivo, error) {
	q := url.Values{
		"q":        {fmt.Sprintf("trashed = false and mimeType != '%s' and modifiedTime > '%s'", tipoPasta, desde.UTC().Format(time.RFC3339Nano))},
		"orderBy":  {"modifiedTime"},
		"pageSize": {strconv.Itoa(limite)},
		"fields":   {"files(id,name,mimeType,modifiedTime,size,parents)"},
	}
	var r struct {
		Files []Arquivo `json:"files"`
	}
	if err := p.json(ctx, "/files?"+q.Encode(), &r); err != nil {
		return nil, err
	}
	return r.Files, nil
}

// Arquivo lê um item pelo id (https://developers.google.com/workspace/drive/api/reference/rest/v3/files/get).
func (p *Pasta) Arquivo(ctx context.Context, id string) (Arquivo, error) {
	var a Arquivo
	err := p.json(ctx, "/files/"+url.PathEscape(id)+"?supportsAllDrives=true&fields=id,name,mimeType,modifiedTime,size,parents,trashed", &a)
	return a, err
}

// Pai devolve nome e pais de uma pasta, para montar o caminho (files.get).
func (p *Pasta) Pai(ctx context.Context, id string) (nome string, pais []string, err error) {
	var r struct {
		Nome string   `json:"name"`
		Pais []string `json:"parents"`
	}
	if err := p.json(ctx, "/files/"+url.PathEscape(id)+"?fields=name,parents", &r); err != nil {
		return "", nil, err
	}
	return r.Nome, r.Pais, nil
}

// Baixar traz o conteúdo: alt=media no binário, files.export no nativo
// (https://developers.google.com/workspace/drive/api/guides/manage-downloads).
func (p *Pasta) Baixar(ctx context.Context, a Arquivo) ([]byte, error) {
	caminho := "/files/" + url.PathEscape(a.ID) + "?alt=media&supportsAllDrives=true"
	if a.Nativo() {
		caminho = "/files/" + url.PathEscape(a.ID) + "/export?mimeType=" + url.QueryEscape(exportar[a.Mime])
	}
	resp, err := p.pedir(ctx, caminho)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	b, err := io.ReadAll(io.LimitReader(resp.Body, TamanhoMaximo+1))
	if err != nil {
		return nil, fmt.Errorf("baixar arquivo do drive: %w", err)
	}
	if len(b) > TamanhoMaximo {
		return nil, ErrGrande
	}
	return b, nil
}

// ErrGrande avisa que o conteúdo (o export e o binário sem size não informam tamanho antes) passou de 200 MB.
var ErrGrande = errors.New("drive: arquivo acima de 25 MB")

func (p *Pasta) json(ctx context.Context, caminho string, v any) error {
	resp, err := p.pedir(ctx, caminho)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	if err := json.NewDecoder(resp.Body).Decode(v); err != nil {
		return fmt.Errorf("ler resposta do drive: %w", err)
	}
	return nil
}

func (p *Pasta) pedir(ctx context.Context, caminho string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, p.api+caminho, nil)
	if err != nil {
		return nil, fmt.Errorf("montar requisição do drive: %w", err)
	}
	resp, err := p.http.Do(req)
	if err != nil {
		return nil, traduzir(err, "chamar drive")
	}
	if resp.StatusCode == http.StatusOK {
		return resp, nil
	}
	defer func() { _ = resp.Body.Close() }()
	switch resp.StatusCode {
	case http.StatusNotFound:
		return nil, ErrNaoEncontrado
	case http.StatusUnauthorized:
		return nil, ErrRevogado
	}
	corpo, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
	return nil, fmt.Errorf("drive respondeu %d: %s", resp.StatusCode, corpo)
}

// ErrNaoEPasta avisa que o id existe mas não é uma pasta.
var ErrNaoEPasta = errors.New("drive: o id não é de uma pasta")

// NomeDaPasta lê a pasta pelo id, inclusive em drive compartilhado; ErrNaoEncontrado quando a conta não a vê.
func (p *Pasta) NomeDaPasta(ctx context.Context, id string) (string, error) {
	var a Arquivo
	if err := p.json(ctx, "/files/"+url.PathEscape(id)+"?supportsAllDrives=true&fields=id,name,mimeType", &a); err != nil {
		return "", err
	}
	if a.Mime != tipoPasta {
		return "", ErrNaoEPasta
	}
	return a.Nome, nil
}

// Filhos lista uma página dos itens da pasta fora da lixeira, pastas incluídas; proxima vazia = última página
// (https://developers.google.com/workspace/drive/api/guides/search-files).
func (p *Pasta) Filhos(ctx context.Context, pastaID, pagina string) (itens []Arquivo, proxima string, err error) {
	q := url.Values{
		"q":                         {fmt.Sprintf("'%s' in parents and trashed = false", strings.ReplaceAll(pastaID, "'", `\'`))},
		"supportsAllDrives":         {"true"},
		"includeItemsFromAllDrives": {"true"},
		"pageSize":                  {"200"},
		"fields":                    {"nextPageToken,files(id,name,mimeType,modifiedTime,size,parents,shortcutDetails)"},
	}
	if pagina != "" {
		q.Set("pageToken", pagina)
	}
	var r struct {
		Files []Arquivo `json:"files"`
		Next  string    `json:"nextPageToken"`
	}
	if err := p.json(ctx, "/files?"+q.Encode(), &r); err != nil {
		return nil, "", err
	}
	return r.Files, r.Next, nil
}

// EPasta diz se o item é uma pasta.
func (a Arquivo) EPasta() bool { return a.Mime == tipoPasta }

// EAtalho diz se o item é um atalho; o alvo vem em Atalho.
func (a Arquivo) EAtalho() bool { return a.Mime == "application/vnd.google-apps.shortcut" }

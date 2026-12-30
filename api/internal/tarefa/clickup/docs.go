package clickup

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"
)

// Docs do ClickUp pela API v3 (spec 100, itens 9 e 10). Endereços e formato pelas páginas oficiais:
// developer.clickup.com/reference/searchdocspublic (GET /api/v3/workspaces/{workspace_id}/docs, com docs, next_cursor
// e parent {id, type}) e developer.clickup.com/reference/getdocpagespublic
// (GET /api/v3/workspaces/{workspace_id}/docs/{doc_id}/pages, um array de páginas com subpáginas em pages; o conteúdo
// vem em markdown com content_format=text/md).

// Tipos do pai de um Doc (PublicDocsParentDto.type).
const (
	PaiTarefa    = 1
	PaiEspaco    = 4
	PaiPasta     = 5
	PaiLista     = 6
	PaiTudo      = 7
	PaiWorkspace = 12
)

// limiteDocs é o maior limit que a busca de Docs aceita.
const limiteDocs = 100

// nomesDoPai traduz o tipo do pai escrito por extenso (o enum do filtro aceita os dois).
var nomesDoPai = map[string]int{
	"TASK": PaiTarefa, "SPACE": PaiEspaco, "FOLDER": PaiPasta, "LIST": PaiLista, "EVERYTHING": PaiTudo,
	"WORKSPACE": PaiWorkspace,
}

// TipoDoPai é o tipo do pai do Doc; aceita o código numérico ou o nome (LIST, SPACE...).
type TipoDoPai int

// UnmarshalJSON aceita número, texto numérico ou o nome do tipo.
func (t *TipoDoPai) UnmarshalJSON(b []byte) error {
	if bytes.Equal(b, []byte("null")) {
		return nil
	}
	var s string
	if err := json.Unmarshal(b, &s); err != nil {
		s = string(b)
	}
	if n, ok := nomesDoPai[strings.ToUpper(s)]; ok {
		*t = TipoDoPai(n)
		return nil
	}
	n, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil {
		return fmt.Errorf("clickup: tipo de pai inválido %q", s)
	}
	*t = TipoDoPai(n)
	return nil
}

// PaiDoDoc é o lugar da hierarquia de onde o Doc pende (tarefa, lista, pasta, espaço ou workspace).
type PaiDoDoc struct {
	ID   ID        `json:"id"`
	Tipo TipoDoPai `json:"type"`
}

// Doc é um Doc do workspace (PublicDocsDocCoreDto).
type Doc struct {
	ID         ID       `json:"id"`
	Nome       string   `json:"name"`
	Pai        PaiDoDoc `json:"parent"`
	Apagado    bool     `json:"deleted"`
	Arquivado  bool     `json:"archived"`
	Atualizado Numero   `json:"date_updated"`
	// TinhaCredencial: como em Tarefa, no nome do Doc.
	TinhaCredencial bool `json:"-"`
}

// PaginaDoc é uma página de Doc (PublicDocsPublicPageDto), com o conteúdo em markdown.
type PaginaDoc struct {
	ID         ID          `json:"id"`
	DocID      ID          `json:"doc_id"`
	PaginaPai  ID          `json:"parent_page_id"`
	Nome       string      `json:"name"`
	Conteudo   string      `json:"content"`
	Apagada    bool        `json:"deleted"`
	Arquivada  bool        `json:"archived"`
	Atualizada Numero      `json:"date_updated"`
	Paginas    []PaginaDoc `json:"pages"`
	// TinhaCredencial: como em Tarefa.
	TinhaCredencial bool `json:"-"`
}

// baseV3 troca o /v2 da base pelo /v3 dos Docs.
func (c *Cliente) baseV3() string {
	return strings.TrimSuffix(c.base, "/v2") + "/v3"
}

// Docs lê uma página da busca de Docs do workspace, nunca os apagados: os ativos, ou só os arquivados com arquivados
// (a busca separa os dois); cursor vazio começa do início e proximo vazio diz que acabou.
func (c *Cliente) Docs(ctx context.Context, workspaceID, cursor string, arquivados bool) (docs []Doc, proximo string, err error) {
	var r struct {
		Docs       []Doc  `json:"docs"`
		NextCursor string `json:"next_cursor"`
	}
	consulta := url.Values{"limit": {strconv.Itoa(limiteDocs)}, "deleted": {"false"}, "archived": {strconv.FormatBool(arquivados)}}
	if cursor != "" {
		consulta.Set("cursor", cursor)
	}
	caminho := "/workspaces/" + url.PathEscape(workspaceID) + "/docs"
	if err := c.obterEm(ctx, c.baseV3(), caminho, consulta, &r); err != nil {
		return nil, "", err
	}
	return r.Docs, r.NextCursor, nil
}

// PaginasDoDoc lê todas as páginas do Doc, sem limite de profundidade, em markdown; devolve a árvore achatada, a mãe
// antes das filhas.
func (c *Cliente) PaginasDoDoc(ctx context.Context, workspaceID, docID string) ([]PaginaDoc, error) {
	var arvore []PaginaDoc
	consulta := url.Values{"max_page_depth": {"-1"}, "content_format": {"text/md"}}
	caminho := "/workspaces/" + url.PathEscape(workspaceID) + "/docs/" + url.PathEscape(docID) + "/pages"
	if err := c.obterEm(ctx, c.baseV3(), caminho, consulta, &arvore); err != nil {
		return nil, err
	}
	return achatar(nil, arvore), nil
}

func achatar(dst, paginas []PaginaDoc) []PaginaDoc {
	for _, p := range paginas {
		filhas := p.Paginas
		p.Paginas = nil
		dst = achatar(append(dst, p), filhas)
	}
	return dst
}

package clickup_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/tarefa/clickup"
	"github.com/Crud-Make/nm2/api/internal/tarefa/clickup/clickupteste"
)

// Formato pela página oficial: developer.clickup.com/reference/searchdocspublic (docs, next_cursor, parent {id, type})
// e developer.clickup.com/reference/getdocpagespublic (array de páginas com subpáginas em pages).

func TestDocsPaginadosPeloCursor(t *testing.T) {
	c := clickupteste.Novo(t).Cliente(clickupteste.Token)
	docs, proximo := deveDois(c.Docs(t.Context(), clickupteste.WorkspaceID, "", false))(t)
	igual(t, "docs na primeira", len(docs), 1)
	igual(t, "cursor", proximo, clickupteste.CursorDocs)
	igual(t, "pai", string(docs[0].Pai.ID), clickupteste.ListaID)
	igual(t, "tipo do pai", int(docs[0].Pai.Tipo), clickup.PaiLista)
	docs, proximo = deveDois(c.Docs(t.Context(), clickupteste.WorkspaceID, proximo, false))(t)
	igual(t, "doc do espaço", string(docs[0].ID), clickupteste.DocDoEspaco)
	igual(t, "tipo do pai", int(docs[0].Pai.Tipo), clickup.PaiEspaco)
	igual(t, "fim", proximo, "")
}

func TestPaginasDoDocAchatadas(t *testing.T) {
	c := clickupteste.Novo(t).Cliente(clickupteste.Token)
	ps := deve(c.PaginasDoDoc(t.Context(), clickupteste.WorkspaceID, clickupteste.DocDaLista))(t)
	igual(t, "páginas", len(ps), 2)
	igual(t, "mãe primeiro", string(ps[0].ID), clickupteste.PaginaDaLista)
	igual(t, "filha", string(ps[1].PaginaPai), clickupteste.PaginaDaLista)
	igual(t, "markdown", ps[0].Conteudo, "# Fatos\n\nO cliente relata o atraso.\n")
}

func TestDocsErros(t *testing.T) {
	s := clickupteste.Novo(t)
	c := s.Cliente(clickupteste.Token)
	s.Falhar(http.StatusUnauthorized, 1)
	if _, _, err := c.Docs(t.Context(), clickupteste.WorkspaceID, "", false); !errors.Is(err, clickup.ErrTokenInvalido) {
		t.Errorf("401: %v", err)
	}
	s.Falhar(http.StatusServiceUnavailable, 1)
	if _, _, err := c.Docs(t.Context(), clickupteste.WorkspaceID, "", false); !errors.Is(err, clickup.ErrForaDoAr) {
		t.Errorf("503: %v", err)
	}
	s.SemDocs()
	_, _, err := c.Docs(t.Context(), clickupteste.WorkspaceID, "", false)
	if r, ok := errors.AsType[*clickup.ErrResposta](err); !ok || r.Status != http.StatusNotFound {
		t.Errorf("sem a API de Docs: %v", err)
	}
}

func TestTipoDoPaiPorNome(t *testing.T) {
	var p clickup.PaiDoDoc
	if err := json.Unmarshal([]byte(`{"id":"1","type":"FOLDER"}`), &p); err != nil || int(p.Tipo) != clickup.PaiPasta {
		t.Errorf("FOLDER: %v %d", err, p.Tipo)
	}
}

func TestDocsArquivadosNaSegundaBusca(t *testing.T) {
	c := clickupteste.Novo(t).Cliente(clickupteste.Token)
	docs, proximo := deveDois(c.Docs(t.Context(), clickupteste.WorkspaceID, "", true))(t)
	igual(t, "arquivados", len(docs), 1)
	igual(t, "doc arquivado", string(docs[0].ID), clickupteste.DocArquivado)
	igual(t, "arquivado", docs[0].Arquivado, true)
	igual(t, "fim", proximo, "")
}

func TestLugarDaListaEDaPasta(t *testing.T) {
	c := clickupteste.Novo(t).Cliente(clickupteste.Token)
	l := deve(c.Lugar(t.Context(), clickup.TipoLista, clickupteste.ListaID))(t)
	igual(t, "pasta da lista", string(l.Pasta.ID), clickupteste.PastaID)
	igual(t, "espaço da lista", string(l.Espaco.ID), clickupteste.EspacoID)
	igual(t, "pasta oculta", deve(c.Lugar(t.Context(), clickup.TipoLista, clickupteste.ListaSemPasta))(t).Pasta.Oculta, true)
	igual(t, "espaço da pasta", string(deve(c.Lugar(t.Context(), clickup.TipoPasta, clickupteste.PastaID))(t).Espaco.ID), clickupteste.EspacoID)
}

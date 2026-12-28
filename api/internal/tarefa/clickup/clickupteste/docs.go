package clickupteste

import (
	"io/fs"
	"net/http"
	"strings"
)

// Ids das fixtures de Docs (API v3): DocDaLista pende da ListaID e tem duas páginas (a segunda filha da primeira);
// DocDoEspaco pende do EspacoID e vem na segunda página da busca (cursor CursorDocs).
const (
	DocDaLista       = "d1-100"
	PaginaDaLista    = "d1-101"
	SubpaginaDaLista = "d1-102"
	DocDoEspaco      = "d2-200"
	PaginaDoEspaco   = "d2-201"
	CursorDocs       = "c2"
	// DocArquivado pende da ListaID e só vem na busca com archived=true.
	DocArquivado    = "d3-300"
	PaginaArquivada = "d3-301"
)

// SemDocs faz a API v3 de Docs responder 404 a tudo, como num plano sem a API.
func (s *Servidor) SemDocs() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.semDocs = true
}

// docs serve /api/v3/workspaces/{id}/docs (com cursor) e /api/v3/workspaces/{id}/docs/{doc}/pages.
func (s *Servidor) docs(w http.ResponseWriter, r *http.Request) {
	if s.proximaFalha(w) {
		return
	}
	if r.Header.Get("Authorization") != Token {
		escreverFalha(w, falha{status: http.StatusUnauthorized})
		return
	}
	s.mu.Lock()
	sem := s.semDocs
	s.mu.Unlock()
	nome := fixtureDeDocs(strings.TrimPrefix(r.URL.Path, "/api/v3"), r.URL.Query().Get("cursor"))
	if r.URL.Query().Get("archived") == "true" && strings.HasSuffix(r.URL.Path, "/docs") {
		nome = strings.TrimSuffix(nome, ".json") + "_arquivados.json"
	}
	corpo, err := fs.ReadFile(fixtures, "fixtures/"+nome)
	w.Header().Set("Content-Type", "application/json")
	if sem || nome == "" || err != nil {
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"status":404,"message":"Not found","trace_id":null,"timestamp":0}`))
		return
	}
	_, _ = w.Write(s.trocar(nome, corpo))
}

func fixtureDeDocs(caminho, cursor string) string {
	partes := strings.Split(strings.Trim(caminho, "/"), "/")
	switch {
	case len(partes) == 3 && partes[0] == "workspaces" && partes[2] == "docs" && cursor == "":
		return "docs_" + partes[1] + ".json"
	case len(partes) == 3 && partes[0] == "workspaces" && partes[2] == "docs":
		return "docs_" + partes[1] + "_" + cursor + ".json"
	case len(partes) == 5 && partes[0] == "workspaces" && partes[2] == "docs" && partes[4] == "pages":
		return "doc_pages_" + partes[3] + ".json"
	}
	return ""
}

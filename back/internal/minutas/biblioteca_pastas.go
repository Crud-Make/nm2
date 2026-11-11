package minutas

import (
	"net/http"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/minutas/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// listarPastas é o GET /v1/biblioteca/pastas: as do advogado e as compartilhadas com ele (direto ou por ancestral).
func (a *Arquivos) listarPastas(w http.ResponseWriter, r *http.Request) {
	quem, _ := sessao.Ler(r.Context())
	linhas, err := db.New(a.pool).ListarPastasBiblioteca(r.Context(), db.ListarPastasBibliotecaParams{
		TenantID: quem.TenantID, UsuarioID: quem.UsuarioID})
	if err != nil {
		erroInternoArquivo(w, r, "listar pastas", err)
		return
	}
	itens := make([]pastaJSON, 0, len(linhas))
	for _, l := range linhas {
		itens = append(itens, dePasta(db.PermissaoPastaBibliotecaRow(l), quem.UsuarioID))
	}
	escreverJSONArquivos(w, http.StatusOK, map[string]any{"itens": itens})
}

// corpoPasta é o corpo do criar e do editar pasta.
type corpoPasta struct {
	Nome  string      `json:"nome"`
	PaiID pgtype.UUID `json:"paiId"`
	Chave pgtype.UUID `json:"chaveIdempotencia"`
}

// criarPasta é o POST /v1/biblioteca/pastas: na raiz, ou dentro de pasta que o advogado pode editar.
func (a *Arquivos) criarPasta(w http.ResponseWriter, r *http.Request) {
	var c corpoPasta
	if !lerJSONEstrito(w, r, &c) || !chaveValida(w, c.Chave) || !nomeValido(w, c.Nome, maxNomePasta) {
		return
	}
	if c.PaiID.Valid {
		if _, ok := a.permissaoPasta(w, r, c.PaiID, podeEditar); !ok {
			return
		}
	}
	quem, _ := sessao.Ler(r.Context())
	l, err := db.New(a.pool).CriarPastaBiblioteca(r.Context(), db.CriarPastaBibliotecaParams{
		TenantID: quem.TenantID, DonoID: quem.UsuarioID, PaiID: c.PaiID, Nome: c.Nome, ChaveIdempotencia: c.Chave})
	if nomeRepetido(err) {
		sessao.Problema(w, http.StatusConflict, "ja existe pasta com esse nome aqui")
		return
	}
	if err != nil {
		erroInternoArquivo(w, r, "criar pasta", err)
		return
	}
	a.responderPasta(w, r, l.ID, http.StatusCreated)
}

// editarPasta é o PUT /v1/biblioteca/pastas/{id}: renomeia ou move; o destino também tem de ser editável e não
// pode ficar dentro da própria pasta.
func (a *Arquivos) editarPasta(w http.ResponseWriter, r *http.Request) {
	id, ok := idDoCaminho(w, r)
	if !ok {
		return
	}
	if _, ok := a.permissaoPasta(w, r, id, podeEditar); !ok {
		return
	}
	var c struct {
		Nome  string      `json:"nome"`
		PaiID pgtype.UUID `json:"paiId"`
	}
	if !lerJSONEstrito(w, r, &c) || !nomeValido(w, c.Nome, maxNomePasta) || !a.destinoValido(w, r, id, c.PaiID) {
		return
	}
	quem, _ := sessao.Ler(r.Context())
	_, err := db.New(a.pool).EditarPastaBiblioteca(r.Context(), db.EditarPastaBibliotecaParams{
		TenantID: quem.TenantID, ID: id, Nome: c.Nome, PaiID: c.PaiID})
	if nomeRepetido(err) {
		sessao.Problema(w, http.StatusConflict, "ja existe pasta com esse nome aqui")
		return
	}
	if err != nil {
		achouOuNao(w, r, "editar pasta", err)
		return
	}
	a.responderPasta(w, r, id, http.StatusOK)
}

// destinoValido confere o novo pai: editável por quem move e fora da subárvore da pasta movida (senão 422).
func (a *Arquivos) destinoValido(w http.ResponseWriter, r *http.Request, id, pai pgtype.UUID) bool {
	if !pai.Valid {
		return true
	}
	if _, ok := a.permissaoPasta(w, r, pai, podeEditar); !ok {
		return false
	}
	tenant, _ := sessao.TenantID(r.Context())
	dentro, err := db.New(a.pool).PastaDescendeDe(r.Context(), db.PastaDescendeDeParams{TenantID: tenant, ID: pai, AncestralID: id})
	if err != nil {
		erroInternoArquivo(w, r, "conferir destino da pasta", err)
		return false
	}
	if dentro {
		recusarArquivo(w, "Destino inválido", "a pasta não pode ir para dentro dela mesma")
		return false
	}
	return true
}

// apagarPasta é o DELETE /v1/biblioteca/pastas/{id}: só o dono, e só a pasta vazia (409).
func (a *Arquivos) apagarPasta(w http.ResponseWriter, r *http.Request) {
	id, ok := idDoCaminho(w, r)
	if !ok {
		return
	}
	if _, ok := a.permissaoPasta(w, r, id, soDono); !ok {
		return
	}
	tenant, _ := sessao.TenantID(r.Context())
	n, err := db.New(a.pool).ApagarPastaBibliotecaVazia(r.Context(), db.ApagarPastaBibliotecaVaziaParams{TenantID: tenant, ID: id})
	if err != nil {
		erroInternoArquivo(w, r, "apagar pasta", err)
		return
	}
	if n == 0 {
		sessao.Problema(w, http.StatusConflict, "a pasta nao esta vazia")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// responderPasta relê a pasta com a permissão de quem pede.
func (a *Arquivos) responderPasta(w http.ResponseWriter, r *http.Request, id pgtype.UUID, status int) {
	l, ok := a.permissaoPasta(w, r, id, qualquer)
	if !ok {
		return
	}
	quem, _ := sessao.Ler(r.Context())
	escreverJSONArquivos(w, status, dePasta(l, quem.UsuarioID))
}

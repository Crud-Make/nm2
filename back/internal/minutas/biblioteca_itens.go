package minutas

import (
	"errors"
	"net/http"
	"slices"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/minutas/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

var tiposItem = []string{itemDocumento, itemModelo, itemPrompt, itemLegislacao, itemPeca}

// listarItens é o GET /v1/biblioteca/itens: os de uma pasta, ou a busca por nome e tipo do "@"; só os que o advogado vê.
func (a *Arquivos) listarItens(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	p := db.ListarItensBibliotecaParams{
		Q: pgtype.Text{String: q.Get("q"), Valid: q.Get("q") != ""}, Tipo: pgtype.Text{String: q.Get("tipo"), Valid: q.Get("tipo") != ""}}
	if (q.Has("pastaId") && p.PastaID.Scan(q.Get("pastaId")) != nil) || utf8.RuneCountInString(p.Q.String) > 120 ||
		(p.Tipo.Valid && !slices.Contains(tiposItem, p.Tipo.String)) {
		sessao.Problema(w, http.StatusBadRequest, "pastaId, q ou tipo invalido")
		return
	}
	if p.PastaID.Valid {
		if _, ok := a.permissaoPasta(w, r, p.PastaID, qualquer); !ok {
			return
		}
	}
	quem, _ := sessao.Ler(r.Context())
	p.TenantID, p.UsuarioID = quem.TenantID, quem.UsuarioID
	linhas, err := db.New(a.pool).ListarItensBiblioteca(r.Context(), p)
	if err != nil {
		erroInternoArquivo(w, r, "listar itens", err)
		return
	}
	itens := make([]itemJSON, 0, len(linhas))
	for _, l := range linhas {
		itens = append(itens, deItem(db.PermissaoItemBibliotecaRow(l)))
	}
	escreverJSONArquivos(w, http.StatusOK, map[string]any{"itens": itens})
}

// corpoItem é o corpo do criarItemBiblioteca.
type corpoItem struct {
	PastaID   pgtype.UUID      `json:"pastaId"`
	Tipo      string           `json:"tipo"`
	Nome      string           `json:"nome"`
	ArquivoID pgtype.UUID      `json:"arquivoId"`
	ModeloID  pgtype.UUID      `json:"modeloId"`
	PromptID  pgtype.UUID      `json:"promptId"`
	Artigo    *ArtigoEscolhido `json:"artigo"`
	Chave     pgtype.UUID      `json:"chaveIdempotencia"`
}

// referenciaCerta: cada tipo leva só a sua referência (documento e peça, o arquivo; modelo; prompt; artigo).
func (c corpoItem) referenciaCerta() bool {
	doc := c.Tipo == itemDocumento || c.Tipo == itemPeca
	artigoOk := c.Artigo != nil && c.Artigo.Norma != "" && c.Artigo.Numero != "" &&
		utf8.RuneCountInString(c.Artigo.Norma) <= 40 && utf8.RuneCountInString(c.Artigo.Numero) <= 40
	return c.ArquivoID.Valid == doc && c.ModeloID.Valid == (c.Tipo == itemModelo) &&
		c.PromptID.Valid == (c.Tipo == itemPrompt) && (c.Artigo != nil) == (c.Tipo == itemLegislacao) &&
		(c.Tipo != itemLegislacao || artigoOk)
}

// criarItem é o POST /v1/biblioteca/itens: põe numa pasta editável um documento já enviado, um modelo, um prompt ou
// um artigo; a referência de outro tenant cai na FK composta (422).
func (a *Arquivos) criarItem(w http.ResponseWriter, r *http.Request) {
	var c corpoItem
	if !lerJSONEstrito(w, r, &c) || !chaveValida(w, c.Chave) || !nomeValido(w, c.Nome, maxNomeItem) {
		return
	}
	if !slices.Contains(tiposItem, c.Tipo) || !c.PastaID.Valid || !c.referenciaCerta() {
		recusarArquivo(w, "Item inválido", "cada tipo leva a sua referência: arquivoId, modeloId, promptId ou artigo")
		return
	}
	if _, ok := a.permissaoPasta(w, r, c.PastaID, podeEditar); !ok || !a.arquivoDaBiblioteca(w, r, c.ArquivoID) {
		return
	}
	quem, _ := sessao.Ler(r.Context())
	p := db.CriarItemBibliotecaParams{TenantID: quem.TenantID, PastaID: c.PastaID, Tipo: c.Tipo, Nome: c.Nome,
		ArquivoID: c.ArquivoID, ModeloID: c.ModeloID, PromptID: c.PromptID, DonoID: quem.UsuarioID, ChaveIdempotencia: c.Chave}
	if c.Artigo != nil {
		p.Norma, p.Numero = pgtype.Text{String: c.Artigo.Norma, Valid: true}, pgtype.Text{String: c.Artigo.Numero, Valid: true}
	}
	id, err := db.New(a.pool).CriarItemBiblioteca(r.Context(), p)
	if violouFK(err) {
		recusarArquivo(w, "Referência inválida", "o modelo ou o prompt não existe")
		return
	}
	if err != nil {
		erroInternoArquivo(w, r, "criar item", err)
		return
	}
	a.responderItem(w, r, id, http.StatusCreated)
}

// arquivoDaBiblioteca: documento e peça só apontam para arquivo que quem cria enviou pela Biblioteca; o do processo e
// o de outro advogado (lido de um item compartilhado) não entram, senão o colega viraria dono e burlaria o descompartilhar.
func (a *Arquivos) arquivoDaBiblioteca(w http.ResponseWriter, r *http.Request, id pgtype.UUID) bool {
	if !id.Valid {
		return true
	}
	quem, _ := sessao.Ler(r.Context())
	arq, err := db.New(a.pool).AcharArquivo(r.Context(), db.AcharArquivoParams{TenantID: quem.TenantID, ID: id})
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && (arq.Tipo != tipoBiblioteca || arq.CriadoPor != quem.UsuarioID)) {
		sessao.Problema(w, http.StatusNotFound, "arquivo nao encontrado")
		return false
	}
	if err != nil {
		erroInternoArquivo(w, r, "achar arquivo", err)
		return false
	}
	return true
}

// editarItem é o PUT /v1/biblioteca/itens/{id}: renomeia ou move para outra pasta editável.
func (a *Arquivos) editarItem(w http.ResponseWriter, r *http.Request) {
	id, ok := idDoCaminho(w, r)
	if !ok {
		return
	}
	if _, ok := a.permissaoItem(w, r, id, podeEditar); !ok {
		return
	}
	var c struct {
		Nome    string      `json:"nome"`
		PastaID pgtype.UUID `json:"pastaId"`
	}
	if !lerJSONEstrito(w, r, &c) || !nomeValido(w, c.Nome, maxNomeItem) {
		return
	}
	if !c.PastaID.Valid {
		sessao.Problema(w, http.StatusBadRequest, "pastaId obrigatorio")
		return
	}
	if _, ok := a.permissaoPasta(w, r, c.PastaID, podeEditar); !ok {
		return
	}
	tenant, _ := sessao.TenantID(r.Context())
	_, err := db.New(a.pool).EditarItemBiblioteca(r.Context(), db.EditarItemBibliotecaParams{TenantID: tenant, ID: id, Nome: c.Nome, PastaID: c.PastaID})
	if err != nil {
		erroInternoArquivo(w, r, "editar item", err)
		return
	}
	a.responderItem(w, r, id, http.StatusOK)
}

// apagarItem é o DELETE /v1/biblioteca/itens/{id}: tira o item; o modelo, o prompt e o arquivo continuam.
func (a *Arquivos) apagarItem(w http.ResponseWriter, r *http.Request) {
	id, ok := idDoCaminho(w, r)
	if !ok {
		return
	}
	if _, ok := a.permissaoItem(w, r, id, podeEditar); !ok {
		return
	}
	tenant, _ := sessao.TenantID(r.Context())
	if _, err := db.New(a.pool).ApagarItemBiblioteca(r.Context(), db.ApagarItemBibliotecaParams{TenantID: tenant, ID: id}); err != nil {
		erroInternoArquivo(w, r, "apagar item", err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// responderItem relê o item com a permissão e o estado do arquivo.
func (a *Arquivos) responderItem(w http.ResponseWriter, r *http.Request, id pgtype.UUID, status int) {
	l, ok := a.permissaoItem(w, r, id, qualquer)
	if ok {
		escreverJSONArquivos(w, status, deItem(l))
	}
}

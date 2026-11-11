package minutas

import (
	"errors"
	"net/http"
	"strconv"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/minutas/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// Permissão efetiva na Biblioteca (spec 056, item 21): o banco a calcula pelo dono e pelos compartilhamentos da
// pasta, das ancestrais e do item; quem não tem nenhuma não vê (404).
const (
	permDono   = "dono"
	permEditar = "editar"
	permVer    = "ver"
)

// Limites dos nomes do contrato (PastaBiblioteca e ItemBiblioteca).
const (
	maxNomePasta = 120
	maxNomeItem  = 160
)

// Tipos de item: documento e peça apontam para um arquivo da Biblioteca; os outros só referenciam.
const (
	itemDocumento  = "documento"
	itemModelo     = "modelo"
	itemPrompt     = "prompt"
	itemLegislacao = "legislacao"
	itemPeca       = "peca"
	tipoBiblioteca = "biblioteca"
)

// pastaJSON é o schema PastaBiblioteca do contrato.
type pastaJSON struct {
	ID        string    `json:"id"`
	PaiID     string    `json:"paiId,omitempty"`
	Nome      string    `json:"nome"`
	Meu       bool      `json:"meu"`
	Permissao string    `json:"permissao"`
	CriadaEm  time.Time `json:"criadaEm"`
}

func dePasta(l db.PermissaoPastaBibliotecaRow, eu pgtype.UUID) pastaJSON {
	p := pastaJSON{ID: l.ID.String(), Nome: l.Nome, Meu: l.DonoID == eu, Permissao: l.Permissao, CriadaEm: l.CriadaEm.Time}
	if l.PaiID.Valid {
		p.PaiID = l.PaiID.String()
	}
	return p
}

// itemJSON é o schema ItemBiblioteca do contrato.
type itemJSON struct {
	ID        string           `json:"id"`
	PastaID   string           `json:"pastaId"`
	Tipo      string           `json:"tipo"`
	Nome      string           `json:"nome"`
	ArquivoID string           `json:"arquivoId,omitempty"`
	ModeloID  string           `json:"modeloId,omitempty"`
	PromptID  string           `json:"promptId,omitempty"`
	Artigo    *ArtigoEscolhido `json:"artigo,omitempty"`
	Estado    string           `json:"estado,omitempty"`
	Permissao string           `json:"permissao"`
	CriadoEm  time.Time        `json:"criadoEm"`
}

func deItem(l db.PermissaoItemBibliotecaRow) itemJSON {
	it := itemJSON{ID: l.ID.String(), PastaID: l.PastaID.String(), Tipo: l.Tipo, Nome: l.Nome, Estado: l.EstadoArquivo.String,
		Permissao: l.Permissao, CriadoEm: l.CriadoEm.Time}
	if l.ArquivoID.Valid {
		it.ArquivoID = l.ArquivoID.String()
	}
	if l.ModeloID.Valid {
		it.ModeloID = l.ModeloID.String()
	}
	if l.PromptID.Valid {
		it.PromptID = l.PromptID.String()
	}
	if l.Norma.Valid {
		it.Artigo = &ArtigoEscolhido{Norma: l.Norma.String, Numero: l.Numero.String}
	}
	return it
}

// nomeValido responde 422 fora de 1 a maximo caracteres.
func nomeValido(w http.ResponseWriter, nome string, maximo int) bool {
	n := utf8.RuneCountInString(nome)
	if n < 1 || n > maximo {
		recusarArquivo(w, "Nome inválido", "o nome tem de 1 a "+strconv.Itoa(maximo)+" caracteres")
		return false
	}
	return true
}

// permissaoPasta lê a permissão de quem pede na pasta; sem nenhuma é 404, abaixo da exigida é 403.
func (a *Arquivos) permissaoPasta(w http.ResponseWriter, r *http.Request, id pgtype.UUID, exige func(string) bool) (db.PermissaoPastaBibliotecaRow, bool) {
	quem, _ := sessao.Ler(r.Context())
	l, err := db.New(a.pool).PermissaoPastaBiblioteca(r.Context(), db.PermissaoPastaBibliotecaParams{
		TenantID: quem.TenantID, UsuarioID: quem.UsuarioID, ID: id})
	if err != nil {
		naoAchou(w, r, err)
		return l, false
	}
	if !exige(l.Permissao) {
		sessao.Problema(w, http.StatusForbidden, "sem permissao nesta pasta")
		return l, false
	}
	return l, true
}

// permissaoItem é o permissaoPasta do item.
func (a *Arquivos) permissaoItem(w http.ResponseWriter, r *http.Request, id pgtype.UUID, exige func(string) bool) (db.PermissaoItemBibliotecaRow, bool) {
	quem, _ := sessao.Ler(r.Context())
	l, err := db.New(a.pool).PermissaoItemBiblioteca(r.Context(), db.PermissaoItemBibliotecaParams{
		TenantID: quem.TenantID, UsuarioID: quem.UsuarioID, ID: id})
	if err != nil {
		naoAchou(w, r, err)
		return l, false
	}
	if !exige(l.Permissao) {
		sessao.Problema(w, http.StatusForbidden, "sem permissao neste item")
		return l, false
	}
	return l, true
}

func qualquer(string) bool     { return true }
func podeEditar(p string) bool { return p == permDono || p == permEditar }
func soDono(p string) bool     { return p == permDono }

// nomeRepetido reconhece o UNIQUE (tenant_id, pai_id, nome) da pasta: outra pasta com o mesmo nome no mesmo lugar.
func nomeRepetido(err error) bool {
	pg, ok := errors.AsType[*pgconn.PgError](err)
	return ok && pg.Code == "23505"
}

// achouOuNao separa a linha que sumiu entre a permissão e a escrita (404) do erro do banco.
func achouOuNao(w http.ResponseWriter, r *http.Request, acao string, err error) {
	if errors.Is(err, pgx.ErrNoRows) {
		sessao.Problema(w, http.StatusNotFound, "nao encontrado")
		return
	}
	erroInternoArquivo(w, r, acao, err)
}

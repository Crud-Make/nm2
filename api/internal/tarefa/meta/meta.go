// Package meta são as metas do ClickNM (spec 055-H): pastas, metas, alvos e a atualização manual do alvo.
package meta

import (
	"errors"
	"net/http"
	"time"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
)

// Limites das metas (spec 055-H, contrato).
const (
	maxAlvosMeta       = 50
	maxDonosMeta       = 20
	maxTarefasAlvo     = 500
	maxNotaAlvo        = 1000
	corpoMaxMeta       = 16384
	corpoMaxAlvoMeta   = 32768
	moedaPadraoMeta    = "BRL"
	tituloMetaSumiu    = "Meta não encontrada"
	tituloAlvoSumiu    = "Alvo não encontrado"
	tituloPastaSumiu   = "Pasta não encontrada"
	tituloSoDonoDaMeta = "Só os donos, quem criou, o gestor ou o admin mexem na meta"
)

// Erros das metas; o falharMeta dá o status de cada um.
var (
	ErrMetaNaoEncontrada = errors.New("meta não encontrada")
	ErrAlvoNaoEncontrado = errors.New("alvo da meta não encontrado")
	ErrPastaMetaSumiu    = errors.New("pasta de metas não encontrada")
	ErrSoDonoDaMeta      = errors.New("só os donos, quem criou, o gestor ou o admin mexem na meta")
	errChaveMetaDeOutro  = &tarefa.ErrRegraClickNM{Status: http.StatusUnprocessableEntity, Titulo: "A Idempotency-Key já foi usada em outro item"}
	errLimiteAlvosMeta   = &tarefa.ErrRegraClickNM{Status: http.StatusUnprocessableEntity, Titulo: "A meta já tem 50 alvos", Detalhe: "alvos"}
)

// PastaMetas é o schema PastaMetas.
type PastaMetas struct {
	ID       string    `json:"id"`
	Nome     string    `json:"nome"`
	Ordem    int32     `json:"ordem"`
	CriadoEm time.Time `json:"criadoEm"`
}

// mexeNaMeta: editar, apagar e atualizar é dos donos e de quem criou (doUsuario), do gestor e do admin (os outros = 403).
func mexeNaMeta(quem sessao.Identidade, doUsuario bool) bool {
	return doUsuario || quem.Papel.Alcanca(sessao.Gestor)
}

// regraCampoMeta é o 422 com o campo no detail.
func regraCampoMeta(titulo, campo string) error {
	return &tarefa.ErrRegraClickNM{Status: http.StatusUnprocessableEntity, Titulo: titulo, Detalhe: campo}
}

package drive

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	gdrive "github.com/Crud-Make/nm2/api/internal/plataforma/drive"
)

const (
	auditoriaTempo  = 20 * time.Minute
	auditoriaMaximo = 20000 // arquivos; acima disso a auditoria sai parcial
	problemasMaximo = 200
	raiz            = "(raiz)"
)

var (
	// ErrPastaInvalida avisa que o texto não é link nem id de pasta do Drive.
	ErrPastaInvalida = errors.New("drive: não é link nem id de pasta do drive")
	// ErrGoogleFora avisa que o Google não respondeu (fora do ar, limite ou erro do lado dele).
	ErrGoogleFora = errors.New("drive: google drive indisponível")
)

// ContagemAuditoria é a conta de uma pasta auditada (spec 089, item 1).
type ContagemAuditoria struct {
	NoDrive       int `json:"noDrive"`
	Indexados     int `json:"indexados"`
	Pendentes     int `json:"pendentes"`
	Falhas        int `json:"falhas"`
	NaoImportados int `json:"naoImportados"`
}

// ContagemSubpasta é a conta de uma subpasta de primeiro nível; arquivos soltos na raiz saem como "(raiz)".
type ContagemSubpasta struct {
	ContagemAuditoria
	Nome string `json:"nome"`
}

// Problema é um arquivo que não está pronto na base.
type Problema struct {
	Caminho  string `json:"caminho"`
	Situacao string `json:"situacao"` // pendente, falha ou nao_importado
	Motivo   string `json:"motivo,omitempty"`
	Link     string `json:"link"`
}

// PastaAuditada identifica a pasta pedida.
type PastaAuditada struct {
	ID   string `json:"id"`
	Nome string `json:"nome"`
}

// Auditoria é o schema AuditoriaDrive do contrato.
type Auditoria struct {
	ContagemAuditoria
	Pasta             PastaAuditada      `json:"pasta"`
	Subpastas         int                `json:"subpastas"`
	ForaDasPermitidas *int               `json:"foraDasPermitidas,omitempty"`
	Parcial           bool               `json:"parcial"`
	PorSubpasta       []ContagemSubpasta `json:"porSubpasta"`
	Problemas         []Problema         `json:"problemas"`
}

// achado é um arquivo visto ao vivo no Drive, com o caminho a partir da pasta auditada.
type achado struct {
	id, caminho, sub string
	modificado       time.Time
}

// arvore é o pedaço da Drive API que o percurso usa; o teste troca por uma árvore em memória.
type arvore interface {
	Filhos(ctx context.Context, pastaID, pagina string) ([]gdrive.Arquivo, string, error)
	Arquivo(ctx context.Context, id string) (gdrive.Arquivo, error)
}

// IDDaPasta aceita o id puro ou o link da pasta.
func IDDaPasta(s string) (string, bool) {
	s = strings.TrimSpace(s)
	if idDoDrive.MatchString(s) {
		return s, true
	}
	return ExtrairIDPasta(s)
}

// Auditar percorre a pasta ao vivo (com subpastas) e cruza cada arquivo com o que a base já tem; só lê.
func (m *Modulo) Auditar(ctx context.Context, tenant pgtype.UUID, pasta string) (Auditoria, error) {
	id, ok := IDDaPasta(pasta)
	if !ok {
		return Auditoria{}, ErrPastaInvalida
	}
	vivo, cancel := context.WithTimeout(ctx, auditoriaTempo)
	defer cancel()
	p, nome, err := m.abrirPasta(vivo, tenant, id)
	if err != nil {
		return Auditoria{}, err
	}
	achados, subpastas, parcial, err := percorrerVivo(vivo, p, id)
	if err != nil {
		return Auditoria{}, err
	}
	a := Auditoria{Pasta: PastaAuditada{ID: id, Nome: nome}, Subpastas: subpastas, Parcial: parcial}
	if err := m.cruzar(ctx, tenant, achados, &a); err != nil {
		return Auditoria{}, err
	}
	if a.ForaDasPermitidas, err = m.foraDasPermitidas(ctx, tenant); err != nil {
		return Auditoria{}, err
	}
	return a, nil
}

// AuditarPermitida é a auditoria pedida ao Caco: só de pasta permitida ou dentro de uma (spec 089, item 4). A tela usa
// Auditar, que serve também para a administração avaliar a pasta antes de liberar.
func (m *Modulo) AuditarPermitida(ctx context.Context, tenant pgtype.UUID, pasta string) (Auditoria, error) {
	id, ok := IDDaPasta(pasta)
	if !ok {
		return Auditoria{}, ErrPastaInvalida
	}
	p, _, err := m.abrirPasta(ctx, tenant, id)
	if err != nil {
		return Auditoria{}, err
	}
	if err := m.conferirPermitida(ctx, tenant, p.Pai, id); err != nil {
		return Auditoria{}, err
	}
	return m.Auditar(ctx, tenant, id)
}

// abrirPasta abre a sessão do Google e lê o nome da pasta, traduzindo os erros para os do contrato.
func (m *Modulo) abrirPasta(ctx context.Context, tenant pgtype.UUID, id string) (*gdrive.Pasta, string, error) {
	p, err := m.sessaoGoogle(ctx, tenant)
	if err != nil {
		return nil, "", erroDoGoogle(err)
	}
	nome, err := p.NomeDaPasta(ctx, id)
	if err != nil {
		return nil, "", erroDaPasta(err)
	}
	return p, nome, nil
}

// erroDaPasta: pasta que a conta não vê, ou id que não é pasta, vira ErrSemAcesso.
func erroDaPasta(err error) error {
	if errors.Is(err, gdrive.ErrNaoEncontrado) || errors.Is(err, gdrive.ErrNaoEPasta) {
		return ErrSemAcesso
	}
	return erroDoGoogle(err)
}

// erroDoGoogle: revogado pede reconectar (ErrDesconectado); o resto do Google é ErrGoogleFora.
func erroDoGoogle(err error) error {
	switch {
	case errors.Is(err, ErrDesconectado), errors.Is(err, gdrive.ErrRevogado):
		return ErrDesconectado
	case errors.Is(err, ErrSemAcesso):
		return err
	}
	return fmt.Errorf("%w: %w", ErrGoogleFora, err)
}

// noVivo é uma pasta na fila do percurso: caminho a partir da pasta auditada e subpasta de primeiro nível.
type noVivo struct{ id, caminho, sub string }

// percurso guarda a fila e o que já foi visto; nada é gravado.
type percurso struct {
	p         arvore
	fila      []noVivo
	vistas    map[string]bool
	achados   []achado
	subpastas int
}

// percorrerVivo anda pela pasta em largura, seguindo atalhos e evitando ciclo; o prazo vencido devolve o parcial.
func percorrerVivo(ctx context.Context, p arvore, pastaID string) (achados []achado, subpastas int, parcial bool, err error) {
	w := percurso{p: p, fila: []noVivo{{id: pastaID}}, vistas: map[string]bool{pastaID: true}}
	for len(w.fila) > 0 {
		n := w.fila[0]
		w.fila = w.fila[1:]
		for pagina := ""; ; {
			itens, prox, err := p.Filhos(ctx, n.id, pagina)
			if ctx.Err() != nil {
				return w.achados, w.subpastas, true, nil
			}
			if errors.Is(err, gdrive.ErrNaoEncontrado) && n.id != pastaID {
				break // subpasta apagada no meio do percurso
			}
			if err != nil {
				return nil, 0, false, erroDoGoogle(err)
			}
			for _, a := range itens {
				if !w.anotar(ctx, n, a) {
					return w.achados, w.subpastas, true, nil
				}
			}
			if prox == "" {
				break
			}
			pagina = prox
		}
	}
	return w.achados, w.subpastas, false, nil
}

// anotar enfileira a subpasta ou guarda o arquivo; false quando passou do máximo.
func (w *percurso) anotar(ctx context.Context, n noVivo, a gdrive.Arquivo) bool {
	if a.EAtalho() {
		alvo, err := seguirAtalho(ctx, w.p, a)
		if err != nil {
			return true // alvo apagado ou sem acesso
		}
		a = alvo
	}
	caminho := juntar(n.caminho, a.Nome)
	if a.EPasta() {
		sub := n.sub
		if sub == "" {
			sub = a.Nome
		}
		if !w.vistas[a.ID] {
			w.vistas[a.ID], w.subpastas = true, w.subpastas+1
			w.fila = append(w.fila, noVivo{id: a.ID, caminho: caminho, sub: sub})
		}
		return true
	}
	if len(w.achados) >= auditoriaMaximo {
		return false
	}
	w.achados = append(w.achados, achado{id: a.ID, caminho: caminho, sub: n.sub, modificado: a.ModificadoEm})
	return true
}

package minutas

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/minutas/internal/db"
)

// Limites e escopos do prompt salvo (spec 056, item 20), como no contrato.
const (
	maxNomePrompt  = 80
	maxTextoPrompt = 4000

	EscopoMeu           = "meu"
	EscopoCompartilhado = "compartilhado"
	EscopoEscritorio    = "escritorio"
)

var (
	// ErrPromptInvalido é o nome, o texto, o modo ou o escopo fora do contrato: vira 422.
	ErrPromptInvalido = errors.New("minutas: prompt inválido")
	// ErrPromptNaoEncontrado é o prompt de outro tenant, o "meu" de outra pessoa ou apagado: vira 404.
	ErrPromptNaoEncontrado = errors.New("minutas: prompt não encontrado")
	// ErrPromptSemPermissao é o prompt que a pessoa vê mas não pode mexer, ou o escopo escritorio sem ser gestor: 403.
	ErrPromptSemPermissao = errors.New("minutas: prompt sem permissão")
	// ErrPromptNomeRepetido é outro prompt do mesmo dono (ou do escritório) com o mesmo nome: vira 409.
	ErrPromptNomeRepetido = errors.New("minutas: prompt com esse nome já existe")
)

// QuemPrompt é quem pede e se o papel alcança gestor, que cuida dos prompts do escritório.
type QuemPrompt struct {
	Quem
	Gestor bool
}

// EntradaPrompt é o que a pessoa grava.
type EntradaPrompt struct {
	Nome   string `json:"nome"`
	Texto  string `json:"texto"`
	Modo   string `json:"modo"`
	Escopo string `json:"escopo"`
}

// PromptMinuta é o prompt como sai na API.
type PromptMinuta struct {
	ID       string    `json:"id"`
	Nome     string    `json:"nome"`
	Texto    string    `json:"texto"`
	Modo     string    `json:"modo"`
	Escopo   string    `json:"escopo"`
	Meu      bool      `json:"meu"`
	CriadoEm time.Time `json:"criadoEm"`
}

// valida apara o nome e confere os limites, o modo e o escopo; escritorio exige gestor.
func (e *EntradaPrompt) valida(q QuemPrompt) error {
	e.Nome = strings.TrimSpace(e.Nome)
	n, t := utf8.RuneCountInString(e.Nome), utf8.RuneCountInString(e.Texto)
	modo := e.Modo == ModoMinuta || e.Modo == ModoChat || e.Modo == ModoAnalise
	escopo := e.Escopo == EscopoMeu || e.Escopo == EscopoCompartilhado || e.Escopo == EscopoEscritorio
	if n == 0 || n > maxNomePrompt || strings.TrimSpace(e.Texto) == "" || t > maxTextoPrompt || !modo || !escopo {
		return ErrPromptInvalido
	}
	if e.Escopo == EscopoEscritorio && !q.Gestor {
		return ErrPromptSemPermissao
	}
	return nil
}

// donoDoEscopo: o prompt do escritório não tem dono; os outros são de quem grava.
func donoDoEscopo(q QuemPrompt, escopo string) pgtype.UUID {
	if escopo == EscopoEscritorio {
		return pgtype.UUID{}
	}
	return q.UsuarioID
}

// podeMexer: o dono mexe no seu; o do escritório, só o gestor.
func podeMexer(q QuemPrompt, p db.PromptsMinutum) bool {
	if p.Escopo == EscopoEscritorio {
		return q.Gestor
	}
	return p.DonoID == q.UsuarioID
}

// vePrompt: o "meu" só o dono vê; compartilhado e do escritório, a equipe toda.
func vePrompt(q QuemPrompt, p db.PromptsMinutum) bool {
	return p.Escopo != EscopoMeu || p.DonoID == q.UsuarioID
}

func promptDeDB(q QuemPrompt, p db.PromptsMinutum) PromptMinuta {
	return PromptMinuta{ID: p.ID.String(), Nome: p.Nome, Texto: p.Texto, Modo: p.Modo, Escopo: p.Escopo,
		Meu: podeMexer(q, p), CriadoEm: p.CriadoEm.Time}
}

// ListarPrompts devolve os meus, os compartilhados da equipe e os do escritório, por nome.
func (m *Modulo) ListarPrompts(ctx context.Context, q QuemPrompt) ([]PromptMinuta, error) {
	linhas, err := db.New(m.pool).ListarPromptsMinuta(ctx, db.ListarPromptsMinutaParams{TenantID: q.TenantID, UsuarioID: q.UsuarioID})
	if err != nil {
		return nil, fmt.Errorf("listar prompts: %w", err)
	}
	out := make([]PromptMinuta, 0, len(linhas))
	for _, p := range linhas {
		out = append(out, promptDeDB(q, p))
	}
	return out, nil
}

// promptParaMexer acha o prompt: invisível é 404; visível sem permissão, 403.
func promptParaMexer(ctx context.Context, qs *db.Queries, q QuemPrompt, id pgtype.UUID) (db.PromptsMinutum, error) {
	p, err := qs.AcharPromptMinuta(ctx, db.AcharPromptMinutaParams{TenantID: q.TenantID, ID: id})
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && !vePrompt(q, p)) {
		return p, ErrPromptNaoEncontrado
	}
	if err != nil {
		return p, fmt.Errorf("achar prompt: %w", err)
	}
	if !podeMexer(q, p) {
		return p, ErrPromptSemPermissao
	}
	return p, nil
}

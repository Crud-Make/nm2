package minutas

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/listas"
	"github.com/Crud-Make/nm2/api/internal/minutas/internal/db"
)

// Limites da tese (spec 066-B), como no contrato e na migration 0187.
const (
	maxTituloTese      = 200
	maxTextoTese       = 20000
	maxFundamentosTese = 4000
	maxTesesLista      = 200
	tesesNaGeracao     = 3
	charsTeseNaGeracao = 3000
)

var (
	// ErrTeseInvalida é título, texto ou fundamentos fora do limite, ou área fora da lista area_direito: 422.
	ErrTeseInvalida = errors.New("minutas: tese inválida")
	// ErrTeseNaoEncontrada é a tese de outro tenant ou apagada: 404.
	ErrTeseNaoEncontrada = errors.New("minutas: tese não encontrada")
	// ErrTeseSemPermissao é a tese de outra pessoa para quem não é gestor: 403.
	ErrTeseSemPermissao = errors.New("minutas: tese sem permissão")
)

// EntradaTese é o que o advogado grava (a partir de um trecho da minuta ou do zero).
type EntradaTese struct {
	Titulo      string `json:"titulo"`
	Area        string `json:"area"`
	Texto       string `json:"texto"`
	Fundamentos string `json:"fundamentos"`
}

// TeseMinuta é a tese como sai na API.
type TeseMinuta struct {
	ID          string    `json:"id"`
	Titulo      string    `json:"titulo"`
	Area        string    `json:"area"`
	Texto       string    `json:"texto"`
	Fundamentos string    `json:"fundamentos"`
	Meu         bool      `json:"meu"`
	CriadoEm    time.Time `json:"criadoEm"`
}

// FiltroTeses filtra a lista por área e por palavras; vazio não filtra.
type FiltroTeses struct {
	Area  string
	Busca string
}

// valida apara e confere os limites e a área contra a lista do escritório.
func (m *Modulo) validaTese(ctx context.Context, tenant pgtype.UUID, e *EntradaTese) error {
	e.Titulo, e.Area, e.Fundamentos = strings.TrimSpace(e.Titulo), strings.TrimSpace(e.Area), strings.TrimSpace(e.Fundamentos)
	t := utf8.RuneCountInString(e.Texto)
	if e.Titulo == "" || utf8.RuneCountInString(e.Titulo) > maxTituloTese || strings.TrimSpace(e.Texto) == "" ||
		t > maxTextoTese || utf8.RuneCountInString(e.Fundamentos) > maxFundamentosTese {
		return ErrTeseInvalida
	}
	ok, err := listas.Ativa(ctx, m.pool, tenant, "area_direito", e.Area)
	if err != nil {
		return fmt.Errorf("ler áreas: %w", err)
	}
	if !ok {
		return ErrTeseInvalida
	}
	return nil
}

func teseDeDB(q QuemPrompt, r db.ListarTesesMinutaRow) TeseMinuta {
	return TeseMinuta{ID: r.ID.String(), Titulo: r.Titulo, Area: r.Area, Texto: r.Texto, Fundamentos: r.Fundamentos,
		Meu: q.Gestor || r.CriadoPor == q.UsuarioID, CriadoEm: r.CriadoEm.Time}
}

func textoOuNulo(s string) pgtype.Text {
	s = strings.TrimSpace(s)
	return pgtype.Text{String: s, Valid: s != ""}
}

// ListarTeses devolve as teses do escritório; com busca, as mais aderentes primeiro.
func (m *Modulo) ListarTeses(ctx context.Context, q QuemPrompt, f FiltroTeses) ([]TeseMinuta, error) {
	linhas, err := db.New(m.pool).ListarTesesMinuta(ctx, db.ListarTesesMinutaParams{
		TenantID: q.TenantID, Area: textoOuNulo(f.Area), Busca: textoOuNulo(f.Busca), Limite: maxTesesLista,
	})
	if err != nil {
		return nil, fmt.Errorf("listar teses: %w", err)
	}
	out := make([]TeseMinuta, 0, len(linhas))
	for _, r := range linhas {
		out = append(out, teseDeDB(q, r))
	}
	return out, nil
}

// teseParaMexer: outro tenant é 404; de outra pessoa, só o gestor mexe.
func teseParaMexer(ctx context.Context, qs *db.Queries, q QuemPrompt, id pgtype.UUID) error {
	r, err := qs.AcharTeseMinuta(ctx, db.AcharTeseMinutaParams{TenantID: q.TenantID, ID: id})
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrTeseNaoEncontrada
	}
	if err != nil {
		return fmt.Errorf("achar tese: %w", err)
	}
	if !q.Gestor && r.CriadoPor != q.UsuarioID {
		return ErrTeseSemPermissao
	}
	return nil
}

// buscaDaInstrucao vira as palavras do pedido numa busca "qualquer uma" (websearch_to_tsquery com or).
func buscaDaInstrucao(instrucao string) string {
	var palavras []string
	for _, p := range strings.FieldsFunc(instrucao, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }) {
		if utf8.RuneCountInString(p) >= 4 && len(palavras) < 30 {
			palavras = append(palavras, p)
		}
	}
	return strings.Join(palavras, " or ")
}

// tesesParaGeracao acha as teses do escritório que casam com o pedido; a IA recebe como sugestão.
func (m *Modulo) tesesParaGeracao(ctx context.Context, mi db.Minuta) ([]string, error) {
	busca := buscaDaInstrucao(mi.Titulo + " " + mi.Instrucao)
	if busca == "" {
		return nil, nil
	}
	linhas, err := db.New(m.pool).ListarTesesMinuta(ctx, db.ListarTesesMinutaParams{
		TenantID: mi.TenantID, Busca: pgtype.Text{String: busca, Valid: true}, Limite: tesesNaGeracao,
	})
	if err != nil {
		return nil, fmt.Errorf("teses da geração: %w", err)
	}
	out := make([]string, 0, len(linhas))
	for _, t := range linhas {
		s := "Tese do escritório que pode servir (use se couber, adaptando ao caso): " + t.Titulo + " (" + t.Area + ")\n" +
			cortar(t.Texto, charsTeseNaGeracao)
		if t.Fundamentos != "" {
			s += "\nFundamentos: " + t.Fundamentos
		}
		out = append(out, s)
	}
	return out, nil
}

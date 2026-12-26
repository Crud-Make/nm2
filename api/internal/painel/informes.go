package painel

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/painel/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// informeMax é o maxLength do contrato (Informe.texto) e o CHECK da migration 0217.
const informeMax = 500

// Prioridades do informe (PrioridadeDoInforme do contrato e CHECK da migration 0232), da mais urgente à que espera.
const (
	ExtremamenteUrgente = "extremamente_urgente"
	Urgente             = "urgente"
	Normal              = "normal"
	PodeEsperar         = "pode_esperar"
)

var prioridades = []string{ExtremamenteUrgente, Urgente, Normal, PodeEsperar}

var (
	// ErrInformeInvalido é o texto vazio, só com espaços ou acima de 500 caracteres (422).
	ErrInformeInvalido = errors.New("texto do informe inválido")
	// ErrPrioridadeInvalida é a prioridade fora de PrioridadeDoInforme (422).
	ErrPrioridadeInvalida = errors.New("prioridade do informe inválida")
	// ErrAlteracaoVazia é o PATCH sem texto nem prioridade (422, minProperties: 1).
	ErrAlteracaoVazia = errors.New("alteração do informe vazia")
	// ErrInformeNaoEncontrado é o informe inexistente, já encerrado ou de outro tenant (404).
	ErrInformeNaoEncontrado = errors.New("informe não encontrado")
)

// Informe é o schema Informe do contrato (spec 088 e 095).
type Informe struct {
	ID         pgtype.UUID `json:"id"`
	Texto      string      `json:"texto"`
	Prioridade string      `json:"prioridade"`
	AutorNome  string      `json:"autorNome"`
	CriadoEm   time.Time   `json:"criadoEm"`
}

// AlteracaoDoInforme é o corpo do PATCH: campo nulo fica como está.
type AlteracaoDoInforme struct {
	Texto      *string `json:"texto"`
	Prioridade *string `json:"prioridade"`
}

func textoValido(texto string) bool {
	return strings.TrimSpace(texto) != "" && utf8.RuneCountInString(texto) <= informeMax
}

// ListarInformes devolve os informes ativos do escritório, por prioridade e depois o mais recente (até 12).
func ListarInformes(ctx context.Context, b Banco, quem sessao.Identidade) ([]Informe, error) {
	linhas, err := db.New(b).ListarInformesAtivos(ctx, quem.TenantID)
	if err != nil {
		return nil, fmt.Errorf("listar informes: %w", err)
	}
	out := make([]Informe, 0, len(linhas))
	for _, l := range linhas {
		out = append(out, Informe{ID: l.ID, Texto: l.Texto, Prioridade: l.Prioridade, AutorNome: l.AutorNome,
			CriadoEm: l.CriadoEm.Time})
	}
	return out, nil
}

// CriarInforme grava o recado do admin para a equipe (prioridade vazia = normal); a mesma chave devolve o mesmo informe.
func CriarInforme(ctx context.Context, b Banco, quem sessao.Identidade, texto, prioridade string, chave pgtype.UUID) (
	Informe, error) {
	if !textoValido(texto) {
		return Informe{}, ErrInformeInvalido
	}
	if prioridade == "" {
		prioridade = Normal
	}
	if !slices.Contains(prioridades, prioridade) {
		return Informe{}, ErrPrioridadeInvalida
	}
	l, err := db.New(b).CriarInforme(ctx, db.CriarInformeParams{
		TenantID: quem.TenantID, Texto: texto, Prioridade: prioridade, AutorID: quem.UsuarioID, ChaveIdempotencia: chave,
	})
	if err != nil {
		return Informe{}, fmt.Errorf("criar informe: %w", err)
	}
	return Informe{ID: l.ID, Texto: l.Texto, Prioridade: l.Prioridade, AutorNome: l.AutorNome, CriadoEm: l.CriadoEm.Time}, nil
}

// AlterarInforme muda o texto e/ou a prioridade de um informe ativo; encerrado ou de outro tenant é não encontrado.
func AlterarInforme(ctx context.Context, b Banco, quem sessao.Identidade, id pgtype.UUID, a AlteracaoDoInforme) (
	Informe, error) {
	if a.Texto == nil && a.Prioridade == nil {
		return Informe{}, ErrAlteracaoVazia
	}
	p := db.AlterarInformeParams{TenantID: quem.TenantID, ID: id}
	if a.Texto != nil {
		if !textoValido(*a.Texto) {
			return Informe{}, ErrInformeInvalido
		}
		p.Texto = pgtype.Text{String: *a.Texto, Valid: true}
	}
	if a.Prioridade != nil {
		if !slices.Contains(prioridades, *a.Prioridade) {
			return Informe{}, ErrPrioridadeInvalida
		}
		p.Prioridade = pgtype.Text{String: *a.Prioridade, Valid: true}
	}
	l, err := db.New(b).AlterarInforme(ctx, p)
	if errors.Is(err, pgx.ErrNoRows) {
		return Informe{}, ErrInformeNaoEncontrado
	}
	if err != nil {
		return Informe{}, fmt.Errorf("alterar informe: %w", err)
	}
	return Informe{ID: l.ID, Texto: l.Texto, Prioridade: l.Prioridade, AutorNome: l.AutorNome, CriadoEm: l.CriadoEm.Time}, nil
}

// EncerrarInforme tira o informe do painel; já encerrado ou de outro tenant é não encontrado.
func EncerrarInforme(ctx context.Context, b Banco, quem sessao.Identidade, id pgtype.UUID) error {
	n, err := db.New(b).EncerrarInforme(ctx, db.EncerrarInformeParams{
		EncerradoPor: quem.UsuarioID, TenantID: quem.TenantID, ID: id,
	})
	if err != nil {
		return fmt.Errorf("encerrar informe: %w", err)
	}
	if n == 0 {
		return ErrInformeNaoEncontrado
	}
	return nil
}

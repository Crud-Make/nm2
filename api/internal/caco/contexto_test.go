package caco

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

func linhas(n int) []string {
	r := make([]string, n)
	for i := range r {
		r[i] = fmt.Sprintf("item %d", i)
	}
	return r
}

func TestContextoCortaSecaoEPulaFonteComFalha(t *testing.T) {
	var desdeEmail time.Time
	f := Fontes{
		Prazos:    func(context.Context, pgtype.UUID, time.Time) ([]string, error) { return linhas(20), nil },
		Atrasadas: func(context.Context, sessao.Identidade) ([]string, error) { return nil, errors.New("fora") },
		Reunioes: func(context.Context, pgtype.UUID, time.Time, time.Time) ([]string, error) {
			return []string{"10:00 com X"}, nil
		},
		Pendencias: func(context.Context, pgtype.UUID) ([]string, error) { return nil, nil },
		Emails: func(_ context.Context, _ pgtype.UUID, d time.Time) ([]string, error) {
			desdeEmail = d
			return []string{"de a: b"}, nil
		},
		Memorias: func(context.Context, Alvo) ([]string, error) { return []string{"combinou ligar"}, nil },
	}
	agora := time.Date(2026, 12, 16, 15, 0, 0, 0, time.UTC)
	txt, err := f.Contexto(t.Context(), Alvo{Papel: sessao.Admin}, agora)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(txt, "item 15") || !strings.Contains(txt, "item 14") {
		t.Errorf("seção não cortada em %d:\n%s", MaxPorSecao, txt)
	}
	if strings.Contains(txt, "atrasadas") || strings.Contains(txt, "Pendências abertas") {
		t.Errorf("seção com falha ou vazia apareceu:\n%s", txt)
	}
	for _, s := range []string{"10:00 com X", "de a: b", "combinou ligar"} {
		if !strings.Contains(txt, s) {
			t.Errorf("faltou %q", s)
		}
	}
	if !desdeEmail.Equal(agora.Add(-Intervalo)) {
		t.Errorf("e-mails desde %v", desdeEmail)
	}
}

func TestContextoSemGmailNemNada(t *testing.T) {
	vazio := func(context.Context, pgtype.UUID) ([]string, error) { return nil, nil }
	f := Fontes{
		Prazos:     func(context.Context, pgtype.UUID, time.Time) ([]string, error) { return nil, nil },
		Atrasadas:  func(context.Context, sessao.Identidade) ([]string, error) { return nil, nil },
		Reunioes:   func(context.Context, pgtype.UUID, time.Time, time.Time) ([]string, error) { return nil, nil },
		Pendencias: vazio,
		Memorias:   func(context.Context, Alvo) ([]string, error) { return nil, nil },
	}
	txt, err := f.Contexto(t.Context(), Alvo{}, time.Now())
	if err != nil || txt != "" {
		t.Fatalf("txt=%q err=%v, quero vazio", txt, err)
	}
}

// Os e-mails do escritório só entram na situação lida por quem administra; na rodada, cujo resumo a equipe toda lê, nunca.
func TestContextoEmailsSoDaAdministracao(t *testing.T) {
	nada := func(context.Context, pgtype.UUID) ([]string, error) { return nil, nil }
	f := Fontes{
		Prazos:     func(context.Context, pgtype.UUID, time.Time) ([]string, error) { return nil, nil },
		Atrasadas:  func(context.Context, sessao.Identidade) ([]string, error) { return nil, nil },
		Reunioes:   func(context.Context, pgtype.UUID, time.Time, time.Time) ([]string, error) { return nil, nil },
		Pendencias: nada,
		Emails:     func(context.Context, pgtype.UUID, time.Time) ([]string, error) { return []string{"de a: b"}, nil },
		Memorias:   func(context.Context, Alvo) ([]string, error) { return nil, nil },
	}
	for papel, quer := range map[sessao.Papel]bool{"": false, sessao.Admin: true, sessao.Gestor: false, sessao.Atendente: false} {
		if txt, err := f.Contexto(t.Context(), Alvo{Papel: papel}, time.Now()); err != nil || strings.Contains(txt, "de a: b") != quer {
			t.Errorf("papel %q: %q, %v; quero e-mail = %v", papel, txt, err, quer)
		}
	}
}

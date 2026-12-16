package caco

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/fala"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

type semSessao struct{}

func (semSessao) Validar(context.Context, []byte) (sessao.Identidade, error) {
	return sessao.Identidade{}, errors.New("sem sessão")
}

func vozFalsa(instr *string) VozAoVivo {
	return VozAoVivo{
		Persona:  "PERSONA\n",
		Conversa: func(context.Context, sessao.Identidade) (string, error) { return "c1", nil },
		Nome:     func(context.Context, sessao.Identidade) string { return "Dr. Carlos" },
		Memorias: func(_ context.Context, a Alvo) ([]string, error) {
			return []string{"combinado: ligar " + a.Tenant.String()}, nil
		},
		Situacao: func(context.Context, Alvo) (string, error) { return "nada", nil },
		Acervo:   func(context.Context, pgtype.UUID, string) (string, error) { return "trecho", nil },
		Lei:      func(_ context.Context, p, n, a string) (string, error) { return n + "|" + a + "|" + p, nil },
		Chave: func(_ context.Context, i string, fs []fala.FerramentaAoVivo) (fala.ChaveAoVivo, error) {
			*instr = i
			return fala.ChaveAoVivo{Valor: "ek_x", Expira: time.Unix(1, 0)}, nil
		},
		Estourado: func(context.Context, pgtype.UUID) bool { return false },
	}
}

func TestVozAoVivo_SessaoLevaPersonaEMemoriasDoTenant(t *testing.T) {
	var instr string
	quem := sessao.Identidade{TenantID: pgtype.UUID{Bytes: [16]byte{1}, Valid: true}}
	s, err := vozFalsa(&instr).AbrirSessao(t.Context(), quem)
	if err != nil || s.ClientSecret != "ek_x" || s.ConversaID != "c1" || s.Modelo != fala.ModeloAoVivo {
		t.Fatalf("sessão = %+v, %v", s, err)
	}
	for _, quer := range []string{"PERSONA", "não chame pelo nome da conta", "combinado: ligar " + quem.TenantID.String()} {
		if !strings.Contains(instr, quer) {
			t.Errorf("instruções sem %q", quer)
		}
	}
	if _, err := vozFalsa(&instr).Executar(t.Context(), quem, "apagar_tudo", nil); !errors.Is(err, ErrFerramentaDesconhecida) {
		t.Errorf("ferramenta de escrita aceita: %v", err)
	}
}

func TestVozAoVivo_SemSessao401(t *testing.T) {
	var instr string
	for _, rt := range vozFalsa(&instr).Rotas(semSessao{}) {
		w := httptest.NewRecorder()
		rt.Handler(w, httptest.NewRequest(http.MethodPost, rt.Caminho, strings.NewReader("{}")))
		if w.Code != http.StatusUnauthorized {
			t.Errorf("%s = %d, quer 401", rt.Caminho, w.Code)
		}
	}
}

func TestVozAoVivo_BuscarLei(t *testing.T) {
	var instr string
	v := vozFalsa(&instr)
	if _, err := v.AbrirSessao(t.Context(), sessao.Identidade{}); err != nil || !strings.Contains(instr, "chame buscar_lei") {
		t.Fatalf("persona sem buscar_lei: %v", err)
	}
	got, err := v.Executar(t.Context(), sessao.Identidade{}, "buscar_lei", map[string]any{"pergunta": "multa", "norma": " CLT ", "artigo": "477"})
	if err != nil || got != "CLT|477|multa" {
		t.Errorf("buscar_lei = %q, %v", got, err)
	}
}

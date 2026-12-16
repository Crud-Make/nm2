package caco

import (
	"context"
	"errors"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

func vozComAcao(gravou *atomic.Int32) VozAoVivo {
	var instr string
	v := vozFalsa(&instr)
	v.Propostas = &Propostas{}
	v.Acoes = map[string]AcaoDeVoz{"criar_tarefa": {Papel: sessao.Atendente,
		Preparar: func(_ context.Context, _ sessao.Identidade, a map[string]any) (string, func(context.Context) (string, error), error) {
			return "Vou criar " + a["titulo"].(string) + ".", func(context.Context) (string, error) {
				gravou.Add(1)
				return "Feito.", nil
			}, nil
		}}}
	return v
}

func idDaProposta(t *testing.T, r string) string {
	t.Helper()
	_, depois, ok := strings.Cut(r, "Proposta ")
	if !ok {
		t.Fatalf("sem proposta: %q", r)
	}
	return depois[:16]
}

func TestVozAcoes_SemConfirmarNaoGravaEConfirmarDuasVezesGravaUma(t *testing.T) {
	var gravou atomic.Int32
	v := vozComAcao(&gravou)
	quem := sessao.Identidade{TenantID: pgtype.UUID{Bytes: [16]byte{1}, Valid: true}, UsuarioID: pgtype.UUID{Bytes: [16]byte{2}, Valid: true}, Papel: sessao.Atendente}
	r, err := v.Executar(t.Context(), quem, "propor_acao", map[string]any{"tipo": "criar_tarefa", "titulo": "ligar"})
	if err != nil || !strings.Contains(r, "Vou criar ligar.") || gravou.Load() != 0 {
		t.Fatalf("propor = %q, %v, gravou %d", r, err, gravou.Load())
	}
	id := idDaProposta(t, r)
	outro := quem
	outro.UsuarioID = pgtype.UUID{Bytes: [16]byte{3}, Valid: true}
	if r, _ := v.Executar(t.Context(), outro, "confirmar_acao", map[string]any{"id": id}); gravou.Load() != 0 {
		t.Fatalf("outro usuário confirmou: %q", r)
	}
	for range 2 {
		if r, _ := v.Executar(t.Context(), quem, "confirmar_acao", map[string]any{"id": id}); r != "Feito." {
			t.Errorf("confirmar = %q", r)
		}
	}
	if gravou.Load() != 1 {
		t.Errorf("gravou %d vezes, quer 1", gravou.Load())
	}
}

func TestVozAcoes_PapelSemAcaoNaoVeFerramenta(t *testing.T) {
	var gravou atomic.Int32
	v := vozComAcao(&gravou)
	v.Acoes["criar_tarefa"] = AcaoDeVoz{Papel: sessao.Gestor, Preparar: v.Acoes["criar_tarefa"].Preparar}
	if _, err := v.Executar(t.Context(), sessao.Identidade{Papel: sessao.Atendente}, "propor_acao", map[string]any{"tipo": "criar_tarefa", "titulo": "x"}); !errors.Is(err, ErrFerramentaDesconhecida) {
		t.Errorf("atendente propôs: %v", err)
	}
}

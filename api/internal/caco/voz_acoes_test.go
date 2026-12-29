package caco

import (
	"context"
	"errors"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/fala"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

func vozComAcao(gravou *atomic.Int32) VozAoVivo {
	var instr string
	v := vozFalsa(&instr)
	v.Propostas = &Propostas{}
	v.Falas = func(context.Context, sessao.Identidade, string, time.Time) ([]fala.FalaDaSessao, error) {
		return []fala.FalaDaSessao{{DoModelo: true, Texto: "Vou criar ligar. Confirma?"}, {Texto: "Sim."}}, nil
	}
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

// Spec 113, item 5: o modelo chama confirmar_acao, mas só a fala da pessoa depois da leitura do resumo grava.
func TestVozAcoes_SoOSimFaladoDepoisDaLeituraGrava(t *testing.T) {
	caco := func(s string) fala.FalaDaSessao { return fala.FalaDaSessao{DoModelo: true, Texto: s} }
	pessoa := func(s string) fala.FalaDaSessao { return fala.FalaDaSessao{Texto: s} }
	leitura := caco("Vou criar a tarefa de ligar. Confirma?")
	for nome, c := range map[string]struct {
		falas []fala.FalaDaSessao
		grava int32
	}{
		"nenhuma fala":                       {nil, 0},
		"só a leitura":                       {[]fala.FalaDaSessao{leitura}, 0},
		"pedido atrasado, sem o Caco":        {[]fala.FalaDaSessao{pessoa("Pode criar.")}, 0},
		"sim atrasado, antes da leitura":     {[]fala.FalaDaSessao{pessoa("Sim."), leitura}, 0},
		"sim sem ouvir o resumo":             {[]fala.FalaDaSessao{caco("Deixa eu ver aqui…"), pessoa("Sim.")}, 0},
		"não":                                {[]fala.FalaDaSessao{leitura, pessoa("Não.")}, 0},
		"mudou":                              {[]fala.FalaDaSessao{leitura, pessoa("Sim, mas para sexta.")}, 0},
		"sim e depois espera":                {[]fala.FalaDaSessao{leitura, pessoa("Sim."), pessoa("Espera.")}, 0},
		"não, e um certo para a despedida":   {[]fala.FalaDaSessao{leitura, pessoa("Não."), caco("Tudo bem, não faço."), pessoa("Certo.")}, 0},
		"sim depois da leitura":              {[]fala.FalaDaSessao{pessoa("Cria a tarefa de ligar."), leitura, pessoa("Sim, pode.")}, 1},
		"não, leitura de novo e sim":         {[]fala.FalaDaSessao{leitura, pessoa("Não."), leitura, pessoa("Isso mesmo.")}, 1},
		"sim e o Caco falando ao gravar":     {[]fala.FalaDaSessao{leitura, pessoa("Confirmo."), caco("Gravando aqui…")}, 1},
		"leitura em duas falas, sim em duas": {[]fala.FalaDaSessao{caco("Vou criar a tarefa"), caco("de ligar, certo?"), pessoa("Sim."), pessoa("Pode.")}, 1},
	} {
		t.Run(nome, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				var gravou atomic.Int32
				v := vozComAcao(&gravou)
				v.Falas = func(context.Context, sessao.Identidade, string, time.Time) ([]fala.FalaDaSessao, error) {
					return c.falas, nil
				}
				quem := sessao.Identidade{Papel: sessao.Atendente}
				r, err := v.Executar(t.Context(), quem, "propor_acao", map[string]any{"tipo": "criar_tarefa", "titulo": "ligar"})
				if err != nil {
					t.Fatal(err)
				}
				r, err = v.Executar(t.Context(), quem, "confirmar_acao", map[string]any{"id": idDaProposta(t, r)})
				if err != nil || gravou.Load() != c.grava || c.grava == 0 && r != naoOuviOSim {
					t.Errorf("gravou %d, quer %d: %q, %v", gravou.Load(), c.grava, r, err)
				}
			})
		})
	}
}

// A transcrição do sim chega um instante depois da chamada: a confirmação espera por ela, lendo só o que veio da proposta em diante.
func TestVozAcoes_EsperaATranscricaoDoSim(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var gravou atomic.Int32
		v := vozComAcao(&gravou)
		inicio := time.Now()
		v.Falas = func(_ context.Context, _ sessao.Identidade, conversa string, desde time.Time) ([]fala.FalaDaSessao, error) {
			if conversa != "c1" || !desde.Equal(inicio) {
				t.Errorf("leu a conversa %q desde %s, quer c1 desde %s", conversa, desde, inicio)
			}
			fs := []fala.FalaDaSessao{{DoModelo: true, Texto: "Vou criar ligar. Confirma?"}}
			if time.Since(inicio) > 2*time.Second {
				fs = append(fs, fala.FalaDaSessao{Texto: "Tá bom."})
			}
			return fs, nil
		}
		quem := sessao.Identidade{Papel: sessao.Atendente}
		r, _ := v.Executar(t.Context(), quem, "propor_acao", map[string]any{"tipo": "criar_tarefa", "titulo": "ligar"})
		if r, err := v.Executar(t.Context(), quem, "confirmar_acao", map[string]any{"id": idDaProposta(t, r)}); err != nil || gravou.Load() != 1 {
			t.Errorf("gravou %d: %q, %v", gravou.Load(), r, err)
		}
	})
}

func TestEhAceite(t *testing.T) {
	for _, s := range []string{"sim", "Sim!", "pode", "Pode sim.", "confirmo", "Isso", "isso mesmo", "É isso aí.", "certo", "OK", "tá bom", "Está bom.", "claro",
		"Claro que sim", "manda ver", "Pode ser", "Sim, pode criar a tarefa, por favor.", "Então pode lançar", "com certeza", "Sim. Sim.",
		"Aham", "bora", "Fechado!", "quero sim", "Pode salvar", "sim, valeu"} {
		if !ehAceite(s) {
			t.Errorf("%q não foi aceite", s)
		}
	}
	for _, s := range []string{"", "...", "não", "Não, pode deixar.", "pode deixar", "Sim, mas para sexta", "sim, dia 20", "sim, 20", "espera", "peraí", "Pera aí, isso não",
		"cancela", "muda pra amanhã", "na verdade, sim", "Pode, só que com outro prazo", "claro que não", "pode criar uma tarefa", "Pode criar uma tarefa para ligar para o cliente",
		"Isso?", "sim ou não", "tá", "obrigado", "valeu", "quero mudar", "bora ver outro", "pode parar", "certo, e a audiência"} {
		if ehAceite(s) {
			t.Errorf("%q virou aceite", s)
		}
	}
}

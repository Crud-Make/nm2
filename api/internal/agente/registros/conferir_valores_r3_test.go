package registros

import (
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

// P0.2 a P0.4 (Thiago, 20/12/2026): os textos reais da rodada 3, com as chamadas reais, rodam pelo agente no banco de
// teste; testdata/r3_p0_ausencia_20261220.json é o recorte de r3-replay.json com esses casos.
type casoR3Real struct {
	ID       string `json:"id"`
	Papel    string `json:"papel"`
	Pergunta string `json:"pergunta"`
	Chamadas []struct {
		Nome    string          `json:"nome"`
		Entrada json.RawMessage `json:"entrada"`
	} `json:"chamadas"`
	Texto string `json:"texto"`
}

func casosR3Reais(t *testing.T) map[string]casoR3Real {
	t.Helper()
	b, err := os.ReadFile("testdata/r3_p0_ausencia_20261220.json")
	if err != nil {
		t.Fatal(err)
	}
	var cs []casoR3Real
	if err := json.Unmarshal(b, &cs); err != nil {
		t.Fatal(err)
	}
	m := map[string]casoR3Real{}
	for _, c := range cs {
		m[c.ID] = c
	}
	return m
}

// rodarReal roda as chamadas gravadas de uma vez e o texto gravado; devolve a resposta e as falhas da conferência.
func (a *ambiente) rodarReal(t *testing.T, k casoR3Real, txt string) (string, []string) {
	t.Helper()
	var cs []ia.Chamada
	for i, c := range k.Chamadas {
		cs = append(cs, ia.Chamada{ID: fmt.Sprintf("r%d", i), Nome: c.Nome, Entrada: c.Entrada})
	}
	todas := func([]ia.Resultado) ia.Resposta { return ia.Resposta{Chamadas: cs} }
	quem := a.atendente
	if k.Papel == "admin" {
		quem = a.admin
	}
	got, rs := a.perguntar(t, quem, k.Pergunta, todas, texto(txt))
	return got, falhasConferidas(rs)
}

func falhasConferidas(rs []equipe.Registro) []string {
	var out []string
	for _, r := range rs {
		if r.Ferramenta != FerramentaConferir {
			continue
		}
		var p struct {
			Falhas []string `json:"falhas"`
		}
		_ = json.Unmarshal(r.Parametros, &p)
		out = append(out, p.Falhas...)
	}
	return out
}

// Ausências verdadeiras da rodada 3 que o CACO trocava pela genérica: os valores de valores_dos_filtros, a consulta
// filtrada pela lacuna e a contagem agrupada sustentam a frase; a resposta do modelo chega à pessoa.
func TestR3_AusenciaVerdadeiraComBaseMantida(t *testing.T) {
	a := novoAmbiente(t)
	cs := casosR3Reais(t)
	for _, id := range []string{"45#12", "45#13", "45#19", "45#29", "45#37", "21#3", "21#18", "R3#14", "R3#16", "45#39"} {
		t.Run(id, func(t *testing.T) {
			k := cs[id]
			got, falhas := a.rodarReal(t, k, k.Texto)
			inicio := string([]rune(k.Texto)[:40])
			if len(falhas) > 0 || !strings.HasPrefix(got, inicio) {
				t.Fatalf("falhas %v; resposta trocada:\n%s", falhas, got)
			}
		})
	}
}

// 45#24 e 21#12: a ausência verdadeira não cai em ausencia_sem_base nem em contagem_na_ausencia pelo "[n]".
func TestR3_SemFalhaDeAusenciaIndevida(t *testing.T) {
	a := novoAmbiente(t)
	cs := casosR3Reais(t)
	for _, id := range []string{"45#24", "21#12"} {
		t.Run(id, func(t *testing.T) {
			_, falhas := a.rodarReal(t, cs[id], cs[id].Texto)
			if slices.Contains(falhas, FalhaAusenciaSemBase) || slices.Contains(falhas, FalhaContagemNaAusencia) {
				t.Fatalf("falhas %v", falhas)
			}
		})
	}
}

// R3#29: o prazo da c04 é o texto "não retornado pela origem." (prazoTextoNaoData); "não tem prazo" é ausência falsa.
func TestR3_29PrazoTextoNaoDataContradizAusencia(t *testing.T) {
	a := novoAmbiente(t)
	k := casosR3Reais(t)["R3#29"]
	got, falhas := a.rodarReal(t, k, k.Texto)
	if !slices.Contains(falhas, FalhaAusenciaContraditada) || strings.Contains(got, "não tem prazo") {
		t.Fatalf("ausência falsa aceita: falhas %v\n%s", falhas, got)
	}
}

// R3#31, R3#32, 45#24, 45#26: o número de valores_dos_filtros não prova contagem (a resposta é trocada), mas a
// montada lista os valores que vieram, sem número e sem dizer ausência.
func TestR3_ValoresListadosSemContagem(t *testing.T) {
	a := novoAmbiente(t)
	cs := casosR3Reais(t)
	casos := map[string][]string{"R3#31": {"em andamento", "concluída"}, "R3#32": {"Ana Souza", "Bruno Lima"},
		"45#24": {"Benefício Assistencial", "Benefício Previdenciário"}, "45#26": {"Benefício Assistencial", "Benefício Previdenciário"}}
	for id, quer := range casos {
		t.Run(id, func(t *testing.T) {
			got, falhas := a.rodarReal(t, cs[id], cs[id].Texto)
			if !slices.Contains(falhas, FalhaNumero) {
				t.Fatalf("número de valores_dos_filtros aceito: %v\n%s", falhas, got)
			}
			c := a.colhidoDe(t, cs[id])
			l := ValoresListados(cs[id].Texto, c)
			for _, q := range quer {
				if !strings.Contains(l, q) {
					t.Fatalf("sem %q na lista:\n%s", q, l)
				}
			}
			if strings.ContainsAny(l, "0123456789") || strings.HasPrefix(l, PrefixoSemInformacao) {
				t.Fatalf("lista com número ou ausência:\n%s", l)
			}
		})
	}
}

// colhidoDe roda as chamadas reais pelo módulo e devolve o colhido, como o agente o guarda.
func (a *ambiente) colhidoDe(t *testing.T, k casoR3Real) *colhido {
	t.Helper()
	quem := a.atendente
	if k.Papel == "admin" {
		quem = a.admin
	}
	ag, c := New(a.m, nil), novoColhido()
	for _, ch := range k.Chamadas {
		r, _ := ag.Chamar(t.Context(), quem, ia.Chamada{Nome: ch.Nome, Entrada: ch.Entrada})
		c.guardar(ch.Nome, ch.Entrada, r)
	}
	return c
}

// Casos negativos: a ausência falsa continua barrada mesmo com valores_dos_filtros, e o número dele não vira prova.
func TestR3_ValoresNaoSustentamAusenciaFalsa(t *testing.T) {
	a := novoAmbiente(t)
	vals := casoR3Real{Papel: "admin", Pergunta: "quantas tarefas da lista Trabalhista?"}
	vals.Chamadas = append(vals.Chamadas, casosR3Reais(t)["45#37"].Chamadas...)
	for _, frase := range []string{
		"Não encontrei uma lista chamada Trabalhista na fotografia histórica.",
		"Não há nenhum responsável Ana Souza nos registros.",
		"Não achei o status em andamento nos registros.",
	} {
		got, falhas := a.rodarReal(t, vals, frase)
		if !slices.Contains(falhas, FalhaAusenciaSemBase) || strings.Contains(got, frase) {
			t.Fatalf("ausência falsa aceita %q: %v\n%s", frase, falhas, got)
		}
	}
	c01 := casoR3Real{Papel: "admin", Pergunta: "qual o prazo da c01?", Chamadas: casosR3Reais(t)["R3#29"].Chamadas}
	c01.Chamadas[0].Entrada = json.RawMessage(`{"entidade":"clickup_tarefa","filtros":{"ids":["c01"]}}`)
	for _, frase := range []string{"Sem informação: a tarefa c01 não tem prazo preenchido no registro.", "A c01 está sem prazo."} {
		if got, falhas := a.rodarReal(t, c01, frase); len(falhas) == 0 || strings.Contains(got, frase) {
			t.Fatalf("c01 sem prazo aceita %q: %v\n%s", frase, falhas, got)
		}
	}
	r31 := casosR3Reais(t)["R3#31"]
	if _, falhas := a.rodarReal(t, r31, "Há 3 tarefas concluídas e 5 em andamento."); !slices.Contains(falhas, FalhaNumero) {
		t.Fatalf("contagem de valores_dos_filtros aceita: %v", falhas)
	}
}

// P0.4: o "[n]" de fonte não é contagem na ausência, e a frase de campo vazio montada leva o campo e o ID.
func TestR3_MarcadorNaoEContagemECampoVazioComCampo(t *testing.T) {
	a := novoAmbiente(t)
	k := casosR3Reais(t)["45#39"]
	c := a.colhidoDe(t, k)
	if len(c.fontes) != 1 {
		t.Fatalf("fontes %d, recusas %v", len(c.fontes), c.recusas)
	}
	if contagemNaAusencia(k.Texto, c) {
		t.Fatal("[1] contou como número na ausência")
	}
	if contagemNaAusencia("Sem informação: a tarefa c03 não tem prazo; são 2 tarefas.", c) == false {
		t.Fatal("número de verdade na ausência passou")
	}
	if f := fraseDeAusencia("Sem informação: a tarefa c03 não tem prazo preenchido no registro.", c); !strings.Contains(f, "c03 não tem prazo preenchido") {
		t.Fatalf("frase de campo vazio sem campo ou ID: %q", f)
	}
}

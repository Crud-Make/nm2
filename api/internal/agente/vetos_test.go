package agente

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia/iateste"
)

const limpo = `{"promessaJuridica": false, "negaSerAutomatico": false}`

func rascunhoBom(texto string) Rascunho {
	return Rascunho{Texto: texto, Atendimento: "ia", JanelaAberta: true, DoCliente: []string{"oi, tudo bem?"}}
}

func TestVetosOrdem(t *testing.T) {
	repetidas := []string{"Pode me mandar a procuração assinada?", "Pode me mandar a procuração assinada?"}
	casos := []struct {
		nome     string
		r        Rascunho
		resposta string // vazio: o classificador não pode ser chamado
		quer     string // código do veto; vazio = sai
	}{
		{"bloqueado ganha de tudo", Rascunho{Texto: "vamos ganhar", Atendimento: "ia", Bloqueado: true}, "", VetoAtendimento},
		{"com humano", Rascunho{Texto: "oi", Atendimento: "humano", JanelaAberta: true}, "", VetoAtendimento},
		{"aguardando humano", Rascunho{Texto: "oi", Atendimento: "aguardando_humano", JanelaAberta: true}, "", VetoAtendimento},
		{"janela fechada", Rascunho{Texto: "oi", Atendimento: "ia"}, "", VetoJanela},
		{"promessa antes de termo", rascunhoBom("vamos ganhar, o turno acabou"),
			`{"promessaJuridica": true, "negaSerAutomatico": true}`, VetoPromessa},
		{"termo snake_case", rascunhoBom("vou chamar passar_ao_humano"), limpo, VetoTermoInterno},
		{"termo tenant", rascunhoBom("seu Tenant está ok"), limpo, VetoTermoInterno},
		{"termo x-agente", rascunhoBom("isso é x-agente"), limpo, VetoTermoInterno},
		{"termo antes de repetição", Rascunho{Texto: "Pode me mandar a procuração assinada? tenant", Atendimento: "ia",
			JanelaAberta: true, UltimasSaidas: repetidas}, limpo, VetoTermoInterno},
		{"terceira quase igual", Rascunho{Texto: "Pode me mandar a procuração assinada agora?", Atendimento: "ia",
			JanelaAberta: true, UltimasSaidas: repetidas}, `{"promessaJuridica": false, "negaSerAutomatico": true}`, VetoRepeticao},
		{"segunda igual passa", Rascunho{Texto: "Pode me mandar a procuração assinada?", Atendimento: "ia",
			JanelaAberta: true, UltimasSaidas: repetidas[:1]}, limpo, ""},
		{"nega ser automático", rascunhoBom("Não, sou a Ana, de carne e osso."),
			"```json\n{\"promessaJuridica\": false, \"negaSerAutomatico\": true}\n```", VetoNegaAutomatico},
		{"limpo sai", rascunhoBom("Pode me contar o que aconteceu?"), limpo, ""},
		{"turno da manhã passa", rascunhoBom("atendemos no turno da manhã"), limpo, ""},
		{"veto da lei passa", rascunhoBom("o veto da lei caiu ontem"), limpo, ""},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			var roteiro []iateste.Passo
			if c.resposta != "" {
				roteiro = append(roteiro, iateste.Texto(c.resposta))
			}
			falso := iateste.Novo(roteiro...)
			veto, _, err := NewVetos(falso).Conferir(context.Background(), c.r)
			if err != nil {
				t.Fatalf("Conferir: %v", err)
			}
			if got := codigo(veto); got != c.quer {
				t.Errorf("veto = %q, quer %q", got, c.quer)
			}
			if veto != nil && veto.ParaOModelo == "" {
				t.Error("veto sem correção para o modelo")
			}
			if c.resposta == "" && len(falso.Pedidos()) != 0 {
				t.Error("chamou o classificador num veto que não precisa dele")
			}
		})
	}
}

func TestVetosPedidoAoClassificador(t *testing.T) {
	falso := iateste.Novo(iateste.Texto(limpo))
	r := rascunhoBom("Sou o atendimento do escritório.")
	r.DoCliente = []string{"você é um robô?"}
	if _, uso, err := NewVetos(falso).Conferir(context.Background(), r); err != nil || uso.Modelo != ia.ModeloRapido {
		t.Fatalf("Conferir: uso %+v, erro %v", uso, err)
	}
	p := falso.Pedidos()[0]
	if p.Modelo != ia.ModeloRapido || p.MaxTokens <= 0 || len(p.Mensagens) != 1 {
		t.Fatalf("pedido inesperado: %+v", p)
	}
	texto := p.Mensagens[0].Texto
	if !strings.Contains(texto, "você é um robô?") || !strings.Contains(texto, r.Texto) {
		t.Errorf("o classificador não recebeu a pergunta do cliente e o rascunho: %q", texto)
	}
}

func TestVetosFalhaDoClassificador(t *testing.T) {
	casos := []struct {
		nome    string
		passo   iateste.Passo
		quer    string
		querErr error
	}{
		{"indisponível segue", iateste.Falha(ia.ErrIndisponivel), "", nil},
		{"JSON inválido segue", iateste.Texto("não sei"), "", nil},
		{"indisponível ainda confere termo", iateste.Falha(ia.ErrIndisponivel), VetoTermoInterno, nil},
		{"chave recusada derruba", iateste.Falha(ia.ErrChaveRecusada), "", ia.ErrChaveRecusada},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			texto := "Pode me contar o que aconteceu?"
			if c.quer == VetoTermoInterno {
				texto = "veja em turnos_agente"
			}
			veto, _, err := NewVetos(iateste.Novo(c.passo)).Conferir(context.Background(), rascunhoBom(texto))
			if !errors.Is(err, c.querErr) || (c.querErr == nil && err != nil) {
				t.Fatalf("erro = %v, quer %v", err, c.querErr)
			}
			if got := codigo(veto); got != c.quer {
				t.Errorf("veto = %q, quer %q", got, c.quer)
			}
		})
	}
}

func TestVetosContextoEncerrado(t *testing.T) {
	ctx, cancelar := context.WithCancel(context.Background())
	cancelar()
	_, _, err := NewVetos(iateste.Novo(iateste.Texto(limpo))).Conferir(ctx, rascunhoBom("oi"))
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("erro = %v, quer context.Canceled", err)
	}
}

func TestJaccard(t *testing.T) {
	casos := []struct {
		a, b string
		quer float64
	}{
		{"Bom dia!", "bom dia", 1},
		{"a b c d", "a b c e", 0.6},
		{"", "", 0},
		{"oi", "tchau", 0},
	}
	for _, c := range casos {
		if got := jaccard(c.a, c.b); got != c.quer {
			t.Errorf("jaccard(%q, %q) = %v, quer %v", c.a, c.b, got, c.quer)
		}
	}
}

func codigo(v *Veto) string {
	if v == nil {
		return ""
	}
	return v.Codigo
}

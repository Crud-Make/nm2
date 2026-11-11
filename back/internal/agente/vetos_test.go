package agente

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/Crud-Make/nm2/back/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/back/internal/plataforma/ia/iateste"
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
		{"e-mail com sublinhado passa", rascunhoBom("Pode mandar para maria_souza@exemplo.com.br"), limpo, ""},
		{"snake_case fora do e-mail barra", rascunhoBom("mande para maria@exemplo.com, veja turnos_agente"), limpo, VetoTermoInterno},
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

// Spec 027, cenário 2: o classificador vê os trechos do material do turno; sem consulta, o pedido não muda.
func TestVetosPedidoComMaterial(t *testing.T) {
	r := rascunhoBom("A consulta custa R$ 300.")
	if strings.Contains(pedidoDoClassificador(r), "material") {
		t.Errorf("sem consulta, o pedido não fala de material: %q", pedidoDoClassificador(r))
	}
	r.Material = []string{"Consulta inicial: R$ 300", "Retorno: sem custo"}
	texto := pedidoDoClassificador(r)
	if !strings.Contains(texto, "Consulta inicial: R$ 300") || !strings.Contains(texto, "Retorno: sem custo") {
		t.Errorf("o classificador não recebeu os trechos: %q", texto)
	}
	if !strings.Contains(instrucoesDoClassificador, "nos trechos do material") {
		t.Error("as instruções do classificador precisam aceitar valor que está no material")
	}
}

// O classificador falha fechado: sem ele o rascunho não sai e o turno repete (cenários 12 e 19).
func TestVetosFalhaDoClassificador(t *testing.T) {
	casos := []struct {
		nome    string
		passo   iateste.Passo
		querErr error
	}{
		{"indisponível", iateste.Falha(ia.ErrIndisponivel), ia.ErrIndisponivel},
		{"recusa do modelo", iateste.Falha(ia.ErrRecusado), ia.ErrIndisponivel},
		{"JSON inválido", iateste.Texto("não sei"), ia.ErrIndisponivel},
		{"JSON sem objeto fechado", iateste.Texto(`{"promessaJuridica": tru`), ia.ErrIndisponivel},
		{"chave recusada", iateste.Falha(ia.ErrChaveRecusada), ia.ErrChaveRecusada},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			veto, _, err := NewVetos(iateste.Novo(c.passo)).Conferir(context.Background(), rascunhoBom("veja turnos_agente"))
			if !errors.Is(err, c.querErr) {
				t.Fatalf("erro = %v, quer %v", err, c.querErr)
			}
			if errors.Is(c.querErr, ia.ErrChaveRecusada) && errors.Is(err, ia.ErrIndisponivel) {
				t.Error("chave recusada não pode virar indisponível: o turno repetiria em vez de cancelar")
			}
			if veto != nil {
				t.Errorf("veto = %q junto com erro, quer nil", veto.Codigo)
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

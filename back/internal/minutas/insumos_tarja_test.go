package minutas

import (
	"strings"
	"testing"
)

// Spec 019, item 15 nos insumos: nome de terceiro nas orientações e nas peças de estilo não vai à IA.

const terceiro = "Carlos Alberto Nunes"

// Dado uma peça de estilo e uma orientação com o nome de um terceiro, quando o contexto é tarjado (minuta comum),
// então o nome some das orientações e o devolver o traz de volta.
func TestInsumosTarjamTerceiroEDevolvem(t *testing.T) {
	b := brutos{caso: "## Pedido\nCobrança.", in: insumos{
		estilo:        EstiloProprio,
		orientacoes:   []string{"Contestação: cite o caso de " + terceiro + " como exemplo"},
		trechosEstilo: []string{"Requer a citação de " + terceiro + ", já qualificado."},
	}}
	c, err := b.tarjar(false, nomeCliente)
	if err != nil {
		t.Fatal(err)
	}
	volatil := orientacoes(c.insumos)
	if strings.Contains(volatil, "Carlos") || strings.Contains(volatil, "Nunes") {
		t.Fatalf("nome de terceiro chegou à IA: %q", volatil)
	}
	if !strings.Contains(volatil, "[PESSOA_") || !strings.Contains(volatil, "Requer a citação de") {
		t.Errorf("orientações sem o marcador ou sem o texto da peça: %q", volatil)
	}
	if got := c.anon.devolver(volatil); !strings.Contains(got, terceiro) {
		t.Errorf("devolver não restaurou o nome: %q", got)
	}
}

// Dado o caso com nome de terceiro numa minuta comum, quando tarjado, então o caso fica como era (a tarja larga é só
// dos insumos e da minuta sigilosa).
func TestInsumosNaoLigamTarjaLargaNoCaso(t *testing.T) {
	b := brutos{caso: "O réu " + terceiro + " deve.", in: insumos{trechosEstilo: []string{"Peça de " + terceiro}}}
	c, err := b.tarjar(false, nomeCliente)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(c.caso, terceiro) {
		t.Errorf("caso da minuta comum perdeu o nome do réu: %q", c.caso)
	}
}

// Dado três peças de estilo com o nome de um terceiro, quando a minuta é gerada, então o pedido da redação à IA não
// leva o nome.
func TestPecaDeEstiloComTerceiroNaoChegaAIA(t *testing.T) {
	e := novoAmbiente(t, redacao("Minuta")...)
	for _, p := range []string{"Data venia, requer", "Termos em que pede deferimento", "Nestes termos"} {
		e.pecaEstilo(t, p+" contra "+terceiro)
	}
	m := e.pedir(t, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c41")
	e.gerar(t, m.ID)
	for i, p := range e.falso.Pedidos() {
		if strings.Contains(p.Volatil, terceiro) || strings.Contains(p.Estavel, terceiro) || strings.Contains(p.Mensagens[0].Texto, terceiro) {
			t.Errorf("pedido %d à IA com o nome do terceiro", i)
		}
	}
	if v := e.falso.Pedidos()[2].Volatil; !strings.Contains(v, "Data venia") {
		t.Errorf("redação sem os trechos do estilo: %q", v)
	}
}

// Dado o molde do lote com o nome de um terceiro, quando vira estrutura e passa pela tarja da minuta, então o
// insumo da IA não leva o nome e traz [PARTE DO MOLDE] no lugar.
func TestMoldeDoLoteTarjaTerceiro(t *testing.T) {
	molde := tarjarMolde("DOS FATOS\nO autor José Pereira Lima move ação contra Carlos Nunes, CPF 111.444.777-35.", "José Pereira Lima")
	b := brutos{caso: "## Pedido\nRevisional.", estrutura: molde, origemEstrutura: "o molde do lote"}
	c, err := b.tarjar(false, nomeCliente)
	if err != nil {
		t.Fatal(err)
	}
	for _, nome := range []string{"Carlos", "Nunes", "José", "111.444"} {
		if strings.Contains(c.estrutura, nome) {
			t.Errorf("estrutura à IA com %q: %q", nome, c.estrutura)
		}
	}
	if strings.Count(c.estrutura, parteDoMolde) != 3 || strings.Contains(c.anon.devolver(c.estrutura), "Carlos") {
		t.Errorf("estrutura sem os três [PARTE DO MOLDE] ou o devolver trouxe o terceiro: %q", c.estrutura)
	}
}

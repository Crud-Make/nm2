package agente

import (
	"errors"
	"strings"
	"testing"

	"github.com/Crud-Make/nm2/back/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/back/internal/plataforma/ia/iateste"
)

var doisAgentes = []Elegivel{
	{Nome: "Previdenciário", Assunto: "aposentadoria e INSS", Exemplos: []string{"quero me aposentar"}},
	{Nome: "Trabalhista", Assunto: "demissão e verbas", Exemplos: []string{"fui demitido"}},
}

// Cenário 10: o modelo rápido devolve o código do agente; inventado ou malformado vale nenhum, e a falha volta como erro.
func TestClassificarAgente(t *testing.T) {
	casos := []struct {
		nome, texto string
		agente      string
		confianca   float64
		erro        bool
	}{
		{"escolhe pelo código", `{"agente": "A2", "confianca": 0.9}`, "Trabalhista", 0.9, false},
		{"com cerca de código", "```json\n{\"agente\":\"A1\",\"confianca\":0.7}\n```", "Previdenciário", 0.7, false},
		{"código inventado", `{"agente": "A7", "confianca": 0.95}`, "", 0, false},
		{"nome em vez de código", `{"agente": "Trabalhista", "confianca": 0.95}`, "", 0, false},
		{"nenhum", `{"agente": "", "confianca": 0}`, "", 0, false},
		{"confiança fora da faixa", `{"agente": "A1", "confianca": 3}`, "Previdenciário", 1, false},
		{"sem JSON", `não sei`, "", 0, true},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			esc, _, err := classificarAgente(t.Context(), iateste.Novo(iateste.Texto(c.texto)), []string{"fui mandado embora"}, doisAgentes)
			if (err != nil) != c.erro {
				t.Fatalf("erro = %v, queria erro %v", err, c.erro)
			}
			nome := ""
			if esc.Agente != nil {
				nome = esc.Agente.Nome
			}
			if nome != c.agente || esc.Confianca != c.confianca {
				t.Errorf("escolha = %q %.2f, queria %q %.2f", nome, esc.Confianca, c.agente, c.confianca)
			}
		})
	}
}

// Cenário 11: abaixo de 0,6 não gruda.
func TestEscolha_GrudaSoAcimaDaConfiancaMinima(t *testing.T) {
	a := &doisAgentes[0]
	if (Escolha{Agente: a, Confianca: 0.59}).gruda() || !(Escolha{Agente: a, Confianca: 0.6}).gruda() || (Escolha{Confianca: 1}).gruda() {
		t.Error("a régua de 0,6 não vale")
	}
}

// O pedido usa o modelo rápido e leva nome, assunto e exemplos de cada agente com a mensagem do cliente.
func TestClassificarAgente_Pedido(t *testing.T) {
	m := iateste.Novo(iateste.Falha(ia.ErrIndisponivel))
	_, _, err := classificarAgente(t.Context(), m, []string{"fui mandado embora"}, doisAgentes)
	if !errors.Is(err, ia.ErrIndisponivel) {
		t.Fatalf("erro = %v", err)
	}
	p := m.Pedidos()[0]
	texto := p.Mensagens[0].Texto
	for _, parte := range []string{"A1 — Previdenciário", "aposentadoria e INSS", "- fui demitido", "fui mandado embora"} {
		if !strings.Contains(texto, parte) {
			t.Errorf("pedido sem %q:\n%s", parte, texto)
		}
	}
	if p.Modelo != ia.ModeloRapido || len(p.Ferramentas) != 0 {
		t.Errorf("modelo = %s, ferramentas = %d", p.Modelo, len(p.Ferramentas))
	}
}

package agente

import (
	"testing"

	"github.com/Crud-Make/nm2/back/nicho/advocacia"
)

func TestPediuPessoa(t *testing.T) {
	nicho := advocacia.Palavras()
	casos := []struct {
		nome     string
		textos   []string
		palavras []string
		quer     string
	}{
		{"advogado", []string{"Quero falar com o advogado"}, nicho, MotivoPediuPessoa},
		{"pessoa por favor", []string{"Uma pessoa, por favor!"}, nil, MotivoPediuPessoa},
		{"alguém com acento", []string{"quero falar com alguém"}, nil, MotivoPediuPessoa},
		{"atendente humano", []string{"tem atendente HUMANO aí?"}, nil, MotivoPediuPessoa},
		{"advogada", []string{"preciso falar com a advogada"}, nil, MotivoPediuPessoa},
		{"doutora", []string{"posso falar com a doutora?"}, nil, MotivoPediuPessoa},
		{"não quero robô", []string{"não quero robô"}, nil, MotivoPediuPessoa},
		{"rajada: pedido no meio", []string{"oi", "quero falar com uma pessoa", "obrigado"}, nil, MotivoPediuPessoa},
		{"pessoa ganha de assunto", []string{"tenho audiência amanhã", "quero falar com alguém"}, nicho, MotivoPediuPessoa},
		{"assunto do nicho", []string{"recebi uma intimação ontem"}, nicho, MotivoAssuntoAdvogado},
		{"assunto do nicho sem acento", []string{"saiu a liminar?", "e a audiencia"}, nicho, MotivoAssuntoAdvogado},
		{"palavra do escritório", []string{"é sobre processo trabalhista"}, []string{"Processo Trabalhista"}, MotivoAssuntoAdvogado},
		{"pessoa de verdade é pergunta, não pedido", []string{"é uma pessoa de verdade?"}, nicho, ""},
		{"pessoa do processo", []string{"a pessoa do processo não apareceu"}, nicho, ""},
		{"advogado da outra parte", []string{"o advogado da outra parte me ligou"}, nicho, ""},
		{"advogado anterior", []string{"meu advogado anterior sumiu"}, nicho, ""},
		{"falar com a esposa", []string{"vou falar com a minha esposa e volto"}, nicho, ""},
		{"falei com alguém", []string{"já falei com alguém do fórum"}, nicho, ""},
		{"pessoal não é pessoa", []string{"falar com pessoal do RH"}, nicho, ""},
		{"palavra vazia não casa", []string{"bom dia"}, []string{"", "  "}, ""},
		{"rajada vazia", nil, nicho, ""},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			if got := PediuPessoa(c.textos, c.palavras); got != c.quer {
				t.Errorf("PediuPessoa(%q, %q) = %q, quer %q", c.textos, c.palavras, got, c.quer)
			}
		})
	}
}

// A lista do nicho não repete os pedidos de pessoa: cada frase cai em um motivo só.
func TestPalavrasDoNichoNaoRepetemPedidoDePessoa(t *testing.T) {
	for _, p := range advocacia.Palavras() {
		if PediuPessoa([]string{p}, nil) != "" {
			t.Errorf("%q está no nicho e também em pedidosDePessoa", p)
		}
	}
}

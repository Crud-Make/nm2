package agente

import "testing"

func TestPediuPessoa(t *testing.T) {
	casos := []struct {
		nome   string
		textos []string
		extras []string
		quer   bool
	}{
		{"advogado", []string{"Quero falar com o advogado"}, nil, true},
		{"pessoa por favor", []string{"Uma pessoa, por favor!"}, nil, true},
		{"alguém com acento", []string{"quero falar com alguém"}, nil, true},
		{"atendente humano", []string{"tem atendente HUMANO aí?"}, nil, true},
		{"advogada", []string{"preciso falar com a advogada"}, nil, true},
		{"não quero robô", []string{"não quero robô"}, nil, true},
		{"pessoa de verdade", []string{"é uma pessoa de verdade?"}, nil, true},
		{"rajada: pedido no meio", []string{"oi", "quero falar com uma pessoa", "obrigado"}, nil, true},
		{"palavra do escritório", []string{"é sobre processo trabalhista"}, []string{"Processo Trabalhista"}, true},
		{"pessoa do processo", []string{"a pessoa do processo não apareceu"}, nil, false},
		{"advogado da outra parte", []string{"o advogado da outra parte me ligou"}, nil, false},
		{"advogado anterior", []string{"meu advogado anterior sumiu"}, nil, false},
		{"falar com a esposa", []string{"vou falar com a minha esposa e volto"}, nil, false},
		{"falei com alguém", []string{"já falei com alguém do fórum"}, nil, false},
		{"pessoal não é pessoa", []string{"falar com pessoal do RH"}, nil, false},
		{"extra vazio não casa", []string{"bom dia"}, []string{"", "  "}, false},
		{"rajada vazia", nil, nil, false},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			if got := PediuPessoa(c.textos, c.extras); got != c.quer {
				t.Errorf("PediuPessoa(%q, %q) = %v, quer %v", c.textos, c.extras, got, c.quer)
			}
		})
	}
}

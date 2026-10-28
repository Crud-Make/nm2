package minutas

import (
	"errors"
	"strings"
	"testing"
)

func TestTarjaLarga(t *testing.T) {
	casos := []struct {
		nome, texto, some, marcador string
		sigiloso                    bool
	}{
		{"endereco com nº", "mora na Rua das Flores, nº 120, bairro X", "Flores", "[ENDERECO_0001]", false},
		{"avenida sem vírgula", "sede na Av. Paulista 1000.", "Paulista", "[ENDERECO_0001]", false},
		{"valor com milhar", "pagou R$ 1.234,56 de multa", "1.234,56", "[VALOR_0001]", false},
		{"valor sem espaço", "dívida de R$1500", "1500", "[VALOR_0001]", false},
		{"terceiro na sigilosa", "a testemunha Carlos Alberto da Silva disse", "Carlos", "[PESSOA_0001]", true},
		{"terceiro em caixa alta", "a ré MARIA APARECIDA SOUZA confessa", "MARIA", "[PESSOA_0001]", true},
		{"rótulo antes do nome", "o Réu José Santos alega", "José", "[PESSOA_0001]", true},
		{"requerente", "Requerente Maria da Silva pede", "Maria", "[PESSOA_0001]", true},
		{"começo de frase", "Em Maria Silva confiamos", "Silva", "Em [PESSOA_0001]", true},
		{"quebra de linha", "testemunha João\nSilva", "João", "[PESSOA_0001]", true},
		{"terceiro fica sem sigilo", "a testemunha Carlos Alberto disse", "", "Carlos Alberto", false},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			a := novoAnonimizador()
			if c.sigiloso {
				a = novoAnonimizadorSigiloso()
			}
			got := a.tarjar(c.texto)
			if (c.some != "" && strings.Contains(got, c.some)) || !strings.Contains(got, c.marcador) {
				t.Fatalf("tarjar(%q) = %q", c.texto, got)
			}
			if volta := a.devolver(got); volta != c.texto {
				t.Errorf("ida e volta: %q", volta)
			}
		})
	}
}

func TestPessoaNaoPegaInstituicao(t *testing.T) {
	for _, texto := range []string{
		"conforme o Supremo Tribunal Federal", "nos termos do Código Civil", "o Art. 5º da Constituição Federal",
		"em São Paulo e Rio de Janeiro", "a Lei Maria da Penha", "em Santo André", "o Tribunal de Justiça decidiu",
	} {
		if got := novoAnonimizadorSigiloso().tarjar(texto); got != texto {
			t.Errorf("tarjou o que não é pessoa: %q -> %q", texto, got)
		}
	}
}

func TestGuardaDeVazamento(t *testing.T) {
	casos := []struct {
		nome, texto string
		barra       bool
	}{
		{"limpo", "Autora " + nomeCliente + ", CPF " + cpfCliente + ", fone (11) 98765-4321", false},
		{"cpf com dígito errado", "CPF 123.456.789-00 da parte", true},
		{"cpf colado em palavra", "doc" + strings.ReplaceAll(strings.ReplaceAll(cpfCliente, ".", ""), "-", "") + "x", true},
		{"email colado", "contato:fulano@exemplo.com.brX9", true},
		{"email em marcador quebrado", "escreva para a@b", false},
		{"telefone colado", "tel(11)98765-4321abc", true},
		{"celular sem parênteses colado", "tel11 98765-4321x", true},
		{"celular só dígitos colado", "fone11987654321", true},
		{"celular com +55 colado", "ligar+55 11 98765-4321já", true},
		{"cnj sem pontos não é celular", "Processo 10012345620248260100", false},
		{"processo não é cpf", "Processo 1234567-89.2024.8.26.0100", false},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			_, err := novoAnonimizador(nomeCliente).tarjarGuardado(c.texto, "o documento inicial.pdf")
			e, ok := errors.AsType[ErrDadoPessoalSobrou](err)
			if ok != c.barra {
				t.Fatalf("barrou = %v (%v), quer %v", ok, err, c.barra)
			}
			if ok && e.Error() != "sobrou dado pessoal no texto; confira o documento inicial.pdf" {
				t.Errorf("motivo = %q", e.Error())
			}
		})
	}
}

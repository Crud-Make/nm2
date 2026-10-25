package minutas

import (
	"strings"
	"testing"
)

func TestAnonimizarIdaEVolta(t *testing.T) {
	pessoais := []string{nomeCliente, cpfCliente, "11.222.333/0001-81", emailCli, "(11) 98765-4321", "01310-100", "12.345.678-9"}
	texto := "Autora " + pessoais[0] + ", CPF " + pessoais[1] + ", empresa CNPJ " + pessoais[2] + ", e-mail " + pessoais[3] +
		", telefone " + pessoais[4] + ", CEP " + pessoais[5] + ", RG " + pessoais[6] + "; a ré MARIA APARECIDA SOUZA confessa."
	a := novoAnonimizador(nomeCliente)
	tarjado := a.tarjar(texto)
	for _, p := range pessoais {
		if strings.Contains(tarjado, p) {
			t.Errorf("%q passou para a IA: %s", p, tarjado)
		}
	}
	if strings.Contains(strings.ToLower(tarjado), "maria aparecida") {
		t.Errorf("nome em outra caixa passou: %s", tarjado)
	}
	if !strings.Contains(tarjado, "[NOME_0001]") || !strings.Contains(tarjado, "[CPF_0001]") {
		t.Errorf("sem marcadores: %s", tarjado)
	}
	if volta := a.devolver(tarjado); !strings.Contains(volta, cpfCliente) || !strings.Contains(volta, nomeCliente) {
		t.Errorf("devolver = %s", volta)
	}
}

func TestAnonimizarNaoTocaNoQueNaoEDadoPessoal(t *testing.T) {
	texto := "Processo 1234567-89.2024.8.26.0100, art. 319 do CPC, CPF falso 111.111.111-11 e 123.456.789-00, [CONFERIR: tema]."
	if got := novoAnonimizador("Ana").tarjar(texto); got != texto {
		t.Errorf("tarjou o que não devia:\n%s\n%s", texto, got)
	}
}

func TestDevolverMantemMarcadorInventado(t *testing.T) {
	a := novoAnonimizador()
	if got := a.devolver("[NOME_0042] foi citado"); got != "[NOME_0042] foi citado" {
		t.Errorf("devolver = %q", got)
	}
}

func TestAnonimizarNomeComAcento(t *testing.T) {
	for _, nome := range []string{"Maria José", "Érica Souza"} {
		a := novoAnonimizador(nome)
		texto := "Autora " + nome + ", e " + strings.ToUpper(nome) + "; " + nome + "."
		got := a.tarjar(texto)
		if strings.Contains(strings.ToLower(got), strings.ToLower(nome)) {
			t.Errorf("%q passou: %s", nome, got)
		}
		if got != "Autora [NOME_0001], e [NOME_0001]; [NOME_0001]." {
			t.Errorf("bordas = %q", got)
		}
		if a.devolver(got) != "Autora "+nome+", e "+nome+"; "+nome+"." {
			t.Errorf("devolver = %q", a.devolver(got))
		}
	}
	if got := novoAnonimizador("José").tarjar("Josélia veio"); got != "Josélia veio" {
		t.Errorf("tarjou parte de outro nome: %q", got)
	}
}

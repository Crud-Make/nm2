package registros

import (
	"strings"
	"testing"
)

// O responder pede um campo que a entidade não tem: a falta é provada pelo esquema, com a frase fixa e o ID.
func TestFatosEsquema_CampoForaDoEsquemaViraFraseFixa(t *testing.T) {
	a := novoAmbienteFatos(t)
	got, _ := a.perguntar(t, a.atendente, "qual o CPF da c01?", chamar(ListarRegistros.Nome, listarIDs("c01")),
		comCampos([]string{"cpf"}, 1))
	if !strings.Contains(got, FraseCampoInexistente("cpf")[:len(PrefixoCampoInexistente)]+"cpf não existe nos registros do ClickUp") {
		t.Fatalf("sem a frase de campo inexistente:\n%s", got)
	}
	if !strings.Contains(got, "perguntar ao acervo") {
		t.Fatalf("sem o aviso do acervo:\n%s", got)
	}
	if strings.Contains(got, "10/03/2026") || strings.Contains(got, "Ana Souza") {
		t.Fatalf("o pedido de um campo inexistente despejou a ficha:\n%s", got)
	}
}

// Campo do esquema não vira inexistência, mesmo que o modelo o peça.
func TestFatosEsquema_CampoDoEsquemaNaoViraFalta(t *testing.T) {
	a := novoAmbienteFatos(t)
	got, _ := a.perguntar(t, a.atendente, "qual o status da c01?", chamar(ListarRegistros.Nome, listarIDs("c01")),
		comCampos([]string{"status"}, 1))
	if strings.Contains(got, PrefixoCampoInexistente) {
		t.Fatalf("campo do esquema virou inexistente:\n%s", got)
	}
}

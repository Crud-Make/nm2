package registros

import (
	"strings"
	"testing"
)

// Achado médio 1 da auditoria do P2: nome em minúscula, fora das evidências escolhidas, não passa na interpretação.
func TestFatosNomes_MinusculaForaDaEvidenciaSai(t *testing.T) {
	a := novoAmbienteFatos(t)
	got, _ := a.perguntar(t, a.atendente, "quem cuida da c01?", chamar(ListarRegistros.Nome, listarIDs("c01")),
		responder(respFalsa{Ato: "responder", Fontes: []int{1}, Campos: []string{"responsaveis"},
			Interpretacao: &interpFalsa{Tipo: "sugestao", Texto: "vale passar a tarefa para o bruno lima, que está livre."}}))
	semInterpretacao(t, got)
	if strings.Contains(strings.ToLower(got), "bruno") {
		t.Fatalf("nome fora da evidência passou:\n%s", got)
	}
	if !strings.Contains(got, "Ana Souza") {
		t.Fatalf("o fato do responsável sumiu com a interpretação:\n%s", got)
	}
}

func TestFatosNomes_InterpretacaoSemNomeContinua(t *testing.T) {
	a := novoAmbienteFatos(t)
	got, _ := a.perguntar(t, a.atendente, "quem cuida da c01?", chamar(ListarRegistros.Nome, listarIDs("c01")),
		responder(respFalsa{Ato: "responder", Fontes: []int{1}, Campos: []string{"responsaveis"},
			Interpretacao: &interpFalsa{Tipo: "sugestao", Texto: "vale confirmar com a equipe antes de redistribuir."}}))
	if !strings.Contains(got, "Sugestão:") {
		t.Fatalf("interpretação sem fato novo foi removida:\n%s", got)
	}
}

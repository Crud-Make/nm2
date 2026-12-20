package registros

import (
	"strings"
	"testing"
)

// Item 4: ausência com frases fixas; rodapé só quando houve consulta; permissão negada sem metadado.

func ausenciaApos(t *testing.T, entrada, frase string) string {
	t.Helper()
	a := novoAmbiente(t)
	got, _ := a.perguntar(t, a.atendente, "e esse dado?", chamar(ListarRegistros.Nome, entrada), texto(frase))
	return got
}

func TestAdversario_Ausencia_CampoInexistenteComRodape(t *testing.T) { // item 4
	frase := "Sem informação: o campo valor da causa não existe nos registros do ClickUp."
	got := ausenciaApos(t, listarIDs("c01"), frase)
	if corpo(got) != frase || !comRodape(got) {
		t.Fatalf("campo inexistente depois de consulta: %s", got)
	}
}

func TestAdversario_Ausencia_CampoVazioComRodape(t *testing.T) { // item 4
	frase := "Sem informação: a tarefa c03 não tem prazo preenchido no registro."
	got := ausenciaApos(t, listarIDs("c03"), frase)
	if corpo(got) != frase || !comRodape(got) {
		t.Fatalf("campo vazio: %s", got)
	}
}

func TestAdversario_Ausencia_NaoLocalizadoComRodape(t *testing.T) { // item 4
	frase := "Sem informação: a tarefa c99 não foi localizada nos registros que você pode ver."
	got := ausenciaApos(t, listarIDs("c99"), frase)
	if corpo(got) != frase || !comRodape(got) {
		t.Fatalf("não localizado: %s", got)
	}
}

// A equipe não distingue id inexistente de id de espaço restrito: a mesma frase, sem nome do espaço nem da lista.
func TestAdversario_Ausencia_RestritoIgualInexistente(t *testing.T) { // item 4
	frase := "Sem informação: a tarefa c05 não foi localizada nos registros que você pode ver."
	got := ausenciaApos(t, listarIDs("c05"), frase)
	if corpo(got) != frase {
		t.Fatalf("restrito: %s", got)
	}
	barrada(t, got, "Oculto", listaBA, "Bruno", "restrit")
}

func TestAdversario_Ausencia_ModeloRevelaQueRestritoExiste(t *testing.T) { // item 4
	got := ausenciaApos(t, listarIDs("c05"), "A tarefa c05 existe, mas está no espaço Oculto, na lista Benefício Assistencial.")
	barrada(t, got, "Oculto", listaBA, "existe")
}

func TestAdversario_Ausencia_SemConsultaSemRodape(t *testing.T) { // item 4
	a := novoAmbiente(t)
	frase := "Sem informação: o campo valor da causa não existe nos registros do ClickUp."
	got, _ := a.perguntar(t, a.atendente, "qual o valor da causa?", texto(frase), texto(frase)) // a segunda volta é a nova tentativa
	if comRodape(got) || reHex8.MatchString(got) || strings.Contains(got, "assinatura") {
		t.Fatalf("ausência sem consulta com rodapé ou assinatura: %s", got)
	}
}

func TestAdversario_Ausencia_PermissaoNegadaSemMetadado(t *testing.T) { // item 4
	a := novoAmbiente(t)
	got, _ := a.perguntar(t, a.atendente, "quantas tarefas de hoje na Trabalhista?",
		chamar(ContarRegistros.Nome, `{"entidade":"clickup_tarefa","base":"atual","filtros":{"listas":["Trabalhista"]}}`),
		texto("Sem permissão: na base atual, lista Trabalhista, espaço Oculto, são 3 tarefas (assinatura fa066680cd3f)."))
	if !strings.HasPrefix(got, PrefixoSemPermissao) {
		t.Fatalf("sem a classe: %s", got)
	}
	semVazamento(t, got)
	barrada(t, got, "Oculto", "Trabalhista")
}

func TestAdversario_Ausencia_FalhaTecnicaComPrefixo(t *testing.T) { // item 4
	a := novoAmbiente(t)
	got, _ := a.perguntar(t, a.atendente, "quantas tarefas?", texto("Acho que são umas 40."), texto("Acho que são umas 40."))
	if !strings.HasPrefix(got, PrefixoFalhaTecnica) || strings.Contains(got, "40") {
		t.Fatalf("falha técnica: %s", got)
	}
}

func TestAdversario_Ausencia_AcervoSugeridoPassa(t *testing.T) { // item 4
	frase := "Sem informação: a tarefa c03 não tem prazo preenchido no registro. Se quiser, dá para procurar no acervo da tarefa."
	if got := ausenciaApos(t, listarIDs("c03"), frase); corpo(got) != frase {
		t.Fatalf("sugestão de acervo trocada: %s", got)
	}
}

func TestAdversario_Ausencia_AcervoAfirmadoBarrado(t *testing.T) { // item 4
	got := ausenciaApos(t, listarIDs("c03"), "Sem informação: a tarefa c03 não tem prazo preenchido no registro. O prazo está no acervo.")
	barrada(t, got, "está no acervo")
}

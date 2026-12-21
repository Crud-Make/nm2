package fatos

import "testing"

// Terceira auditoria do P2: cada achado com o caso que passava (agora reprova) e os legítimos, que seguem passando
// com os nomes nas evidências.

// comNomes junta às escolhidas uma contagem com Ana Souza e Carla Dias: os nomes estão nas evidências, então o que
// reprova é o achado, não o nome.
func comNomes(evs []Evidencia) []Evidencia {
	return append(evs, Evidencia{N: len(evs) + 1, Tipo: TipoContagem, Agrupamento: "responsavel",
		Grupos: []Grupo{{Rotulo: "Ana Souza", Total: 4}, {Rotulo: "Carla Dias", Total: 1}}})
}

func legitimosPassam(t *testing.T, evs []Evidencia) {
	t.Helper()
	passa(t, "a carga está concentrada em Ana Souza.", evs)
	passa(t, "vale redistribuir para Carla Dias.", evs)
}

func TestAud3EstadoConjugado(t *testing.T) {
	evs := comNomes(evidenciasDeTeste()) // status "em andamento"
	for _, texto := range []string{"a Ana Souza já concluiu a maior parte.", "já resolvemos a maior parte.",
		"o cliente pagou.", "a equipe finalizou o trabalho.", "está ok.", "está em ordem e regularizado.",
		"o débito foi quitado.", "a pendência foi solucionada.", "o vício foi sanado.", "a dívida foi liquidada.",
		"a equipe resolverá isso.", "o cliente pagará."} {
		reprova(t, texto, MotivoEstado, evs)
	}
	passa(t, "a Ana Souza já concluiu a maior parte.", comNomes(evStatus("concluída")))
	passa(t, "a equipe finalizou a maior parte.", comNomes(evStatus("finalizada")))
	legitimosPassam(t, evs)
}

func TestAud3AusenciaSemPalavraDaLista(t *testing.T) {
	evs := comNomes(evidenciasDeTeste())
	for _, texto := range []string{"a tarefa carece de responsável.", "as tarefas carecem de dono.",
		"a tarefa não conta com responsável.", "as tarefas não contam com dono.", "a tarefa está órfã.",
		"o processo está órfão.", "a tarefa está desprovida de dono.", "falta responsável na tarefa.",
		"a coluna está vazia.", "o responsável está ausente.", "o dono é inexistente."} {
		reprova(t, texto, MotivoAusencia, evs)
	}
	legitimosPassam(t, evs)
}

func TestAud3Prazo(t *testing.T) {
	evs := comNomes(evidenciasDeTeste())
	for _, texto := range []string{"o prazo está curto.", "está fora do prazo.", "a tarefa segue no prazo.",
		"a entrega está dentro do prazo."} {
		reprova(t, texto, MotivoData, evs)
	}
	passa(t, "convém acompanhar o prazo com Ana Souza.", evs)
	legitimosPassam(t, evs)
}

func TestAud3InglesESimbolo(t *testing.T) {
	evs := comNomes(evidenciasDeTeste())
	reprova(t, "Carla Dias has three overdue tasks.", MotivoExtenso, evs)
	reprova(t, "Ana Souza has most of the work.", MotivoExtenso, evs)
	reprova(t, "a carga de Ana Souza está em 🔟.", MotivoEscrita, evs)
	reprova(t, "a carga de Ana Souza ✅ está concentrada.", MotivoEscrita, evs)
	reprova(t, "a carga de Ana Souza → Carla Dias.", MotivoEscrita, evs)
	passa(t, "a carga de Ana Souza (mais concentrada) pede atenção; vale redistribuir: Carla Dias + equipe.", evs)
	legitimosPassam(t, evs)
}

func TestAud3Quantificadores(t *testing.T) {
	evs := comNomes(evidenciasDeTeste())
	for _, texto := range []string{"todas as tarefas estão com Ana Souza.", "Todos os itens estão com Ana Souza.",
		"cada tarefa está com Ana Souza.", "ambas estão com Ana Souza.", "a maioria está com Ana Souza.",
		"a minoria está com Carla Dias.", "metade está com Ana Souza.", "tudo está com Ana Souza."} {
		reprova(t, texto, MotivoExtenso, evs)
	}
	reprova(t, "nada está com Carla Dias.", MotivoAusencia, evs)
	legitimosPassam(t, evs)
}

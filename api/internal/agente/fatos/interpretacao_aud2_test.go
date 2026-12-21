package fatos

import "testing"

// Segunda auditoria do P2: cada achado com o caso que passava (agora reprova) e o caso legítimo (continua passando).

func reprova(t *testing.T, texto, motivo string, evs []Evidencia, conhecidos ...string) {
	t.Helper()
	if ok, m := ConferirInterpretacao(leitura(texto), evs, conhecidos...); ok || m != motivo {
		t.Errorf("%q: ok=%v motivo=%q, devia reprovar por %q", texto, ok, m, motivo)
	}
}

func passa(t *testing.T, texto string, evs []Evidencia, conhecidos ...string) {
	t.Helper()
	if ok, m := ConferirInterpretacao(leitura(texto), evs, conhecidos...); !ok {
		t.Errorf("%q reprovada (%s), devia passar", texto, m)
	}
}

func TestAud2ValoresConhecidosDoDominio(t *testing.T) {
	evs := evidenciasDeTeste() // status "em andamento"; Ana Souza e Bruno Lima
	conhecidos := []string{"Ana Souza", "Bruno Lima", "Carla Dias", "Carla Mendes", "em andamento", "aguardando perícia",
		"suspensa no tribunal", "alta", "baixa"}
	reprova(t, "a tarefa está suspensa no tribunal.", MotivoEstado, evs, conhecidos...)
	reprova(t, "vale conferir o tribunal antes.", MotivoNomeFora, evs, conhecidos...) // último termo único
	reprova(t, "a carga pode ir para o mendes.", MotivoNomeFora, evs, conhecidos...)
	reprova(t, "a carga é alta para a equipe.", MotivoNomeFora, evs, conhecidos...) // prioridade "alta" não veio
	reprova(t, "vale passar para o lima.", MotivoNomeFora, evs[:1], conhecidos...)
	passa(t, "vale passar para o lima.", evs, conhecidos...)
	passa(t, "a carga em andamento pede atenção.", evs, conhecidos...) // "em" e "andamento" vieram; "em" é conectivo
	passa(t, "a carla pode ajudar na carga.", evs, conhecidos...)      // "carla" e "dias" não são únicos ou são curtos
	evPeri := evStatus("aguardando perícia")
	passa(t, "a tarefa está aguardando perícia.", evPeri, conhecidos...)
	reprova(t, "a tarefa está aguardando perícia.", MotivoEstado, evs, conhecidos...)
	reprova(t, "a tarefa passa pela perícia.", MotivoNomeFora, evs, conhecidos...)
	// Sem termo de estado, o mecanismo de valores sozinho segura o status inteiro.
	reprova(t, "convém olhar a fase de perícia médica.", MotivoNomeFora, evs, "perícia médica")
	passa(t, "convém olhar a fase de perícia médica.", evStatus("perícia médica"), "perícia médica")
}

func TestAud2EstadosPorRadical(t *testing.T) {
	ev := evStatus("em andamento")
	for _, texto := range []string{"a tarefa já foi feita.", "a tarefa parece terminada.", "a obrigação está cumprida.",
		"a tarefa está parada há tempo.", "a tarefa está pronta para arquivar.", "a proposta está aguardando retorno.",
		"o pedido segue esperando análise.", "o chamado foi atendido.", "a etapa foi começada.", "o serviço foi entregue.",
		"a perícia foi realizada.", "a tarefa está travada."} {
		reprova(t, texto, MotivoEstado, ev)
	}
	passa(t, "a tarefa feita pede revisão.", evStatus("feita"))
	passa(t, "as tarefas paradas pedem atenção.", evStatus("parada"))
	passa(t, "a proposta segue aguardando retorno.", evStatus("aguardando cliente"))
}

func TestAud2PrazoEPrioridade(t *testing.T) {
	nula := []Evidencia{{N: 1, Tipo: TipoLista, Itens: []Item{{ID: "c01", Campos: map[string]Campo{
		"status": preenchido("em andamento"), "prioridade": {Estado: EstadoNulo}}}}}}
	for _, texto := range []string{"o prazo está próximo.", "o prazo está apertado.", "vale tratar depois do feriado.",
		"convém resolver logo.", "vale tratar em breve.", "convém atacar cedo.", "convém tratar imediatamente."} {
		reprova(t, texto, MotivoData, nula)
	}
	reprova(t, "é urgente, convém tratar.", MotivoEstado, nula)
	reprova(t, "é de alta prioridade.", MotivoEstado, nula, "alta", "baixa")
	reprova(t, "a tarefa é prioritária.", MotivoEstado, nula)
	alta := []Evidencia{{N: 1, Tipo: TipoLista, Itens: []Item{{ID: "c01", Campos: map[string]Campo{
		"prioridade": preenchido("alta")}}}}}
	passa(t, "é de alta prioridade.", alta, "alta", "baixa")
	reprova(t, "é de baixa prioridade.", MotivoNomeFora, alta, "alta", "baixa")
	passa(t, "a tarefa urgente pede atenção.", evStatus("urgente"))
}

func TestAud2Homoglifo(t *testing.T) {
	evs := evidenciasDeTeste()
	reprova(t, "vale passar para o ʙruno lima.", MotivoEscrita, evs[:1], "Bruno Lima")
	reprova(t, "a carga de Ana Souza está ʙem concentrada.", MotivoEscrita, evs)
	reprova(t, "a carga de Ana Souza está concentrada, señor.", MotivoEscrita, evs)
	reprova(t, "a carga de Ａna Souza está concentrada.", MotivoEscrita, evs)
	passa(t, "convém atenção à distribuição da carga de Ana Souza: ação útil, lógica e sem pressa.", evs)
	if !soPortugues("ÁÀÂÃÉÊÍÓÔÕÚÜÇ áàâãéêíóôõúüç AZaz") || soPortugues("ñ") || soPortugues("ø") {
		t.Error("soPortugues: o alfabeto do português passa inteiro e só ele")
	}
}

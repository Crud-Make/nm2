package registros

import (
	"strings"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

// Auditoria, Médio 3: um pânico fora da composição (aqui, no meio do laço do caminho novo, depois de uma consulta)
// cai no caminho de hoje, igual ao da chave desligada, e a consulta do caminho novo fica marcada como abandonada.
func TestFatos_PanicoCaiNoCaminhoAntigo(t *testing.T) {
	a := novoAmbiente(t)
	antigo := func() []passo { return []passo{chamar(ContarRegistros.Nome, contarTudo), texto("São 12 tarefas.")} }
	t.Setenv(chaveFatos, "")
	quer, _ := a.perguntar(t, a.admin, "quantas tarefas históricas temos?", antigo()...)
	t.Setenv(chaveFatos, "todos")
	panico := func([]ia.Resultado) ia.Resposta { panic("falha simulada") }
	got, rs := a.perguntar(t, a.admin, "quantas tarefas históricas temos?",
		append([]passo{chamar(ContarRegistros.Nome, contarTudo), panico}, antigo()...)...)
	if got != quer {
		t.Fatalf("o pânico não caiu no caminho antigo:\nquer %q\ngot  %q", quer, got)
	}
	abandonos := 0
	for _, r := range rs {
		if r.Ferramenta == "responder" && r.Motivo == motivoAbandonado && r.Resultado == equipe.ResultadoErro {
			abandonos++
		}
	}
	if abandonos != 1 {
		t.Fatalf("auditoria sem o registro de abandono: %+v", rs)
	}
}

// Auditoria, Alto 3 (45#41): o modelo contou a base inteira e disse que o recorte está no acervo; sai só a frase do
// acervo, sem o total. Com um filtro, o total filtrado continua saindo.
func TestFatos_AcervoSemRecorteNaoMostraOTotal(t *testing.T) {
	a := novoAmbiente(t)
	t.Setenv(chaveFatos, "todos")
	livre := "O registro não tem o recorte de auxílio-doença; esse dado pode estar no acervo."
	got, _ := a.perguntar(t, a.admin, "quantas tarefas tratam de auxílio-doença?", chamar(ContarRegistros.Nome, contarTudo), texto(livre))
	if got != FraseAcervo {
		t.Fatalf("resposta = %q", got)
	}
	filtrada := contarCom(`{"listas":["` + listaBP + `"],"status":["concluída"]}`)
	got, _ = a.perguntar(t, a.admin, "quantas concluídas tratam de auxílio-doença?", chamar(ContarRegistros.Nome, filtrada), texto(livre))
	if !strings.Contains(got, "há 2 tarefas") || !strings.Contains(got, strings.TrimSuffix(FraseAcervo, ".")) {
		t.Fatalf("a contagem filtrada sumiu: %q", got)
	}
}

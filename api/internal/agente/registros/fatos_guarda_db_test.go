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

// Segunda auditoria, Médio (45#41): o total legítimo aparece mesmo com o modelo citando documentos ou o acervo; a
// contagem sem filtro sai rotulada como base inteira, e o acervo continua só como aviso.
func TestFatos_AcervoNoTextoNaoEscondeOTotal(t *testing.T) {
	a := novoAmbiente(t)
	t.Setenv(chaveFatos, "todos")
	for _, livre := range []string{"São 12 tarefas; os documentos ficam no acervo.",
		"O registro não tem o recorte de auxílio-doença; esse dado pode estar no acervo."} {
		got, _ := a.perguntar(t, a.admin, "quantas tarefas temos no total?", chamar(ContarRegistros.Nome, contarTudo), texto(livre))
		if !strings.Contains(got, "12 tarefas") || !strings.Contains(got, "base inteira") || got == FraseAcervo {
			t.Fatalf("o total legítimo sumiu (%q): %q", livre, got)
		}
	}
}

// Positivo: com filtro, o total filtrado sai e o acervo continua como aviso.
func TestFatos_AcervoComFiltroMostraOTotalFiltrado(t *testing.T) {
	a := novoAmbiente(t)
	t.Setenv(chaveFatos, "todos")
	livre := "O registro não tem o recorte de auxílio-doença; esse dado pode estar no acervo."
	filtrada := contarCom(`{"listas":["` + listaBP + `"],"status":["concluída"]}`)
	got, _ := a.perguntar(t, a.admin, "quantas concluídas tratam de auxílio-doença?", chamar(ContarRegistros.Nome, filtrada), texto(livre))
	if !strings.Contains(got, "há 2 tarefas") || !strings.Contains(got, strings.TrimSuffix(FraseAcervo, ".")) {
		t.Fatalf("a contagem filtrada sumiu: %q", got)
	}
}

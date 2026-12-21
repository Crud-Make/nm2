package registros

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

const textoDoModeloFatos = "São 999 tarefas, confie."

// passosFatos: o modelo conta e, na volta seguinte, chama responder com a fonte 1 e um texto que não pode sair.
func passosFatos() []passo {
	return []passo{chamar(ContarRegistros.Nome, contarTudo), func([]ia.Resultado) ia.Resposta {
		return ia.Resposta{Texto: textoDoModeloFatos, Chamadas: []ia.Chamada{{ID: "r", Nome: "responder",
			Entrada: json.RawMessage(`{"ato":"responder","fontes":[1]}`)}}}
	}}
}

// Com o tenant ligado, a pergunta simples sai pelo caminho novo: texto dos fatos com [1] e rodapé, nada do texto do
// modelo, e o responder auditado sem a pergunta.
func TestFatos_TenantLigadoSaiPeloCaminhoNovo(t *testing.T) {
	a := novoAmbiente(t)
	t.Setenv(chaveFatos, "tenants:"+a.admin.TenantID.String())
	got, rs := a.perguntar(t, a.admin, "quantas tarefas históricas temos?", passosFatos()...)
	total := fmt.Sprint(len(tarefasSinteticas))
	if strings.Contains(got, textoDoModeloFatos) || !strings.Contains(got, total) || !strings.Contains(got, "[1]") || !strings.Contains(got, "Fontes:") {
		t.Fatalf("resposta = %q", got)
	}
	var responder *equipe.Registro
	for i := range rs {
		if rs[i].Ferramenta == "responder" {
			responder = &rs[i]
		}
	}
	if responder == nil || responder.Itens != 1 || !strings.HasPrefix(responder.Motivo, "ato=responder;") || strings.Contains(responder.Motivo, "quantas") {
		t.Fatalf("auditoria do responder = %+v (registros %+v)", responder, rs)
	}
}

// Com outro tenant na chave (ou desligada), o tenant de teste fica no caminho de hoje, byte a byte.
func TestFatos_OutroTenantFicaNoCaminhoAntigo(t *testing.T) {
	a := novoAmbiente(t)
	passos := func() []passo { return []passo{chamar(ContarRegistros.Nome, contarTudo), texto("São 12 tarefas.")} }
	t.Setenv(chaveFatos, "")
	antes, _ := a.perguntar(t, a.admin, "quantas tarefas históricas temos?", passos()...)
	t.Setenv(chaveFatos, "tenants:0190a3c2-0000-7000-8000-0000000000ff")
	depois, rs := a.perguntar(t, a.admin, "quantas tarefas históricas temos?", passos()...)
	if antes != depois {
		t.Fatalf("o caminho mudou com outro tenant na chave:\nantes  %q\ndepois %q", antes, depois)
	}
	for _, r := range rs {
		if r.Ferramenta == "responder" {
			t.Fatal("responder auditado no caminho antigo")
		}
	}
}

// Isolamento: o caminho novo consulta só com p.Quem; outro tenant ligado não vê a contagem deste.
func TestFatos_IsolamentoDeTenant(t *testing.T) {
	a := novoAmbiente(t)
	b := novoAmbiente(t) // outro escritório, sem fotografia carregada para a
	t.Setenv(chaveFatos, "todos")
	intruso := sessao.Identidade{TenantID: b.admin.TenantID, UsuarioID: b.admin.UsuarioID, Papel: sessao.Admin}
	got, _ := a.perguntar(t, intruso, "quantas tarefas históricas temos?",
		chamar(ContarRegistros.Nome, `{"entidade":"clickup_tarefa","base":"historico","fotografiaId":"`+a.foto.String()+`"}`),
		func([]ia.Resultado) ia.Resposta {
			return ia.Resposta{Chamadas: []ia.Chamada{{ID: "r", Nome: "responder", Entrada: json.RawMessage(`{"ato":"responder","fontes":[1]}`)}}}
		})
	if strings.Contains(got, a.foto.String()) || strings.Contains(got, fmt.Sprint(len(tarefasSinteticas))+" tarefas") {
		t.Fatalf("o tenant b viu dado do a: %q", got)
	}
}

// Sem nenhuma evidência (o modelo só chama responder, duas vezes), a resposta é a falha fixa.
func TestFatos_SemEvidenciaEhFalhaFixa(t *testing.T) {
	a := novoAmbiente(t)
	t.Setenv(chaveFatos, "todos")
	responder := func([]ia.Resultado) ia.Resposta {
		return ia.Resposta{Chamadas: []ia.Chamada{{ID: "r", Nome: "responder", Entrada: json.RawMessage(`{"ato":"responder","fontes":[1]}`)}}}
	}
	got, _ := a.perguntar(t, a.admin, "quantas?", responder, responder)
	if got != FraseFalhaSemConsulta {
		t.Fatalf("resposta = %q", got)
	}
}

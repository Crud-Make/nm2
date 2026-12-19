package conhecimento

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
)

// duasTarefas é o Markdown do ClickUp com duas tarefas de ID rotulado e uma senha (que a indexação mascara).
const duasTarefas = `# Espaço 12 · Previdenciário
Lista exportada do ClickUp.

### Aposentadoria da Maria
- **ID:** 86adx58y4
Pedir CNIS atualizado.

### Revisão do benefício do João
- ID: 17tkhj545c
Calcular a RMI. Senha: Segredo@123
`

// validada indexa duasTarefas no escritório A, aplica a mudança nos trechos e valida pelo nome.
func validada(t *testing.T, mudanca string) Validacao {
	t.Helper()
	b := novaBase(t)
	b.indexada(t, b.a, "Drive · espacos/12/006.md", tipoDocumento, duasTarefas)
	if mudanca != "" {
		if _, err := b.pool.Exec(t.Context(), mudanca, b.a.TenantID); err != nil {
			t.Fatal(err)
		}
	}
	v, err := b.s.ValidarFragmentos(t.Context(), b.a.TenantID, "006.md")
	if err != nil {
		t.Fatal(err)
	}
	if j, _ := json.Marshal(v); strings.Contains(string(j), "Segredo@123") {
		t.Fatalf("validação devolveu credencial: %s", j)
	}
	return v
}

func TestValidarFragmentos_Correto(t *testing.T) {
	v := validada(t, "")
	if v.FontesConferidas != 1 || v.FontesOK != 1 || len(v.Problemas) != 0 || v.Trechos != 3 || v.TrechosComTarefa != 2 {
		t.Fatalf("validação = %+v", v)
	}
	if f := v.Fontes[0]; f.TarefasNoOriginal != 2 || f.TarefasComFragmento != 2 {
		t.Fatalf("fonte = %+v", f)
	}
}

func TestValidarFragmentos_TarefaIDErrado(t *testing.T) {
	v := validada(t, `UPDATE trechos_conhecimento SET tarefa_id = '17tkhj545c' WHERE tenant_id = $1 AND tarefa_id = '86adx58y4'`)
	if v.Problemas[ProblemaCabecalho] != 1 || v.Problemas[ProblemaSemFragmento] != 1 || v.FontesOK != 0 {
		t.Fatalf("problemas = %v", v.Problemas)
	}
}

func TestValidarFragmentos_IDDeOutraTarefa(t *testing.T) {
	v := validada(t, `UPDATE trechos_conhecimento SET conteudo = conteudo || E'\n- ID: 17tkhj545c'
		WHERE tenant_id = $1 AND tarefa_id = '86adx58y4'`)
	i := slices.IndexFunc(v.Exemplos, func(p ProblemaFragmento) bool { return p.Tipo == ProblemaIDDeOutra })
	if v.Problemas[ProblemaIDDeOutra] != 1 || i < 0 {
		t.Fatalf("problemas = %v", v.Problemas)
	}
	if p := v.Exemplos[i]; p.Tarefa != "86adx58y4" || p.Parte != 2 || !slices.Equal(p.IDsEstranhos, []string{"17tkhj545c"}) ||
		p.UltimaLinha != "- ID: 17tkhj545c" {
		t.Fatalf("exemplo = %+v", p)
	}
}

func TestValidarFragmentos_TarefaSemFragmento(t *testing.T) {
	v := validada(t, `DELETE FROM trechos_conhecimento WHERE tenant_id = $1 AND tarefa_id = '17tkhj545c'`)
	if v.Problemas[ProblemaSemFragmento] != 1 || len(v.Problemas) != 1 || v.Fontes[0].TarefasComFragmento != 1 {
		t.Fatalf("problemas = %v, fontes = %+v", v.Problemas, v.Fontes)
	}
	if v.Exemplos[0].Tarefa != "17tkhj545c" || v.Exemplos[0].Parte != 0 {
		t.Fatalf("exemplo = %+v", v.Exemplos[0])
	}
}

// O escritório B não vê a fonte de A, nem com filtro nem sem; o sem filtro de A acha a fonte do Drive.
func TestValidarFragmentos_TenantIsolado(t *testing.T) {
	b := novaBase(t)
	b.indexada(t, b.a, "Drive · espacos/12/006.md", tipoDocumento, duasTarefas)
	for _, caso := range []struct {
		tenant pgtype.UUID
		filtro string
		fontes int
	}{{b.b.TenantID, "006.md", 0}, {b.b.TenantID, "", 0}, {b.a.TenantID, "", 1}} {
		v, err := b.s.ValidarFragmentos(t.Context(), caso.tenant, caso.filtro)
		if err != nil {
			t.Fatal(err)
		}
		if v.FontesConferidas != caso.fontes || len(v.Fontes) != caso.fontes {
			t.Fatalf("filtro %q: %+v", caso.filtro, v)
		}
	}
}

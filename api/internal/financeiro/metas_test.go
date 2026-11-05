package financeiro

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
)

// Spec 038-C pelas rotas: meta, tarefas, PIX, 401, 403 e tenant.

const metaNov = `{"periodo":"mensal","inicio":"2026-11-15","valorAlvoCentavos":500000,"tarefas":[{"descricao":"Cobrar atrasados","responsavelId":"RESP"},{"descricao":"Sem dono"}]}`

func (m mesa) atendente(t *testing.T, escritorio string) pgtype.UUID {
	t.Helper()
	return m.inserir(t, `SELECT id FROM usuarios WHERE tenant_id = $1 AND papel = 'atendente'`, m.tenant[escritorio])
}

func (m mesa) meta(t *testing.T, escritorio, corpo string) map[string]any {
	t.Helper()
	corpo = strings.Replace(corpo, "RESP", m.atendente(t, escritorio).String(), 1)
	st, d := m.pedir(t, escritorio+"-admin", http.MethodPut, "/v1/metas-financeiras", corpo)
	if st != http.StatusOK {
		t.Fatalf("salvar meta = %d %v", st, d)
	}
	return d
}

func tarefas(d map[string]any) []map[string]any {
	var out []map[string]any
	for _, x := range d["tarefas"].([]any) {
		out = append(out, x.(map[string]any))
	}
	return out
}

func TestMetas_401(t *testing.T) {
	m := novaMesa(t)
	for _, r := range [][2]string{
		{http.MethodGet, "/v1/metas-financeiras"}, {http.MethodPut, "/v1/metas-financeiras"},
		{http.MethodDelete, "/v1/metas-financeiras/x"}, {http.MethodPatch, "/v1/tarefas-meta/x"},
		{http.MethodGet, "/v1/financeiro/config"}, {http.MethodPut, "/v1/financeiro/config"},
	} {
		if st, _ := m.pedir(t, "", r[0], r[1], "{}"); st != http.StatusUnauthorized {
			t.Errorf("%s %s sem sessão = %d, quero 401", r[0], r[1], st)
		}
	}
}

func TestSalvarMeta_UmaPorPeriodoEMantemAMarca(t *testing.T) {
	m := novaMesa(t)
	d := m.meta(t, "a", metaNov)
	if d["inicio"] != "2026-11-01" || len(tarefas(d)) != 2 {
		t.Fatalf("meta = %v", d)
	}
	feita := tarefas(d)[0]["id"].(string)
	if st, x := m.pedir(t, "a", http.MethodPatch, "/v1/tarefas-meta/"+feita, `{"concluida":true}`); st != http.StatusOK || x["concluidaEm"] == nil {
		t.Fatalf("marcar = %d %v", st, x)
	}
	// Item 19: a mesma meta salva de novo, sem a tarefa sem dono e com a feita renomeada.
	d2 := m.meta(t, "a", `{"periodo":"mensal","inicio":"2026-11-30","valorAlvoCentavos":600000,"tarefas":[{"id":"`+feita+`","descricao":"Cobrar todos"}]}`)
	ts := tarefas(d2)
	if d2["id"] != d["id"] || d2["valorAlvoCentavos"] != float64(600000) || len(ts) != 1 || ts[0]["concluida"] != true || ts[0]["descricao"] != "Cobrar todos" {
		t.Errorf("upsert = %v", d2)
	}
}

func TestSalvarMeta_NaoAdmin403EInvalido422(t *testing.T) {
	m := novaMesa(t)
	if st, _ := m.pedir(t, "a", http.MethodPut, "/v1/metas-financeiras", metaNov); st != http.StatusForbidden {
		t.Errorf("atendente salvando meta = %d, quero 403", st)
	}
	if st, _ := m.pedir(t, "a-admin", http.MethodPut, "/v1/metas-financeiras", `{"periodo":"mensal","inicio":"2026-11-01","valorAlvoCentavos":0,"tarefas":[]}`); st != http.StatusUnprocessableEntity {
		t.Errorf("valor zero = %d, quero 422", st)
	}
	longa := `{"periodo":"mensal","inicio":"2026-11-01","valorAlvoCentavos":1,"observacao":"` + strings.Repeat("é", 2001) + `","tarefas":[]}`
	if st, _ := m.pedir(t, "a-admin", http.MethodPut, "/v1/metas-financeiras", longa); st != http.StatusUnprocessableEntity {
		t.Errorf("observação de 2001 = %d, quero 422", st)
	}
	// responsável de outro escritório
	corpo := strings.Replace(metaNov, "RESP", m.atendente(t, "b").String(), 1)
	if st, _ := m.pedir(t, "a-admin", http.MethodPut, "/v1/metas-financeiras", corpo); st != http.StatusUnprocessableEntity {
		t.Errorf("responsável do B = %d, quero 422", st)
	}
}

func TestMarcarTarefa_SoResponsavelOuAdmin(t *testing.T) {
	m := novaMesa(t)
	ts := tarefas(m.meta(t, "a", metaNov))
	semDono := ts[1]["id"].(string)
	if st, d := m.pedir(t, "a", http.MethodPatch, "/v1/tarefas-meta/"+semDono, `{"concluida":true}`); st != http.StatusForbidden {
		t.Errorf("colaborador em tarefa sem dono = %d %v, quero 403", st, d)
	}
	if st, _ := m.pedir(t, "a-admin", http.MethodPatch, "/v1/tarefas-meta/"+semDono, `{"concluida":true}`); st != http.StatusOK {
		t.Errorf("admin = %d, quero 200", st)
	}
	if st, d := m.pedir(t, "a-admin", http.MethodPatch, "/v1/tarefas-meta/"+semDono, `{"concluida":false}`); st != http.StatusOK || d["concluidaEm"] != nil {
		t.Errorf("desmarcar = %d %v, quero concluidaEm nulo", st, d)
	}
	// A permissão está no UPDATE: o antigo responsável não marca depois de perder a tarefa.
	dele := ts[0]["id"].(string)
	m.meta(t, "a", `{"periodo":"mensal","inicio":"2026-11-01","valorAlvoCentavos":500000,"tarefas":[{"id":"`+dele+`","descricao":"Cobrar"}]}`)
	if st, _ := m.pedir(t, "a", http.MethodPatch, "/v1/tarefas-meta/"+dele, `{"concluida":true}`); st != http.StatusForbidden {
		t.Errorf("antigo responsável = %d, quero 403", st)
	}
}

func TestMetas_Tenant(t *testing.T) {
	m := novaMesa(t)
	d := m.meta(t, "a", metaNov)
	tarefa := tarefas(d)[0]["id"].(string)
	if st, x := m.pedir(t, "b", http.MethodGet, "/v1/metas-financeiras", ""); st != http.StatusOK || len(x["itens"].([]any)) != 0 {
		t.Errorf("B vê metas do A: %d %v", st, x)
	}
	if st, _ := m.pedir(t, "b-admin", http.MethodPatch, "/v1/tarefas-meta/"+tarefa, `{"concluida":true}`); st != http.StatusNotFound {
		t.Errorf("B marcando tarefa do A = %d, quero 404", st)
	}
	if st, _ := m.pedir(t, "b-admin", http.MethodDelete, "/v1/metas-financeiras/"+d["id"].(string), ""); st != http.StatusNotFound {
		t.Errorf("B apagando meta do A = %d, quero 404", st)
	}
	if st, _ := m.pedir(t, "a-admin", http.MethodDelete, "/v1/metas-financeiras/"+d["id"].(string), ""); st != http.StatusNoContent {
		t.Errorf("A apagando a própria = %d, quero 204", st)
	}
}

func TestConfigFinanceiro(t *testing.T) {
	m := novaMesa(t)
	if st, d := m.pedir(t, "a", http.MethodGet, "/v1/financeiro/config", ""); st != http.StatusOK || d["pixChave"] != nil || d["modeloPadrao"] != ModeloPadrao {
		t.Fatalf("config nunca gravada = %d %v", st, d)
	}
	if st, _ := m.pedir(t, "a", http.MethodPut, "/v1/financeiro/config", `{"pixChave":"x"}`); st != http.StatusForbidden {
		t.Errorf("atendente gravando PIX = %d, quero 403", st)
	}
	corpo := `{"escritorioNome":"Novaes","pixTipo":"CNPJ","pixChave":"00.000.000/0001-00","modeloCobranca":` + jsonTexto(ModeloPadrao) + `}`
	if st, d := m.pedir(t, "a-admin", http.MethodPut, "/v1/financeiro/config", corpo); st != http.StatusOK || d["modeloCobranca"] != nil || d["pixTipo"] != "CNPJ" {
		t.Errorf("gravar = %d %v (modelo igual ao padrão grava nulo)", st, d)
	}
	if _, d := m.pedir(t, "b", http.MethodGet, "/v1/financeiro/config", ""); d["pixChave"] != nil {
		t.Errorf("B vê o PIX do A: %v", d)
	}
}

func TestPainel_TrazAMeta(t *testing.T) {
	m := novaMesa(t)
	m.meta(t, "a", `{"periodo":"mensal","inicio":"2026-11-01","valorAlvoCentavos":500000,"tarefas":[]}`)
	_, d := m.pedir(t, "a", http.MethodGet, "/v1/financeiro/painel?periodo=mensal&inicio=2026-11-10", "")
	meta, _ := d["meta"].(map[string]any)
	if meta == nil || meta["valorAlvoCentavos"] != float64(500000) || meta["faltaCentavos"] != float64(500000) {
		t.Errorf("meta no painel = %v", d["meta"])
	}
	if _, d := m.pedir(t, "b", http.MethodGet, "/v1/financeiro/painel?periodo=mensal&inicio=2026-11-10", ""); d["meta"] != nil {
		t.Errorf("B vê a meta do A: %v", d["meta"])
	}
}

func jsonTexto(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}

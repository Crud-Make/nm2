package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// cenarioDaPasta é o cenário isolado com as tarefas soltas do cliente e um anexo na mãe aberta; a principal privada já
// tem o dela, e a mãe aberta tem uma subtarefa privada.
func cenarioDaPasta(t *testing.T) (c *cenarioIsolado, abrir func(*testing.T, quemIsolado) *navegador, soltar func()) {
	t.Helper()
	c, abrir = abrirIsolamento(t)
	soma := sha256.Sum256([]byte(c.sufixo))
	c.exec(t, `WITH m AS (INSERT INTO midias (tenant_id, mime, tamanho, nome_arquivo, sha256, estado) VALUES ($1, 'text/plain', 1, 'aberto.txt', $2, 'disponivel') RETURNING id)
		INSERT INTO tarefas_anexos (tenant_id, tarefa_id, midia_id, nome) SELECT $1, $3, id, 'aberto.txt' FROM m`, c.tenant, hex.EncodeToString(soma[:]), c.ids["mae"][0])
	return c, abrir, func() {
		c.exec(t, `UPDATE tarefas SET cliente_id = NULL WHERE tenant_id = $1`, c.tenant)
		c.exec(t, `DELETE FROM anexos_cliente WHERE tenant_id = $1`, c.tenant)
	}
}

func (c *cenarioIsolado) clienteDa(t *testing.T, tarefa string) string {
	t.Helper()
	return c.novo(t, `SELECT coalesce(cliente_id::text, '') FROM tarefas WHERE id = $1`, tarefa)
}

// Spec 100, item 15, pela rota: sem sessão é 401; tarefa de outro escritório ou de espaço privado que a pessoa não vê
// é o mesmo 404 da que não existe, sem gravar nada; o cliente de outro escritório é 422.
func TestVincularAPastaPelaRota_Recusas(t *testing.T) {
	c, abrir, soltar := cenarioDaPasta(t)
	soltar()
	principal, mae := c.ids["principal"][0], c.ids["mae"][0]
	corpo := `{"clienteId":"` + c.ids["clientes"][0] + `"}`
	rota := func(id string) string { return "/v1/clicknm/tarefas/" + id + "/pasta" }

	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, rota(mae), strings.NewReader(corpo))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	if abrir(t, c.pessoa("fora")).h.ServeHTTP(w, req); w.Code != http.StatusUnauthorized {
		t.Errorf("sem sessão = %d, quer 401", w.Code)
	}
	for nome, tarefas := range map[string][]string{"fora": {principal}, "responsavel": {principal}, "outro": {principal, mae}} {
		n := abrir(t, c.pessoa(nome))
		inexistente := n.pedir(t, http.MethodPost, rota("00000000-0000-7000-8000-000000000001"), corpo)
		for _, id := range tarefas {
			r := n.pedir(t, http.MethodPost, rota(id), corpo)
			if r.status != http.StatusNotFound || inexistente.status != http.StatusNotFound || r.texto != inexistente.texto {
				t.Errorf("%s = %d %s, quer o 404 da inexistente", nome, r.status, r.texto)
			}
			if cli := c.clienteDa(t, id); cli != "" {
				t.Errorf("%s ligou a tarefa que não vê a %s", nome, cli)
			}
		}
	}
	alheio := c.novo(t, `INSERT INTO clientes (tenant_id, nome) VALUES ($1, 'Do B') RETURNING id::text`, c.pessoa("outro").tenant)
	if r := abrir(t, c.pessoa("admin")).pedir(t, http.MethodPost, rota(mae), `{"clienteId":"`+alheio+`"}`); r.status != http.StatusUnprocessableEntity || c.clienteDa(t, mae) != "" {
		t.Errorf("cliente do outro escritório = %d %s, quer 422", r.status, r.texto)
	}
	if n := c.novo(t, `SELECT count(*)::text FROM eventos WHERE nome = 'tarefa.vinculada_pasta.v1' AND tenant_id = ANY($1::uuid[])`,
		[]string{c.tenant, c.pessoa("outro").tenant}); n != "0" {
		t.Errorf("%s eventos nas recusas, quer 0", n)
	}
}

// Quem vê a privada a liga, mas o anexo dela não vai para a pasta, que toda a equipe abre. Quem não vê a subtarefa
// privada liga só a mãe aberta, e a resposta não conta a subtarefa.
func TestVincularAPastaPelaRota_EspacoPrivado(t *testing.T) {
	c, abrir, soltar := cenarioDaPasta(t)
	principal, mae, sub, cliente := c.ids["principal"][0], c.ids["mae"][0], c.ids["subtarefa"][0], c.ids["clientes"][0]
	for _, quem := range c.pessoas {
		if quem.nome == "outro" {
			continue
		}
		soltar()
		n := abrir(t, quem)
		ligar := func(id string) (v struct{ Subtarefas, AnexosNaPasta int }) {
			r := n.pedir(t, http.MethodPost, "/v1/clicknm/tarefas/"+id+"/pasta", `{"clienteId":"`+cliente+`"}`)
			if r.status != http.StatusOK {
				t.Fatalf("%s = %d %s", quem.nome, r.status, r.texto)
			}
			if _, corpo, _ := strings.Cut(r.texto, "{"); json.Unmarshal([]byte("{"+corpo), &v) != nil {
				t.Fatalf("%s: %s", quem.nome, r.texto)
			}
			return v
		}
		subs, ligada := 0, ""
		if quem.ve {
			subs, ligada = 1, cliente
			if v := ligar(principal); v.Subtarefas != 1 || v.AnexosNaPasta != 0 {
				t.Errorf("%s, tarefa privada: %+v, quer a filha aberta e nenhum anexo", quem.nome, v)
			}
		}
		if v := ligar(mae); v.Subtarefas != subs || v.AnexosNaPasta != 1 || c.clienteDa(t, sub) != ligada {
			t.Errorf("%s, mãe aberta: %+v e subtarefa privada em %q; quer %d subtarefas e 1 anexo", quem.nome, v, c.clienteDa(t, sub), subs)
		}
		fora := abrir(t, c.pessoa("fora"))
		if r := fora.pedir(t, http.MethodGet, "/v1/clientes/"+cliente+"/anexos", ""); !strings.Contains(r.texto, "aberto.txt") || len(c.vistos(r)) > 0 {
			t.Errorf("depois de %s, a pasta mostra %v: %s", quem.nome, c.vistos(r), r.texto)
		}
	}
}

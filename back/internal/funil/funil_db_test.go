package funil

import (
	"net/http"
	"slices"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
)

// Itens 4 e 8: cliente não entra; a busca filtra os cartões e não os totais.
func TestFunil_QuadroEBusca(t *testing.T) {
	m := novaMesa(t)
	maria := m.lead(t, "a", "Maria Souza", "5511999990001", "lead_novo")
	joao := m.lead(t, "a", "João Lima", "5511999990002", "lead_novo")
	cliente := m.lead(t, "a", "Pedro Cliente", "5511999990003", "qualificacao")
	pasta := m.inserir(t, `INSERT INTO clientes (tenant_id, nome) VALUES ($1, 'Pedro Cliente') RETURNING id`, m.tenant["a"])
	m.inserir(t, `INSERT INTO clientes_contatos (tenant_id, cliente_id, contato_id) VALUES ($1, $2, $3) RETURNING cliente_id`,
		m.tenant["a"], pasta, cliente)
	c := m.colunas(t, "a", "")
	if c["lead_novo"][0].(float64) != 2 || c["qualificacao"][0].(float64) != 0 {
		t.Fatalf("totais = %v, quero 2 em lead novo e o cliente fora", c)
	}
	c = m.colunas(t, "a", "?busca=maria")
	if ids := c["lead_novo"][1].([]string); c["lead_novo"][0].(float64) != 2 || !slices.Equal(ids, []string{maria}) {
		t.Errorf("busca maria = %v, quero só %s com total 2", c["lead_novo"], maria)
	}
	if ids := m.colunas(t, "a", "?busca=990002")["lead_novo"][1].([]string); !slices.Equal(ids, []string{joao}) {
		t.Errorf("busca pelo telefone = %v, quero %s", ids, joao)
	}
}

// Itens 6, 7 e 11, cenários 35 e 36: mover, repetir, corrida, mesma coluna e etapa desligada.
func TestFunil_Mover(t *testing.T) {
	m := novaMesa(t)
	lead := m.lead(t, "a", "Maria", "5511999990001", "lead_novo")
	novo, qual, fech := m.etapa(t, "a", "lead_novo"), m.etapa(t, "a", "qualificacao"), m.etapa(t, "a", "fechamento")
	caminho := "/v1/contatos/" + lead + "/etapa-funil"
	st, d := m.pedir(t, "a", http.MethodPost, caminho, `{"de":"`+novo+`","para":"`+qual+`"}`)
	if st != http.StatusOK || d["etapaId"] != qual {
		t.Fatalf("mover = %d %v", st, d)
	}
	if st, _ := m.pedir(t, "a", http.MethodPost, caminho, `{"de":"`+novo+`","para":"`+qual+`"}`); st != http.StatusOK {
		t.Errorf("repetir = %d, quero 200", st)
	}
	if st, _ := m.pedir(t, "a", http.MethodPost, caminho, `{"de":"`+novo+`","para":"`+fech+`"}`); st != http.StatusConflict {
		t.Errorf("de desatualizado = %d, quero 409", st)
	}
	if st, _ := m.pedir(t, "a", http.MethodPost, caminho, `{"de":"`+qual+`","para":"`+qual+`"}`); st != http.StatusOK {
		t.Errorf("mesma coluna = %d, quero 200", st)
	}
	if n := m.eventos(t, "a"); n != 1 {
		t.Errorf("contato.etapa_mudou.v1 = %d, quero 1", n)
	}
	var id pgtype.UUID
	_ = id.Scan(lead)
	sit, err := SituacaoDosContatos(t.Context(), m.pool, m.tenant["a"], []pgtype.UUID{id})
	if err != nil || !sit[id].Lead || sit[id].EtapaID.String() != qual {
		t.Errorf("situação para o 037 = %v %v", sit, err)
	}
	if _, err := m.pool.Exec(t.Context(), `UPDATE etapas_funil SET ativa = false WHERE id = $1`, fech); err != nil {
		t.Fatal(err)
	}
	if st, _ := m.pedir(t, "a", http.MethodPost, caminho, `{"de":"`+qual+`","para":"`+fech+`"}`); st != http.StatusUnprocessableEntity {
		t.Errorf("etapa desligada = %d, quero 422", st)
	}
	if _, ok := m.colunas(t, "a", "")["fechamento"]; ok {
		t.Error("etapa desligada no quadro")
	}
}

// Item 12: o A não vê nem move lead do B, nem usa etapa do B.
func TestFunil_Tenant(t *testing.T) {
	m := novaMesa(t)
	doB := m.lead(t, "b", "Cliente do B", "5511999990009", "lead_novo")
	m.lead(t, "a", "Do A", "5511999990001", "lead_novo")
	if c := m.colunas(t, "a", ""); c["lead_novo"][0].(float64) != 1 || slices.Contains(c["lead_novo"][1].([]string), doB) {
		t.Fatalf("A vê o B: %v", c)
	}
	novoB, qualB := m.etapa(t, "b", "lead_novo"), m.etapa(t, "b", "qualificacao")
	if st, _ := m.pedir(t, "a", http.MethodPost, "/v1/contatos/"+doB+"/etapa-funil", `{"de":"`+novoB+`","para":"`+qualB+`"}`); st != http.StatusNotFound {
		t.Errorf("A move lead do B = %d, quero 404", st)
	}
	doA := m.lead(t, "a", "Outro do A", "5511999990002", "lead_novo")
	novoA := m.etapa(t, "a", "lead_novo")
	if st, _ := m.pedir(t, "a", http.MethodPost, "/v1/contatos/"+doA+"/etapa-funil", `{"de":"`+novoA+`","para":"`+qualB+`"}`); st != http.StatusUnprocessableEntity {
		t.Errorf("A usa etapa do B = %d, quero 422", st)
	}
}

// Decisão 11: só admin ajusta; a lista inteira, sem apagar; chave nova vira etapa própria.
func TestFunil_AjustarEtapas(t *testing.T) {
	m := novaMesa(t)
	m.pedir(t, "admin", http.MethodGet, "/v1/etapas-funil", "")
	todas := `{"chave":"lead_novo","rotulo":"Lead novo","ativa":true},{"chave":"qualificacao","rotulo":"Qualificação","ativa":true},` +
		`{"chave":"aguardando_documento","rotulo":"Aguardando documento","ativa":false},` +
		`{"chave":"diagnostico_proposta","rotulo":"Diagnóstico / proposta","ativa":true},{"chave":"fechamento","rotulo":"Fechamento","ativa":true}`
	corpo := `{"etapas":[` + todas + `,{"chave":"pos_venda","rotulo":"Pós-venda","ativa":true}]}`
	if st, _ := m.pedir(t, "a", http.MethodPut, "/v1/etapas-funil", corpo); st != http.StatusForbidden {
		t.Errorf("atendente ajusta = %d, quero 403", st)
	}
	st, d := m.pedir(t, "admin", http.MethodPut, "/v1/etapas-funil", corpo)
	if st != http.StatusOK || len(d["itens"].([]any)) != 6 || d["itens"].([]any)[5].(map[string]any)["propria"] != true {
		t.Fatalf("ajustar = %d %v", st, d)
	}
	if c := m.colunas(t, "a", ""); len(c) != 5 {
		t.Errorf("colunas = %d, quero 5 (uma desligada, uma própria)", len(c))
	}
	if st, _ := m.pedir(t, "admin", http.MethodPut, "/v1/etapas-funil", `{"etapas":[`+todas+`]}`); st != http.StatusUnprocessableEntity {
		t.Errorf("lista sem a própria = %d, quero 422", st)
	}
	if st, _ := m.pedir(t, "b", http.MethodGet, "/v1/etapas-funil", ""); st != http.StatusOK {
		t.Fatalf("etapas do B = %d", st)
	}
	if c := m.colunas(t, "b", ""); len(c) != 5 {
		t.Errorf("B vê o ajuste do A: %d colunas", len(c))
	}
}

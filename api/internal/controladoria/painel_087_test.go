package controladoria

import (
	"net/http"
	"slices"
	"testing"
)

// Spec 087: os três cartões do painel (finalizadas na semana, pendentes de documento, precisam de atenção),
// o foco de cada um na lista e a ordem por criação, só do próprio escritório.

// statusEm põe a pasta no status e grava o evento de status com a data dada (expressão SQL relativa ao início da semana).
func (c carteira) statusEm(t *testing.T, token, cliente, para, quando string) {
	t.Helper()
	c.inserir(t, `UPDATE clientes SET status = $3 WHERE tenant_id = $1 AND id = $2 RETURNING id`, c.tenant[token], cliente, para)
	c.inserir(t, `INSERT INTO clientes_eventos (tenant_id, cliente_id, tipo, para, criado_em)
		VALUES ($1, $2, 'status', $3, (date_trunc('week', now() AT TIME ZONE 'America/Sao_Paulo') + $4::interval)
		AT TIME ZONE 'America/Sao_Paulo') RETURNING id`, c.tenant[token], cliente, para, quando)
}

func (c carteira) itemPendente(t *testing.T, token, cliente string) {
	t.Helper()
	c.inserir(t, `INSERT INTO itens_barema (tenant_id, cliente_id, modelo_nome, rotulo, ordem) VALUES ($1, $2, 'Base', 'RG', 1) RETURNING id`,
		c.tenant[token], cliente)
}

func (c carteira) pendencia(t *testing.T, token, cliente string) {
	t.Helper()
	c.inserir(t, `INSERT INTO pendencias_cliente (tenant_id, cliente_id, tipo) VALUES ($1, $2, 'documento') RETURNING id`,
		c.tenant[token], cliente)
}

func (c carteira) urgente(t *testing.T, token, cliente string) {
	t.Helper()
	c.inserir(t, `UPDATE clientes SET urgencia = 'urgente' WHERE tenant_id = $1 AND id = $2 RETURNING id`, c.tenant[token], cliente)
}

func TestPainel087_Resumo(t *testing.T) {
	c := novaCarteira(t)
	estaSemana := c.criar(t, "a", `{"nome":"Ana","area":"civel"}`)
	c.statusEm(t, "a", estaSemana, "concluido", "1 minute")
	passada := c.criar(t, "a", `{"nome":"Bia","area":"civel"}`)
	c.statusEm(t, "a", passada, "concluido", "-3 days")
	reaberta := c.criar(t, "a", `{"nome":"Caio","area":"civel"}`)
	c.statusEm(t, "a", reaberta, "concluido", "1 minute")
	c.statusEm(t, "a", reaberta, "em_andamento", "2 minutes")
	c.itemPendente(t, "a", reaberta)
	c.pendencia(t, "a", reaberta)
	c.tarefa(t, "a", reaberta, "1 day", "pendente") // dois motivos: conta uma vez
	c.itemPendente(t, "a", estaSemana)              // concluída: não conta como pendente de documento
	comPendencia := c.criar(t, "a", `{"nome":"Davi","area":"civel"}`)
	c.pendencia(t, "a", comPendencia)
	c.urgente(t, "a", c.criar(t, "a", `{"nome":"Eva","area":"civel"}`))
	doB := c.criar(t, "b", `{"nome":"Do B","area":"civel"}`)
	c.statusEm(t, "b", doB, "concluido", "1 minute")
	c.urgente(t, "b", c.criar(t, "b", `{"nome":"B2","area":"civel"}`))

	// A pasta nasce com o barema padrão pendente; só os itens "RG" semeados aqui ficam.
	if _, err := c.pool.Exec(t.Context(), `DELETE FROM itens_barema WHERE rotulo <> 'RG' AND tenant_id IN ($1, $2)`, c.tenant["a"], c.tenant["b"]); err != nil {
		t.Fatal(err)
	}
	st, r := c.pedir(t, "a", http.MethodGet, "/v1/clientes/resumo", "")
	quero := map[string]float64{"finalizadasSemana": 1, "finalizadasSemanaPassada": 1, "pastasComDocumentoPendente": 1,
		"precisamAtencao": 3, "atencaoPrazos": 1, "atencaoPendencias": 2, "total": 5}
	for campo, v := range quero {
		if st != http.StatusOK || r[campo] != v {
			t.Errorf("resumo do A: %s = %v (status %d), quero %v", campo, r[campo], st, v)
		}
	}
	for foco, nomes := range map[string][]string{"finalizadas": {"Ana"}, "atencao": {"Caio", "Davi", "Eva"}, "documentos": {"Caio"}} {
		st, p := c.pedir(t, "a", http.MethodGet, "/v1/clientes?foco="+foco, "")
		if st != http.StatusOK || !slices.Equal(nomesDa(p), nomes) {
			t.Errorf("foco=%s = %d %v, quero %v", foco, st, nomesDa(p), nomes)
		}
	}
}

func TestPainel087_Ordem(t *testing.T) {
	c := novaCarteira(t)
	for _, nome := range []string{"Bia", "Ana", "Caio"} {
		c.criar(t, "a", `{"nome":"`+nome+`","area":"civel"}`)
	}
	c.criar(t, "b", `{"nome":"Do B","area":"civel"}`)
	for ordem, quero := range map[string][]string{"": {"Ana", "Bia", "Caio"}, "nome": {"Ana", "Bia", "Caio"},
		"criacao": {"Caio", "Ana", "Bia"}} {
		st, p := c.pedir(t, "a", http.MethodGet, "/v1/clientes?ordem="+ordem, "")
		if st != http.StatusOK || !slices.Equal(nomesDa(p), quero) {
			t.Errorf("ordem=%q = %d %v, quero %v", ordem, st, nomesDa(p), quero)
		}
	}
	for _, q := range []string{"ordem=data", "foco=semana"} {
		if st, _ := c.pedir(t, "a", http.MethodGet, "/v1/clientes?"+q, ""); st != http.StatusBadRequest {
			t.Errorf("%s = %d, quero 400", q, st)
		}
	}
	for _, caminho := range []string{"/v1/clientes?foco=finalizadas", "/v1/clientes?foco=atencao&ordem=criacao"} {
		if st, _ := c.pedir(t, "", http.MethodGet, caminho, ""); st != http.StatusUnauthorized {
			t.Errorf("%s sem sessão = %d, quero 401", caminho, st)
		}
	}
}

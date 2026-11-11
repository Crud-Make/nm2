package controladoria

import (
	"net/http"
	"slices"
	"testing"
)

// Spec 031-A, cenário 4: "audiência marcada" e "prazos fatais" no topo e como filtro (foco), só do próprio escritório.

func (c carteira) audiencia(t *testing.T, token, cliente, status string) {
	t.Helper()
	c.inserir(t, `INSERT INTO audiencias (tenant_id, cliente_id, tipo, data_hora, status, criado_por)
		SELECT $1, $2, 'una', now() + interval '3 days', $3, id FROM usuarios WHERE tenant_id = $1 LIMIT 1 RETURNING id`,
		c.tenant[token], cliente, status)
}

func (c carteira) tarefa(t *testing.T, token, cliente, prazo, status string) {
	t.Helper()
	c.inserir(t, `INSERT INTO tarefas (tenant_id, descricao, prazo, status, cliente_id, origem, concluida_em)
		VALUES ($1, 'Prazo', now() + $2::interval, $3, $4, 'pessoa', CASE WHEN $3 = 'concluida' THEN now() END)
		RETURNING id`, c.tenant[token], prazo, status, cliente)
}

func TestResumo_AudienciaEPrazoFatal(t *testing.T) {
	c := novaCarteira(t)
	ana := c.criar(t, "a", `{"nome":"Ana","area":"civel"}`)
	bia := c.criar(t, "a", `{"nome":"Bia","area":"civel"}`)
	caio := c.criar(t, "a", `{"nome":"Caio","area":"civel"}`)
	c.audiencia(t, "a", ana, "agendada")
	c.audiencia(t, "a", ana, "agendada")
	c.audiencia(t, "a", bia, "realizada")
	c.tarefa(t, "a", bia, "1 day", "pendente")
	c.tarefa(t, "a", caio, "10 days", "pendente")
	c.tarefa(t, "a", caio, "-1 day", "concluida")
	doB := c.criar(t, "b", `{"nome":"Do B","area":"civel"}`)
	c.audiencia(t, "b", doB, "agendada")
	c.tarefa(t, "b", doB, "1 hour", "pendente")

	if st, r := c.pedir(t, "a", http.MethodGet, "/v1/clientes/resumo", ""); st != http.StatusOK ||
		r["audienciaMarcada"] != 1.0 || r["prazosFatais"] != 1.0 || r["total"] != 3.0 {
		t.Errorf("resumo do A = %d %v, quero 1 audiência e 1 prazo fatal", st, r)
	}
	for foco, quero := range map[string][]string{"audiencia": {"Ana"}, "prazo": {"Bia"}} {
		st, p := c.pedir(t, "a", http.MethodGet, "/v1/clientes?foco="+foco, "")
		if st != http.StatusOK || !slices.Equal(nomesDa(p), quero) || p["total"] != 1.0 {
			t.Errorf("foco=%s = %d %v, quero %v", foco, st, p, quero)
		}
	}
	if st, _ := c.pedir(t, "a", http.MethodGet, "/v1/clientes?foco=fatal", ""); st != http.StatusBadRequest {
		t.Errorf("foco fora do contrato = %d, quero 400", st)
	}
}

func TestResumo_401(t *testing.T) {
	c := novaCarteira(t)
	for _, caminho := range []string{"/v1/clientes/resumo", "/v1/clientes?foco=audiencia", "/v1/clientes?foco=prazo"} {
		if st, _ := c.pedir(t, "", http.MethodGet, caminho, ""); st != http.StatusUnauthorized {
			t.Errorf("%s sem sessão = %d, quero 401", caminho, st)
		}
	}
}

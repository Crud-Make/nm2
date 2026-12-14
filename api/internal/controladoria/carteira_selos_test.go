package controladoria

import (
	"net/http"
	"slices"
	"testing"
	"time"
)

// Spec 071, cenários 2 e 3: selos de audiência e prazo fatal, atualizadoEm e foco=documentos, só do próprio escritório.

func linhaDe(p map[string]any, nome string) map[string]any {
	for _, i := range p["itens"].([]any) {
		if l := i.(map[string]any); l["nome"] == nome {
			return l
		}
	}
	return nil
}

func TestCarteira_SelosEAtualizadoEm(t *testing.T) {
	c := novaCarteira(t)
	ana := c.criar(t, "a", `{"nome":"Ana","area":"civel"}`)
	bia := c.criar(t, "a", `{"nome":"Bia","area":"civel"}`)
	c.criar(t, "a", `{"nome":"Caio","area":"civel"}`)
	c.audiencia(t, "a", ana, "agendada")
	c.audiencia(t, "a", bia, "realizada")
	c.tarefa(t, "a", bia, "1 day", "pendente")
	c.tarefa(t, "a", ana, "10 days", "pendente")
	c.inserir(t, `UPDATE clientes SET atualizado_em = '2026-01-02T03:04:05Z' WHERE id = $1 RETURNING id`, ana)
	// Selos do escritório B não vazam para a linha do A.
	doB := c.criar(t, "b", `{"nome":"Do B","area":"civel"}`)
	c.audiencia(t, "b", doB, "agendada")
	c.tarefa(t, "b", doB, "1 hour", "pendente")

	st, p := c.pedir(t, "a", http.MethodGet, "/v1/clientes", "")
	if st != http.StatusOK || !slices.Equal(nomesDa(p), []string{"Ana", "Bia", "Caio"}) {
		t.Fatalf("carteira do A = %d %v", st, p)
	}
	quero := map[string][2]bool{"Ana": {true, false}, "Bia": {false, true}, "Caio": {false, false}}
	for nome, q := range quero {
		l := linhaDe(p, nome)
		if l["audienciaMarcada"] != q[0] || l["prazoFatal"] != q[1] {
			t.Errorf("%s: audienciaMarcada=%v prazoFatal=%v, quero %v", nome, l["audienciaMarcada"], l["prazoFatal"], q)
		}
		if _, err := time.Parse(time.RFC3339, l["atualizadoEm"].(string)); err != nil {
			t.Errorf("%s: atualizadoEm %v: %v", nome, l["atualizadoEm"], err)
		}
	}
	if em, _ := time.Parse(time.RFC3339, linhaDe(p, "Ana")["atualizadoEm"].(string)); !em.Equal(time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)) {
		t.Errorf("atualizadoEm da Ana = %v, quero clientes.atualizado_em", em)
	}
}

func TestCarteira_FocoDocumentos(t *testing.T) {
	c := novoBarema(t)
	completa := c.criar(t, "a", `{"nome":"Completa","area":"civel"}`)
	c.criar(t, "a", `{"nome":"Pendente","area":"civel"}`)
	c.inserir(t, `UPDATE itens_barema SET status = 'recebido' WHERE cliente_id = $1 RETURNING cliente_id`, completa)
	c.criar(t, "b", `{"nome":"Do B","area":"civel"}`)

	st, p := c.pedir(t, "a", http.MethodGet, "/v1/clientes?foco=documentos", "")
	if st != http.StatusOK || !slices.Equal(nomesDa(p), []string{"Pendente"}) || p["total"] != 1.0 {
		t.Errorf("foco=documentos = %d %v, quero só Pendente", st, p)
	}
	if st, _ := c.pedir(t, "", http.MethodGet, "/v1/clientes?foco=documentos", ""); st != http.StatusUnauthorized {
		t.Errorf("foco=documentos sem sessão = %d, quero 401", st)
	}
}

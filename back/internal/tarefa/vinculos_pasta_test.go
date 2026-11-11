package tarefa

import (
	"net/http"
	"testing"
)

// Spec 050 (A2): sem clienteId, a tarefa do contato nasce na pasta do cliente dele e aparece no filtro da aba Agenda.
func TestCriar_ClienteDoContato(t *testing.T) {
	m := novaMesa(t)
	contato := m.inserir(t, `INSERT INTO contatos (tenant_id, canal, id_externo) VALUES ($1, 'whatsapp', '5511988880000') RETURNING id`, m.tenant["a"])
	m.inserir(t, `INSERT INTO clientes_contatos (tenant_id, cliente_id, contato_id) VALUES ($1, $2, $3) RETURNING cliente_id`,
		m.tenant["a"], m.pcli["a"], contato)
	id := m.nova(t, "a", `{"descricao":"Enviar o laudo","contatoId":"`+contato.String()+`"}`)
	st, d := m.pedir(t, "a", http.MethodGet, "/v1/tarefas/"+id, "")
	if st != http.StatusOK || d["clienteId"] != m.pcli["a"].String() || d["contatoId"] != contato.String() {
		t.Fatalf("tarefa do contato = %d %v, quero o cliente %s", st, d, m.pcli["a"])
	}
	if _, l := m.pedir(t, "a", http.MethodGet, "/v1/tarefas?clienteId="+m.pcli["a"].String(), ""); l["total"] != float64(1) {
		t.Errorf("filtro da pasta = %v, quero 1", l)
	}
	if _, l := m.pedir(t, "b", http.MethodGet, "/v1/tarefas?clienteId="+m.pcli["a"].String(), ""); l["total"] != float64(0) {
		t.Errorf("B filtrando a pasta do A = %v, quero 0", l)
	}
}

// Spec 033, item 20: a orientação nasce ligada à testemunha e à audiência dela; testemunha de outro escritório é 404.
func TestCriar_OrientacaoDaTestemunha(t *testing.T) {
	m := novaMesa(t)
	testemunha := map[string]string{}
	audiencia := map[string]string{}
	for _, k := range []string{"a", "b"} {
		aud := m.inserir(t, `INSERT INTO audiencias (tenant_id, cliente_id, tipo, data_hora, criado_por) VALUES ($1, $2, 'una', now() + interval '3 days', $3) RETURNING id`,
			m.tenant[k], m.pcli[k], m.usuario[k])
		audiencia[k] = aud.String()
		testemunha[k] = m.inserir(t, `INSERT INTO testemunhas_audiencia (tenant_id, audiencia_id, nome, criado_por) VALUES ($1, $2, 'João', $3) RETURNING id`,
			m.tenant[k], aud, m.usuario[k]).String()
	}
	id := m.nova(t, "a", `{"descricao":"Orientar o João","tipo":"reuniao","testemunhaId":"`+testemunha["a"]+`"}`)
	if _, d := m.pedir(t, "a", http.MethodGet, "/v1/tarefas/"+id, ""); d["testemunhaId"] != testemunha["a"] || d["audienciaId"] != audiencia["a"] {
		t.Errorf("orientação = %v, quero testemunha %s e audiência %s", d, testemunha["a"], audiencia["a"])
	}
	st, d := m.pedir(t, "a", http.MethodPost, "/v1/tarefas", `{"descricao":"x","testemunhaId":"`+testemunha["b"]+`"}`)
	if st != http.StatusNotFound || d["title"] != tituloTestemunha {
		t.Errorf("testemunha do B = %d %v, quero 404 %q", st, d, tituloTestemunha)
	}
	if st, _ := m.pedir(t, "a", http.MethodPost, "/v1/tarefas", `{"descricao":"x","testemunhaId":"nao-e-uuid"}`); st != http.StatusBadRequest {
		t.Errorf("testemunhaId inválido = %d, quero 400", st)
	}
	if st, _ := m.pedir(t, "", http.MethodPost, "/v1/tarefas", `{"descricao":"x"}`); st != http.StatusUnauthorized {
		t.Errorf("sem sessão = %d, quero 401", st)
	}
}

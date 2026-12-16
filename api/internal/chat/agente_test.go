package chat

import (
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

// Spec 057-A: a conversa da pessoa com o agente da equipe, a pergunta publicada e a resposta do agente.

const perguntaAoAgente = "chat.pergunta_ao_agente.v1"

func (m mesa) tenantDe(t *testing.T, quem string) pgtype.UUID {
	t.Helper()
	return m.inserir(t, `SELECT tenant_id FROM usuarios WHERE id = $1`, m.usuario[quem])
}

// abrirAgente abre pela rota a conversa de quem com o agente e devolve o status e o id.
func (m mesa) abrirAgente(t *testing.T, quem string) (int, string) {
	t.Helper()
	st, d := m.pedir(t, quem, http.MethodPost, "/v1/chat/agente", "")
	id, _ := d["id"].(string)
	return st, id
}

func TestChatAgente_401(t *testing.T) {
	m := novaMesa(t)
	if st, _ := m.pedir(t, "", http.MethodPost, "/v1/chat/agente", ""); st != http.StatusUnauthorized {
		t.Errorf("sem sessão = %d, quero 401", st)
	}
}

// Uma por pessoa: 201 na primeira, 200 com a mesma depois; só ela participa; outra pessoa e o tenant B têm a sua.
func TestChatAgente_Abrir(t *testing.T) {
	m := novaMesa(t)
	st, d := m.pedir(t, "ana", http.MethodPost, "/v1/chat/agente", "")
	if st != http.StatusCreated || d["tipo"] != tipoAgente || d["nome"] != nomeAgente {
		t.Fatalf("abrir = %d %v", st, d)
	}
	id := d["id"].(string)
	if st, deNovo := m.abrirAgente(t, "ana"); st != http.StatusOK || deNovo != id {
		t.Errorf("abrir de novo = %d %s, quero 200 com %s", st, deNovo, id)
	}
	var participantes int
	if err := m.pool.QueryRow(t.Context(), `SELECT count(*) FROM chat_participantes WHERE conversa_id = $1`, id).Scan(&participantes); err != nil || participantes != 1 {
		t.Errorf("participantes = %d (%v), quero 1", participantes, err)
	}
	for _, quem := range []string{"bia", "beto"} {
		if st, outra := m.abrirAgente(t, quem); st != http.StatusCreated || outra == id {
			t.Errorf("%s abre = %d %s, quero 201 com outra conversa", quem, st, outra)
		}
		if st, _ := m.pedir(t, quem, http.MethodGet, "/v1/chat/conversas/"+id+"/mensagens", ""); st != http.StatusNotFound {
			t.Errorf("%s lendo a conversa da ana = %d, quero 404", quem, st)
		}
	}
	if c := m.conversas(t, "ana", "")[id]; c == nil || c["nome"] != nomeAgente {
		t.Errorf("lista da ana = %v", c)
	}
}

// A pergunta sai na mesma transação, uma vez por idCliente e só na conversa do agente, com os ids.
func TestChatAgente_EnviarPublica(t *testing.T) {
	m := novaMesa(t)
	_, conversa := m.abrirAgente(t, "ana")
	tenant := m.tenantDe(t, "ana")
	st, msg := m.enviar(t, "ana", conversa, "quanto recebemos hoje?", "0193a5c0-0000-7000-8000-0000000057a1")
	if st != http.StatusCreated {
		t.Fatalf("enviar = %d %v", st, msg)
	}
	if st, _ := m.enviar(t, "ana", conversa, "quanto recebemos hoje?", "0193a5c0-0000-7000-8000-0000000057a1"); st != http.StatusOK {
		t.Errorf("repetir = %d, quero 200", st)
	}
	if n := testebanco.Eventos(t, m.pool, tenant, perguntaAoAgente); n != 1 {
		t.Errorf("eventos = %d, quero 1", n)
	}
	var conv, mens, usuario string
	err := m.pool.QueryRow(t.Context(), `SELECT dados->>'conversaId', dados->>'mensagemId', dados->>'usuarioId' FROM eventos
		WHERE tenant_id = $1 AND nome = $2`, tenant, perguntaAoAgente).Scan(&conv, &mens, &usuario)
	if err != nil || conv != conversa || mens != msg["id"] || usuario != m.usuario["ana"].String() {
		t.Errorf("dados = %s %s %s (%v)", conv, mens, usuario, err)
	}
	g := m.grupo(t, "ana", "bia")
	if st, _ := m.enviar(t, "ana", g, "e no grupo?", "0193a5c0-0000-7000-8000-0000000057a2"); st != http.StatusCreated {
		t.Fatalf("enviar no grupo = %d", st)
	}
	if n := testebanco.Eventos(t, m.pool, tenant, perguntaAoAgente); n != 1 {
		t.Errorf("eventos depois do grupo = %d, quero 1", n)
	}
}

// Na conversa do agente só entra texto da pessoa: participante, sair, arquivar, menção, anexo e capa dão 422.
func TestChatAgente_Recusas(t *testing.T) {
	m := novaMesa(t)
	_, conversa := m.abrirAgente(t, "ana")
	base := "/v1/chat/conversas/" + conversa
	for _, r := range [][3]string{
		{http.MethodPost, base + "/participantes", `{"usuarioIds":["` + m.usuario["bia"].String() + `"]}`},
		{http.MethodDelete, base + "/participantes/eu", ""},
		{http.MethodPost, base + "/arquivar", ""},
	} {
		if st, d := m.pedir(t, "ana", r[0], r[1], r[2]); st != http.StatusUnprocessableEntity {
			t.Errorf("%s %s = %d %v, quero 422", r[0], r[1], st, d)
		}
	}
	for i, texto := range []string{"@todos olá", "sou a @ana"} {
		id := []string{"0193a5c0-0000-7000-8000-0000000057b1", "0193a5c0-0000-7000-8000-0000000057b2"}[i]
		if st, _ := m.enviar(t, "ana", conversa, texto, id); st != http.StatusUnprocessableEntity {
			t.Errorf("menção %q = %d, quero 422", texto, st)
		}
	}
	campos := map[string]string{"idCliente": "0193a5c0-0000-7000-8000-0000000057b3"}
	if st, _ := m.enviarAnexo(t, "ana", conversa, "a.pdf", pdfDeTeste, campos); st != http.StatusUnprocessableEntity {
		t.Errorf("anexo = %d, quero 422", st)
	}
	if st, _ := m.enviarCapa(t, "ana", conversa, pngDeTeste); st != http.StatusUnprocessableEntity {
		t.Errorf("capa = %d, quero 422", st)
	}
	if n := testebanco.Eventos(t, m.pool, m.tenantDe(t, "ana"), perguntaAoAgente); n != 0 {
		t.Errorf("eventos = %d, quero 0", n)
	}
}

// A resposta do agente chega com doAgente e propostaId, sem autor, conta como não lida e entra no histórico.
func TestChatAgente_Responder(t *testing.T) {
	m := novaMesa(t)
	_, id := m.abrirAgente(t, "ana")
	tenant, conversa := m.tenantDe(t, "ana"), uuidDe(t, id)
	proposta := uuidDe(t, "0193a5c0-0000-7000-8000-0000000057c1")
	m.enviar(t, "ana", id, "crie uma tarefa", "0193a5c0-0000-7000-8000-0000000057c2")
	r := m.responder(t, tenant, conversa, "Faltou o prazo.", proposta)
	if !r.DoAgente || r.AutorID != "" || r.PropostaID != proposta.String() || r.AutorNome != nomeAgente {
		t.Errorf("resposta = %+v", r)
	}
	if c := m.conversas(t, "ana", "")[id]; c["naoLidas"] != float64(1) {
		t.Errorf("não lidas = %v, quero 1", c["naoLidas"])
	}
	_, pagina := m.pedir(t, "ana", http.MethodGet, "/v1/chat/conversas/"+id+"/mensagens", "")
	itens, _ := pagina["itens"].([]any)
	if len(itens) != 2 {
		t.Fatalf("mensagens = %v", pagina)
	}
	ultima := itens[1].(map[string]any)
	if ultima["doAgente"] != true || ultima["propostaId"] != proposta.String() || ultima["autorId"] != nil {
		t.Errorf("mensagem do agente = %v", ultima)
	}
	if itens[0].(map[string]any)["doAgente"] != false {
		t.Errorf("mensagem da pessoa = %v", itens[0])
	}
}

// Historico termina na mensagem pedida, em ordem de envio, com até n falas.
func TestChatAgente_Historico(t *testing.T) {
	m := novaMesa(t)
	_, id := m.abrirAgente(t, "ana")
	tenant, conversa := m.tenantDe(t, "ana"), uuidDe(t, id)
	_, p1 := m.enviar(t, "ana", id, "um", "0193a5c0-0000-7000-8000-0000000057d1")
	_, p2 := m.enviar(t, "ana", id, "dois", "0193a5c0-0000-7000-8000-0000000057d2")
	m.responder(t, tenant, conversa, "três", pgtype.UUID{})
	_, p4 := m.enviar(t, "ana", id, "quatro", "0193a5c0-0000-7000-8000-0000000057d4")
	casos := []struct {
		ate  map[string]any
		n    int
		quer []Fala
	}{
		{p4, 10, []Fala{{false, "um"}, {false, "dois"}, {true, "três"}, {false, "quatro"}}},
		{p4, 2, []Fala{{true, "três"}, {false, "quatro"}}},
		{p2, 10, []Fala{{false, "um"}, {false, "dois"}}},
		{p1, 1, []Fala{{false, "um"}}},
	}
	for _, c := range casos {
		falas, err := Historico(t.Context(), m.pool, tenant, conversa, uuidDe(t, c.ate["id"].(string)), c.n)
		if err != nil || len(falas) != len(c.quer) {
			t.Fatalf("histórico até %v = %v (%v), quero %v", c.ate["texto"], falas, err, c.quer)
		}
		for i := range falas {
			if falas[i] != c.quer[i] {
				t.Errorf("histórico até %v = %v, quero %v", c.ate["texto"], falas, c.quer)
			}
		}
	}
}

// Historico e ResponderComoAgente só na conversa do agente do tenant: grupo, tenant B ou mensagem de fora dão 404.
func TestChatAgente_SoNaConversaDoAgente(t *testing.T) {
	m := novaMesa(t)
	_, id := m.abrirAgente(t, "ana")
	_, msg := m.enviar(t, "ana", id, "oi", "0193a5c0-0000-7000-8000-0000000057e1")
	g := m.grupo(t, "ana", "bia")
	_, noGrupo := m.enviar(t, "ana", g, "oi", "0193a5c0-0000-7000-8000-0000000057e2")
	tenantA, tenantB := m.tenantDe(t, "ana"), m.tenantDe(t, "beto")
	casos := []struct {
		nome                    string
		tenant, conversa, ateID pgtype.UUID
	}{
		{"grupo", tenantA, uuidDe(t, g), uuidDe(t, noGrupo["id"].(string))},
		{"tenant B", tenantB, uuidDe(t, id), uuidDe(t, msg["id"].(string))},
		{"mensagem de outra conversa", tenantA, uuidDe(t, id), uuidDe(t, noGrupo["id"].(string))},
	}
	for _, c := range casos {
		if _, err := Historico(t.Context(), m.pool, c.tenant, c.conversa, c.ateID, 10); !errors.Is(err, ErrNaoEncontrada) {
			t.Errorf("histórico no %s = %v, quero ErrNaoEncontrada", c.nome, err)
		}
	}
	for _, c := range casos[:2] {
		tx, err := m.pool.Begin(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		if _, err := ResponderComoAgente(t.Context(), tx, c.tenant, c.conversa, "oi", pgtype.UUID{}); !errors.Is(err, ErrNaoEncontrada) {
			t.Errorf("responder no %s = %v, quero ErrNaoEncontrada", c.nome, err)
		}
		_ = tx.Rollback(t.Context())
	}
}

// responder grava a resposta do agente numa transação própria, como o orquestrador faz.
func (m mesa) responder(t *testing.T, tenant, conversa pgtype.UUID, texto string, proposta pgtype.UUID) Mensagem {
	t.Helper()
	tx, err := m.pool.Begin(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	r, err := ResponderComoAgente(t.Context(), tx, tenant, conversa, texto, proposta)
	if err != nil {
		_ = tx.Rollback(t.Context())
		t.Fatalf("responder como agente: %v", err)
	}
	if err := tx.Commit(t.Context()); err != nil {
		t.Fatal(err)
	}
	return r
}

// Na conversa do agente, pergunta e resposta vão até 100000 caracteres (CHECK da 0201); acima disso ou vazia é erro de regra.
func TestChatAgente_RespostaLonga(t *testing.T) {
	m := novaMesa(t)
	_, id := m.abrirAgente(t, "ana")
	tenant, conversa := m.tenantDe(t, "ana"), uuidDe(t, id)
	if r := m.responder(t, tenant, conversa, strings.Repeat("é", 100000), pgtype.UUID{}); len([]rune(r.Texto)) != 100000 {
		t.Errorf("resposta longa gravou %d caracteres, quero 100000", len([]rune(r.Texto)))
	}
	if st, _ := m.enviar(t, "ana", id, strings.Repeat("a", 100000), "0193a5c0-0000-7000-8000-0000000057f1"); st != http.StatusCreated {
		t.Errorf("pergunta de 100000 ao agente = %d, quero 201", st)
	}
	if st, _ := m.enviar(t, "ana", id, strings.Repeat("a", 100001), "0193a5c0-0000-7000-8000-0000000057f2"); st != http.StatusUnprocessableEntity {
		t.Errorf("pergunta de 100001 ao agente = %d, quero 422", st)
	}
	for _, texto := range []string{"  ", strings.Repeat("a", 100001)} {
		tx, err := m.pool.Begin(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		var regra *ErrRegra
		if _, err := ResponderComoAgente(t.Context(), tx, tenant, conversa, texto, pgtype.UUID{}); !errors.As(err, &regra) {
			t.Errorf("resposta de %d caracteres = %v, quero ErrRegra", len(texto), err)
		}
		_ = tx.Rollback(t.Context())
	}
}

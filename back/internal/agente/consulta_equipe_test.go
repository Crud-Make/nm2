package agente

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"

	"github.com/Crud-Make/nm2/back/internal/plataforma/servidor"
)

// Spec 021, cenários 5, 6 e 12, pela rota: a equipe vê as consultas da conversa e responde.

func ambienteDaEquipe(t *testing.T) ambiente {
	t.Helper()
	a := novoAmbiente(t)
	fila, err := river.NewClient(riverpgxv5.New(a.pool), &river.Config{})
	if err != nil {
		t.Fatal(err)
	}
	a.h = servidor.New(nil, "dev", a.m.RotasConsultaEquipe(a.sessoes, fila)...)
	return a
}

// consultaAberta grava uma consulta esperando a equipe, com o evento de abertura e o aviso, como o agente abriria.
func consultaAberta(t *testing.T, pool *pgxpool.Pool, tenant, conv pgtype.UUID) pgtype.UUID {
	t.Helper()
	var id pgtype.UUID
	err := pool.QueryRow(t.Context(), `WITH c AS (INSERT INTO consultas (tenant_id, conversa_id, tipo, titulo, situacao, falta, origem)
		VALUES ($1, $2, 'agendamento', 'Remarcar a reunião', 'O cliente pediu sexta', 'Podemos remarcar para sexta?', 'agente')
		RETURNING tenant_id, id),
		e AS (INSERT INTO eventos_consulta (tenant_id, consulta_id, tipo, quem) SELECT tenant_id, id, 'aberta', 'agente' FROM c)
		INSERT INTO avisos (tenant_id, tipo, gravidade, titulo, corpo, ref_tipo, ref_id)
		SELECT tenant_id, 'consulta_equipe', 'atencao', 'O atendimento automático pediu ajuda', '', 'conversa', $2 FROM c
		RETURNING (SELECT id FROM c)`, tenant, conv).Scan(&id)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

// jobsDaResposta conta os turnos da resposta enfileirados para a conversa.
func jobsDaResposta(t *testing.T, pool *pgxpool.Pool, conv pgtype.UUID) int {
	t.Helper()
	var n int
	err := pool.QueryRow(t.Context(), `SELECT count(*) FROM river_job WHERE kind = 'agente.consulta_respondida'
		AND args->>'conversa_id' = $1`, conv.String()).Scan(&n)
	if err != nil {
		t.Fatal(err)
	}
	return n
}

// Cenários 5 e 6: resolvi fecha, grava quem respondeu, enfileira o turno e resolve o aviso; a segunda resposta dá 409.
func TestEquipeHTTP_ResolviEnfileiraOTurno(t *testing.T) {
	a := ambienteDaEquipe(t)
	conv := conversaDoRetorno(t, a.pool, a.tenantA)
	id := consultaAberta(t, a.pool, a.tenantA, conv)
	rota := "/v1/consultas/" + id.String() + "/responder"
	resp := a.chamar(t, http.MethodPost, rota, "atend-a", `{"acao":"resolvi","texto":"Pode remarcar para sexta às 10h"}`)
	if resp.Code != http.StatusOK {
		t.Fatalf("responder = %d %s", resp.Code, resp.Body)
	}
	c := lerConsulta(t, resp.Body.Bytes())
	ultimo := c.Eventos[len(c.Eventos)-1]
	if c.Status != ConsultaResolvida || c.FechadaEm == nil || ultimo.Tipo != EventoRespondida || ultimo.Acao != AcaoResolvi ||
		ultimo.UsuarioNome != "Atendente A" || ultimo.Quem != QuemEquipe {
		t.Errorf("consulta = %+v, último evento %+v", c, ultimo)
	}
	if n := jobsDaResposta(t, a.pool, conv); n != 1 {
		t.Errorf("turnos da resposta = %d, quero 1", n)
	}
	var abertos int
	if err := a.pool.QueryRow(t.Context(), `SELECT count(*) FROM avisos WHERE tenant_id = $1 AND tipo = 'consulta_equipe'
		AND ref_id = $2 AND status = 'aberto'`, a.tenantA, conv).Scan(&abertos); err != nil || abertos != 0 {
		t.Errorf("avisos abertos = %d (%v), quero 0", abertos, err)
	}
	resp = a.chamar(t, http.MethodPost, rota, "admin-a", `{"acao":"preciso_do_cliente","texto":"Qual horário?"}`)
	if resp.Code != http.StatusConflict || jobsDaResposta(t, a.pool, conv) != 1 {
		t.Errorf("segunda resposta = %d, quero 409 sem outro turno", resp.Code)
	}
}

// Cenário 5: preciso do cliente deixa a consulta aberta esperando o cliente e também chama o agente.
func TestEquipeHTTP_PrecisoDoClienteEsperaOCliente(t *testing.T) {
	a := ambienteDaEquipe(t)
	conv := conversaDoRetorno(t, a.pool, a.tenantA)
	id := consultaAberta(t, a.pool, a.tenantA, conv)
	resp := a.chamar(t, http.MethodPost, "/v1/consultas/"+id.String()+"/responder", "atend-a",
		`{"acao":"preciso_do_cliente","texto":"Pergunte se pode de manhã"}`)
	if c := lerConsulta(t, resp.Body.Bytes()); resp.Code != http.StatusOK || c.Status != ConsultaAguardandoCliente || c.FechadaEm != nil {
		t.Fatalf("responder = %d %s", resp.Code, resp.Body)
	}
	if n := jobsDaResposta(t, a.pool, conv); n != 1 {
		t.Errorf("turnos da resposta = %d, quero 1", n)
	}
}

// Cenário 5: assumir passa a conversa a quem respondeu e fecha a consulta, sem turno do agente.
func TestEquipeHTTP_AssumirPassaAConversa(t *testing.T) {
	a := ambienteDaEquipe(t)
	conv := conversaDoRetorno(t, a.pool, a.tenantA)
	id := consultaAberta(t, a.pool, a.tenantA, conv)
	resp := a.chamar(t, http.MethodPost, "/v1/consultas/"+id.String()+"/responder", "atend-a", `{"acao":"assumir","texto":"Eu falo com ele"}`)
	if c := lerConsulta(t, resp.Body.Bytes()); resp.Code != http.StatusOK || c.Status != ConsultaAssumida {
		t.Fatalf("assumir = %d %s", resp.Code, resp.Body)
	}
	var atendimento, por string
	err := a.pool.QueryRow(t.Context(), `SELECT c.atendimento, u.nome FROM conversas c JOIN usuarios u ON u.id = c.assumida_por
		WHERE c.id = $1`, conv).Scan(&atendimento, &por)
	if err != nil || atendimento != "humano" || por != "Atendente A" {
		t.Errorf("conversa = %s por %s (%v), quero humano com a Atendente A", atendimento, por, err)
	}
	if n := jobsDaResposta(t, a.pool, conv); n != 0 {
		t.Errorf("turnos da resposta = %d, quero 0", n)
	}
}

// Cenário 5: nenhuma resposta pré-selecionada nem vazia.
func TestEquipeHTTP_RespostaInvalida(t *testing.T) {
	a := ambienteDaEquipe(t)
	conv := conversaDoRetorno(t, a.pool, a.tenantA)
	rota := "/v1/consultas/" + consultaAberta(t, a.pool, a.tenantA, conv).String() + "/responder"
	for _, corpo := range []string{`{"acao":"","texto":"x"}`, `{"acao":"resolvi","texto":"   "}`, `{"texto":"x"}`, `{"acao":"resolvi","texto":"x","y":1}`} {
		if resp := a.chamar(t, http.MethodPost, rota, "atend-a", corpo); resp.Code != http.StatusBadRequest {
			t.Errorf("%s = %d, quero 400", corpo, resp.Code)
		}
	}
}

// Cenário 12 e Security Gate: a aberta vem primeiro; sem sessão 401; o escritório B não vê nem responde a do A.
func TestEquipeHTTP_ListarSessaoETenant(t *testing.T) {
	a := ambienteDaEquipe(t)
	conv := conversaDoRetorno(t, a.pool, a.tenantA)
	fechada := consultaAberta(t, a.pool, a.tenantA, conv)
	if resp := a.chamar(t, http.MethodPost, "/v1/consultas/"+fechada.String()+"/responder", "atend-a", `{"acao":"resolvi","texto":"Sim"}`); resp.Code != http.StatusOK {
		t.Fatalf("responder = %d", resp.Code)
	}
	aberta := consultaAberta(t, a.pool, a.tenantA, conv)
	lista := "/v1/conversas/" + conv.String() + "/consultas"
	resp := a.chamar(t, http.MethodGet, lista, "atend-a", "")
	var corpo struct{ Itens []ConsultaJSON }
	if err := json.Unmarshal(resp.Body.Bytes(), &corpo); err != nil || resp.Code != http.StatusOK {
		t.Fatalf("listar = %d %s", resp.Code, resp.Body)
	}
	if len(corpo.Itens) != 2 || corpo.Itens[0].ID != aberta.String() || corpo.Itens[1].ID != fechada.String() ||
		len(corpo.Itens[1].Eventos) != 2 || corpo.Itens[1].Eventos[1].UsuarioNome != "Atendente A" {
		t.Errorf("lista = %+v", corpo.Itens)
	}
	responder := "/v1/consultas/" + aberta.String() + "/responder"
	if resp := a.chamar(t, http.MethodGet, lista, "", ""); resp.Code != http.StatusUnauthorized {
		t.Errorf("listar sem sessão = %d, quero 401", resp.Code)
	}
	if resp := a.chamar(t, http.MethodPost, responder, "", `{"acao":"resolvi","texto":"x"}`); resp.Code != http.StatusUnauthorized {
		t.Errorf("responder sem sessão = %d, quero 401", resp.Code)
	}
	if resp := a.chamar(t, http.MethodGet, lista, "admin-b", ""); resp.Code != http.StatusNotFound {
		t.Errorf("listar pelo B = %d, quero 404", resp.Code)
	}
	if resp := a.chamar(t, http.MethodPost, responder, "admin-b", `{"acao":"resolvi","texto":"x"}`); resp.Code != http.StatusNotFound {
		t.Errorf("responder pelo B = %d, quero 404", resp.Code)
	}
	if resp := a.chamar(t, http.MethodPost, responder, "admin-a", `{"acao":"resolvi","texto":"x"}`); resp.Code != http.StatusOK {
		t.Errorf("a consulta do A mudou com o B: responder = %d", resp.Code)
	}
}

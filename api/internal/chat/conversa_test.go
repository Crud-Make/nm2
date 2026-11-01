package chat

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"
)

// Item 6: abrir a direta de novo, pelo outro lado ou ao mesmo tempo dá sempre a mesma conversa.
func TestChat_DiretaUnica(t *testing.T) {
	m := novaMesa(t)
	corpo := func(quem string) string { return `{"usuarioId":"` + m.usuario[quem].String() + `"}` }
	st, d := m.pedir(t, "ana", http.MethodPost, "/v1/chat/diretas", corpo("bia"))
	if st != http.StatusCreated || d["tipo"] != "direta" || d["nome"] != "Bia Souza" || d["admin"] != true {
		t.Fatalf("abrir direta = %d %v", st, d)
	}
	id := d["id"]
	if st, d := m.pedir(t, "bia", http.MethodPost, "/v1/chat/diretas", corpo("ana")); st != http.StatusOK || d["id"] != id || d["nome"] != "Ana Paula" {
		t.Errorf("pelo outro lado = %d %v, quero 200 com a mesma", st, d)
	}
	if st, _ := m.pedir(t, "ana", http.MethodPost, "/v1/chat/diretas", corpo("ana")); st != http.StatusUnprocessableEntity {
		t.Errorf("direta comigo mesma = %d, quero 422", st)
	}
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() { m.pedir(t, "caio", http.MethodPost, "/v1/chat/diretas", corpo("ana")) })
	}
	wg.Wait()
	var n int
	if err := m.pool.QueryRow(t.Context(), `SELECT count(*) FROM chat_conversas WHERE tipo = 'direta' AND criado_por IN ($1, $2)`,
		m.usuario["caio"], m.usuario["ana"]).Scan(&n); err != nil || n != 2 {
		t.Errorf("diretas = %d (%v), quero 2 (ana-bia e caio-ana)", n, err)
	}
}

// Itens 7 e 8: regras do grupo e do canal; 22: grupo encerrado sai da lista.
func TestChat_GrupoECanal(t *testing.T) {
	m := novaMesa(t)
	bia := `"` + m.usuario["bia"].String() + `"`
	ruins := map[string]int{
		`{"tipo":"grupo","nome":"  ","participantes":[` + bia + `]}`:                                   422,
		`{"tipo":"grupo","nome":"Sem gente"}`:                                                          422,
		`{"tipo":"grupo","nome":"X","participantes":[` + bia + `],"prioridade":"altissima"}`:           422,
		`{"tipo":"grupo","nome":"X","participantes":[` + bia + `],"encerraEm":"2001-01-01T00:00:00Z"}`: 422,
		`{"tipo":"canal","nome":"X","encerraEm":"2999-01-01T00:00:00Z"}`:                               422,
		`{"tipo":"direta","nome":"X"}`:                                                                 422,
		`{"tipo":"grupo","nome":"X","participantes":["` + m.usuario["beto"].String() + `"]}`:           404,
		`{"tipo":"grupo","nome":"X","participantes":["nao-uuid"]}`:                                     400,
		`{"tipo":"canal","nome":"X","extra":1}`:                                                        400,
	}
	for corpo, quero := range ruins {
		if st, d := m.pedir(t, "ana", http.MethodPost, "/v1/chat/conversas", corpo); st != quero {
			t.Errorf("%s = %d %v, quero %d", corpo, st, d, quero)
		}
	}
	st, canal := m.pedir(t, "ana", http.MethodPost, "/v1/chat/conversas", `{"tipo":"canal","nome":"Avisos"}`)
	if st != http.StatusCreated || canal["publico"] != true || canal["prioridade"] != "normal" || canal["admin"] != true {
		t.Fatalf("canal = %d %v", st, canal)
	}
	g := m.grupo(t, "ana", "bia")
	if c := m.conversas(t, "bia", "")[g]; c == nil || c["admin"] != false || c["nome"] != "Prazos" {
		t.Errorf("bia no grupo = %v, quero participante sem admin", c)
	}
	if _, err := m.pool.Exec(t.Context(), `UPDATE chat_conversas SET encerra_em = now() - interval '1 second' WHERE id = $1`, g); err != nil {
		t.Fatal(err)
	}
	lista := m.conversas(t, "ana", "")
	if _, ok := lista[g]; ok || lista[canal["id"].(string)] == nil {
		t.Errorf("grupo encerrado continua na lista ou canal sumiu: %v", lista)
	}
	if c := m.conversas(t, "ana", "?filtro=grupos"); len(c) != 0 {
		t.Errorf("filtro grupos = %v, quero vazio", c)
	}
	if c := m.conversas(t, "ana", "?busca=avi"); len(c) != 1 {
		t.Errorf("busca avi = %v, quero o canal", c)
	}
}

// Itens 3, 4, 11 e 13 e a repetição: menções, não lidas no banco, lida ao abrir e ao enviar, idCliente.
func TestChat_Mensagens(t *testing.T) {
	m := novaMesa(t)
	g := m.grupo(t, "ana", "bia")
	st, d := m.enviar(t, "ana", g, "@bia olha o prazo; @caio não está aqui", "0193a5c0-0000-7000-8000-000000000101")
	if st != http.StatusCreated || d["autorNome"] != "Ana Paula" || fmt.Sprint(d["mencionados"]) != "["+m.usuario["bia"].String()+"]" {
		t.Fatalf("enviar = %d %v", st, d)
	}
	primeira := d["id"].(string)
	if st, d := m.enviar(t, "ana", g, "@bia olha o prazo; @caio não está aqui", "0193a5c0-0000-7000-8000-000000000101"); st != http.StatusOK || d["id"] != primeira {
		t.Errorf("repetir idCliente = %d %v, quero 200 com a mesma", st, d)
	}
	if c := m.conversas(t, "bia", "?filtro=nao_lidas")[g]; c == nil || c["naoLidas"] != float64(1) {
		t.Errorf("não lidas de bia = %v, quero 1", c)
	}
	if c := m.conversas(t, "ana", "")[g]; c["naoLidas"] != float64(0) || c["ultimaMensagem"] == nil {
		t.Errorf("a própria mensagem não conta = %v", c)
	}
	if _, d := m.pedir(t, "bia", http.MethodGet, "/v1/chat/nao-lidas", ""); d["total"] != float64(1) {
		t.Errorf("total de bia = %v, quero 1", d)
	}
	conferirResposta(t, m, g, primeira)
	if st, _ := m.pedir(t, "ana", http.MethodPost, "/v1/chat/conversas/"+g+"/lida", ""); st != http.StatusNoContent {
		t.Errorf("lida = %d", st)
	}
	if c := m.conversas(t, "ana", "")[g]; c["naoLidas"] != float64(0) {
		t.Errorf("depois de lida = %v", c)
	}
	conferirRecusas(t, m, g, primeira)
}

// conferirResposta: responder cita texto e autor (item 13) e enviar marca lida para quem envia (item 4).
func conferirResposta(t *testing.T, m mesa, g, primeira string) {
	t.Helper()
	resposta, _ := json.Marshal(map[string]string{"texto": "vi", "idCliente": "0193a5c0-0000-7000-8000-000000000102", "respostaAId": primeira})
	st, d := m.pedir(t, "bia", http.MethodPost, "/v1/chat/conversas/"+g+"/mensagens", string(resposta))
	if cit, _ := d["respostaA"].(map[string]any); st != http.StatusCreated || cit["texto"] != "@bia olha o prazo; @caio não está aqui" {
		t.Fatalf("responder = %d %v", st, d)
	}
	if _, d := m.pedir(t, "bia", http.MethodGet, "/v1/chat/nao-lidas", ""); d["total"] != float64(0) {
		t.Errorf("enviar não marcou lida para bia: %v", d)
	}
}

func conferirRecusas(t *testing.T, m mesa, g, primeira string) {
	t.Helper()
	outro := m.grupo(t, "ana", "bia")
	resposta, _ := json.Marshal(map[string]string{"texto": "x", "idCliente": "0193a5c0-0000-7000-8000-000000000103", "respostaAId": primeira})
	if st, _ := m.pedir(t, "ana", http.MethodPost, "/v1/chat/conversas/"+outro+"/mensagens", string(resposta)); st != http.StatusUnprocessableEntity {
		t.Errorf("responder mensagem de outra conversa = %d, quero 422", st)
	}
	if st, _ := m.enviar(t, "ana", outro, "x", "0193a5c0-0000-7000-8000-000000000101"); st != http.StatusUnprocessableEntity {
		t.Errorf("idCliente de outra conversa = %d, quero 422", st)
	}
	for texto, quero := range map[string]int{"   ": 422, strings.Repeat("a", 4001): 422, strings.Repeat("é", 4000): 201} {
		if st, _ := m.enviar(t, "ana", g, texto, fmt.Sprintf("0193a5c0-0000-7000-8000-%012d", len(texto))); st != quero {
			t.Errorf("texto de %d runas = %d, quero %d", len([]rune(texto)), st, quero)
		}
	}
	if st, _ := m.enviar(t, "ana", g, "oi", "nao-uuid"); st != http.StatusBadRequest {
		t.Errorf("idCliente inválido = %d, quero 400", st)
	}
}

// Item 5: as 50 mais recentes em ordem de envio e o cursor para as anteriores.
func TestChat_Paginas(t *testing.T) {
	m := novaMesa(t)
	g := m.grupo(t, "ana", "bia")
	_, err := m.pool.Exec(t.Context(), `INSERT INTO chat_mensagens (tenant_id, conversa_id, autor_id, texto, criada_em)
		SELECT c.tenant_id, c.id, $2, 'm' || i, now() - make_interval(secs => 100 - i)
		FROM chat_conversas c, generate_series(1, 55) i WHERE c.id = $1`, g, m.usuario["bia"])
	if err != nil {
		t.Fatal(err)
	}
	st, d := m.pedir(t, "ana", http.MethodGet, "/v1/chat/conversas/"+g+"/mensagens", "")
	itens, _ := d["itens"].([]any)
	if st != http.StatusOK || len(itens) != 50 || itens[0].(map[string]any)["texto"] != "m6" || itens[49].(map[string]any)["texto"] != "m55" {
		t.Fatalf("primeira página = %d, %d itens", st, len(itens))
	}
	_, d = m.pedir(t, "ana", http.MethodGet, "/v1/chat/conversas/"+g+"/mensagens?antes="+d["anteriores"].(string), "")
	itens, _ = d["itens"].([]any)
	if len(itens) != 5 || itens[0].(map[string]any)["texto"] != "m1" || d["anteriores"] != nil {
		t.Errorf("segunda página = %v", d)
	}
}

// Item 23 e decisão 016: o aviso sai na transação com só tenant, conversa e tipo; nunca o texto.
func TestChat_AvisoSemTexto(t *testing.T) {
	m := novaMesa(t)
	conn, err := m.pool.Acquire(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Release()
	if _, err := conn.Exec(t.Context(), "LISTEN conversas"); err != nil {
		t.Fatal(err)
	}
	g := m.grupo(t, "ana", "bia")
	m.enviar(t, "ana", g, "texto sigiloso", "0193a5c0-0000-7000-8000-000000000201")
	tipos := map[string]bool{}
	for range 2 {
		ctx, cancelar := context.WithTimeout(t.Context(), 5*time.Second)
		n, err := conn.Conn().WaitForNotification(ctx)
		cancelar()
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(n.Payload, "sigiloso") || strings.Contains(n.Payload, "Ana") || !strings.Contains(n.Payload, g) {
			t.Errorf("aviso = %s", n.Payload)
		}
		var a struct{ Tipo string }
		_ = json.Unmarshal([]byte(n.Payload), &a)
		tipos[a.Tipo] = true
	}
	if !tipos["chat.conversa"] || !tipos["chat.mensagem"] {
		t.Errorf("tipos = %v", tipos)
	}
}

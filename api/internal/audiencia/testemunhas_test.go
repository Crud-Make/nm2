package audiencia

import (
	"net/http"
	"strings"
	"testing"
	"time"
)

// Spec 033-B pelas rotas: ficha, status, contatos, remoção, 401, validação e isolamento entre escritórios.

func (p pauta) testemunha(t *testing.T, token, audienciaID, corpo string) map[string]any {
	t.Helper()
	st, d := p.pedir(t, token, http.MethodPost, "/v1/audiencias/"+audienciaID+"/testemunhas", corpo)
	if st != http.StatusCreated {
		t.Fatalf("criar testemunha %s = %d %v", corpo, st, d)
	}
	return d
}

func itens(d map[string]any) []any {
	v, _ := d["itens"].([]any)
	return v
}

func TestTestemunhas_401(t *testing.T) {
	p := novaPauta(t)
	zero := "00000000-0000-0000-0000-000000000000"
	for _, r := range [][2]string{{"GET", "/v1/audiencias/" + zero + "/testemunhas"}, {"POST", "/v1/audiencias/" + zero + "/testemunhas"},
		{"PATCH", "/v1/testemunhas/" + zero}, {"DELETE", "/v1/testemunhas/" + zero},
		{"GET", "/v1/testemunhas/" + zero + "/contatos"}, {"POST", "/v1/testemunhas/" + zero + "/contatos"}} {
		if st, _ := p.pedir(t, "", r[0], r[1], `{}`); st != http.StatusUnauthorized {
			t.Errorf("%s %s sem sessão = %d, quero 401", r[0], r[1], st)
		}
	}
}

func TestTestemunhas_FichaStatusESemaforo(t *testing.T) {
	p := novaPauta(t)
	a := p.cadastrar(t, "a", "una", time.Now().Add(20*24*time.Hour), "")
	aid := a["id"].(string)
	te := p.testemunha(t, "a", aid, `{"nome":" João ","cpf":"123","formaParticipacao":"presencial"}`)
	if te["status"] != "nao_contatada" || te["nome"] != "João" || te["cpf"] != "123" {
		t.Fatalf("ficha criada = %v", te)
	}
	_, d := p.pedir(t, "a", http.MethodGet, "/v1/audiencias/"+aid, "")
	if d["testemunhasPendentes"] != float64(1) {
		t.Fatalf("pendentes com não contatada = %v, quero 1", d["testemunhasPendentes"])
	}
	st, ed := p.pedir(t, "a", http.MethodPatch, "/v1/testemunhas/"+te["id"].(string), `{"status":"confirmada","cpf":null}`)
	if st != http.StatusOK || ed["status"] != "confirmada" || ed["cpf"] != nil || ed["formaParticipacao"] != "presencial" {
		t.Fatalf("editar = %d %v", st, ed)
	}
	_, d = p.pedir(t, "a", http.MethodGet, "/v1/audiencias/"+aid, "")
	if d["testemunhasPendentes"] != float64(0) {
		t.Fatalf("pendentes com confirmada = %v, quero 0", d["testemunhasPendentes"])
	}
	_, l := p.pedir(t, "a", http.MethodGet, "/v1/audiencias/"+aid+"/testemunhas", "")
	if len(itens(l)) != 1 {
		t.Fatalf("lista = %v", l)
	}
}

func TestTestemunhas_Idempotencia(t *testing.T) {
	p := novaPauta(t)
	aid := p.cadastrar(t, "a", "una", time.Now().Add(24*time.Hour), "")["id"].(string)
	chave := "0190f0a0-0000-7000-8000-000000000001"
	_, d1 := p.pedir(t, "a", http.MethodPost, "/v1/audiencias/"+aid+"/testemunhas", `{"nome":"Ana"}`, "Idempotency-Key", chave)
	_, d2 := p.pedir(t, "a", http.MethodPost, "/v1/audiencias/"+aid+"/testemunhas", `{"nome":"Ana"}`, "Idempotency-Key", chave)
	if d1["id"] == nil || d1["id"] != d2["id"] {
		t.Fatalf("mesma chave = %v e %v, quero o mesmo id", d1["id"], d2["id"])
	}
}

func TestTestemunhas_Validacao(t *testing.T) {
	p := novaPauta(t)
	aid := p.cadastrar(t, "a", "una", time.Now().Add(24*time.Hour), "")["id"].(string)
	url := "/v1/audiencias/" + aid + "/testemunhas"
	casos := []struct {
		corpo string
		quer  int
	}{
		{`{"nome":"Ana","campoNovo":1}`, http.StatusBadRequest},
		{`{"nome":`, http.StatusBadRequest},
		{`{"nome":"` + strings.Repeat("x", 201) + `"}`, http.StatusUnprocessableEntity},
		{`{"nome":"Ana","cpf":"` + strings.Repeat("1", 21) + `"}`, http.StatusUnprocessableEntity},
		{`{"nome":"Ana","telefone":"` + strings.Repeat("9", 31) + `"}`, http.StatusUnprocessableEntity},
		{`{"cpf":"1"}`, http.StatusUnprocessableEntity},
		{`{"nome":"  "}`, http.StatusUnprocessableEntity},
		{`{"nome":"Ana","status":"sumida"}`, http.StatusUnprocessableEntity},
		{`{"nome":"Ana","formaParticipacao":"carta"}`, http.StatusUnprocessableEntity},
	}
	for _, c := range casos {
		if st, _ := p.pedir(t, "a", http.MethodPost, url, c.corpo); st != c.quer {
			t.Errorf("POST %s = %d, quero %d", c.corpo, st, c.quer)
		}
	}
	if st, _ := p.pedir(t, "a", http.MethodPost, url, `{"nome":"Ana"}`, "Idempotency-Key", "x"); st != http.StatusBadRequest {
		t.Errorf("chave inválida = %d, quero 400", st)
	}
	id := p.testemunha(t, "a", aid, `{"nome":"Ana"}`)["id"].(string)
	if st, _ := p.pedir(t, "a", http.MethodPatch, "/v1/testemunhas/"+id, `{"nome":null}`); st != http.StatusUnprocessableEntity {
		t.Errorf("PATCH nome null = %d, quero 422", st)
	}
	if st, _ := p.pedir(t, "a", http.MethodPost, "/v1/testemunhas/"+id+"/contatos", `{"tipo":"ligacao","resumo":" "}`); st != http.StatusUnprocessableEntity {
		t.Errorf("contato sem resumo = %d, quero 422", st)
	}
}

func TestTestemunhas_ContatosERemocao(t *testing.T) {
	p := novaPauta(t)
	aid := p.cadastrar(t, "a", "una", time.Now().Add(24*time.Hour), "")["id"].(string)
	id := p.testemunha(t, "a", aid, `{"nome":"Ana"}`)["id"].(string)
	for _, r := range []string{"primeiro", "segundo"} {
		st, c := p.pedir(t, "a", http.MethodPost, "/v1/testemunhas/"+id+"/contatos", `{"tipo":"whatsapp","resumo":"`+r+`"}`)
		if st != http.StatusCreated || c["autor"].(map[string]any)["nome"] != "Dra. Ana" {
			t.Fatalf("contato = %d %v", st, c)
		}
	}
	_, l := p.pedir(t, "a", http.MethodGet, "/v1/testemunhas/"+id+"/contatos", "")
	if h := itens(l); len(h) != 2 || h[0].(map[string]any)["resumo"] != "segundo" {
		t.Fatalf("histórico = %v, quero 2 do mais novo ao mais antigo", l)
	}
	if st, _ := p.pedir(t, "a", http.MethodDelete, "/v1/testemunhas/"+id, ""); st != http.StatusNoContent {
		t.Fatalf("remover = %d", st)
	}
	var sobrou int
	if err := p.pool.QueryRow(t.Context(), `SELECT count(*) FROM contatos_testemunha WHERE testemunha_id = $1`, id).Scan(&sobrou); err != nil || sobrou != 0 {
		t.Fatalf("contatos depois de remover = %d (%v), quero 0", sobrou, err)
	}
	if st, _ := p.pedir(t, "a", http.MethodDelete, "/v1/testemunhas/"+id, ""); st != http.StatusNotFound {
		t.Errorf("remover de novo = %d, quero 404", st)
	}
}

func TestTestemunhas_OutroEscritorio(t *testing.T) {
	p := novaPauta(t)
	aid := p.cadastrar(t, "a", "una", time.Now().Add(24*time.Hour), "")["id"].(string)
	id := p.testemunha(t, "a", aid, `{"nome":"Ana","cpf":"123"}`)["id"].(string)
	for _, r := range [][3]string{
		{"GET", "/v1/audiencias/" + aid + "/testemunhas", ""},
		{"POST", "/v1/audiencias/" + aid + "/testemunhas", `{"nome":"Intrusa"}`},
		{"PATCH", "/v1/testemunhas/" + id, `{"status":"confirmada"}`},
		{"DELETE", "/v1/testemunhas/" + id, ""},
		{"GET", "/v1/testemunhas/" + id + "/contatos", ""},
		{"POST", "/v1/testemunhas/" + id + "/contatos", `{"tipo":"outro","resumo":"x"}`},
	} {
		if st, d := p.pedir(t, "b", r[0], r[1], r[2]); st != http.StatusNotFound {
			t.Errorf("B em %s %s = %d %v, quero 404", r[0], r[1], st, d)
		}
	}
	_, l := p.pedir(t, "a", http.MethodGet, "/v1/audiencias/"+aid+"/testemunhas", "")
	if h := itens(l); len(h) != 1 || h[0].(map[string]any)["status"] != "nao_contatada" {
		t.Fatalf("testemunha do A depois do B = %v, quero intacta", l)
	}
}

// Cenário 32: o mesmo Idempotency-Key no contato devolve o mesmo registro e não cria um segundo.
func TestTestemunhas_ContatoIdempotente(t *testing.T) {
	p := novaPauta(t)
	aid := p.cadastrar(t, "a", "una", time.Now().Add(24*time.Hour), "")["id"].(string)
	id := p.testemunha(t, "a", aid, `{"nome":"Ana"}`)["id"].(string)
	url, chave := "/v1/testemunhas/"+id+"/contatos", "0190f0a0-0000-7000-8000-000000000032"
	st1, c1 := p.pedir(t, "a", http.MethodPost, url, `{"tipo":"ligacao","resumo":"ligou"}`, "Idempotency-Key", chave)
	_, c2 := p.pedir(t, "a", http.MethodPost, url, `{"tipo":"ligacao","resumo":"ligou"}`, "Idempotency-Key", chave)
	if st1 != http.StatusCreated || c1["id"] == nil || c1["id"] != c2["id"] {
		t.Fatalf("mesma chave = %d %v e %v, quero o mesmo id", st1, c1, c2)
	}
	if _, l := p.pedir(t, "a", http.MethodGet, url, ""); len(itens(l)) != 1 {
		t.Fatalf("histórico = %v, quero 1 contato", l)
	}
}

// Cenário 9: pendente é nem confirmada nem "não poderá comparecer"; vale no detalhe, na lista e no topo.
func TestTestemunhas_ContagemDePendentes(t *testing.T) {
	p := novaPauta(t)
	aid := p.cadastrar(t, "a", "una", time.Now().Add(20*24*time.Hour), "")["id"].(string)
	p.testemunha(t, "a", aid, `{"nome":"Ana","status":"aguardando_confirmacao"}`)
	p.testemunha(t, "a", aid, `{"nome":"Bia","status":"nao_podera_comparecer"}`)
	p.testemunha(t, "a", aid, `{"nome":"Caio","status":"confirmada"}`)
	if _, d := p.pedir(t, "a", http.MethodGet, "/v1/audiencias/"+aid, ""); d["testemunhasPendentes"] != float64(1) {
		t.Fatalf("detalhe pendentes = %v, quero 1 (só a aguardando)", d["testemunhasPendentes"])
	}
	_, l := p.pedir(t, "a", http.MethodGet, "/v1/audiencias", "")
	if h := itens(l); len(h) != 1 || h[0].(map[string]any)["testemunhasPendentes"] != float64(1) {
		t.Fatalf("lista = %v, quero 1 pendente", l)
	}
	if _, r := p.pedir(t, "a", http.MethodGet, "/v1/audiencias/resumo", ""); r["comTestemunhasPendentes"] != float64(1) {
		t.Fatalf("topo = %v, quero comTestemunhasPendentes 1", r)
	}
}

// Cenário 35: duas edições em sequência; vale a última e o que não veio no corpo fica como estava.
func TestTestemunhas_EdicaoUltimaGravacao(t *testing.T) {
	p := novaPauta(t)
	aid := p.cadastrar(t, "a", "una", time.Now().Add(24*time.Hour), "")["id"].(string)
	url := "/v1/testemunhas/" + p.testemunha(t, "a", aid, `{"nome":"Ana","cpf":"123"}`)["id"].(string)
	if st, _ := p.pedir(t, "a", http.MethodPatch, url, `{"telefone":"11999","status":"aguardando_confirmacao"}`); st != http.StatusOK {
		t.Fatalf("primeira edição = %d", st)
	}
	st, e := p.pedir(t, "a", http.MethodPatch, url, `{"email":"ana@x.com","status":"confirmada"}`)
	if st != http.StatusOK || e["status"] != "confirmada" || e["email"] != "ana@x.com" || e["telefone"] != "11999" ||
		e["cpf"] != "123" || e["nome"] != "Ana" {
		t.Fatalf("segunda edição = %d %v, quero a última valendo e os outros campos intactos", st, e)
	}
}

// Cenário 33: resumo acima do limite e tipo fora da lista são 422.
func TestTestemunhas_ContatoInvalido(t *testing.T) {
	p := novaPauta(t)
	aid := p.cadastrar(t, "a", "una", time.Now().Add(24*time.Hour), "")["id"].(string)
	url := "/v1/testemunhas/" + p.testemunha(t, "a", aid, `{"nome":"Ana"}`)["id"].(string) + "/contatos"
	for _, corpo := range []string{`{"tipo":"ligacao","resumo":"` + strings.Repeat("x", 2001) + `"}`, `{"tipo":"pombo","resumo":"x"}`} {
		if st, _ := p.pedir(t, "a", http.MethodPost, url, corpo); st != http.StatusUnprocessableEntity {
			t.Errorf("contato %.40s = %d, quero 422", corpo, st)
		}
	}
}

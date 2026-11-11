package funil

import (
	"net/http"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
)

// Spec 036-B pelas rotas: fila, classificar, repetir, palpite, captação, 401 e tenant.

// conversando grava um contato com conversa aberta e uma mensagem de texto (vazio = áudio).
func (m mesa) conversando(t *testing.T, token, nome, telefone, texto string) string {
	t.Helper()
	c := m.inserir(t, `INSERT INTO contatos (tenant_id, canal, id_externo, nome) VALUES ($1, 'whatsapp', $2, $3) RETURNING id`,
		m.tenant[token], telefone, nome)
	cv := m.inserir(t, `INSERT INTO conversas (tenant_id, contato_id, canal, ultima_mensagem_em) VALUES ($1, $2, 'whatsapp', now()) RETURNING id`,
		m.tenant[token], c)
	tipo, conteudo := "audio", `{}`
	if texto != "" {
		tipo, conteudo = "text", `{"text":{"body":"`+texto+`"}}`
	}
	m.inserir(t, `INSERT INTO mensagens (tenant_id, conversa_id, canal, id_externo, direcao, tipo, conteudo, status, enviada_em)
		VALUES ($1, $2, 'whatsapp', uuidv7()::text, 'entrada', $3, $4, 'recebida', now()) RETURNING id`, m.tenant[token], cv, tipo, conteudo)
	return c.String()
}

func (m mesa) fila(t *testing.T, token string) (float64, []map[string]any) {
	t.Helper()
	st, d := m.pedir(t, token, http.MethodGet, "/v1/funil/triagem", "")
	if st != http.StatusOK {
		t.Fatalf("fila = %d %v", st, d)
	}
	var itens []map[string]any
	for _, i := range d["itens"].([]any) {
		itens = append(itens, i.(map[string]any))
	}
	return d["total"].(float64), itens
}

// Itens 14, 18 e 19: pendente entra com prévia e palpite; lead e cliente não; mais recente primeiro.
func TestTriagem_Fila(t *testing.T) {
	m := novaMesa(t)
	audio := m.conversando(t, "a", "Ana", "5511999990001", "")
	texto := m.conversando(t, "a", "Bia", "5511999990002", strings.Repeat("x", 200))
	m.lead(t, "a", "Já lead", "5511999990003", "lead_novo")
	cliente := m.conversando(t, "a", "Cliente", "5511999990004", "oi")
	pasta := m.inserir(t, `INSERT INTO clientes (tenant_id, nome) VALUES ($1, 'Cliente') RETURNING id`, m.tenant["a"])
	m.inserir(t, `INSERT INTO clientes_contatos (tenant_id, cliente_id, contato_id) VALUES ($1, $2, $3) RETURNING cliente_id`,
		m.tenant["a"], pasta, cliente)
	if st, _ := m.pedir(t, "a", http.MethodPut, "/v1/contatos/"+audio+"/triagem/palpite", `{"palpite":"recado"}`); st != http.StatusNoContent {
		t.Fatalf("palpite = %d", st)
	}
	total, itens := m.fila(t, "a")
	if total != 2 || len(itens) != 2 || itens[0]["contatoId"] != texto || itens[1]["contatoId"] != audio {
		t.Fatalf("fila = %v %v, quero Bia e Ana", total, itens)
	}
	if len(itens[0]["texto"].(string)) != 180 || itens[1]["texto"] != "" || itens[1]["palpite"] != "recado" || itens[0]["palpite"] != nil {
		t.Errorf("prévia ou palpite errados: %v", itens)
	}
	if st, _ := m.pedir(t, "a", http.MethodGet, "/v1/funil/triagem?pagina=0", ""); st != http.StatusBadRequest {
		t.Errorf("página 0 = %d, quero 400", st)
	}
}

// Itens 16 e 20, cenário 36: é lead entra em Lead novo; repetir não troca; não é lead sai; motivo longo é 422.
func TestTriagem_Classificar(t *testing.T) {
	m := novaMesa(t)
	ana := m.conversando(t, "a", "Ana", "5511999990001", "quero abrir um caso")
	bia := m.conversando(t, "a", "Bia", "5511999990002", "recado")
	st, d := m.pedir(t, "a", http.MethodPost, "/v1/contatos/"+ana+"/triagem", `{"decisao":"lead"}`)
	if st != http.StatusOK || d["triagem"] != "lead" || d["etapaId"] != m.etapa(t, "a", "lead_novo") {
		t.Fatalf("é lead = %d %v", st, d)
	}
	if st, d := m.pedir(t, "a", http.MethodPost, "/v1/contatos/"+ana+"/triagem", `{"decisao":"lead"}`); st != http.StatusOK || d["triagem"] != "lead" {
		t.Errorf("repetir = %d %v, quero a primeira decisão", st, d)
	}
	corpo := `{"decisao":"nao_lead","motivo":"` + strings.Repeat("m", 501) + `"}`
	if st, _ := m.pedir(t, "a", http.MethodPost, "/v1/contatos/"+bia+"/triagem", corpo); st != http.StatusUnprocessableEntity {
		t.Errorf("motivo longo = %d, quero 422", st)
	}
	if st, _ := m.pedir(t, "a", http.MethodPost, "/v1/contatos/"+bia+"/triagem", `{"decisao":"talvez"}`); st != http.StatusBadRequest {
		t.Errorf("decisão fora do contrato = %d, quero 400", st)
	}
	if st, d := m.pedir(t, "a", http.MethodPost, "/v1/contatos/"+bia+"/triagem", `{"decisao":"nao_lead","motivo":"fornecedor"}`); st != http.StatusOK || d["triagem"] != "nao_lead" {
		t.Errorf("não é lead = %d %v", st, d)
	}
	if st, _ := m.pedir(t, "a", http.MethodPut, "/v1/contatos/"+bia+"/triagem/palpite", `{"palpite":"novo_caso"}`); st != http.StatusNoContent {
		t.Errorf("palpite depois da decisão = %d, quero 204 sem efeito", st)
	}
	if total, _ := m.fila(t, "a"); total != 0 {
		t.Errorf("fila = %v, quero 0", total)
	}
	if c := m.colunas(t, "a", ""); c["lead_novo"][0].(float64) != 1 {
		t.Errorf("quadro = %v, quero Ana em Lead novo", c)
	}
}

// Item 17: "Não é lead" no cartão tira do funil quem já é lead; depois disso a decisão não volta pela triagem (item 20).
func TestTriagem_NaoELeadNoCartao(t *testing.T) {
	m := novaMesa(t)
	ana := m.conversando(t, "a", "Ana", "5511999990001", "quero abrir um caso")
	if st, _ := m.pedir(t, "a", http.MethodPost, "/v1/contatos/"+ana+"/triagem", `{"decisao":"lead"}`); st != http.StatusOK {
		t.Fatalf("é lead = %d", st)
	}
	st, d := m.pedir(t, "a", http.MethodPost, "/v1/contatos/"+ana+"/triagem", `{"decisao":"nao_lead","motivo":"fornecedor"}`)
	if st != http.StatusOK || d["triagem"] != "nao_lead" || d["etapaId"] != nil {
		t.Fatalf("não é lead no cartão = %d %v, quero fora do funil", st, d)
	}
	if st, d := m.pedir(t, "a", http.MethodPost, "/v1/contatos/"+ana+"/triagem", `{"decisao":"lead"}`); st != http.StatusOK || d["triagem"] != "nao_lead" {
		t.Errorf("é lead depois = %d %v, quero a decisão que vale", st, d)
	}
	if c := m.colunas(t, "a", ""); c["lead_novo"][0].(float64) != 0 {
		t.Errorf("quadro = %v, quero Ana fora do funil", c)
	}
	if total, _ := m.fila(t, "a"); total != 0 {
		t.Errorf("fila = %v, quero 0: não volta para a triagem", total)
	}
}

// Item 19: o lead da captação entra direto em Lead novo, pelo sistema.
func TestTriagem_EntrarComoLead(t *testing.T) {
	m := novaMesa(t)
	var id pgtype.UUID
	_ = id.Scan(m.conversando(t, "a", "Ana", "5511999990001", "oi"))
	if err := EntrarComoLead(t.Context(), m.pool, m.tenant["a"], id); err != nil {
		t.Fatal(err)
	}
	var sistema bool
	if err := m.pool.QueryRow(t.Context(), `SELECT triado_pelo_sistema FROM contatos_funil WHERE contato_id = $1 AND triagem = 'lead'`, id).Scan(&sistema); err != nil || !sistema {
		t.Errorf("captação = %v %v", sistema, err)
	}
	if total, _ := m.fila(t, "a"); total != 0 {
		t.Errorf("lead da captação na fila: %v", total)
	}
}

// O A não vê a fila do B nem classifica ou palpita contato do B.
func TestTriagem_Tenant(t *testing.T) {
	m := novaMesa(t)
	doB := m.conversando(t, "b", "Do B", "5511999990009", "oi")
	if total, _ := m.fila(t, "a"); total != 0 {
		t.Fatalf("A vê a fila do B: %v", total)
	}
	if st, _ := m.pedir(t, "a", http.MethodPost, "/v1/contatos/"+doB+"/triagem", `{"decisao":"lead"}`); st != http.StatusNotFound {
		t.Errorf("A classifica contato do B = %d, quero 404", st)
	}
	if st, _ := m.pedir(t, "a", http.MethodPut, "/v1/contatos/"+doB+"/triagem/palpite", `{"palpite":"recado"}`); st != http.StatusNotFound {
		t.Errorf("A palpita contato do B = %d, quero 404", st)
	}
	if total, _ := m.fila(t, "b"); total != 1 {
		t.Errorf("fila do B = %v, quero 1", total)
	}
}

func TestTriagem_401(t *testing.T) {
	m := novaMesa(t)
	id := "/v1/contatos/00000000-0000-0000-0000-000000000000/triagem"
	for _, r := range [][2]string{{"GET", "/v1/funil/triagem"}, {"POST", id}, {"PUT", id + "/palpite"}} {
		if st, _ := m.pedir(t, "", r[0], r[1], `{}`); st != http.StatusUnauthorized {
			t.Errorf("%s %s sem sessão = %d, quero 401", r[0], r[1], st)
		}
	}
}

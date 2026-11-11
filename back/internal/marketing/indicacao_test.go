package marketing

import (
	"net/http"
	"testing"

	"github.com/Crud-Make/nm2/back/internal/funil"
	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
)

// Spec 037-A pelas rotas: registrar indicação (6, 7, 9, 21, 22), origem (2 a 5), ranking (8), 401 e tenant (10).

// contato cria o contato no escritório do token, com conversa de origem (vazia = Chegou direto).
func (m mesa) contato(t *testing.T, token, nome, origem string) string {
	t.Helper()
	tenant := m.sessao[token].TenantID
	c := m.inserir(t, `INSERT INTO contatos (tenant_id, canal, id_externo, nome) VALUES ($1, 'whatsapp', uuidv7()::text, $2) RETURNING id`, tenant, nome)
	m.inserir(t, `INSERT INTO conversas (tenant_id, contato_id, canal, ultima_mensagem_em, origem)
		VALUES ($1, $2, 'whatsapp', now(), NULLIF($3, '')) RETURNING id`, tenant, c, origem)
	return c.String()
}

// fechado dá ao contato uma pasta de cliente (spec 031).
func (m mesa) fechado(t *testing.T, token, contato string) {
	t.Helper()
	tenant := m.sessao[token].TenantID
	cli := m.inserir(t, `INSERT INTO clientes (tenant_id, nome) VALUES ($1, 'Pasta') RETURNING id`, tenant)
	m.inserir(t, `INSERT INTO clientes_contatos (tenant_id, cliente_id, contato_id) VALUES ($1, $2, $3) RETURNING contato_id`, tenant, cli, contato)
}

func (m mesa) indicar(t *testing.T, token, corpo string, cabecalhos ...string) (int, map[string]any) {
	t.Helper()
	return m.pedir(t, token, http.MethodPost, "/v1/indicacoes", corpo, cabecalhos...)
}

func TestIndicacoes_401(t *testing.T) {
	m := novaMesa(t)
	for _, c := range [][2]string{{http.MethodGet, "/v1/indicacoes"}, {http.MethodPost, "/v1/indicacoes"},
		{http.MethodGet, "/v1/marketing/origem"}, {http.MethodGet, "/v1/marketing/indicadores"}} {
		if st, _ := m.pedir(t, "", c[0], c[1], `{}`); st != http.StatusUnauthorized {
			t.Errorf("%s %s sem sessão = %d", c[0], c[1], st)
		}
	}
}

// Cenários 6, 7, 9 e 22: registra com o autor e o evento interno; o segundo é 409; sem indicador, o próprio e tipo
// fora da lista são 422.
func TestRegistrarIndicacao(t *testing.T) {
	m := novaMesa(t)
	maria, joao := m.contato(t, "ana", "Maria", ""), m.contato(t, "ana", "João", "")
	st, d := m.indicar(t, "ana", `{"indicadoContatoId":"`+maria+`","indicadorContatoId":"`+joao+`","observacao":" vizinha "}`)
	if st != http.StatusCreated || d["indicadorNome"] != "João" || d["indicadoNome"] != "Maria" || d["tipoIndicador"] != "cliente" ||
		d["observacao"] != "vizinha" || d["registradoPorId"] != m.sessao["ana"].UsuarioID.String() || d["registradoPeloAgente"] != false {
		t.Fatalf("registrar = %d %v", st, d)
	}
	if n := testebanco.Eventos(t, m.pool, m.sessao["ana"].TenantID, string(EventoIndicacao)); n != 1 {
		t.Fatalf("eventos indicacao.registrada.v1 = %d", n)
	}
	if st, d := m.indicar(t, "bia", `{"indicadoContatoId":"`+maria+`","indicadorNome":"Dr. Paulo"}`); st != http.StatusConflict || d["title"] != tituloJaIndicado {
		t.Fatalf("segunda indicação = %d %v", st, d)
	}
	for corpo, titulo := range map[string]string{
		`{"indicadoContatoId":"` + joao + `"}`:                                             tituloQuemIndicou,
		`{"indicadoContatoId":"` + joao + `","indicadorNome":"   "}`:                       tituloQuemIndicou,
		`{"indicadoContatoId":"` + joao + `","indicadorContatoId":"` + joao + `"}`:         tituloMesmoContato,
		`{"indicadoContatoId":"` + joao + `","indicadorNome":"X","tipoIndicador":"chefe"}`: tituloTipoIndicador,
	} {
		if st, d := m.indicar(t, "ana", corpo); st != http.StatusUnprocessableEntity || d["title"] != titulo {
			t.Errorf("%s = %d %v, quero 422 %q", corpo, st, d, titulo)
		}
	}
	if st, _ := m.indicar(t, "ana", `{"indicadoContatoId":"x","indicadorNome":"X"}`); st != http.StatusBadRequest {
		t.Errorf("id inválido = %d", st)
	}
}

// Cenário 21: a mesma Idempotency-Key devolve a mesma indicação e não publica de novo.
func TestRegistrarIndicacaoIdempotente(t *testing.T) {
	m := novaMesa(t)
	maria := m.contato(t, "ana", "Maria", "")
	chave := "0190f000-0000-7000-8000-000000000002"
	corpo := `{"indicadoContatoId":"` + maria + `","indicadorNome":"Sindicato dos Bancários","tipoIndicador":"sindicato"}`
	_, a := m.indicar(t, "ana", corpo, "Idempotency-Key", chave)
	st, b := m.indicar(t, "ana", corpo, "Idempotency-Key", chave)
	if st != http.StatusCreated || a["id"] == nil || a["id"] != b["id"] {
		t.Fatalf("repetição = %d %v %v", st, a, b)
	}
	if n := testebanco.Eventos(t, m.pool, m.sessao["ana"].TenantID, string(EventoIndicacao)); n != 1 {
		t.Fatalf("repetição publicou: %d", n)
	}
}

// mesaComOrigem: Maria (fonte e indicação, fechou), João (fonte, Lead novo), Pedro e Rita (Chegou direto).
func mesaComOrigem(t *testing.T) mesa {
	t.Helper()
	m := novaMesa(t)
	maria, joao := m.contato(t, "ana", "Maria", "Site do escritório"), m.contato(t, "ana", "João", "Site do escritório")
	m.contato(t, "ana", "Pedro", "")
	m.contato(t, "ana", "Rita", "")
	m.fechado(t, "ana", maria)
	if st, d := m.indicar(t, "ana", `{"indicadoContatoId":"`+maria+`","indicadorNome":"Dona Cida"}`); st != http.StatusCreated {
		t.Fatalf("indicar = %d %v", st, d)
	}
	m.emLeadNovo(t, "ana", joao)
	return m
}

// Cenário 8: a Dona Cida indicou uma pessoa, que fechou.
func TestRanking(t *testing.T) {
	m := mesaComOrigem(t)
	_, r := m.pedir(t, "ana", http.MethodGet, "/v1/marketing/indicadores", "")
	if it := r["itens"].([]any); len(it) != 1 || it[0].(map[string]any)["nome"] != "Dona Cida" || it[0].(map[string]any)["fecharam"].(float64) != 1 {
		t.Errorf("ranking = %v", r)
	}
}

// Cenários 2 a 5: indicação vence a fonte; fonte pelo nome; sem fonte é Chegou direto; fecharam e Lead novo.
func TestOrigem(t *testing.T) {
	m := mesaComOrigem(t)
	st, o := m.pedir(t, "ana", http.MethodGet, "/v1/marketing/origem?dias=30", "")
	if st != http.StatusOK || o["total"].(float64) != 4 || o["chegouDireto"].(float64) != 2 {
		t.Fatalf("origem = %d %v", st, o)
	}
	grupos := map[string]map[string]any{}
	for _, g := range o["grupos"].([]any) {
		grupos[g.(map[string]any)["grupo"].(string)] = g.(map[string]any)
	}
	ind, link := grupos["indicacao"], grupos["link"]
	if ind["contatos"].(float64) != 1 || ind["fecharam"].(float64) != 1 || ind["detalhes"].([]any)[0].(map[string]any)["nome"] != "Dona Cida" {
		t.Errorf("indicação = %v", ind)
	}
	if link["contatos"].(float64) != 1 || link["paradosLeadNovo"].(float64) != 1 || link["detalhes"].([]any)[0].(map[string]any)["nome"] != "Site do escritório" {
		t.Errorf("link = %v", link)
	}
	if o["grupos"].([]any)[0].(map[string]any)["grupo"] != GrupoDireto {
		t.Errorf("ordem por contatos: %v", o["grupos"])
	}
	if st, _ := m.pedir(t, "ana", http.MethodGet, "/v1/marketing/origem?dias=7", ""); st != http.StatusBadRequest {
		t.Errorf("dias=7 = %d", st)
	}
}

func (m mesa) emLeadNovo(t *testing.T, token, contato string) {
	t.Helper()
	tenant := m.sessao[token].TenantID
	if _, err := funil.Etapas(t.Context(), m.pool, tenant); err != nil {
		t.Fatal(err)
	}
	m.inserir(t, `INSERT INTO contatos_funil (tenant_id, contato_id, triagem, etapa_id, etapa_desde)
		SELECT $1, $2, 'lead', id, now() FROM etapas_funil WHERE tenant_id = $1 AND chave = 'lead_novo' RETURNING id`, tenant, contato)
}

// Cenário 10: o B não vê origem, ranking nem lista do A, e não indica contato do A (422 pela FK composta).
func TestIndicacoesIsolamentoDeTenant(t *testing.T) {
	m := novaMesa(t)
	maria := m.contato(t, "ana", "Maria", "")
	if st, _ := m.indicar(t, "ana", `{"indicadoContatoId":"`+maria+`","indicadorNome":"Dona Cida"}`); st != http.StatusCreated {
		t.Fatalf("indicar no A = %d", st)
	}
	doB := m.contato(t, "b", "Do B", "")
	for _, corpo := range []string{`{"indicadoContatoId":"` + maria + `","indicadorNome":"X"}`,
		`{"indicadoContatoId":"` + doB + `","indicadorContatoId":"` + maria + `"}`} {
		if st, d := m.indicar(t, "b", corpo); st != http.StatusUnprocessableEntity || d["title"] != tituloContatoNaoExist {
			t.Errorf("B com contato do A: %s = %d %v", corpo, st, d)
		}
	}
	_, l := m.pedir(t, "b", http.MethodGet, "/v1/indicacoes", "")
	_, r := m.pedir(t, "b", http.MethodGet, "/v1/marketing/indicadores", "")
	_, o := m.pedir(t, "b", http.MethodGet, "/v1/marketing/origem", "")
	if l["total"].(float64) != 0 || len(r["itens"].([]any)) != 0 || o["total"].(float64) != 1 {
		t.Fatalf("B viu do A: lista %v ranking %v origem %v", l, r, o)
	}
	if testebanco.Eventos(t, m.pool, m.sessao["b"].TenantID, string(EventoIndicacao)) != 0 {
		t.Fatal("B publicou indicação")
	}
}

// 037-C: o detalhe da indicação traz o contatoId quando o indicador é contato; nome livre não traz.
func TestOrigemContatoDoIndicador(t *testing.T) {
	m := mesaComOrigem(t)
	pedro := m.contato(t, "ana", "Seu Pedro", "")
	indicado := m.contato(t, "ana", "Lia", "")
	if st, d := m.indicar(t, "ana", `{"indicadoContatoId":"`+indicado+`","indicadorContatoId":"`+pedro+`"}`); st != http.StatusCreated {
		t.Fatalf("indicar = %d %v", st, d)
	}
	_, o := m.pedir(t, "ana", http.MethodGet, "/v1/marketing/origem?dias=30", "")
	ids := map[string]any{}
	for _, g := range o["grupos"].([]any) {
		if g.(map[string]any)["grupo"] != "indicacao" {
			continue
		}
		for _, d := range g.(map[string]any)["detalhes"].([]any) {
			ids[d.(map[string]any)["nome"].(string)] = d.(map[string]any)["contatoId"]
		}
	}
	if ids["Seu Pedro"] != pedro || ids["Dona Cida"] != nil {
		t.Errorf("contatoId dos detalhes = %v", ids)
	}
}

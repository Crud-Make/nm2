package processo

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
)

// Spec 026, partes A a C, pelas rotas: cadastro, ficha, linha do tempo, edição, leitura e prazo.

const (
	cnjTJSP   = "0001234-71.2024.8.26.0100"
	cnjDigito = "00012347120248260100"
)

func TestProcessos_401(t *testing.T) {
	pool := testebanco.Pool(t)
	c := novaCaixa(t, pool, nil)
	id := "/00000000-0000-0000-0000-000000000000"
	for _, p := range [][2]string{
		{http.MethodGet, "/v1/processos"}, {http.MethodPost, "/v1/processos"}, {http.MethodGet, "/v1/processos" + id},
		{http.MethodPatch, "/v1/processos" + id}, {http.MethodPost, "/v1/processos" + id + "/movimentacoes"},
		{http.MethodPut, "/v1/movimentacoes" + id + "/leitura"}, {http.MethodPut, "/v1/movimentacoes" + id + "/prazo"},
		{http.MethodPost, "/v1/prazos" + id + "/cumprir"},
	} {
		if st, _ := c.pedir(t, "", p[0], p[1], `{}`); st != http.StatusUnauthorized {
			t.Errorf("%s %s sem sessão = %d, quero 401", p[0], p[1], st)
		}
	}
}

// Cenários 1 e 2: CNJ com ou sem pontuação, dígito conferido, repetido abre o existente, tribunal pelo número.
func TestProcessos_CadastroEhIdempotentePeloNumero(t *testing.T) {
	pool := testebanco.Pool(t)
	tenant := novoTenant(t, pool)
	c := novaCaixa(t, pool, map[string]pgtype.UUID{"a": tenant})
	ana := novoContato(t, pool, tenant, "Ana Souza")

	st, p := c.pedir(t, "a", http.MethodPost, "/v1/processos",
		`{"numeroCnj":"`+cnjTJSP+`","contatoId":"`+ana+`","area":"Trabalhista","parteContraria":"Loja X"}`)
	if st != http.StatusCreated || p["numeroCnj"] != cnjDigito || p["tribunal"] != "TJSP" || p["situacao"] != "ativo" ||
		p["ligadoPor"] != "equipe" || p["cliente"].(map[string]any)["nome"] != "Ana Souza" {
		t.Fatalf("cadastro = %d %v", st, p)
	}
	st, deNovo := c.pedir(t, "a", http.MethodPost, "/v1/processos", `{"numeroCnj":"`+cnjDigito+`","area":"Cível"}`)
	if st != http.StatusOK || deNovo["id"] != p["id"] || deNovo["area"] != "Trabalhista" {
		t.Errorf("número repetido = %d %v, quero 200 com o existente sem mudar", st, deNovo)
	}
	st, erro := c.pedir(t, "a", http.MethodPost, "/v1/processos", `{"numeroCnj":"0001234-72.2024.8.26.0100"}`)
	if st != http.StatusBadRequest || !strings.HasPrefix(erro["title"].(string), "Número do processo inválido") {
		t.Errorf("dígito errado = %d %v, quero 400 com o título da tela", st, erro)
	}
	for _, corpo := range []string{`{"numeroCnj":"` + cnjTJSP + `","situacao":"perdido"}`, `{"numeroCnj":"x","extra":1}`, `{`} {
		if st, _ := c.pedir(t, "a", http.MethodPost, "/v1/processos", corpo); st != http.StatusBadRequest {
			t.Errorf("corpo %s = %d, quero 400", corpo, st)
		}
	}
	if st, _ := c.pedir(t, "a", http.MethodPost, "/v1/processos", `{"numeroCnj":"`+strings.Repeat("1", 5000)+`"}`); st != http.StatusRequestEntityTooLarge {
		t.Errorf("corpo grande = %d, quero 413", st)
	}
}

// Cenários 3 e 4: e-mail e manual numa linha do tempo; a última é a maior data, não a última lançada.
func TestProcessos_LinhaDoTempoUnicaEUltimaPelaData(t *testing.T) {
	pool := testebanco.Pool(t)
	tenant := novoTenant(t, pool)
	c := novaCaixa(t, pool, map[string]pgtype.UUID{"a": tenant})
	proc, _, err := lerEmail(t, pool, tenant, cnjAleatorio(t), "e-linha")
	if err != nil {
		t.Fatal(err)
	}
	hoje := HojeSP(time.Now()).Format(time.DateOnly)
	url := "/v1/processos/" + proc.String()
	st, m := c.pedir(t, "a", http.MethodPost, url+"/movimentacoes", `{"dataMovimento":"2026-01-10","texto":"Despacho: cite-se."}`)
	if st != http.StatusCreated || m["origem"] != "manual" || m["dataMovimento"] != "2026-01-10" || m["assunto"] != nil {
		t.Fatalf("lançar = %d %v", st, m)
	}
	if n := jobsDeLeitura(t, c, m["id"].(string)); n != 1 {
		t.Errorf("jobs movimentacao.ler da manual = %d, quero 1 na mesma transação", n)
	}
	st, f := c.pedir(t, "a", http.MethodGet, url, "")
	linha, _ := f["linhaDoTempo"].([]any)
	if st != 200 || len(linha) != 2 || f["ultimaMovimentacao"] != hoje || f["diasParado"] != 0.0 {
		t.Fatalf("ficha = %d %v", st, f)
	}
	if linha[0].(map[string]any)["origem"] != "email" || linha[1].(map[string]any)["id"] != m["id"] {
		t.Errorf("linha do tempo fora de ordem: %v", linha)
	}
	for _, corpo := range []string{`{"dataMovimento":"10/01/2026","texto":"abc"}`, `{"dataMovimento":"2026-01-10","texto":"a"}`} {
		if st, _ := c.pedir(t, "a", http.MethodPost, url+"/movimentacoes", corpo); st != http.StatusBadRequest {
			t.Errorf("movimentação %s = %d, quero 400", corpo, st)
		}
	}
}

// Cenários 1 e 6: PATCH muda só o que veio; vazio apaga.
func TestProcessos_EditarMudaSoOQueVeio(t *testing.T) {
	pool := testebanco.Pool(t)
	tenant := novoTenant(t, pool)
	c := novaCaixa(t, pool, map[string]pgtype.UUID{"a": tenant})
	_, p := c.pedir(t, "a", http.MethodPost, "/v1/processos", `{"numeroCnj":"`+cnjTJSP+`","area":"Trabalhista","parteContraria":"Loja X"}`)
	url := "/v1/processos/" + p["id"].(string)
	st, e := c.pedir(t, "a", http.MethodPatch, url, `{"area":"","segredoJustica":true,"situacao":"suspenso"}`)
	if st != 200 || e["area"] != nil || e["parteContraria"] != "Loja X" || e["segredoJustica"] != true || e["situacao"] != "suspenso" {
		t.Errorf("editar = %d %v", st, e)
	}
	if st, _ := c.pedir(t, "a", http.MethodPatch, url, `{"situacao":"perdido"}`); st != http.StatusBadRequest {
		t.Errorf("situação fora da lista = %d, quero 400", st)
	}
}

// Cenário 29 e GET /v1/movimentacoes da spec 004: a correção da equipe vence e a aba mostra leitura e prazo.
func TestProcessos_CorrecaoDaLeituraEPrazoNaAba(t *testing.T) {
	pool := testebanco.Pool(t)
	tenant := novoTenant(t, pool)
	c := novaCaixa(t, pool, map[string]pgtype.UUID{"a": tenant})
	mov := movimentacaoManual(t, c, "a", "2026-10-28")
	st, m := c.pedir(t, "a", http.MethodPut, "/v1/movimentacoes/"+mov+"/leitura",
		`{"tipo":"intimacao","resumoEquipe":"Intimação para manifestar","resumoCliente":"O juiz pediu uma manifestação"}`)
	leitura, _ := m["leitura"].(map[string]any)
	if st != 200 || leitura["situacao"] != "lida" || leitura["editadaPelaEquipe"] != true || leitura["tipo"] != "intimacao" {
		t.Fatalf("corrigir = %d %v", st, m)
	}
	if st, _ := c.pedir(t, "a", http.MethodPut, "/v1/movimentacoes/"+mov+"/leitura", `{"tipo":"palpite","resumoEquipe":"","resumoCliente":""}`); st != 400 {
		t.Errorf("tipo fora da lista = %d, quero 400", st)
	}
	c.pedir(t, "a", http.MethodPut, "/v1/movimentacoes/"+mov+"/prazo", `{"dias":5,"corrido":false}`)
	_, aba := c.pedir(t, "a", http.MethodGet, "/v1/movimentacoes", "")
	item := aba["itens"].([]any)[0].(map[string]any)
	if item["origem"] != "manual" || item["dataMovimento"] != "2026-10-28" || item["leitura"] == nil ||
		item["prazo"].(map[string]any)["dataLimite"] != "2026-11-05" {
		t.Errorf("aba = %v, quero origem, data, leitura e prazo", item)
	}
}

// Cenários 7, 8 e 22: o servidor calcula a data limite; lançar de novo corrige o mesmo prazo.
func TestProcessos_PrazoUnicoComDataLimiteDoServidor(t *testing.T) {
	pool := testebanco.Pool(t)
	tenant := novoTenant(t, pool)
	c := novaCaixa(t, pool, map[string]pgtype.UUID{"a": tenant})
	mov := movimentacaoManual(t, c, "a", "2026-10-28")
	url := "/v1/movimentacoes/" + mov + "/prazo"
	st, p1 := c.pedir(t, "a", http.MethodPut, url, `{"dias":5,"corrido":false}`)
	if st != 200 || p1["dataLimite"] != "2026-11-05" {
		t.Fatalf("prazo de 5 úteis = %d %v, quero 2026-11-05", st, p1)
	}
	st, p2 := c.pedir(t, "a", http.MethodPut, url, `{"dias":5,"corrido":true}`)
	if st != 200 || p2["id"] != p1["id"] || p2["dataLimite"] != "2026-11-03" {
		t.Errorf("corrigir para corrido = %d %v, quero o mesmo prazo em 2026-11-03", st, p2)
	}
	for _, corpo := range []string{`{"dias":0,"corrido":false}`, `{"dias":181,"corrido":false}`, `{"dias":5}`} {
		if st, _ := c.pedir(t, "a", http.MethodPut, url, corpo); st != http.StatusBadRequest {
			t.Errorf("prazo %s = %d, quero 400", corpo, st)
		}
	}
	var n int
	if err := pool.QueryRow(t.Context(), "SELECT count(*) FROM prazos WHERE tenant_id = $1", tenant).Scan(&n); err != nil || n != 1 {
		t.Errorf("prazos gravados = %d (%v), quero 1", n, err)
	}
}

// Falha 23: o escritório B nunca vê nem mexe em processo, movimentação ou prazo do A (404, nunca 403).
func TestProcessos_OutroEscritorio404(t *testing.T) {
	pool := testebanco.Pool(t)
	a, b := novoTenant(t, pool), novoTenant(t, pool)
	c := novaCaixa(t, pool, map[string]pgtype.UUID{"a": a, "b": b})
	_, p := c.pedir(t, "a", http.MethodPost, "/v1/processos", `{"numeroCnj":"`+cnjTJSP+`"}`)
	proc := "/v1/processos/" + p["id"].(string)
	_, m := c.pedir(t, "a", http.MethodPost, proc+"/movimentacoes", `{"dataMovimento":"2026-10-28","texto":"Intimação"}`)
	mov := "/v1/movimentacoes/" + m["id"].(string)
	_, pz := c.pedir(t, "a", http.MethodPut, mov+"/prazo", `{"dias":5,"corrido":false}`)
	contatoB := novoContato(t, pool, b, "Bia")
	casos := [][3]string{
		{http.MethodGet, proc, ""}, {http.MethodPatch, proc, `{"area":"x"}`},
		{http.MethodPost, proc + "/movimentacoes", `{"dataMovimento":"2026-10-28","texto":"abc"}`},
		{http.MethodPut, mov + "/leitura", `{"tipo":"outro","resumoEquipe":"x","resumoCliente":"y"}`},
		{http.MethodPut, mov + "/prazo", `{"dias":1,"corrido":true}`}, {http.MethodPost, "/v1/prazos/" + pz["id"].(string) + "/cumprir", ""},
		{http.MethodGet, mov, ""},
	}
	for _, cs := range casos {
		if st, _ := c.pedir(t, "b", cs[0], cs[1], cs[2]); st != http.StatusNotFound {
			t.Errorf("B em %s %s = %d, quero 404", cs[0], cs[1], st)
		}
	}
	if st, _ := c.pedir(t, "a", http.MethodPost, "/v1/processos", `{"numeroCnj":"50012341720234047100","contatoId":"`+contatoB+`"}`); st != 404 {
		t.Errorf("A cadastrando com contato do B = %d, quero 404", st)
	}
	if _, lista := c.pedir(t, "b", http.MethodGet, "/v1/processos", ""); len(lista["itens"].([]any)) != 0 {
		t.Errorf("B listou processos do A: %v", lista)
	}
	if st, _ := c.pedir(t, "b", http.MethodPost, "/v1/processos", `{"numeroCnj":"`+cnjTJSP+`"}`); st != http.StatusCreated {
		t.Errorf("o mesmo número no B = %d, quero 201 (processo do B)", st)
	}
}

// movimentacaoManual cadastra um processo novo com uma movimentação manual na data e devolve o id dela.
func movimentacaoManual(t *testing.T, c caixa, token, dataMovimento string) string {
	t.Helper()
	_, p := c.pedir(t, token, http.MethodPost, "/v1/processos", `{"numeroCnj":"`+cnjTJSP+`"}`)
	st, m := c.pedir(t, token, http.MethodPost, "/v1/processos/"+p["id"].(string)+"/movimentacoes",
		`{"dataMovimento":"`+dataMovimento+`","texto":"Intimação para manifestar em 5 dias"}`)
	if st != http.StatusCreated {
		t.Fatalf("lançar movimentação = %d %v", st, m)
	}
	return m["id"].(string)
}

func jobsDeLeitura(t *testing.T, c caixa, movimentacao string) int {
	t.Helper()
	var n int
	err := c.pool.QueryRow(t.Context(), `SELECT count(*) FROM river_job WHERE kind = 'movimentacao.ler' AND args->>'movimentacao_id' = $1`,
		movimentacao).Scan(&n)
	if err != nil {
		t.Fatal(err)
	}
	return n
}

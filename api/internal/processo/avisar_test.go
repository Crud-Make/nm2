package processo

import (
	"net/http"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

// Spec 026, cenários 9 e 10: avisos de prazo (3 dias úteis antes e no dia), cumprir e processo parado.

type avisoLido struct {
	tipo, gravidade, titulo, status string
}

func avisosDo(t *testing.T, c caixa, tenant pgtype.UUID, tipo string) []avisoLido {
	t.Helper()
	linhas, err := c.pool.Query(t.Context(),
		`SELECT tipo, gravidade, titulo, status FROM avisos WHERE tenant_id = $1 AND tipo = $2 ORDER BY criado_em, id`, tenant, tipo)
	if err != nil {
		t.Fatal(err)
	}
	defer linhas.Close()
	var avisos []avisoLido
	for linhas.Next() {
		var a avisoLido
		if err := linhas.Scan(&a.tipo, &a.gravidade, &a.titulo, &a.status); err != nil {
			t.Fatal(err)
		}
		avisos = append(avisos, a)
	}
	if err := linhas.Err(); err != nil {
		t.Fatal(err)
	}
	return avisos
}

// avisar roda o job ao meio-dia de São Paulo do dia pedido.
func avisar(t *testing.T, c caixa, dia string) {
	t.Helper()
	d, err := time.ParseInLocation(time.DateOnly, dia, fusoSP)
	if err != nil {
		t.Fatal(err)
	}
	if err := Avisar(t.Context(), c.pool, d.Add(12*time.Hour)); err != nil {
		t.Fatal(err)
	}
}

func TestAvisar_PrazoTresDiasUteisAntesNoDiaECumprir(t *testing.T) {
	pool := testebanco.Pool(t)
	tenant := novoTenant(t, pool)
	c := novaCaixa(t, pool, map[string]pgtype.UUID{"a": tenant})
	mov := movimentacaoManual(t, c, "a", "2026-10-28")
	_, pz := c.pedir(t, "a", http.MethodPut, "/v1/movimentacoes/"+mov+"/prazo", `{"dias":5,"corrido":false}`) // vence 05/11

	avisar(t, c, "2026-10-29")
	if a := avisosDo(t, c, tenant, "prazo_vencendo"); len(a) != 0 {
		t.Fatalf("a 4 dias úteis já avisou: %v", a)
	}
	avisar(t, c, "2026-11-02")
	avisar(t, c, "2026-11-02") // repetir no mesmo dia não duplica
	a := avisosDo(t, c, tenant, "prazo_vencendo")
	if len(a) != 1 || a[0].titulo != "Prazo vence em 3 dias úteis" || a[0].gravidade != "atencao" {
		t.Fatalf("3 dias úteis antes = %v, quero um aviso de atenção", a)
	}
	avisar(t, c, "2026-11-05")
	a = avisosDo(t, c, tenant, "prazo_vencendo")
	if len(a) != 2 || a[0].status != "resolvido" || a[1].titulo != "Prazo vence hoje" || a[1].gravidade != "critico" || a[1].status != "aberto" {
		t.Fatalf("no dia = %v, quero o de antes resolvido e o do dia crítico aberto", a)
	}
	var tipos string
	err := c.pool.QueryRow(t.Context(), `SELECT string_agg(dados->>'tipo', ',' ORDER BY criado_em, id) FROM eventos
		WHERE tenant_id = $1 AND nome = $2 AND dados->>'prazoId' = $3`, tenant, string(EventoPrazoVencendo), pz["id"]).Scan(&tipos)
	if err != nil || tipos != "antes,no_dia" {
		t.Errorf("%s no barramento = %q %v, quero um do antes e um do dia", EventoPrazoVencendo, tipos, err)
	}

	conferirCumprir(t, c, tenant, pz["id"].(string), mov)
}

// conferirCumprir: cumprir fecha o aviso e repetir não muda a data (cenário 9).
func conferirCumprir(t *testing.T, c caixa, tenant pgtype.UUID, prazo, mov string) {
	t.Helper()
	st, cumprido := c.pedir(t, "a", http.MethodPost, "/v1/prazos/"+prazo+"/cumprir", "")
	if st != 200 || cumprido["cumpridoEm"] == nil {
		t.Fatalf("cumprir = %d %v", st, cumprido)
	}
	if a := avisosDo(t, c, tenant, "prazo_vencendo"); a[len(a)-1].status != "resolvido" {
		t.Errorf("cumprir não fechou o aviso: %v", a)
	}
	_, deNovo := c.pedir(t, "a", http.MethodPost, "/v1/prazos/"+prazo+"/cumprir", "")
	if deNovo["cumpridoEm"] != cumprido["cumpridoEm"] {
		t.Errorf("cumprir de novo mudou a data: %v -> %v", cumprido["cumpridoEm"], deNovo["cumpridoEm"])
	}
	if _, f := c.pedir(t, "a", http.MethodGet, "/v1/movimentacoes/"+mov, ""); f["prazo"].(map[string]any)["cumpridoEm"] == nil {
		t.Errorf("movimentação sem o prazo cumprido: %v", f)
	}
}

func TestAvisar_ProcessoParadoUmAvisoEnquantoParado(t *testing.T) {
	pool := testebanco.Pool(t)
	tenant := novoTenant(t, pool)
	c := novaCaixa(t, pool, map[string]pgtype.UUID{"a": tenant})
	antiga := HojeSP(time.Now()).AddDate(0, 0, -40).Format(time.DateOnly)
	_, ativo := c.pedir(t, "a", http.MethodPost, "/v1/processos", `{"numeroCnj":"`+cnjTJSP+`"}`)
	_, suspenso := c.pedir(t, "a", http.MethodPost, "/v1/processos", `{"numeroCnj":"50012341720234047100","situacao":"suspenso"}`)
	for _, p := range []map[string]any{ativo, suspenso} {
		if st, _ := c.pedir(t, "a", http.MethodPost, "/v1/processos/"+p["id"].(string)+"/movimentacoes",
			`{"dataMovimento":"`+antiga+`","texto":"Juntada de petição"}`); st != http.StatusCreated {
			t.Fatalf("lançar = %d", st)
		}
	}
	if _, lista := c.pedir(t, "a", http.MethodGet, "/v1/processos?parado=true", ""); len(lista["itens"].([]any)) != 1 {
		t.Errorf("filtro parado = %v, quero só o ativo", lista)
	}
	for range 2 {
		if err := Avisar(t.Context(), pool, time.Now()); err != nil {
			t.Fatal(err)
		}
	}
	a := avisosDo(t, c, tenant, "processo_parado")
	if len(a) != 1 || a[0].titulo != "Processo parado há 40 dias" {
		t.Fatalf("parado = %v, quero um aviso só do ativo", a)
	}
	hoje := HojeSP(time.Now()).Format(time.DateOnly)
	c.pedir(t, "a", http.MethodPost, "/v1/processos/"+ativo["id"].(string)+"/movimentacoes", `{"dataMovimento":"`+hoje+`","texto":"Despacho"}`)
	if a = avisosDo(t, c, tenant, "processo_parado"); a[0].status != "resolvido" {
		t.Errorf("movimentação nova não fechou o aviso de parado: %v", a)
	}
}

func TestProcessos_FiltrosDaLista(t *testing.T) {
	pool := testebanco.Pool(t)
	tenant := novoTenant(t, pool)
	c := novaCaixa(t, pool, map[string]pgtype.UUID{"a": tenant})
	ana := novoContato(t, pool, tenant, "Ana")
	c.pedir(t, "a", http.MethodPost, "/v1/processos", `{"numeroCnj":"`+cnjTJSP+`","contatoId":"`+ana+`","parteContraria":"Banco Azul"}`)
	c.pedir(t, "a", http.MethodPost, "/v1/processos", `{"numeroCnj":"50012341720234047100","situacao":"arquivado"}`)
	casos := map[string]int{
		"": 2, "?situacao=arquivado": 1, "?semCliente=true": 1, "?contato=" + ana: 1,
		"?busca=0001234-71": 1, "?busca=azul": 1, "?busca=nada": 0,
		"?busca=an%C3%A1": 1, "?busca=da": 0, // nome do cliente, sem acento; ligação sozinha não traz a lista toda
		"?busca=%25": 0, "?busca=_": 0, "?busca=%5C": 0, // curinga do ILIKE é texto: sem % nem _ na parte, nada
	}
	for filtro, quero := range casos {
		st, lista := c.pedir(t, "a", http.MethodGet, "/v1/processos"+filtro, "")
		if itens, _ := lista["itens"].([]any); st != 200 || len(itens) != quero {
			t.Errorf("lista%s = %d %v, quero %d", filtro, st, lista, quero)
		}
	}
	for _, filtro := range []string{"?situacao=perdido", "?parado=talvez", "?contato=x", "?depois=adulterado"} {
		if st, _ := c.pedir(t, "a", http.MethodGet, "/v1/processos"+filtro, ""); st != http.StatusBadRequest {
			t.Errorf("filtro %s = %d, quero 400", filtro, st)
		}
	}
}

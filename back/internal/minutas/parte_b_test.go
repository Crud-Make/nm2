package minutas

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/back/internal/plataforma/ia/iateste"
)

// Parte (b) da spec 019: sugestão, habilidades e lote, contra Postgres de verdade.

func TestSugestaoAnonimizaESomaCusto(t *testing.T) {
	roteiro := append(redacao("Minuta"),
		iateste.Passo{Resposta: ia.Resposta{Texto: "[NOME_0001] sofreu dano grave.", Uso: ia.Uso{Entrada: 10, Saida: 5, CustoCentavos: 1.5}}},
		iateste.Falha(ia.ErrIndisponivel))
	e := novoAmbiente(t, roteiro...)
	m := e.pedir(t, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c50")
	caminho := "/v1/minutas/" + m.ID + "/sugestao"
	corpo := `{"trecho":"` + nomeCliente + ` sofreu danos.","acao":"fortalecer"}`
	if resp := e.chamar(t, "POST", caminho, "sessao-a", corpo); resp.Code != http.StatusConflict {
		t.Errorf("sugerir em gerando = %d, quero 409", resp.Code)
	}
	e.gerar(t, m.ID)
	antes := e.ver(t, m.ID)
	resp := e.chamar(t, "POST", caminho, "sessao-a", corpo)
	var s struct{ Texto string }
	_ = json.Unmarshal(resp.Body.Bytes(), &s)
	if resp.Code != http.StatusOK || s.Texto != nomeCliente+" sofreu dano grave." {
		t.Fatalf("sugerir = %d %s", resp.Code, resp.Body)
	}
	pedidos := e.falso.Pedidos()
	if strings.Contains(pedidos[len(pedidos)-1].Mensagens[0].Texto, nomeCliente) {
		t.Error("o nome do cliente saiu para a IA")
	}
	v := e.ver(t, m.ID)
	if v.TokensEntrada-antes.TokensEntrada != 10 || v.TokensSaida-antes.TokensSaida != 5 || v.CustoCentavos-antes.CustoCentavos != 1.5 {
		t.Errorf("a sugestão somou %d/%d/%v", v.TokensEntrada-antes.TokensEntrada, v.TokensSaida-antes.TokensSaida, v.CustoCentavos-antes.CustoCentavos)
	}
	if resp := e.chamar(t, "POST", caminho, "sessao-a", corpo); resp.Code != http.StatusServiceUnavailable || !strings.Contains(resp.Body.String(), "detail") {
		t.Errorf("ia fora = %d %s", resp.Code, resp.Body)
	}
	if resp := e.chamar(t, "POST", caminho, "sessao-a", `{"trecho":"x","acao":"apagar"}`); resp.Code != http.StatusUnprocessableEntity {
		t.Errorf("acao fora da lista = %d", resp.Code)
	}
	if resp := e.chamar(t, "POST", caminho, "sessao-b", corpo); resp.Code != http.StatusNotFound {
		t.Errorf("B sugerindo na minuta de A = %d", resp.Code)
	}
}

func TestHabilidadesCicloEEntreTenants(t *testing.T) {
	e := novoAmbiente(t)
	resp := e.chamar(t, "POST", "/v1/habilidades", "sessao-a", `{"nome":"Linguagem","texto":"Frases curtas"}`)
	var h habilidadeJSON
	_ = json.Unmarshal(resp.Body.Bytes(), &h)
	if resp.Code != http.StatusCreated || !h.Ativa {
		t.Fatalf("criar = %d %s", resp.Code, resp.Body)
	}
	if resp := e.chamar(t, "POST", "/v1/habilidades", "sessao-a", `{"nome":"","texto":"x"}`); resp.Code != http.StatusUnprocessableEntity {
		t.Errorf("nome vazio = %d", resp.Code)
	}
	editar := `{"nome":"Tom","texto":"Formal","ativa":true}`
	if resp := e.chamar(t, "PUT", "/v1/habilidades/"+h.ID, "sessao-b", editar); resp.Code != http.StatusNotFound {
		t.Errorf("B editando de A = %d", resp.Code)
	}
	if resp := e.chamar(t, "DELETE", "/v1/habilidades/"+h.ID, "sessao-b", ""); resp.Code != http.StatusNotFound {
		t.Errorf("B desativando de A = %d", resp.Code)
	}
	if resp := e.chamar(t, "PUT", "/v1/habilidades/"+h.ID, "sessao-a", editar); resp.Code != http.StatusOK || !strings.Contains(resp.Body.String(), "Formal") {
		t.Errorf("editar = %d %s", resp.Code, resp.Body)
	}
	for range 2 {
		if resp := e.chamar(t, "DELETE", "/v1/habilidades/"+h.ID, "sessao-a", ""); resp.Code != http.StatusNoContent {
			t.Errorf("desativar = %d", resp.Code)
		}
	}
	if b := e.chamar(t, "GET", "/v1/habilidades", "sessao-b", "").Body.String(); strings.Contains(b, h.ID) {
		t.Error("B listou a habilidade de A")
	}
}

func TestLoteMoldeEAprovar(t *testing.T) {
	e := novoAmbiente(t, redacao("Molde")...)
	outro := novoContato(t, e, e.a.tenant)
	corpo := `{"contatoIds":["` + e.a.contato.String() + `","` + outro.String() + `"],"titulo":"Revisional","instrucao":"",` +
		`"chaveIdempotencia":"0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c51"}`
	um, dois := e.lote(t, "POST", "/v1/lotes", corpo, http.StatusAccepted), e.lote(t, "POST", "/v1/lotes", corpo, http.StatusAccepted)
	if um.ID != dois.ID || len(um.Minutas) != 1 || um.Minutas[0].ID != um.MoldeMinutaID || um.Minutas[0].LoteID != um.ID {
		t.Fatalf("lote repetido ou sem só o molde: %+v / %+v", um, dois)
	}
	if n := e.contar(t, "SELECT count(*) FROM river_job WHERE kind = 'minutas.gerar' AND args->>'tenant_id' = $1", e.a.tenant.String()); n != 1 {
		t.Errorf("jobs = %d, quero só o do molde", n)
	}
	aprovar := "/v1/lotes/" + um.ID + "/aprovar-molde"
	e.lote(t, "POST", aprovar, "", http.StatusConflict)
	e.gerar(t, um.MoldeMinutaID)
	l := e.lote(t, "POST", aprovar, "", http.StatusAccepted)
	if l.Estado != LoteGerando || len(l.Minutas) != 2 {
		t.Fatalf("aprovado = %+v", l)
	}
	if l2 := e.lote(t, "POST", aprovar, "", http.StatusAccepted); len(l2.Minutas) != 2 {
		t.Errorf("aprovar de novo criou mais: %d", len(l2.Minutas))
	}
	if n := e.contar(t, "SELECT count(*) FROM river_job WHERE kind = 'minutas.gerar' AND args->>'tenant_id' = $1", e.a.tenant.String()); n != 2 {
		t.Errorf("jobs = %d, quero 2", n)
	}
	for _, c := range [][2]string{{"GET", ""}, {"POST", "/aprovar-molde"}} {
		if resp := e.chamar(t, c[0], "/v1/lotes/"+um.ID+c[1], "sessao-b", ""); resp.Code != http.StatusNotFound {
			t.Errorf("B em %s lote de A = %d", c[0], resp.Code)
		}
	}
	corpoB := strings.Replace(corpo, "8c51", "8c52", 1)
	if resp := e.chamar(t, "POST", "/v1/lotes", "sessao-b", corpoB); resp.Code != http.StatusNotFound {
		t.Errorf("B pedindo lote com contatos de A = %d", resp.Code)
	}
}

// Refazer uma minuta de lote já concluído volta o lote a gerando.
func TestLoteReabreAoTentarDeNovo(t *testing.T) {
	e := novoAmbiente(t, redacao("Molde")...)
	outro := novoContato(t, e, e.a.tenant)
	corpo := `{"contatoIds":["` + e.a.contato.String() + `","` + outro.String() + `"],"titulo":"Revisional","instrucao":"",` +
		`"chaveIdempotencia":"0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c53"}`
	um := e.lote(t, "POST", "/v1/lotes", corpo, http.StatusAccepted)
	e.gerar(t, um.MoldeMinutaID)
	l := e.lote(t, "POST", "/v1/lotes/"+um.ID+"/aprovar-molde", "", http.StatusAccepted)
	outra := l.Minutas[1].ID
	if _, err := e.pool.Exec(t.Context(), `WITH mi AS (UPDATE minutas SET estado = 'falhou' WHERE id = $1)
		UPDATE lotes_minuta SET estado = 'concluido' WHERE id = $2`, outra, um.ID); err != nil {
		t.Fatal(err)
	}
	if resp := e.chamar(t, "POST", "/v1/minutas/"+outra+"/tentar-de-novo", "sessao-a", ""); resp.Code != http.StatusAccepted {
		t.Fatalf("tentar de novo = %d %s", resp.Code, resp.Body)
	}
	if l := e.lote(t, "GET", "/v1/lotes/"+um.ID, "", http.StatusOK); l.Estado != LoteGerando {
		t.Errorf("minuta refeita deixou o lote em %s, quero gerando", l.Estado)
	}
}

func (e ambiente) lote(t *testing.T, metodo, caminho, corpo string, quero int) Lote {
	t.Helper()
	resp := e.chamar(t, metodo, caminho, "sessao-a", corpo)
	if resp.Code != quero {
		t.Fatalf("%s %s = %d %s, quero %d", metodo, caminho, resp.Code, resp.Body, quero)
	}
	var l Lote
	_ = json.Unmarshal(resp.Body.Bytes(), &l)
	return l
}

func novoContato(t *testing.T, e ambiente, tenant pgtype.UUID) pgtype.UUID {
	t.Helper()
	var id pgtype.UUID
	err := e.pool.QueryRow(t.Context(), `INSERT INTO contatos (tenant_id, canal, id_externo, nome)
		VALUES ($1, 'whatsapp', uuidv7()::text, 'Outro') RETURNING id`, tenant).Scan(&id)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

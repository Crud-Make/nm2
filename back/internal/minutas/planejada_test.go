package minutas

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/Crud-Make/nm2/back/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/back/internal/plataforma/ia/iateste"
)

const roteiroGerado = `[{"tipo":"secao","titulo":"Dos fatos de [NOME_0001]"},{"tipo":"pedido","titulo":"Pagamento dos aluguéis"}]`

// passosPlanejada: fatos, estrutura e o roteiro; depois de aprovar, só a redação.
func passosPlanejada() []iateste.Passo {
	p := etapasAte(ia.Resposta{Texto: roteiroGerado, Uso: ia.Uso{Entrada: 100, Saida: 10, CustoCentavos: 0.5}})
	return append(p, iateste.Passo{Resposta: ia.Resposta{Texto: "# Petição\n\nTexto.", Uso: ia.Uso{Entrada: 300, Saida: 30, CustoCentavos: 1}}})
}

// pedirCom faz o POST com as opções da 056 e devolve a minuta.
func (e ambiente) pedirCom(t *testing.T, chave string, extra map[string]any) Minuta {
	t.Helper()
	corpo := map[string]any{"contatoId": e.a.contato.String(), "titulo": "Petição inicial", "instrucao": "Cobrança",
		"documentoIds": []string{}, "chaveIdempotencia": chave}
	for k, v := range extra {
		corpo[k] = v
	}
	b, _ := json.Marshal(corpo)
	resp := e.chamar(t, http.MethodPost, "/v1/minutas", "sessao-a", string(b))
	if resp.Code != http.StatusAccepted {
		t.Fatalf("pedir = %d %s", resp.Code, resp.Body)
	}
	var m Minuta
	_ = json.Unmarshal(resp.Body.Bytes(), &m)
	return m
}

func (e ambiente) roteiro(t *testing.T, metodo, caminho, cookie, corpo string, quero int) Roteiro {
	t.Helper()
	resp := e.chamar(t, metodo, caminho, cookie, corpo)
	if resp.Code != quero {
		t.Fatalf("%s %s = %d %s, quero %d", metodo, caminho, resp.Code, resp.Body, quero)
	}
	var r Roteiro
	_ = json.Unmarshal(resp.Body.Bytes(), &r)
	return r
}

func (e ambiente) jobsGerar(t *testing.T) int {
	t.Helper()
	return e.contar(t, "SELECT count(*) FROM river_job WHERE kind = 'minutas.gerar' AND args->>'tenant_id' = $1", e.a.tenant.String())
}

// Spec 056, item 7: a Instantânea com cada esforço manda o modelo e o effort certos em todas as etapas.
func TestInstantaneaPorEsforco(t *testing.T) {
	casos := []struct{ esforco, modelo, effort, chave string }{
		{EsforcoRapido, ia.ModeloRapido, ia.EsforcoBaixo, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e9001"},
		{EsforcoEquilibrado, ia.ModeloConversa, ia.EsforcoMedio, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e9002"},
		{EsforcoProfundo, ia.ModeloConversa, ia.EsforcoAlto, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e9003"},
	}
	for _, c := range casos {
		e := novoAmbiente(t, redacao("# Peça")...)
		m := e.pedirCom(t, c.chave, map[string]any{"esforco": c.esforco, "tamanho": TamanhoCurto})
		if m.Esforco != c.esforco || m.Tamanho != TamanhoCurto || m.Planejamento != PlanejamentoInstantanea {
			t.Fatalf("minuta = %+v", m)
		}
		e.gerar(t, m.ID)
		pedidos := e.falso.Pedidos()
		for _, p := range pedidos {
			if p.Modelo != c.modelo || p.Esforco != c.effort {
				t.Errorf("%s: pedido com %s/%s", c.esforco, p.Modelo, p.Esforco)
			}
		}
		if r := pedidos[2]; !strings.Contains(r.Estavel, "curta e direta") || (c.esforco == EsforcoProfundo) != (r.MaxTokens == 32000) {
			t.Errorf("%s: redação com teto %d e regra %q", c.esforco, r.MaxTokens, r.Estavel)
		}
		if e.ver(t, m.ID).Estado != EstadoPronta {
			t.Errorf("%s: não ficou pronta", c.esforco)
		}
	}
}

// Spec 056, item 9 e cenário 33: a Planejada para no roteiro com aviso; a edição exige a versão; aprovar (duas vezes)
// enfileira só a redação uma vez, com o evento uma vez; sem aprovar, não gera sozinha.
func TestPlanejadaRoteiroAprovarERedigir(t *testing.T) {
	e := novoAmbiente(t, passosPlanejada()...)
	m := e.pedirCom(t, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e9010", map[string]any{"planejamento": PlanejamentoPlanejada})
	e.gerar(t, m.ID)
	if v := e.ver(t, m.ID); v.Estado != EstadoAguardandoRoteiro || v.VersaoAtual != 0 || v.Etapa != "" {
		t.Fatalf("depois da geração = %+v, quero aguardando_roteiro", v)
	}
	base := "/v1/minutas/" + m.ID + "/roteiro"
	r := e.roteiro(t, http.MethodGet, base, "sessao-a", "", http.StatusOK)
	if r.Versao != 1 || len(r.Itens) != 2 || r.Itens[0].Titulo != "Dos fatos de "+nomeCliente || r.AprovadoEm != nil {
		t.Fatalf("roteiro = %+v", r)
	}
	if n := e.contar(t, `SELECT count(*) FROM avisos WHERE tenant_id = $1 AND tipo = 'roteiro_pronto' AND ref_id = $2`, e.a.tenant, m.ID); n != 1 {
		t.Errorf("avisos roteiro_pronto = %d, quero 1", n)
	}
	e.gerar(t, m.ID) // abandonada: o job repetido não gera sozinho
	if len(e.falso.Pedidos()) != 3 || e.ver(t, m.ID).Estado != EstadoAguardandoRoteiro {
		t.Fatal("sem aprovar, a geração andou")
	}

	editarEAprovar(t, e, base)
	conferirRedacaoDoRoteiro(t, e, m.ID)
}

// editarEAprovar: a edição exige a versão atual; aprovar duas vezes enfileira e publica uma vez só.
func editarEAprovar(t *testing.T, e ambiente, base string) {
	t.Helper()
	id := strings.TrimSuffix(strings.TrimPrefix(base, "/v1/minutas/"), "/roteiro")
	editado := `{"versao":1,"itens":[{"id":"i2","tipo":"pedido","titulo":"Pagamento dos aluguéis"},{"id":"n1","tipo":"tese","titulo":"Mora desde março"}]}`
	if r := e.roteiro(t, http.MethodPut, base, "sessao-a", editado, http.StatusOK); r.Versao != 2 {
		t.Fatalf("editar = %+v", r)
	}
	e.roteiro(t, http.MethodPut, base, "sessao-a", editado, http.StatusConflict)
	e.roteiro(t, http.MethodPut, base, "sessao-a", `{"versao":2,"itens":[{"id":"a","tipo":"capitulo","titulo":"x"}]}`, http.StatusUnprocessableEntity)
	e.roteiro(t, http.MethodPost, base+"/aprovar", "sessao-a", `{"versao":1}`, http.StatusConflict)

	jobs := e.jobsGerar(t)
	for range 2 {
		resp := e.chamar(t, http.MethodPost, base+"/aprovar", "sessao-a", `{"versao":2}`)
		var a Minuta
		_ = json.Unmarshal(resp.Body.Bytes(), &a)
		if resp.Code != http.StatusOK || a.Estado != EstadoGerando || a.RoteiroAprovado == nil {
			t.Fatalf("aprovar = %d %s", resp.Code, resp.Body)
		}
	}
	if n := e.jobsGerar(t); n != jobs+1 {
		t.Errorf("jobs depois de aprovar 2x = %d, quero %d", n, jobs+1)
	}
	if n := e.eventos(t, "minuta.roteiro_aprovado.v1", id); n != 1 {
		t.Errorf("eventos roteiro_aprovado = %d, quero 1", n)
	}
	e.roteiro(t, http.MethodPut, base, "sessao-a", strings.Replace(editado, `"versao":1`, `"versao":2`, 1), http.StatusConflict)
}

// conferirRedacaoDoRoteiro: depois de aprovar, só a redação roda, com o roteiro editado, e o custo soma.
func conferirRedacaoDoRoteiro(t *testing.T, e ambiente, id string) {
	t.Helper()
	e.gerar(t, id)
	pedidos := e.falso.Pedidos()
	if len(pedidos) != 4 {
		t.Fatalf("chamadas = %d, quero 3 + só a redação", len(pedidos))
	}
	texto := pedidos[3].Mensagens[0].Texto
	if !strings.Contains(texto, "Tese: Mora desde março") || strings.Contains(texto, "Dos fatos de") || strings.Contains(texto, nomeCliente) {
		t.Errorf("redação não seguiu o roteiro aprovado (ou vazou o nome): %s", texto)
	}
	v := e.ver(t, id)
	if v.Estado != EstadoPronta || v.VersaoAtual != 1 || v.TokensEntrada != 1900 || v.CustoCentavos != 2 {
		t.Errorf("pronta = %+v, quero tokens e custo das quatro etapas", v)
	}
}

// 056-A1: sigilosa não abre o aviso do roteiro; lote com planejada é 422; outro tenant vê 404 em tudo.
func TestPlanejadaSigilosaLoteETenant(t *testing.T) {
	e := novoAmbiente(t, passosPlanejada()...)
	m := e.pedirCom(t, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e9020", map[string]any{"planejamento": PlanejamentoPlanejada, "sigilosa": true})
	e.gerar(t, m.ID)
	if n := e.contar(t, `SELECT count(*) FROM avisos WHERE tenant_id = $1 AND tipo = 'roteiro_pronto'`, e.a.tenant); n != 0 {
		t.Errorf("sigilosa abriu %d aviso(s)", n)
	}
	base := "/v1/minutas/" + m.ID + "/roteiro"
	e.roteiro(t, http.MethodGet, base, "sessao-b", "", http.StatusNotFound)
	e.roteiro(t, http.MethodPut, base, "sessao-b", `{"versao":1,"itens":[{"id":"a","tipo":"tese","titulo":"x"}]}`, http.StatusNotFound)
	e.roteiro(t, http.MethodPost, base+"/aprovar", "sessao-b", `{"versao":1}`, http.StatusNotFound)
	e.roteiro(t, http.MethodGet, base, "sessao-a", "", http.StatusOK)

	outro := novoContato(t, e, e.a.tenant)
	lote := `{"contatoIds":["` + e.a.contato.String() + `","` + outro.String() + `"],"titulo":"Revisional","instrucao":"",` +
		`"chaveIdempotencia":"0192b6a0-7c1e-7e4f-9a55-3b9d1f2e9021","planejamento":"planejada"}`
	e.lote(t, http.MethodPost, "/v1/lotes", lote, http.StatusUnprocessableEntity)

	inst := e.pedirCom(t, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e9022", nil)
	e.roteiro(t, http.MethodGet, "/v1/minutas/"+inst.ID+"/roteiro", "sessao-a", "", http.StatusNotFound)
	resp := e.chamar(t, http.MethodPost, "/v1/minutas", "sessao-a", `{"contatoId":"`+e.a.contato.String()+
		`","titulo":"x","instrucao":"","documentoIds":[],"chaveIdempotencia":"0192b6a0-7c1e-7e4f-9a55-3b9d1f2e9023","esforco":"maximo"}`)
	if resp.Code != http.StatusUnprocessableEntity {
		t.Errorf("esforço fora da lista = %d, quero 422", resp.Code)
	}
}

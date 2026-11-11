package minutas

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/Crud-Make/nm2/back/internal/plataforma/ia/iateste"
)

// propostas é a saída JSON do chat do documento com duas alterações no parágrafo 2 e uma no 3.
const propostas = `{"resposta": "Propus três ajustes.", "alteracoes": [
{"paragrafo": 2, "antes": "deve aluguéis", "depois": "deve os aluguéis vencidos"},
{"paragrafo": 2, "antes": "O réu", "depois": "O locatário"},
{"paragrafo": 3, "antes": "art. 186 do Código Civil", "depois": "art. 186 do CC"}]}`

func (e ambiente) decidir(t *testing.T, caminho, decisao string, quero int) map[string]json.RawMessage {
	t.Helper()
	r := e.chamar(t, http.MethodPut, caminho, "sessao-a", `{"decisao":"`+decisao+`"}`)
	if r.Code != quero {
		t.Fatalf("decidir %s = %d %s, quero %d", decisao, r.Code, r.Body, quero)
	}
	var saida map[string]json.RawMessage
	_ = json.Unmarshal(r.Body.Bytes(), &saida)
	return saida
}

// minutaComChatDoDocumento gera a minuta (com uma citação que o acervo vazio não acha) e roda uma resposta do chat
// do documento com as propostas.
func minutaComChatDoDocumento(t *testing.T) (ambiente, Minuta, Conversa) {
	e := novoAmbiente(t, append(redacao("# DOS FATOS\nO réu deve aluguéis.\nNos termos do art. 186 do Código Civil."),
		iateste.Texto(propostas))...)
	m := e.pedir(t, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2ee001")
	e.mandar(t, m.ID, "Antes de pronta", "0192b6a0-7c1e-7e4f-9a55-3b9d1f2ee002", http.StatusConflict)
	e.gerar(t, m.ID)
	e.mandar(t, m.ID, "Melhore o parágrafo dos fatos", "0192b6a0-7c1e-7e4f-9a55-3b9d1f2ee003", http.StatusAccepted)
	e.responderChat(t, m.ID)
	return e, m, e.conversa(t, m.ID, "sessao-a", http.StatusOK)
}

// Spec 056, item 23: a geração confere as citações antes de gravar a versão 1 e marca [CONFERIR] no que não achou.
func TestGeracaoConfereCitacoes(t *testing.T) {
	e, m, _ := minutaComChatDoDocumento(t)
	if v := e.ver(t, m.ID); !strings.Contains(string(v.Conteudo), "art. 186 do Código Civil [CONFERIR]") {
		t.Errorf("versão 1 sem a marca: %s", v.Conteudo)
	}
	var c CitacoesDaVersao
	r := e.chamar(t, http.MethodGet, "/v1/minutas/"+m.ID+"/citacoes", "sessao-a", "")
	if _ = json.Unmarshal(r.Body.Bytes(), &c); r.Code != http.StatusOK || c.Versao != 1 || len(c.Itens) != 1 || c.Itens[0].Estado != CitacaoConferir {
		t.Fatalf("citações = %d %+v", r.Code, c)
	}
	if r := e.chamar(t, http.MethodPost, "/v1/minutas/"+m.ID+"/citacoes/conferir", "sessao-a", `{"versaoBase":9}`); r.Code != http.StatusConflict {
		t.Errorf("conferir com versão velha = %d", r.Code)
	}
	r = e.chamar(t, http.MethodPost, "/v1/minutas/"+m.ID+"/citacoes/conferir", "sessao-a", `{"versaoBase":1}`)
	if r.Code != http.StatusOK || !strings.Contains(r.Body.String(), `"versaoAtual":2`) {
		t.Fatalf("conferir = %d %s", r.Code, r.Body)
	}
	if v := e.ver(t, m.ID); strings.Count(string(v.Conteudo), marcaConferir) != 1 {
		t.Errorf("conferir de novo duplicou a marca: %s", v.Conteudo)
	}
	for _, caminho := range []string{"/citacoes", "/alteracoes"} {
		if r := e.chamar(t, http.MethodGet, "/v1/minutas/"+m.ID+caminho, "sessao-b", ""); r.Code != http.StatusNotFound {
			t.Errorf("outro tenant em %s = %d", caminho, r.Code)
		}
		if r := e.chamar(t, http.MethodGet, "/v1/minutas/"+m.ID+caminho, "", ""); r.Code != http.StatusUnauthorized {
			t.Errorf("sem sessão em %s = %d", caminho, r.Code)
		}
	}
}

// Spec 056, item 22: a IA recebe o documento tarjado e numerado; as alterações nascem pendentes na resposta; aceitar
// grava versão nova e publica o evento; repetir dá o mesmo; a outra pendente com o trecho mudado vence.
func TestChatDoDocumentoAceitarERecusar(t *testing.T) {
	e, m, c := minutaComChatDoDocumento(t)
	p := e.falso.Pedidos()[len(e.falso.Pedidos())-1]
	if !strings.Contains(p.Estavel, "[2] O réu deve aluguéis.") || !strings.Contains(p.Estavel, `"alteracoes"`) {
		t.Fatalf("pedido sem o documento numerado: %s", p.Estavel)
	}
	alts := c.Mensagens[len(c.Mensagens)-1].Alteracoes
	if len(alts) != 3 || alts[0].Estado != AlteracaoPendente || alts[0].VersaoBase != 1 {
		t.Fatalf("alterações = %+v", alts)
	}
	base := "/v1/minutas/" + m.ID + "/alteracoes/"
	e.decidir(t, base+alts[2].ID, "talvez", http.StatusUnprocessableEntity)
	e.decidir(t, base+alts[2].ID, DecisaoRecusar, http.StatusOK)
	e.decidir(t, base+alts[2].ID, DecisaoAceitar, http.StatusConflict)
	if s := e.decidir(t, base+alts[0].ID, DecisaoAceitar, http.StatusOK); string(s["versaoAtual"]) != "2" {
		t.Fatalf("aceitar = %+v", s)
	}
	e.decidir(t, base+alts[0].ID, DecisaoAceitar, http.StatusOK)
	if v := e.ver(t, m.ID); v.VersaoAtual != 2 || !strings.Contains(string(v.Conteudo), "deve os aluguéis vencidos") {
		t.Fatalf("versão nova = %d %s", v.VersaoAtual, v.Conteudo)
	}
	if n := e.eventos(t, "minuta.alteracao_aceita.v1", alts[0].ID); n != 1 {
		t.Errorf("evento = %d", n)
	}
	var lista struct{ Itens []AlteracaoMinuta }
	_ = json.Unmarshal(e.chamar(t, http.MethodGet, "/v1/minutas/"+m.ID+"/alteracoes", "sessao-a", "").Body.Bytes(), &lista)
	estados := map[string]string{}
	for _, a := range lista.Itens {
		estados[a.ID] = a.Estado + ":" + string(rune('0'+a.VersaoBase))
	}
	if estados[alts[1].ID] != "pendente:2" || estados[alts[2].ID] != "recusada:1" {
		t.Errorf("as outras = %+v", estados)
	}
	salvar := `{"conteudo":{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"Outro"}]}]},"versaoBase":2}`
	if r := e.chamar(t, http.MethodPut, "/v1/minutas/"+m.ID+"/conteudo", "sessao-a", salvar); r.Code != http.StatusOK {
		t.Fatalf("salvar = %d", r.Code)
	}
	e.decidir(t, base+alts[1].ID, DecisaoAceitar, http.StatusConflict)
	if n := e.contar(t, "SELECT count(*) FROM alteracoes_minuta WHERE estado = 'vencida' AND id = $1", alts[1].ID); n != 1 {
		t.Error("a alteração de versão velha não venceu")
	}
}

// Spec 056, item 22: aceitar todas grava uma versão só com as alterações em ordem.
func TestChatDoDocumentoAceitarTodas(t *testing.T) {
	e, m, _ := minutaComChatDoDocumento(t)
	r := e.chamar(t, http.MethodPost, "/v1/minutas/"+m.ID+"/alteracoes/decidir-todas", "sessao-a", `{"decisao":"aceitar"}`)
	if r.Code != http.StatusOK || !strings.Contains(r.Body.String(), `"decididas":3`) || !strings.Contains(r.Body.String(), `"versaoAtual":2`) {
		t.Fatalf("todas = %d %s", r.Code, r.Body)
	}
	if v := e.ver(t, m.ID); !strings.Contains(string(v.Conteudo), "O locatário deve os aluguéis vencidos.") || !strings.Contains(string(v.Conteudo), "art. 186 do CC") {
		t.Errorf("versão = %s", v.Conteudo)
	}
	r = e.chamar(t, http.MethodPost, "/v1/minutas/"+m.ID+"/alteracoes/decidir-todas", "sessao-a", `{"decisao":"recusar"}`)
	if r.Code != http.StatusOK || !strings.Contains(r.Body.String(), `"decididas":0`) {
		t.Errorf("recusar sem pendentes = %d %s", r.Code, r.Body)
	}
}

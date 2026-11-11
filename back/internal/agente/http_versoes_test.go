package agente

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/Crud-Make/nm2/back/nicho/advocacia"
)

const instrucoesNovas = "Atenda com cordialidade e peça o número do processo."

func rascunho(instrucoes string, palavras ...string) string {
	corpo, _ := json.Marshal(map[string]any{"instrucoes": instrucoes, "palavras": append([]string{}, palavras...)})
	return string(corpo)
}

// agente chama a rota e decodifica o Agente devolvido, exigindo o status.
func (a ambiente) agente(t *testing.T, metodo, caminho, cookie, corpo string, quer int) agenteJSON {
	t.Helper()
	resp := a.chamar(t, metodo, caminho, cookie, corpo)
	if resp.Code != quer {
		t.Fatalf("%s %s = %d %s, quero %d", metodo, caminho, resp.Code, resp.Body, quer)
	}
	var g agenteJSON
	if quer == http.StatusOK {
		if err := json.Unmarshal(resp.Body.Bytes(), &g); err != nil {
			t.Fatal(err)
		}
	}
	return g
}

// detalhe chama a rota e devolve o title do Problem Details (onde vai o motivo), exigindo o status.
func (a ambiente) detalhe(t *testing.T, metodo, caminho, cookie, corpo string, quer int) string {
	t.Helper()
	resp := a.chamar(t, metodo, caminho, cookie, corpo)
	var p struct{ Title string }
	if resp.Code != quer || json.Unmarshal(resp.Body.Bytes(), &p) != nil {
		t.Fatalf("%s %s = %d %s, quero %d", metodo, caminho, resp.Code, resp.Body, quer)
	}
	return p.Title
}

func (a ambiente) versoes(t *testing.T, cookie, papel string) []versaoJSON {
	t.Helper()
	resp := a.chamar(t, http.MethodGet, "/v1/agentes/"+papel+"/versoes", cookie, "")
	var corpo struct{ Itens []versaoJSON }
	if resp.Code != http.StatusOK || json.Unmarshal(resp.Body.Bytes(), &corpo) != nil {
		t.Fatalf("versões = %d %s", resp.Code, resp.Body)
	}
	return corpo.Itens
}

// Cenário 27: o rascunho guarda as instruções e as palavras; a publicada segue atendendo; salvar de novo troca o mesmo.
func TestRascunhoNaoMudaPublicada(t *testing.T) {
	a := novoAmbiente(t)
	g := a.agente(t, http.MethodPut, "/v1/agentes/atendimento/rascunho", "admin-a", rascunho(instrucoesNovas, " divórcio "), 200)
	if g.Rascunho == nil || g.Rascunho.Numero != 2 || g.Rascunho.Status != StatusRascunho || g.Rascunho.CriadaPor != "Admin A" {
		t.Fatalf("rascunho = %+v", g.Rascunho)
	}
	if strings.Join(g.Rascunho.Palavras, ",") != "divórcio" || g.Rascunho.PublicadaEm != nil {
		t.Errorf("rascunho = %+v, quero a palavra aparada e sem publicação", g.Rascunho)
	}
	if g.VersaoPublicada != 1 || g.Publicada.Instrucoes != advocacia.Atendimento || g.BloqueioPublicar != MotivoSemCanal {
		t.Errorf("publicada = %d %q, bloqueio %q", g.VersaoPublicada, g.Publicada.Instrucoes, g.BloqueioPublicar)
	}
	g = a.agente(t, http.MethodPut, "/v1/agentes/atendimento/rascunho", "admin-a", rascunho(instrucoesNovas+" Sempre."), 200)
	if g.Rascunho.Numero != 2 || len(g.Rascunho.Palavras) != 0 || len(a.versoes(t, "atend-a", PapelAtendimento)) != 2 {
		t.Errorf("salvar de novo = %+v, quero o mesmo rascunho trocado", g.Rascunho)
	}
}

// Cenário 28: publicar troca a versão que atende; a anterior vira superada e o rascunho some.
func TestPublicar(t *testing.T) {
	a := novoAmbiente(t)
	a.canais[a.tenantA] = true
	a.agente(t, http.MethodPut, "/v1/agentes/atendimento/rascunho", "admin-a", rascunho(instrucoesNovas, "divórcio"), 200)
	g := a.agente(t, http.MethodPost, "/v1/agentes/atendimento/publicar", "admin-a", "", 200)
	if g.VersaoPublicada != 2 || g.Publicada.Instrucoes != instrucoesNovas || g.Publicada.PublicadaPor != "Admin A" || g.Rascunho != nil {
		t.Fatalf("depois de publicar = %+v", g)
	}
	if g.BloqueioPublicar != MotivoSemRascunho {
		t.Errorf("bloqueio = %q", g.BloqueioPublicar)
	}
	vs := a.versoes(t, "atend-a", PapelAtendimento)
	if len(vs) != 2 || vs[0].Status != "publicada" || vs[1].Status != "superada" || vs[1].PublicadaPor != "" {
		t.Errorf("histórico = %+v", vs)
	}
}

// Cenário 29: o servidor confere de novo cada motivo, na ordem da tela; a versão 1 antiga com as palavras do nicho
// conta como igual quando o rascunho só repete as instruções.
func TestBloqueiosDePublicar(t *testing.T) {
	a := novoAmbiente(t)
	a.listar(t, "admin-a")
	_, err := a.pool.Exec(t.Context(), `UPDATE versoes_agente v SET palavras_passagem = $2 FROM agentes ag
		WHERE ag.id = v.agente_id AND ag.tenant_id = $1 AND ag.papel = 'atendimento'`, a.tenantA, nichoDeTeste.Palavras)
	if err != nil {
		t.Fatal(err)
	}
	if d := a.detalhe(t, http.MethodPost, "/v1/agentes/atendimento/publicar", "admin-a", "", 409); d != MotivoSemRascunho {
		t.Errorf("sem rascunho = %q", d)
	}
	g := a.agente(t, http.MethodPut, "/v1/agentes/atendimento/rascunho", "admin-a", rascunho(advocacia.Atendimento), 200)
	if len(g.Publicada.Palavras) != 0 || g.BloqueioPublicar != MotivoIgual {
		t.Errorf("publicada antiga = %v, bloqueio %q", g.Publicada.Palavras, g.BloqueioPublicar)
	}
	if d := a.detalhe(t, http.MethodPost, "/v1/agentes/atendimento/publicar", "admin-a", "", 409); d != MotivoIgual {
		t.Errorf("igual ao publicado = %q", d)
	}
	a.agente(t, http.MethodPut, "/v1/agentes/atendimento/rascunho", "admin-a", rascunho(instrucoesNovas), 200)
	if d := a.detalhe(t, http.MethodPost, "/v1/agentes/atendimento/publicar", "admin-a", "", 409); d != MotivoSemCanal {
		t.Errorf("sem canal = %q", d)
	}
	if g := a.listar(t, "admin-a")[PapelAtendimento]; g.VersaoPublicada != 1 || g.Rascunho == nil {
		t.Errorf("bloqueado mudou a publicada: %+v", g)
	}
}

// Cenário 30: reverter copia a versão escolhida e a publica como versão nova.
func TestReverter(t *testing.T) {
	a := novoAmbiente(t)
	a.canais[a.tenantA] = true
	a.agente(t, http.MethodPut, "/v1/agentes/atendimento/rascunho", "admin-a", rascunho(instrucoesNovas), 200)
	a.agente(t, http.MethodPost, "/v1/agentes/atendimento/publicar", "admin-a", "", 200)
	a.agente(t, http.MethodPut, "/v1/agentes/atendimento/rascunho", "admin-a", rascunho(instrucoesNovas+" Descartado."), 200)
	g := a.agente(t, http.MethodPost, "/v1/agentes/atendimento/versoes/1/reverter", "admin-a", "", 200)
	if g.VersaoPublicada != 3 || g.Publicada.Instrucoes != advocacia.Atendimento || g.Rascunho != nil {
		t.Fatalf("depois de reverter = %+v", g)
	}
	if vs := a.versoes(t, "atend-a", PapelAtendimento); len(vs) != 3 || vs[0].Numero != 3 || vs[2].Numero != 1 {
		t.Errorf("histórico = %+v, quero 3, 2, 1", vs)
	}
	if d := a.detalhe(t, http.MethodPost, "/v1/agentes/atendimento/versoes/3/reverter", "admin-a", "", 409); d != MotivoIgual {
		t.Errorf("reverter para a publicada = %q", d)
	}
	a.detalhe(t, http.MethodPost, "/v1/agentes/atendimento/versoes/99/reverter", "admin-a", "", 404)
	a.detalhe(t, http.MethodPost, "/v1/agentes/atendimento/versoes/0/reverter", "admin-a", "", 400)
	if g := a.listar(t, "admin-a")[PapelAtendimento]; g.VersaoPublicada != 3 || g.Rascunho != nil {
		t.Errorf("reverter recusado deixou rascunho: %+v", g)
	}
}

// Cenários 27 e 32: a régua das instruções e das palavras, com o campo no title.
func TestReguaDoRascunho(t *testing.T) {
	a := novoAmbiente(t)
	vinteUma := make([]string, 21)
	for i := range vinteUma {
		vinteUma[i] = fmt.Sprintf("assunto %d", i)
	}
	casos := []struct{ nome, papel, corpo, campo string }{
		{"instruções curtas", "atendimento", rascunho("  curto   "), "instrucoes"},
		{"instruções longas", "atendimento", rascunho(strings.Repeat("á", 20001)), "instrucoes"},
		{"21 palavras", "atendimento", rascunho(instrucoesNovas, vinteUma...), "palavras"},
		{"palavra longa", "atendimento", rascunho(instrucoesNovas, strings.Repeat("a", 61)), "palavras"},
		{"palavra vazia", "atendimento", rascunho(instrucoesNovas, "   "), "palavras"},
		{"repetida", "atendimento", rascunho(instrucoesNovas, "Divórcio", "divorcio!"), "palavras"},
		{"do nicho", "atendimento", rascunho(instrucoesNovas, strings.ToUpper(nichoDeTeste.Palavras[0])), "palavras"},
		{"operador com palavras", "operador", rascunho(instrucoesNovas, "divórcio"), "palavras"},
		{"leitor com palavras", PapelLeitor, rascunho(instrucoesNovas, "divórcio"), "palavras"},
		{"aviso com palavras", PapelAvisoCliente, rascunho(instrucoesNovas, "divórcio"), "palavras"},
	}
	for _, c := range casos {
		if d := a.detalhe(t, http.MethodPut, "/v1/agentes/"+c.papel+"/rascunho", "admin-a", c.corpo, 400); !strings.HasPrefix(d, c.campo+":") {
			t.Errorf("%s: title = %q, quero o campo %s", c.nome, d, c.campo)
		}
	}
	a.agente(t, http.MethodPut, "/v1/agentes/atendimento/rascunho", "admin-a", rascunho(instrucoesNovas, vinteUma[:20]...), 200)
	if g := a.listar(t, "admin-a")[PapelOperador]; g.Rascunho != nil {
		t.Error("operador ganhou rascunho recusado")
	}
	for _, papel := range []string{PapelOperador, PapelLeitor, PapelAvisoCliente} { // sem palavras, a régua aceita
		a.agente(t, http.MethodPut, "/v1/agentes/"+papel+"/rascunho", "admin-a", rascunho(instrucoesNovas), 200)
	}
}

// Atendente vê e não edita; sem sessão, 401; o escritório B não vê nem mexe nas versões de A.
func TestVersoesSegurancaETenant(t *testing.T) {
	a := novoAmbiente(t)
	a.canais[a.tenantA], a.canais[a.tenantB] = true, true
	a.agente(t, http.MethodPut, "/v1/agentes/atendimento/rascunho", "admin-a", rascunho(instrucoesNovas), 200)
	a.agente(t, http.MethodPost, "/v1/agentes/atendimento/publicar", "admin-a", "", 200)
	escritas := []struct{ metodo, caminho, corpo string }{
		{http.MethodPut, "/v1/agentes/atendimento/rascunho", rascunho(instrucoesNovas + " Outra.")},
		{http.MethodPost, "/v1/agentes/atendimento/publicar", ""},
		{http.MethodPost, "/v1/agentes/atendimento/versoes/1/reverter", ""},
	}
	for _, e := range escritas {
		a.detalhe(t, e.metodo, e.caminho, "atend-a", e.corpo, 403)
		a.detalhe(t, e.metodo, e.caminho, "", e.corpo, 401)
	}
	a.detalhe(t, http.MethodGet, "/v1/agentes/atendimento/versoes", "", "", 401)
	a.detalhe(t, http.MethodPut, "/v1/agentes/atendimento/rascunho", "admin-a", rascunho(instrucoesNovas)+strings.Repeat(" ", 102400), 413)
	if vs := a.versoes(t, "admin-b", PapelAtendimento); len(vs) != 1 {
		t.Errorf("B vê %d versões, quero só a sua", len(vs))
	}
	a.detalhe(t, http.MethodPost, "/v1/agentes/atendimento/versoes/2/reverter", "admin-b", "", 404)
	a.agente(t, http.MethodPut, "/v1/agentes/atendimento/rascunho", "admin-b", rascunho("Instruções do escritório B."), 200)
	if g := a.listar(t, "admin-a")[PapelAtendimento]; g.VersaoPublicada != 2 || g.Rascunho != nil || g.Publicada.Instrucoes != instrucoesNovas {
		t.Errorf("B mexeu em A: %+v", g)
	}
}

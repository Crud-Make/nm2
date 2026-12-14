package controladoria

import (
	"bytes"
	"mime/multipart"
	"net/http"
	"testing"
)

// Spec 074 pelas rotas: cor da pasta, tipo do anexo e a atividade (eventos) da pasta.

// enviarComTipo faz o upload multipart com o campo tipo.
func (p pastaComAnexos) enviarComTipo(t *testing.T, token, cliente, tipo string) (int, map[string]any) {
	t.Helper()
	var corpo bytes.Buffer
	mw := multipart.NewWriter(&corpo)
	f, err := mw.CreateFormFile("arquivo", "doc.pdf")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.Write([]byte(pdfMinimo)); err != nil {
		t.Fatal(err)
	}
	if err := mw.WriteField("tipo", tipo); err != nil {
		t.Fatal(err)
	}
	if err := mw.WriteField("nome", "Comprovante de endereço"); err != nil {
		t.Fatal(err)
	}
	if err := mw.Close(); err != nil {
		t.Fatal(err)
	}
	return p.pedir(t, token, http.MethodPost, "/v1/clientes/"+cliente+"/anexos", corpo.String(), "Content-Type", mw.FormDataContentType())
}

func (c carteira) atividade(t *testing.T, token, cliente string) []any {
	t.Helper()
	st, r := c.pedir(t, token, http.MethodGet, "/v1/clientes/"+cliente+"/atividade", "")
	if st != http.StatusOK {
		t.Fatalf("atividade = %d %v", st, r)
	}
	return r["itens"].([]any)
}

// Cenário 7: a cor grava, aparece na pasta e na carteira, nulo limpa e fora da paleta é 422.
func TestPasta070_Cor(t *testing.T) {
	c := novaCarteira(t)
	id := c.criar(t, "a", `{"nome":"Maria","area":"civel"}`)
	if st, p := c.pedir(t, "a", http.MethodPatch, "/v1/clientes/"+id, `{"cor":"roxo"}`); st != http.StatusOK || p["cor"] != "roxo" {
		t.Fatalf("cor = %d %v", st, p)
	}
	if _, l := c.pedir(t, "a", http.MethodGet, "/v1/clientes", ""); l["itens"].([]any)[0].(map[string]any)["cor"] != "roxo" {
		t.Errorf("carteira sem a cor: %v", l)
	}
	if st, _ := c.pedir(t, "a", http.MethodPatch, "/v1/clientes/"+id, `{"cor":"dourado"}`); st != http.StatusUnprocessableEntity {
		t.Errorf("cor fora da paleta = %d, quero 422", st)
	}
	if st, p := c.pedir(t, "a", http.MethodPatch, "/v1/clientes/"+id, `{"cor":null}`); st != http.StatusOK || p["cor"] != nil {
		t.Errorf("cor nula = %d %v", st, p)
	}
}

// Cenário 8: o PATCH de status grava o evento com de, para e autor; urgência igual não grava.
func TestPasta070_EventoDoStatus(t *testing.T) {
	c := novaCarteira(t)
	id := c.criar(t, "a", `{"nome":"Maria","area":"civel"}`)
	if st, _ := c.pedir(t, "a", http.MethodPatch, "/v1/clientes/"+id, `{"status":"em_andamento","urgencia":"normal","cor":"azul"}`); st != http.StatusOK {
		t.Fatalf("editar = %d", st)
	}
	itens := c.atividade(t, "a", id)
	tipos := map[string]map[string]any{}
	for _, i := range itens {
		e := i.(map[string]any)
		tipos[e["tipo"].(string)] = e
	}
	s := tipos["status"]
	if len(itens) != 2 || s == nil || s["de"] != "falta_documento" || s["para"] != "em_andamento" ||
		s["autor"].(map[string]any)["nome"] != "Ana" || tipos["cor"]["para"] != "azul" {
		t.Fatalf("eventos = %v", itens)
	}
}

// Cenário 5: tipo ligado grava e vira evento; desconhecido ou desligado é 422 no envio e no PATCH.
func TestPasta070_TipoDoAnexo(t *testing.T) {
	p := novaPastaComAnexos(t)
	cliente := p.criar(t, "a", `{"nome":"Maria","area":"civel"}`)
	if st, r := p.enviarComTipo(t, "a", cliente, "nao_existe"); st != http.StatusUnprocessableEntity {
		t.Fatalf("tipo desconhecido = %d %v, quero 422", st, r)
	}
	st, r := p.enviarComTipo(t, "a", cliente, "comprovante_endereco")
	if st != http.StatusCreated {
		t.Fatalf("enviar = %d %v", st, r)
	}
	a := p.anexos(t, "a", cliente)[0].(map[string]any)
	if a["tipo"] != "comprovante_endereco" {
		t.Errorf("anexo sem tipo: %v", a)
	}
	ev := p.atividade(t, "a", cliente)
	if len(ev) != 1 || ev[0].(map[string]any)["tipo"] != "anexo" || ev[0].(map[string]any)["para"] != "Comprovante de endereço" {
		t.Errorf("evento do anexo = %v", ev)
	}
	anexo := r["id"].(string)
	if _, err := p.pool.Exec(t.Context(), `UPDATE listas_opcoes SET ativa = false WHERE tenant_id = $1 AND tipo = 'tipo_documento' AND chave = 'cpf'`, p.tenant["a"]); err != nil {
		t.Fatal(err)
	}
	if st, _ := p.pedir(t, "a", http.MethodPatch, "/v1/anexos-cliente/"+anexo, `{"nome":"CPF","tipo":"cpf"}`); st != http.StatusUnprocessableEntity {
		t.Errorf("tipo desligado = %d, quero 422", st)
	}
	if st, _ := p.pedir(t, "a", http.MethodPatch, "/v1/anexos-cliente/"+anexo, `{"nome":"Laudo","tipo":"documento_medico"}`); st != http.StatusNoContent {
		t.Fatalf("PATCH com tipo = %d", st)
	}
	if a := p.anexos(t, "a", cliente)[0].(map[string]any); a["tipo"] != "documento_medico" || a["nome"] != "Laudo" {
		t.Errorf("depois do PATCH = %v", a)
	}
	if st, _ := p.pedir(t, "a", http.MethodPatch, "/v1/anexos-cliente/"+anexo, `{"nome":"Laudo","tipo":null}`); st != http.StatusNoContent {
		t.Fatalf("PATCH tipo nulo = %d", st)
	}
	if a := p.anexos(t, "a", cliente)[0].(map[string]any); a["tipo"] != nil {
		t.Errorf("tipo nulo não limpou: %v", a)
	}
}

// Sem sessão 401; a atividade da pasta de outro escritório é 404.
func TestPasta070_AtividadeIsolaTenant(t *testing.T) {
	c := novaCarteira(t)
	id := c.criar(t, "a", `{"nome":"Maria","area":"civel"}`)
	c.pedir(t, "a", http.MethodPatch, "/v1/clientes/"+id, `{"status":"em_andamento"}`)
	if st, _ := c.pedir(t, "", http.MethodGet, "/v1/clientes/"+id+"/atividade", ""); st != http.StatusUnauthorized {
		t.Errorf("sem sessão = %d, quero 401", st)
	}
	for _, caminho := range []string{id, "nao-e-uuid"} {
		if st, _ := c.pedir(t, "b", http.MethodGet, "/v1/clientes/"+caminho+"/atividade", ""); st != http.StatusNotFound {
			t.Errorf("atividade %s pelo B = %d, quero 404", caminho, st)
		}
	}
	if len(c.atividade(t, "a", id)) != 1 {
		t.Errorf("o A perdeu o evento")
	}
}

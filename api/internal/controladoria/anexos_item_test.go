package controladoria

import (
	"bytes"
	"mime/multipart"
	"net/http"
	"testing"
)

// Cenário 33 (031-D): guardar e marcar numa chamada; item de outra pasta desfaz o envio inteiro.

func (p pastaComAnexos) enviarComItem(t *testing.T, token, cliente, item string) (int, map[string]any) {
	t.Helper()
	var corpo bytes.Buffer
	mw := multipart.NewWriter(&corpo)
	if err := mw.WriteField("itemBaremaId", item); err != nil {
		t.Fatal(err)
	}
	f, err := mw.CreateFormFile("arquivo", "rg.pdf")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.Write([]byte(pdfMinimo)); err != nil {
		t.Fatal(err)
	}
	if err := mw.Close(); err != nil {
		t.Fatal(err)
	}
	return p.pedir(t, token, http.MethodPost, "/v1/clientes/"+cliente+"/anexos", corpo.String(),
		"Content-Type", mw.FormDataContentType())
}

func (p pastaComAnexos) primeiroItem(t *testing.T, token, cliente string) string {
	t.Helper()
	var id string
	if err := p.pool.QueryRow(t.Context(), `SELECT id::text FROM itens_barema WHERE tenant_id = $1 AND cliente_id = $2
		ORDER BY ordem LIMIT 1`, p.tenant[token], cliente).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

func TestAnexos_GuardarEMarcarItem(t *testing.T) {
	p := novaPastaComAnexos(t)
	maria := p.criar(t, "a", `{"nome":"Maria","area":"civel"}`)
	item := p.primeiroItem(t, "a", maria)
	st, r := p.enviarComItem(t, "a", maria, item)
	if st != http.StatusCreated {
		t.Fatalf("guardar e marcar = %d %v", st, r)
	}
	var status, anexo string
	if err := p.pool.QueryRow(t.Context(), `SELECT status, anexo_id::text FROM itens_barema WHERE id = $1`, item).
		Scan(&status, &anexo); err != nil {
		t.Fatal(err)
	}
	if status != "recebido" || anexo != r["id"] {
		t.Errorf("item = %s %s, quero recebido com o anexo %v", status, anexo, r["id"])
	}
	if st, _ := p.pedir(t, "a", http.MethodDelete, "/v1/anexos-cliente/"+anexo, ""); st != http.StatusNoContent {
		t.Fatalf("apagar = %d", st)
	}
	if err := p.pool.QueryRow(t.Context(), `SELECT status FROM itens_barema WHERE id = $1`, item).Scan(&status); err != nil || status != "pendente" {
		t.Errorf("item depois de apagar o anexo = %s %v, quero pendente", status, err)
	}
}

func TestAnexos_ItemDeOutraPastaOuTenantNaoGuarda(t *testing.T) {
	p := novaPastaComAnexos(t)
	maria := p.criar(t, "a", `{"nome":"Maria","area":"civel"}`)
	joao := p.criar(t, "a", `{"nome":"João","area":"civel"}`)
	pedro := p.criar(t, "b", `{"nome":"Pedro","area":"civel"}`)
	for nome, item := range map[string]string{"outra pasta": p.primeiroItem(t, "a", joao),
		"outro tenant": p.primeiroItem(t, "b", pedro)} {
		if st, r := p.enviarComItem(t, "a", maria, item); st != http.StatusUnprocessableEntity {
			t.Errorf("item de %s = %d %v, quero 422", nome, st, r)
		}
	}
	if st, _ := p.enviarComItem(t, "a", maria, "nao-e-uuid"); st != http.StatusBadRequest {
		t.Errorf("itemBaremaId inválido = %d, quero 400", st)
	}
	if n := len(p.anexos(t, "a", maria)); n != 0 {
		t.Errorf("anexos depois das recusas = %d, quero 0", n)
	}
}

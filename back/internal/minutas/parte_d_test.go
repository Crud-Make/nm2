package minutas

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/servidor"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// Parte (d) da spec 019: sigilo e apagar, contra Postgres de verdade.

// comColegas troca o handler por um com o colega (atendente) e o admin do escritório A, e as rotas dos arquivos.
func (e *ambiente) comColegas(t *testing.T) {
	t.Helper()
	novo := func(papel string) pgtype.UUID {
		var id pgtype.UUID
		err := e.pool.QueryRow(t.Context(), `INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
			VALUES ($1, uuidv7()::text || '@x.com', 'u', $2, 'h') RETURNING id`, e.a.tenant, papel).Scan(&id)
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	v := sessoesFalsas{
		"sessao-a":      {TenantID: e.a.tenant, UsuarioID: e.a.usuario, Papel: sessao.Atendente},
		"sessao-b":      {TenantID: e.b.tenant, UsuarioID: e.b.usuario, Papel: sessao.Atendente},
		"sessao-colega": {TenantID: e.a.tenant, UsuarioID: novo("atendente"), Papel: sessao.Atendente},
		"sessao-admin":  {TenantID: e.a.tenant, UsuarioID: novo("admin"), Papel: sessao.Admin},
	}
	e.h = servidor.New(nil, "dev", append(e.m.Rotas(v), e.m.arquivos.Rotas(v, e.m.fila)...)...)
}

func (e ambiente) status(t *testing.T, metodo, caminho, cookie, corpo string) int {
	t.Helper()
	return e.chamar(t, metodo, caminho, cookie, corpo).Code
}

func TestMinutaSigilosaSoParaQuemCriouEAdmin(t *testing.T) {
	e := novoAmbiente(t, redacao("Minuta")...)
	e.comColegas(t)
	doc := e.documento(t, e.a, "pronto", "Processo em segredo.")
	caminhoDoc := "/v1/documentos-minuta/" + doc.String()
	for _, cookie := range []string{"sessao-b", "sessao-colega"} {
		if c := e.status(t, http.MethodPatch, caminhoDoc, cookie, `{"sigiloso":true}`); c != http.StatusNotFound {
			t.Errorf("%s marcando o documento de A = %d", cookie, c)
		}
	}
	if c := e.status(t, http.MethodPatch, caminhoDoc, "sessao-admin", `{"sigiloso":false}`); c != http.StatusOK {
		t.Errorf("admin marcando = %d", c)
	}
	resp := e.chamar(t, http.MethodPatch, caminhoDoc, "sessao-a", `{"sigiloso":true}`)
	if resp.Code != http.StatusOK || !strings.Contains(resp.Body.String(), `"sigiloso":true`) {
		t.Fatalf("marcar sigilo = %d %s", resp.Code, resp.Body)
	}
	m := e.pedir(t, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8d01", doc)
	if !m.Sigilosa {
		t.Fatal("documento sigiloso não deixou a minuta sigilosa")
	}
	e.gerar(t, m.ID)
	base := "/v1/minutas/" + m.ID
	for _, r := range []struct{ metodo, caminho, corpo string }{
		{http.MethodGet, base, ""}, {http.MethodPut, base + "/conteudo", `{"conteudo":{"type":"doc","content":[]},"versaoBase":1}`},
		{http.MethodGet, base + "/versoes", ""}, {http.MethodGet, base + "/versoes/1", ""},
		{http.MethodGet, base + "/docx", ""}, {http.MethodPost, base + "/sugestao", `{"trecho":"x","acao":"resumir"}`},
		{http.MethodPost, base + "/tentar-de-novo", ""}, {http.MethodPost, base + "/descartar", ""}, {http.MethodDelete, base, ""},
	} {
		if c := e.status(t, r.metodo, r.caminho, "sessao-colega", r.corpo); c != http.StatusNotFound {
			t.Errorf("colega em %s %s = %d, quero 404", r.metodo, r.caminho, c)
		}
	}
	if strings.Contains(e.chamar(t, http.MethodGet, "/v1/minutas", "sessao-colega", "").Body.String(), m.ID) {
		t.Error("a sigilosa apareceu na lista do colega")
	}
	if !strings.Contains(e.chamar(t, http.MethodGet, "/v1/minutas", "sessao-admin", "").Body.String(), m.ID) {
		t.Error("a sigilosa sumiu da lista do admin")
	}
	if c := e.status(t, http.MethodGet, base, "sessao-admin", ""); c != http.StatusOK {
		t.Errorf("admin vendo a sigilosa = %d", c)
	}
}

func TestPedirSigilosaPeloAdvogado(t *testing.T) {
	e := novoAmbiente(t)
	corpo, _ := json.Marshal(map[string]any{"contatoId": e.a.contato.String(), "titulo": "Peça", "instrucao": "",
		"documentoIds": []string{}, "chaveIdempotencia": "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8d02", "sigilosa": true})
	resp := e.chamar(t, http.MethodPost, "/v1/minutas", "sessao-a", string(corpo))
	if resp.Code != http.StatusAccepted || !strings.Contains(resp.Body.String(), `"sigilosa":true`) {
		t.Fatalf("pedir sigilosa = %d %s", resp.Code, resp.Body)
	}
}

func TestApagarMinutaEPDFsQueSoElaUsa(t *testing.T) {
	e := novoAmbiente(t, redacao("Minuta")...)
	e.comColegas(t)
	so, junto := e.documento(t, e.a, "pronto", "Só desta."), e.documento(t, e.a, "pronto", "Das duas.")
	for _, d := range []pgtype.UUID{so, junto} {
		gravarNoDisco(t, e.dir, e.a.tenant, d)
	}
	m := e.pedir(t, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8d03", so, junto)
	outra := e.pedir(t, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8d04", junto)
	resp := e.chamar(t, http.MethodDelete, "/v1/minutas/"+outra.ID, "sessao-a", "")
	if resp.Code != http.StatusConflict || !strings.Contains(resp.Body.String(), "sendo gerada") {
		t.Errorf("apagar em gerando = %d %s", resp.Code, resp.Body)
	}
	e.gerar(t, m.ID)
	base := "/v1/minutas/" + m.ID
	if c := e.status(t, http.MethodDelete, base, "sessao-b", ""); c != http.StatusNotFound {
		t.Errorf("B apagando a de A = %d", c)
	}
	if c := e.status(t, http.MethodDelete, base, "sessao-colega", ""); c != http.StatusNotFound {
		t.Errorf("colega apagando = %d", c)
	}
	if c := e.status(t, http.MethodDelete, base, "sessao-a", ""); c != http.StatusNoContent {
		t.Fatalf("apagar = %d", c)
	}
	if c := e.status(t, http.MethodDelete, base, "sessao-a", ""); c != http.StatusNotFound {
		t.Errorf("apagar de novo = %d, quero 404", c)
	}
	if n := e.contar(t, "SELECT count(*) FROM versoes_minuta WHERE minuta_id = $1", m.ID); n != 0 {
		t.Errorf("sobraram %d versões", n)
	}
	if n := e.contar(t, "SELECT count(*) FROM arquivos_minuta WHERE id = ANY($1)", []pgtype.UUID{so, junto}); n != 1 {
		t.Errorf("arquivos = %d, quero só o que a outra minuta usa", n)
	}
	if noDisco(e.dir, e.a.tenant, so) || !noDisco(e.dir, e.a.tenant, junto) {
		t.Error("o disco não acompanhou o banco")
	}
}

func TestApagarMoldeDeLote409(t *testing.T) {
	e := novoAmbiente(t)
	var outro pgtype.UUID
	if err := e.pool.QueryRow(t.Context(), `INSERT INTO contatos (tenant_id, canal, id_externo, nome)
		VALUES ($1, 'whatsapp', '5511900000009', 'Outro') RETURNING id`, e.a.tenant).Scan(&outro); err != nil {
		t.Fatal(err)
	}
	corpo, _ := json.Marshal(map[string]any{"contatoIds": []string{e.a.contato.String(), outro.String()}, "titulo": "Lote",
		"instrucao": "", "chaveIdempotencia": "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8d05"})
	resp := e.chamar(t, http.MethodPost, "/v1/lotes", "sessao-a", string(corpo))
	var l Lote
	if err := json.Unmarshal(resp.Body.Bytes(), &l); err != nil || resp.Code != http.StatusAccepted {
		t.Fatalf("pedir lote = %d %s", resp.Code, resp.Body)
	}
	if c := e.status(t, http.MethodDelete, "/v1/minutas/"+l.MoldeMinutaID, "sessao-a", ""); c != http.StatusConflict {
		t.Errorf("apagar molde = %d, quero 409", c)
	}
}

func gravarNoDisco(t *testing.T, dir string, tenant, id pgtype.UUID) {
	t.Helper()
	pasta := filepath.Join(dir, tenant.String(), "minutas")
	if err := os.MkdirAll(pasta, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(pasta, id.String()), []byte("%PDF-"), 0o600); err != nil {
		t.Fatal(err)
	}
}

func noDisco(dir string, tenant, id pgtype.UUID) bool {
	_, err := os.Stat(filepath.Join(dir, tenant.String(), "minutas", id.String()))
	return err == nil
}

func TestSugestaoComDadoPessoalSobrando422(t *testing.T) {
	e := novoAmbiente(t, redacao("Minuta")...)
	m := e.pedir(t, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8d06")
	e.gerar(t, m.ID)
	antes := len(e.falso.Pedidos())
	resp := e.chamar(t, http.MethodPost, "/v1/minutas/"+m.ID+"/sugestao", "sessao-a", `{"trecho":"CPF 123.456.789-00 do réu.","acao":"resumir"}`)
	if resp.Code != http.StatusUnprocessableEntity || !strings.Contains(resp.Body.String(), "sobrou dado pessoal") {
		t.Fatalf("sugestão com vazamento = %d %s", resp.Code, resp.Body)
	}
	if n := len(e.falso.Pedidos()) - antes; n != 0 {
		t.Errorf("a IA recebeu %d pedidos com dado pessoal", n)
	}
}

// O PDF é apagado enquanto o pedido chega: a conferência ainda o vê (o DELETE não foi confirmado), o CriarMinuta não.
func TestPedirComDocumentoApagadoNoMeio422(t *testing.T) {
	e := novoAmbiente(t)
	doc := e.documento(t, e.a, "pronto", "Processo.")
	tx, err := e.pool.Begin(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(t.Context(), "DELETE FROM arquivos_minuta WHERE id = $1", doc); err != nil {
		t.Fatal(err)
	}
	pronto := make(chan struct{})
	go func() {
		defer close(pronto)
		time.Sleep(300 * time.Millisecond)
		_ = tx.Commit(context.Background()) // o pedido espera na trava FOR SHARE ou já não acha a linha
	}()
	corpo, _ := json.Marshal(map[string]any{"contatoId": e.a.contato.String(), "titulo": "Peça", "instrucao": "",
		"documentoIds": []string{doc.String()}, "chaveIdempotencia": "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8d07"})
	resp := e.chamar(t, http.MethodPost, "/v1/minutas", "sessao-a", string(corpo))
	<-pronto
	if resp.Code != http.StatusUnprocessableEntity || !strings.Contains(resp.Body.String(), "não existe mais") {
		t.Fatalf("pedir com documento apagado = %d %s", resp.Code, resp.Body)
	}
	if n := e.contar(t, "SELECT count(*) FROM minutas WHERE tenant_id = $1", e.a.tenant); n != 0 {
		t.Errorf("nasceram %d minutas", n)
	}
}

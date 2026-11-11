package minutas

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"errors"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// csvMala tem a linha 2 com o CPF vazio (cenário 36) e a 3 com a coluna Obs vazia, que o modelo não usa.
const csvMala = "Nome;Número CPF;Obs\r\nAna Lima;111;x\r\nBia;;y\r\nCaio/Neto;333;\r\n"

// subirPlanilha faz o POST multipart da planilha com a sessão dada.
func (e ambiente) subirPlanilha(t *testing.T, cookie, nome string, dados []byte) *httptest.ResponseRecorder {
	t.Helper()
	var b bytes.Buffer
	mw := multipart.NewWriter(&b)
	w, err := mw.CreateFormFile("arquivo", nome)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = w.Write(dados)
	_ = mw.Close()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/v1/lotes/planilhas", &b)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	req.AddCookie(&http.Cookie{Name: sessao.NomeCookie, Value: cookie, Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode})
	resp := httptest.NewRecorder()
	e.h.ServeHTTP(resp, req)
	return resp
}

func (e ambiente) planilha(t *testing.T, nome string, dados []byte) PlanilhaLote {
	t.Helper()
	resp := e.subirPlanilha(t, "sessao-a", nome, dados)
	if resp.Code != http.StatusCreated {
		t.Fatalf("planilha = %d %s", resp.Code, resp.Body)
	}
	var p PlanilhaLote
	if err := json.Unmarshal(resp.Body.Bytes(), &p); err != nil {
		t.Fatal(err)
	}
	return p
}

// pedirMala faz o POST /v1/lotes de mala direta com os campos dados por cima do pedido padrão.
func (e ambiente) pedirMala(t *testing.T, modelo, planilha string, extra map[string]any) *httptest.ResponseRecorder {
	t.Helper()
	return e.pedirMalaComo(t, "sessao-a", modelo, planilha, extra)
}

// pedirMalaComo é o pedirMala com outra sessão: o POST /v1/lotes aceita 5 por minuto por sessão.
func (e ambiente) pedirMalaComo(t *testing.T, cookie, modelo, planilha string, extra map[string]any) *httptest.ResponseRecorder {
	t.Helper()
	c := map[string]any{"tipo": "mala_direta", "modeloId": modelo, "planilhaId": planilha, "titulo": "Notificação",
		"chaveIdempotencia": "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c99"}
	for k, v := range extra {
		if v == nil {
			delete(c, k)
			continue
		}
		c[k] = v
	}
	corpo, _ := json.Marshal(c)
	return e.chamar(t, http.MethodPost, "/v1/lotes", cookie, string(corpo))
}

func (e ambiente) loteMalaPronto(t *testing.T, dados []byte, nome string) Lote {
	t.Helper()
	modelo := e.modeloArquivo(t, mimeDOCX, zipMolde(t, docMala)).String()
	resp := e.pedirMala(t, modelo, e.planilha(t, nome, dados).ID, nil)
	if resp.Code != http.StatusAccepted {
		t.Fatalf("pedir = %d %s", resp.Code, resp.Body)
	}
	var l Lote
	if err := json.Unmarshal(resp.Body.Bytes(), &l); err != nil {
		t.Fatal(err)
	}
	return l
}

func TestMalaDiretaCSVDaPlanilhaAoZip(t *testing.T) {
	e := novoAmbiente(t)
	p := e.planilha(t, "clientes.csv", []byte(csvMala))
	if p.Linhas != 3 || strings.Join(p.Colunas, "|") != "Nome|Número CPF|Obs" || len(p.Amostra) != 3 || p.Amostra[1]["Obs"] != "y" {
		t.Fatalf("planilha = %+v", p)
	}
	modelo := e.modeloArquivo(t, mimeDOCX, zipMolde(t, docMala)).String()
	resp := e.pedirMala(t, modelo, p.ID, nil)
	if resp.Code != http.StatusAccepted {
		t.Fatalf("pedir = %d %s", resp.Code, resp.Body)
	}
	var l Lote
	_ = json.Unmarshal(resp.Body.Bytes(), &l)
	conferirLinhasCSV(t, l)
	if de2 := e.pedirMala(t, modelo, p.ID, nil); !strings.Contains(de2.Body.String(), l.ID) {
		t.Errorf("mesma chave não devolveu o mesmo lote: %s", de2.Body)
	}
	if n := e.contar(t, `SELECT count(*) FROM eventos WHERE tenant_id = $1 AND nome = 'minuta.lote_pedido.v1' AND chave = $2`, e.a.tenant, l.ID); n != 1 {
		t.Errorf("eventos = %d, quero 1", n)
	}
	if n := e.contar(t, `SELECT count(*) FROM minutas WHERE tenant_id = $1`, e.a.tenant); n != 0 {
		t.Errorf("a mala direta criou %d minutas", n)
	}
	e.conferirDownloads(t, l.ID)
}

// conferirLinhasCSV: nasce concluido, sem minutas; cenário 36, a linha com a coluna usada vazia sai com erro e as
// outras seguem.
func conferirLinhasCSV(t *testing.T, l Lote) {
	t.Helper()
	if l.Tipo != TipoLoteMalaDireta || l.Estado != LoteConcluido || len(l.Linhas) != 3 || len(l.Minutas) != 0 || l.Planilha == nil {
		t.Fatalf("lote = %+v", l)
	}
	if l.Linhas[0].Estado != EstadoPronta || l.Linhas[1].Estado != linhaErro || l.Linhas[1].Motivo != "a coluna Número CPF está vazia" || l.Linhas[2].Estado != EstadoPronta {
		t.Errorf("linhas = %+v", l.Linhas)
	}
}

func (e ambiente) conferirDownloads(t *testing.T, lote string) {
	t.Helper()
	linha := e.chamar(t, http.MethodGet, "/v1/lotes/"+lote+"/linhas/1/docx", "sessao-a", "")
	if linha.Code != http.StatusOK || !strings.Contains(linha.Header().Get("Content-Disposition"), "001-Ana Lima.docx") {
		t.Fatalf("linha 1 = %d %s %s", linha.Code, linha.Header(), linha.Body)
	}
	doc := partesZip(t, linha.Body.Bytes())[parteDocumento]
	if !strings.Contains(doc, `<w:b/></w:rPr><w:t xml:space="preserve">Ao Sr. Ana Lima</w:t>`) || !strings.Contains(doc, "CPF: 111") {
		t.Errorf("docx da linha 1 sem a troca no run do negrito: %s", doc)
	}
	for caminho, quero := range map[string]int{"/linhas/2/docx": http.StatusConflict, "/linhas/9/docx": http.StatusNotFound, "/linhas/x/docx": http.StatusNotFound} {
		if r := e.chamar(t, http.MethodGet, "/v1/lotes/"+lote+caminho, "sessao-a", ""); r.Code != quero {
			t.Errorf("%s = %d, quero %d", caminho, r.Code, quero)
		}
	}
	z := e.chamar(t, http.MethodGet, "/v1/lotes/"+lote+"/documentos", "sessao-a", "")
	if z.Code != http.StatusOK || z.Header().Get("Content-Type") != mimeZip {
		t.Fatalf("zip = %d %s", z.Code, z.Body)
	}
	zr, err := zip.NewReader(bytes.NewReader(z.Body.Bytes()), int64(z.Body.Len()))
	if err != nil {
		t.Fatal(err)
	}
	var nomes []string
	for _, f := range zr.File {
		nomes = append(nomes, f.Name)
	}
	if !slices.Equal(nomes, []string{"001-Ana Lima.docx", "003-CaioNeto.docx"}) {
		t.Errorf("zip = %q", nomes)
	}
	if r := e.chamar(t, http.MethodGet, "/v1/lotes/"+lote+"/documentos", "sessao-b", ""); r.Code != http.StatusNotFound {
		t.Errorf("zip do lote de A pelo B = %d, quero 404", r.Code)
	}
	if r := e.chamar(t, http.MethodGet, "/v1/lotes/"+lote+"/linhas/1/docx", "sessao-b", ""); r.Code != http.StatusNotFound {
		t.Errorf("linha do lote de A pelo B = %d, quero 404", r.Code)
	}
}

func TestMalaDiretaXLSX(t *testing.T) {
	e := novoAmbiente(t)
	xlsx := montarXLSX(t, []string{"<t>nome</t>", "<t>NUMERO CPF</t>", "<t>Zé</t>"},
		`<row><c r="A1" t="s"><v>0</v></c><c r="B1" t="s"><v>1</v></c></row><row><c r="A2" t="s"><v>2</v></c><c r="B2"><v>12345</v></c></row>`)
	l := e.loteMalaPronto(t, xlsx, "clientes.xlsx")
	if l.Planilha.NomeArquivo != "clientes.xlsx" || len(l.Linhas) != 1 || l.Linhas[0].Estado != EstadoPronta {
		t.Fatalf("lote = %+v", l)
	}
	r := e.chamar(t, http.MethodGet, "/v1/lotes/"+l.ID+"/linhas/1/docx", "sessao-a", "")
	if doc := partesZip(t, r.Body.Bytes())[parteDocumento]; !strings.Contains(doc, "CPF: 12345") || !strings.Contains(doc, "Zé e Zé") {
		t.Errorf("docx = %s", doc)
	}
}

func TestMalaDiretaRecusas(t *testing.T) {
	e := novoAmbiente(t)
	modelo := e.modeloArquivo(t, mimeDOCX, zipMolde(t, docMala)).String()
	pdf := e.modeloArquivo(t, mimePDF, []byte("%PDF-1.7")).String()
	p := e.planilha(t, "c.csv", []byte(csvMala)).ID
	so := e.planilha(t, "so-cpf.csv", []byte("cpf;obs\n1;2\n")).ID
	casos := map[string]struct {
		cookie, modelo, planilha string
		extra                    map[string]any
		status                   int
		trecho                   string
	}{
		"campo fora":      {"sessao-a", modelo, so, nil, 422, "nome, Número CPF"},
		"contatos":        {"sessao-a", modelo, p, map[string]any{"contatoIds": []string{e.a.contato.String(), e.b.contato.String()}}, 422, ""},
		"colunas":         {"sessao-a", modelo, p, map[string]any{"colunas": []string{"x"}}, 422, ""},
		"sem planilha":    {"sessao-a", modelo, p, map[string]any{"planilhaId": nil}, 422, ""},
		"modelo pdf":      {"sessao-a", pdf, p, nil, 422, ".docx"},
		"sem modelo":      {"sessao-b", modelo, p, map[string]any{"modeloId": nil}, 422, ""},
		"planilha ruim":   {"sessao-b", modelo, "zz", nil, 400, ""},
		"modelo de outro": {"sessao-b", modelo, p, nil, 404, ""},
	}
	for nome, c := range casos {
		t.Run(nome, func(t *testing.T) {
			r := e.pedirMalaComo(t, c.cookie, c.modelo, c.planilha, c.extra)
			if r.Code != c.status || !strings.Contains(r.Body.String(), c.trecho) {
				t.Errorf("= %d %s, quero %d com %q", r.Code, r.Body, c.status, c.trecho)
			}
		})
	}
	// Planilha que não existe com o modelo certo: direto no caso de uso, sem gastar o limite da rota.
	_, err := e.m.PedirLoteMalaDireta(t.Context(), PedidoMalaDireta{TenantID: e.a.tenant, CriadoPor: e.a.usuario,
		ModeloID: e.uuid(t, `SELECT $1::uuid`, modelo), PlanilhaID: e.uuid(t, `SELECT uuidv7()`), Chave: e.uuid(t, `SELECT uuidv7()`), Titulo: "x"})
	if !errors.Is(err, ErrNaoEncontrada) {
		t.Errorf("planilha que não existe = %v, quero ErrNaoEncontrada", err)
	}
	for nome, dados := range map[string]string{"repetida": "a;A\n1;2\n", "sem linhas": "a;b\n", "pdf": "%PDF-1.4"} {
		if r := e.subirPlanilha(t, "sessao-a", nome+".csv", []byte(dados)); r.Code != http.StatusUnprocessableEntity {
			t.Errorf("planilha %s = %d %s, quero 422", nome, r.Code, r.Body)
		}
	}
	if r := e.subirPlanilha(t, "sessao-a", "grande.csv", bytes.Repeat([]byte("a;"), maxBytesPlanilha)); r.Code != http.StatusRequestEntityTooLarge {
		t.Errorf("planilha grande = %d, quero 413", r.Code)
	}
}

func TestMalaDiretaPlanilhaDeOutraPessoa(t *testing.T) {
	e := novoAmbiente(t)
	modelo := e.modeloArquivo(t, mimeDOCX, zipMolde(t, docMala)).String()
	doB := e.subirPlanilha(t, "sessao-b", "b.csv", []byte(csvMala))
	var pb PlanilhaLote
	_ = json.Unmarshal(doB.Body.Bytes(), &pb)
	if r := e.pedirMala(t, modelo, pb.ID, nil); r.Code != http.StatusNotFound {
		t.Errorf("planilha de outro tenant = %d, quero 404", r.Code)
	}
	colega := e.uuid(t, `INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
		VALUES ($1, uuidv7()::text || '@x.com', 'colega', 'atendente', 'h') RETURNING id`, e.a.tenant)
	pa := e.planilha(t, "a.csv", []byte(csvMala)).ID
	if _, err := e.pool.Exec(t.Context(), `UPDATE arquivos_minuta SET criado_por = $1 WHERE id = $2`, colega, pa); err != nil {
		t.Fatal(err)
	}
	if r := e.pedirMala(t, modelo, pa, nil); r.Code != http.StatusNotFound {
		t.Errorf("planilha de outra pessoa do escritório = %d, quero 404", r.Code)
	}
}

func TestMalaDiretaEmLoteQueNaoEMala(t *testing.T) {
	e := novoAmbiente(t)
	lote := e.uuid(t, `INSERT INTO lotes_minuta (tenant_id, titulo, instrucao, contato_ids, chave_idempotencia, criado_por)
		VALUES ($1, 'Lote', '', ARRAY[$2::uuid, $2::uuid], uuidv7(), $3) RETURNING id`, e.a.tenant, e.a.contato, e.a.usuario).String()
	for _, c := range []string{"/documentos", "/linhas/1/docx"} {
		if r := e.chamar(t, http.MethodGet, "/v1/lotes/"+lote+c, "sessao-a", ""); r.Code != http.StatusConflict {
			t.Errorf("%s em lote minuta = %d, quero 409", c, r.Code)
		}
	}
}

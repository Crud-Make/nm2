package controladoria

import (
	"bytes"
	"crypto/rand"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/midia"
	"github.com/Crud-Make/nm2/back/internal/plataforma/servidor"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/back/internal/usuario"
)

// Spec 031-D pelas rotas: upload, listagem, download pela sessão, renomear, apagar, limites, tipos e tenant.

const pdfMinimo = "%PDF-1.4\n1 0 obj << >> endobj\ntrailer << >>\n%%EOF\n"

type pastaComAnexos struct {
	carteira
	dir string
}

// novaPastaComAnexos monta as rotas da carteira e dos anexos com a mídia de verdade num diretório temporário.
func novaPastaComAnexos(t *testing.T) pastaComAnexos {
	t.Helper()
	pool := testebanco.Pool(t)
	c := carteira{pool: pool, tenant: map[string]pgtype.UUID{}}
	s := sessoesFalsas{}
	for _, token := range []string{"a", "b"} {
		c.tenant[token] = c.inserir(t, `INSERT INTO tenants (nome) VALUES ('Escritório') RETURNING id`)
		s[token] = sessao.Identidade{TenantID: c.tenant[token], UsuarioID: c.usuario(t, token, "Ana"), Papel: sessao.Atendente}
	}
	dir := t.TempDir()
	chave := make([]byte, 32)
	if _, err := rand.Read(chave); err != nil {
		t.Fatal(err)
	}
	m, err := midia.New(pool, midia.Config{Dir: dir, ChaveURL: chave, URLPublica: "http://teste.local"})
	if err != nil {
		t.Fatal(err)
	}
	rotas := append(Rotas(s, pool, usuario.New(pool).Nomes), RotasAnexos(s, pool, m)...)
	c.h = servidor.New(pool, "teste", rotas...)
	return pastaComAnexos{carteira: c, dir: dir}
}

// enviar faz o upload multipart; nomeArquivo é o nome declarado pelo navegador.
func (p pastaComAnexos) enviar(t *testing.T, token, cliente, nomeArquivo string, dados []byte, cabecalhos ...string) (int, map[string]any) {
	t.Helper()
	var corpo bytes.Buffer
	mw := multipart.NewWriter(&corpo)
	f, err := mw.CreateFormFile("arquivo", nomeArquivo)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.Write(dados); err != nil {
		t.Fatal(err)
	}
	if err := mw.Close(); err != nil {
		t.Fatal(err)
	}
	return p.pedir(t, token, http.MethodPost, "/v1/clientes/"+cliente+"/anexos", corpo.String(), append([]string{"Content-Type", mw.FormDataContentType()}, cabecalhos...)...)
}

func (p pastaComAnexos) anexoNovo(t *testing.T, token, cliente, nome string) string {
	t.Helper()
	st, r := p.enviar(t, token, cliente, nome, []byte(pdfMinimo))
	if st != http.StatusCreated {
		t.Fatalf("enviar %s = %d %v", nome, st, r)
	}
	return r["id"].(string)
}

func (p pastaComAnexos) anexos(t *testing.T, token, cliente string) []any {
	t.Helper()
	st, r := p.pedir(t, token, http.MethodGet, "/v1/clientes/"+cliente+"/anexos", "")
	if st != http.StatusOK {
		t.Fatalf("listar anexos = %d %v", st, r)
	}
	return r["itens"].([]any)
}

// baixar devolve o status e os bytes do arquivo do anexo.
func (p pastaComAnexos) baixar(t *testing.T, token, anexo string) (int, []byte) {
	t.Helper()
	r := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/v1/anexos-cliente/"+anexo+"/arquivo", nil)
	if token != "" {
		r.Header.Set("Cookie", sessao.NomeCookie+"="+token)
	}
	w := httptest.NewRecorder()
	p.h.ServeHTTP(w, r)
	return w.Code, w.Body.Bytes()
}

func TestAnexos_401(t *testing.T) {
	p := novaPastaComAnexos(t)
	zero := "00000000-0000-0000-0000-000000000000"
	for _, r := range [][2]string{{http.MethodGet, "/v1/clientes/" + zero + "/anexos"}, {http.MethodPost, "/v1/clientes/" + zero + "/anexos"},
		{http.MethodPatch, "/v1/anexos-cliente/" + zero}, {http.MethodDelete, "/v1/anexos-cliente/" + zero},
		{http.MethodGet, "/v1/anexos-cliente/" + zero + "/arquivo"}} {
		if st, _ := p.pedir(t, "", r[0], r[1], `{}`); st != http.StatusUnauthorized {
			t.Errorf("%s %s sem sessão = %d, quero 401", r[0], r[1], st)
		}
	}
}

// Cenários 29 e 31: o upload guarda o nome original, a lista mostra o anexo e o arquivo só sai pela sessão.
func TestAnexos_EnviarListarEBaixar(t *testing.T) {
	p := novaPastaComAnexos(t)
	cliente := p.criar(t, "a", `{"nome":"Maria","area":"civel"}`)
	id := p.anexoNovo(t, "a", cliente, "Procuração São João.pdf")
	itens := p.anexos(t, "a", cliente)
	if len(itens) != 1 {
		t.Fatalf("anexos = %v, quero 1", itens)
	}
	a := itens[0].(map[string]any)
	if a["id"] != id || a["nome"] != "Procuração São João.pdf" || a["origem"] != "upload" || a["mime"] != "application/pdf" ||
		a["tamanho"] != float64(len(pdfMinimo)) || a["enviadoPorNome"] != "Ana" {
		t.Errorf("anexo listado = %v", a)
	}
	if st, dados := p.baixar(t, "a", id); st != http.StatusOK || string(dados) != pdfMinimo {
		t.Errorf("baixar com sessão = %d, %d bytes", st, len(dados))
	}
	if st, _ := p.baixar(t, "", id); st != http.StatusUnauthorized {
		t.Errorf("baixar sem sessão = %d, quero 401", st)
	}
}

// Isolamento (cenário 35): o B não lista, não renomeia, não apaga nem baixa o anexo do A, e não envia para a pasta do A.
func TestAnexos_TenantBNaoMexeNoA(t *testing.T) {
	p := novaPastaComAnexos(t)
	clienteA := p.criar(t, "a", `{"nome":"Maria","area":"civel"}`)
	clienteB := p.criar(t, "b", `{"nome":"João","area":"civel"}`)
	id := p.anexoNovo(t, "a", clienteA, "rg.pdf")
	if st, _ := p.pedir(t, "b", http.MethodGet, "/v1/clientes/"+clienteA+"/anexos", ""); st != http.StatusNotFound {
		t.Errorf("B lista a pasta do A = %d, quero 404", st)
	}
	if st, _ := p.pedir(t, "b", http.MethodPatch, "/v1/anexos-cliente/"+id, `{"nome":"Invadido"}`); st != http.StatusNotFound {
		t.Errorf("B renomeia = %d, quero 404", st)
	}
	if st, _ := p.pedir(t, "b", http.MethodDelete, "/v1/anexos-cliente/"+id, ""); st != http.StatusNotFound {
		t.Errorf("B apaga = %d, quero 404", st)
	}
	if st, _ := p.baixar(t, "b", id); st != http.StatusNotFound {
		t.Errorf("B baixa = %d, quero 404", st)
	}
	if st, _ := p.enviar(t, "b", clienteA, "x.pdf", []byte(pdfMinimo)); st != http.StatusNotFound {
		t.Errorf("B envia para a pasta do A = %d, quero 404", st)
	}
	if n := len(p.anexos(t, "b", clienteB)); n != 0 {
		t.Errorf("pasta do B tem %d anexos, quero 0", n)
	}
	a := p.anexos(t, "a", clienteA)
	if len(a) != 1 || a[0].(map[string]any)["nome"] != "rg.pdf" {
		t.Errorf("anexos do A depois do B = %v", a)
	}
}

// x-limites: corpo acima do limite é 413 antes de ler o arquivo.
func TestAnexos_AcimaDoLimite413(t *testing.T) {
	p := novaPastaComAnexos(t)
	cliente := p.criar(t, "a", `{"nome":"Maria","area":"civel"}`)
	r := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/v1/clientes/"+cliente+"/anexos", bytes.NewReader([]byte("x")))
	r.Header.Set("Cookie", sessao.NomeCookie+"=a")
	r.Header.Set("Content-Type", "multipart/form-data; boundary=x")
	r.ContentLength = corpoMaxAnexo + 1
	w := httptest.NewRecorder()
	p.h.ServeHTTP(w, r)
	if w.Code != http.StatusRequestEntityTooLarge {
		t.Errorf("acima do limite = %d, quero 413", w.Code)
	}
	if n := len(p.anexos(t, "a", cliente)); n != 0 {
		t.Errorf("anexos depois do 413 = %d, quero 0", n)
	}
}

// O tipo vem dos bytes: executável com nome .pdf é 415 e não grava nada.
func TestAnexos_TipoNaoAceito415(t *testing.T) {
	p := novaPastaComAnexos(t)
	cliente := p.criar(t, "a", `{"nome":"Maria","area":"civel"}`)
	exe := append([]byte("MZ\x90\x00\x03\x00\x00\x00\x04\x00\x00\x00\xff\xff\x00\x00"), make([]byte, 64)...)
	for _, nome := range []string{"contrato.pdf", "programa.exe"} {
		if st, r := p.enviar(t, "a", cliente, nome, exe); st != http.StatusUnsupportedMediaType {
			t.Errorf("executável como %s = %d %v, quero 415", nome, st, r)
		}
	}
	if n := len(p.anexos(t, "a", cliente)); n != 0 {
		t.Errorf("anexos depois do 415 = %d, quero 0", n)
	}
	var midias int
	if err := p.pool.QueryRow(t.Context(), `SELECT count(*) FROM midias WHERE tenant_id = $1`, p.tenant["a"]).Scan(&midias); err != nil || midias != 0 {
		t.Errorf("mídias depois do 415 = %d, %v", midias, err)
	}
}

// Cenário 30: renomear troca só o nome mostrado; vazio é 422 com a mensagem da spec.
func TestAnexos_Renomear(t *testing.T) {
	p := novaPastaComAnexos(t)
	cliente := p.criar(t, "a", `{"nome":"Maria","area":"civel"}`)
	id := p.anexoNovo(t, "a", cliente, "rg.pdf")
	for _, vazio := range []string{`{"nome":""}`, `{"nome":"   "}`} {
		st, r := p.pedir(t, "a", http.MethodPatch, "/v1/anexos-cliente/"+id, vazio)
		if st != http.StatusUnprocessableEntity || r["title"] != "O nome não pode ficar vazio" {
			t.Errorf("renomear %s = %d %v, quero 422", vazio, st, r)
		}
	}
	if st, _ := p.pedir(t, "a", http.MethodPatch, "/v1/anexos-cliente/"+id, `{"nome":" RG da Maria "}`); st != http.StatusNoContent {
		t.Fatalf("renomear = %d", st)
	}
	a := p.anexos(t, "a", cliente)[0].(map[string]any)
	if a["nome"] != "RG da Maria" || a["mime"] != "application/pdf" {
		t.Errorf("depois de renomear = %v", a)
	}
	if st, dados := p.baixar(t, "a", id); st != http.StatusOK || string(dados) != pdfMinimo {
		t.Errorf("arquivo mudou ao renomear: %d", st)
	}
}

// Cenário 32: apagar tira o anexo e a mídia, e o item do barema ligado volta a pendente sem anexo.
func TestAnexos_ApagarSoltaOItemEApagaAMidia(t *testing.T) {
	p := novaPastaComAnexos(t)
	cliente := p.criar(t, "a", `{"nome":"Maria","area":"civel"}`)
	id := p.anexoNovo(t, "a", cliente, "rg.pdf")
	var midiaID pgtype.UUID
	if err := p.pool.QueryRow(t.Context(), `SELECT midia_id FROM anexos_cliente WHERE tenant_id = $1 AND id = $2`,
		p.tenant["a"], id).Scan(&midiaID); err != nil {
		t.Fatal(err)
	}
	item := p.inserir(t, `UPDATE itens_barema SET anexo_id = $3, status = 'recebido'
		WHERE id = (SELECT id FROM itens_barema WHERE tenant_id = $1 AND cliente_id = $2 ORDER BY ordem LIMIT 1)
		RETURNING id`, p.tenant["a"], cliente, id)
	arquivo := filepath.Join(p.dir, p.tenant["a"].String(), midiaID.String())
	if _, err := os.Stat(arquivo); err != nil {
		t.Fatalf("arquivo do anexo não está no disco: %v", err)
	}
	if st, _ := p.pedir(t, "a", http.MethodDelete, "/v1/anexos-cliente/"+id, ""); st != http.StatusNoContent {
		t.Fatalf("apagar = %d", st)
	}
	var status string
	var anexo pgtype.UUID
	if err := p.pool.QueryRow(t.Context(), `SELECT status, anexo_id FROM itens_barema WHERE id = $1`, item).Scan(&status, &anexo); err != nil {
		t.Fatal(err)
	}
	if status != "pendente" || anexo.Valid {
		t.Errorf("item depois de apagar = %s %v, quero pendente sem anexo", status, anexo)
	}
	var midias int
	if err := p.pool.QueryRow(t.Context(), `SELECT count(*) FROM midias WHERE tenant_id = $1 AND id = $2`,
		p.tenant["a"], midiaID).Scan(&midias); err != nil || midias != 0 {
		t.Errorf("mídia depois de apagar = %d, %v", midias, err)
	}
	if _, err := os.Stat(arquivo); !os.IsNotExist(err) {
		t.Errorf("arquivo continua no disco: %v", err)
	}
	if n := len(p.anexos(t, "a", cliente)); n != 0 {
		t.Errorf("anexos depois de apagar = %d", n)
	}
	if st, _ := p.pedir(t, "a", http.MethodDelete, "/v1/anexos-cliente/"+id, ""); st != http.StatusNotFound {
		t.Errorf("apagar de novo = %d, quero 404", st)
	}
}

// zeros é um leitor infinito de bytes zero, para o corpo real acima do limite.
type zeros struct{}

func (zeros) Read(b []byte) (int, error) { clear(b); return len(b), nil }

// x-limites com corpo real, sem Content-Length: o MaxBytesReader corta a leitura e responde 413.
func TestAnexos_CorpoRealAcimaDoLimite413(t *testing.T) {
	p := novaPastaComAnexos(t)
	cliente := p.criar(t, "a", `{"nome":"Maria","area":"civel"}`)
	var inicio bytes.Buffer
	mw := multipart.NewWriter(&inicio)
	if _, err := mw.CreateFormFile("arquivo", "grande.pdf"); err != nil {
		t.Fatal(err)
	}
	inicio.WriteString(pdfMinimo)
	fim := "\r\n--" + mw.Boundary() + "--\r\n"
	corpo := io.MultiReader(&inicio, io.LimitReader(zeros{}, corpoMaxAnexo+1), bytes.NewReader([]byte(fim)))
	r := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/v1/clientes/"+cliente+"/anexos", corpo)
	r.Header.Set("Cookie", sessao.NomeCookie+"=a")
	r.Header.Set("Content-Type", mw.FormDataContentType())
	w := httptest.NewRecorder()
	p.h.ServeHTTP(w, r)
	if w.Code != http.StatusRequestEntityTooLarge {
		t.Errorf("corpo real acima do limite = %d, quero 413", w.Code)
	}
	if n := len(p.anexos(t, "a", cliente)); n != 0 {
		t.Errorf("anexos depois do 413 = %d, quero 0", n)
	}
}

// Enviar para a pasta de outro escritório é 404 e não deixa arquivo órfão no disco da mídia.
func TestAnexos_PastaDeOutroNaoDeixaArquivo(t *testing.T) {
	p := novaPastaComAnexos(t)
	clienteA := p.criar(t, "a", `{"nome":"Maria","area":"civel"}`)
	if st, _ := p.enviar(t, "b", clienteA, "x.pdf", []byte(pdfMinimo)); st != http.StatusNotFound {
		t.Fatalf("B envia para a pasta do A = %d, quero 404", st)
	}
	var arquivos []string
	err := filepath.WalkDir(p.dir, func(caminho string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			arquivos = append(arquivos, caminho)
		}
		return err
	})
	if err != nil || len(arquivos) != 0 {
		t.Errorf("arquivos no disco depois do 404 = %v, %v; quero nenhum", arquivos, err)
	}
	var midias int
	if err := p.pool.QueryRow(t.Context(), `SELECT count(*) FROM midias WHERE tenant_id = $1`, p.tenant["b"]).Scan(&midias); err != nil || midias != 0 {
		t.Errorf("mídias depois do 404 = %d, %v", midias, err)
	}
}

// A mesma Idempotency-Key devolve o mesmo anexo: uma linha e um arquivo.
func TestAnexos_MesmaChaveUmAnexo(t *testing.T) {
	p := novaPastaComAnexos(t)
	cliente := p.criar(t, "a", `{"nome":"Maria","area":"civel"}`)
	chave := "0190a0b0-0000-7000-8000-0000000000d1"
	st1, r1 := p.enviar(t, "a", cliente, "rg.pdf", []byte(pdfMinimo), "Idempotency-Key", chave)
	st2, r2 := p.enviar(t, "a", cliente, "rg.pdf", []byte(pdfMinimo), "Idempotency-Key", chave)
	if st1 != http.StatusCreated || st2 != http.StatusCreated || r1["id"] != r2["id"] {
		t.Fatalf("repetir a chave = %d %v, %d %v; quero o mesmo id", st1, r1, st2, r2)
	}
	if n := len(p.anexos(t, "a", cliente)); n != 1 {
		t.Errorf("anexos depois de repetir = %d, quero 1", n)
	}
	var midias int
	if err := p.pool.QueryRow(t.Context(), `SELECT count(*) FROM midias WHERE tenant_id = $1`, p.tenant["a"]).Scan(&midias); err != nil || midias != 1 {
		t.Errorf("mídias depois de repetir = %d, %v; quero 1", midias, err)
	}
	if st, _ := p.enviar(t, "a", cliente, "rg.pdf", []byte(pdfMinimo), "Idempotency-Key", "nao-uuid"); st != http.StatusBadRequest {
		t.Errorf("chave inválida = %d, quero 400", st)
	}
}

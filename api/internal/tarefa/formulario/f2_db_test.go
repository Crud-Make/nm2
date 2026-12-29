package formulario

import (
	"bytes"
	"encoding/json"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
)

// Spec 055-F2 pelas rotas: arquivo e assinatura viram anexo (e o campo tipo arquivos), pessoas confere a equipe do
// tenant certo, e as várias páginas cobram a obrigatória de qualquer página.

var (
	pngDeTeste = []byte("\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR")
	pdfDeTeste = []byte("%PDF-1.4\n%fim")
)

type arquivoDoTeste struct {
	nome  string
	dados []byte
}

// pedirMultipart manda o envio público em multipart: respostas em JSON e os arquivos no campo arquivos.
func (c cenaFormulario) pedirMultipart(t *testing.T, caminho, respostas string, arqs ...arquivoDoTeste) (int, map[string]any, string) {
	t.Helper()
	var corpo bytes.Buffer
	mw := multipart.NewWriter(&corpo)
	if err := mw.WriteField("respostas", respostas); err != nil {
		t.Fatal(err)
	}
	for _, a := range arqs {
		w, err := mw.CreateFormFile("arquivos", a.nome)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = w.Write(a.dados)
	}
	_ = mw.Close()
	r := httptest.NewRequestWithContext(t.Context(), http.MethodPost, caminho, &corpo)
	r.Header.Set("Content-Type", mw.FormDataContentType())
	r.RemoteAddr = "203.0.113.7:5000"
	w := httptest.NewRecorder()
	c.h.ServeHTTP(w, r)
	var saida map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &saida)
	return w.Code, saida, w.Body.String()
}

// publicado cria o formulário com as perguntas e a config dadas e publica; devolve o caminho público.
func (c cenaFormulario) publicado(t *testing.T, perguntas, config string) (id, publico string) {
	t.Helper()
	if config == "" {
		config = `{"responsavelIds": [], "respostasNaDescricao": true, "textoBotao": "Enviar", "mensagemFinal": "Valeu"}`
	}
	corpo := `{"nome": "F2", "perguntas": ` + perguntas + `, "config": ` + config + `}`
	st, f, b := c.pedir(t, "gestor", http.MethodPost, "/v1/clicknm/listas/"+c.a.lista.String()+"/formularios", corpo)
	if st != http.StatusCreated {
		t.Fatalf("criar formulário = %d %s", st, b)
	}
	id = f["id"].(string)
	if st, _, b := c.pedir(t, "gestor", http.MethodPost, "/v1/clicknm/formularios/"+id+"/publicar", ""); st != http.StatusOK {
		t.Fatalf("publicar = %d %s", st, b)
	}
	return id, "/v1/publico/formulario/" + f["token"].(string)
}

func recusouEm(t *testing.T, st int, p map[string]any, pergunta string) {
	t.Helper()
	if st != http.StatusUnprocessableEntity || p["detail"] != pergunta {
		t.Fatalf("quero 422 com %q, veio %d %v", pergunta, st, p)
	}
}

func TestFormularioArquivoEAssinaturaViramAnexo(t *testing.T) {
	c := novaCenaFormulario(t)
	docs := campoDoEspaco(t, c.pool, c.a, "Documentos", "arquivos", `{}`, false)
	_, publico := c.publicado(t, `[{"id": "nome", "tipo": "texto_curto", "titulo": "Nome", "obrigatoria": true, "destino": "nome"},
		{"id": "doc", "tipo": "arquivo", "titulo": "Documento", "obrigatoria": true, "destino": "campo:`+docs.String()+`"},
		{"id": "ass", "tipo": "assinatura", "titulo": "Assinatura", "obrigatoria": true}]`, "")
	certo := `{"respostas": [{"perguntaId": "nome", "valor": "Maria"}, {"perguntaId": "doc", "arquivoIndice": 0}, {"perguntaId": "ass", "arquivoIndice": 1}]}`
	st, p, _ := c.pedirMultipart(t, publico, certo, arquivoDoTeste{"peca.pdf", pngDeTeste}, arquivoDoTeste{"ass.pdf", pdfDeTeste})
	recusouEm(t, st, p, "ass")
	st, p, _ = c.pedirMultipart(t, publico, certo, arquivoDoTeste{"x.bin", []byte{0, 1, 2, 3, 0xfe}}, arquivoDoTeste{"ass.png", pngDeTeste})
	recusouEm(t, st, p, "doc")
	st, p, _ = c.pedir(t, "", http.MethodPost, publico, `{"respostas": [{"perguntaId": "nome", "valor": "Maria"}]}`)
	recusouEm(t, st, p, "doc") // o JSON puro da F1 continua valendo
	if st, _, b := c.pedirMultipart(t, publico, certo, arquivoDoTeste{"peca.pdf", pdfDeTeste}, arquivoDoTeste{"ass.png", pngDeTeste}); st != http.StatusCreated {
		t.Fatalf("envio com arquivos = %d %s", st, b)
	}
	var tarefa, anexoDoc pgtype.UUID
	if err := c.pool.QueryRow(t.Context(), `SELECT t.id, a.id FROM tarefas t JOIN tarefas_anexos a ON a.tenant_id = t.tenant_id
		AND a.tarefa_id = t.id AND a.nome = 'peca.pdf' WHERE t.tenant_id = $1 AND t.origem = 'formulario'`, c.a.tenant).Scan(&tarefa, &anexoDoc); err != nil {
		t.Fatalf("anexo do arquivo: %v", err)
	}
	if n := c.contar(t, `SELECT count(*) FROM tarefas_anexos a JOIN midias m ON m.tenant_id = a.tenant_id AND m.id = a.midia_id
		WHERE a.tenant_id = $1 AND a.tarefa_id = $2 AND a.enviado_por IS NULL`, c.a.tenant, tarefa); n != 2 {
		t.Fatalf("anexos da tarefa = %d, quero o arquivo e a assinatura", n)
	}
	var valor string
	if err := c.pool.QueryRow(t.Context(), `SELECT valor::text FROM tarefas_campos_valores WHERE tenant_id = $1 AND tarefa_id = $2
		AND campo_id = $3`, c.a.tenant, tarefa, docs).Scan(&valor); err != nil || valor != `["`+anexoDoc.String()+`"]` {
		t.Fatalf("campo tipo arquivos = %q %v", valor, err)
	}
	if n := c.contar(t, `SELECT count(*) FROM tarefas WHERE tenant_id = $1 AND origem = 'formulario'`, c.a.tenant); n != 1 {
		t.Fatalf("envio recusado criou tarefa: %d", n)
	}
}

func TestFormularioPessoasConfereAEquipeDoTenant(t *testing.T) {
	c := novaCenaFormulario(t)
	quem := campoDoEspaco(t, c.pool, c.a, "Envolvidos", "pessoas", `{"varias": true}`, false)
	umSo := campoDoEspaco(t, c.pool, c.a, "Dono", "pessoas", `{"varias": false}`, false)
	pergunta := `[{"id": "nome", "tipo": "texto_curto", "titulo": "Nome", "obrigatoria": true, "destino": "nome"},
		{"id": "quem", "tipo": "pessoas", "titulo": "Quem atende", "obrigatoria": true, "varias": true, "destino": "campo:%s"},
		{"id": "resp", "tipo": "pessoas", "titulo": "Responsável", "obrigatoria": false}]`
	corpo := `{"nome": "P", "perguntas": ` + strings.Replace(pergunta, "%s", umSo.String(), 1) + `}`
	st, p, _ := c.pedir(t, "gestor", http.MethodPost, "/v1/clicknm/listas/"+c.a.lista.String()+"/formularios", corpo)
	recusouEm(t, st, p, "perguntas[1].destino") // várias pessoas não cabem no campo de uma só
	_, publico := c.publicado(t, strings.Replace(pergunta, "%s", quem.String(), 1), "")
	inativo := atendenteNovo(t, c.pool, c.a.escritorio).UsuarioID
	if _, err := c.pool.Exec(t.Context(), `UPDATE usuarios SET ativo = false WHERE tenant_id = $1 AND id = $2`, c.a.tenant, inativo); err != nil {
		t.Fatal(err)
	}
	st, _, bruto := c.pedir(t, "", http.MethodGet, publico, "")
	if st != http.StatusOK || !strings.Contains(bruto, `"pessoasElegiveis":[`) || !strings.Contains(bruto, c.a.usuario.String()) ||
		strings.Contains(bruto, inativo.String()) || strings.Contains(bruto, c.b.usuario.String()) || !strings.Contains(bruto, `"varias":true`) {
		t.Fatalf("página com a equipe = %d %s", st, bruto)
	}
	envio := func(quemIDs, resp string) string {
		return `{"respostas": [{"perguntaId": "nome", "valor": "X"}, {"perguntaId": "quem", "valor": ` + quemIDs + `}, {"perguntaId": "resp", "valor": ` + resp + `}]}`
	}
	ana := `"` + c.a.usuario.String() + `"`
	st, p, _ = c.pedir(t, "", http.MethodPost, publico, envio(`["`+c.b.usuario.String()+`"]`, "null"))
	recusouEm(t, st, p, "quem") // pessoa de outro tenant
	st, p, _ = c.pedir(t, "", http.MethodPost, publico, envio(`["`+inativo.String()+`"]`, "null"))
	recusouEm(t, st, p, "quem")
	st, p, _ = c.pedir(t, "", http.MethodPost, publico, envio("["+ana+"]", "["+ana+`, "`+c.b.usuario.String()+`"]`))
	recusouEm(t, st, p, "resp") // sem varias, uma só
	if st, _, b := c.pedir(t, "", http.MethodPost, publico, envio("["+ana+"]", ana)); st != http.StatusCreated {
		t.Fatalf("envio com pessoas = %d %s", st, b)
	}
	var valor, rica string
	if err := c.pool.QueryRow(t.Context(), `SELECT v.valor::text, t.descricao_rica::text FROM tarefas t JOIN tarefas_campos_valores v
		ON v.tenant_id = t.tenant_id AND v.tarefa_id = t.id AND v.campo_id = $2 WHERE t.tenant_id = $1 AND t.origem = 'formulario'`,
		c.a.tenant, quem).Scan(&valor, &rica); err != nil || valor != "["+ana+"]" || !strings.Contains(rica, "Dra. Ana") {
		t.Fatalf("campo pessoas = %q, descrição %q, %v", valor, rica, err)
	}
}

func TestFormularioVariasPaginas(t *testing.T) {
	c := novaCenaFormulario(t)
	corpo := `{"nome": "P", "perguntas": [{"id": "a", "tipo": "texto_curto", "titulo": "A", "obrigatoria": false, "pagina": 10}]}`
	st, p, _ := c.pedir(t, "gestor", http.MethodPost, "/v1/clicknm/listas/"+c.a.lista.String()+"/formularios", corpo)
	recusouEm(t, st, p, "perguntas[0].pagina")
	_, publico := c.publicado(t, `[{"id": "tem", "tipo": "escolha_unica", "titulo": "Tem processo?", "obrigatoria": true, "opcoes": ["Sim", "Não"]},
		{"id": "num", "tipo": "texto_curto", "titulo": "Número", "obrigatoria": true, "pagina": 1, "mostrarSe": {"perguntaId": "tem", "igual": "Sim"}},
		{"id": "fim", "tipo": "texto_longo", "titulo": "Algo mais", "obrigatoria": true, "pagina": 2}]`, "")
	if _, _, b := c.pedir(t, "", http.MethodGet, publico, ""); !strings.Contains(b, `"id":"fim","tipo":"texto_longo","titulo":"Algo mais","obrigatoria":true,"pagina":2`) {
		t.Fatalf("página pública sem a página da pergunta: %s", b)
	}
	st, p, _ = c.pedir(t, "", http.MethodPost, publico, `{"respostas": [{"perguntaId": "tem", "valor": "Não"}]}`)
	recusouEm(t, st, p, "fim") // obrigatória da página 3
	st, p, _ = c.pedir(t, "", http.MethodPost, publico, `{"respostas": [{"perguntaId": "tem", "valor": "Sim"}, {"perguntaId": "fim", "valor": "ok"}]}`)
	recusouEm(t, st, p, "num") // mostrarSe entre páginas
	if st, _, b := c.pedir(t, "", http.MethodPost, publico, `{"respostas": [{"perguntaId": "tem", "valor": "Não"}, {"perguntaId": "num", "valor": "x"}, {"perguntaId": "fim", "valor": "ok"}]}`); st != http.StatusCreated {
		t.Fatalf("envio de várias páginas = %d %s", st, b)
	}
}

// TestFormularioMaxCincoPerguntasDeArquivo: o editor não deixa nascer um formulário que o envio nunca consegue
// mandar (o multipart aceita até 5 arquivos, spec 055-F2).
func TestFormularioMaxCincoPerguntasDeArquivo(t *testing.T) {
	c := novaCenaFormulario(t)
	seis := make([]string, 6)
	for i := range seis {
		seis[i] = fmt.Sprintf(`{"id": "a%d", "tipo": "arquivo", "titulo": "Arquivo %d", "obrigatoria": false}`, i, i)
	}
	corpo := `{"nome": "Demais", "perguntas": [` + strings.Join(seis, ",") + `]}`
	st, p, _ := c.pedir(t, "gestor", http.MethodPost, "/v1/clicknm/listas/"+c.a.lista.String()+"/formularios", corpo)
	recusouEm(t, st, p, "perguntas")
}

// TestFormularioArquivoAssinaturaEPessoasNoMesmoEnvio: as três perguntas que viram anexo ou campo da equipe, no
// mesmo multipart, criando uma tarefa só.
func TestFormularioArquivoAssinaturaEPessoasNoMesmoEnvio(t *testing.T) {
	c := novaCenaFormulario(t)
	_, publico := c.publicado(t, `[{"id": "nome", "tipo": "texto_curto", "titulo": "Nome", "obrigatoria": true, "destino": "nome"},
		{"id": "doc", "tipo": "arquivo", "titulo": "Documento", "obrigatoria": true},
		{"id": "ass", "tipo": "assinatura", "titulo": "Assinatura", "obrigatoria": true},
		{"id": "quem", "tipo": "pessoas", "titulo": "Quem atende", "obrigatoria": true}]`, "")
	envio := `{"respostas": [{"perguntaId": "nome", "valor": "Carla"}, {"perguntaId": "doc", "arquivoIndice": 0},
		{"perguntaId": "ass", "arquivoIndice": 1}, {"perguntaId": "quem", "valor": "` + c.a.usuario.String() + `"}]}`
	st, _, b := c.pedirMultipart(t, publico, envio, arquivoDoTeste{"peca.pdf", pdfDeTeste}, arquivoDoTeste{"ass.png", pngDeTeste})
	if st != http.StatusCreated {
		t.Fatalf("envio com arquivo, assinatura e pessoas = %d %s", st, b)
	}
	if n := c.contar(t, `SELECT count(*) FROM tarefas_anexos a JOIN tarefas t ON t.tenant_id = a.tenant_id AND t.id = a.tarefa_id
		WHERE t.tenant_id = $1 AND t.origem = 'formulario'`, c.a.tenant); n != 2 {
		t.Fatalf("anexos do envio combinado = %d, quero 2", n)
	}
}

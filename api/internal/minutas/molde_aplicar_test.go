package minutas

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

// corpoMolde embrulha os parágrafos num document.xml com os prefixos do Word, da equação e do desenho.
func corpoMolde(paragrafos string) string {
	return `<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main" ` +
		`xmlns:m="http://schemas.openxmlformats.org/officeDocument/2006/math" ` +
		`xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main"><w:body>` + paragrafos + `</w:body></w:document>`
}

func conferirDoc(t *testing.T, r moldado, quero string) {
	t.Helper()
	if got := r.partes[parteDocumento]; got != quero {
		t.Errorf("document.xml =\n%s\nquero\n%s", got, quero)
	}
}

func TestDuasTrocasDoMesmoTrechoCaemNasOcorrenciasOriginais(t *testing.T) {
	doc := corpoMolde(`<w:p><w:r><w:t>o autor e o autor</w:t></w:r></w:p>`)
	r := moldarEm(t, doc, trocaIA{Paragrafo: 1, Trecho: "autor", Novo: "autor X"}, trocaIA{Paragrafo: 1, Trecho: "autor", Novo: "Y"})
	conferirDoc(t, r, strings.Replace(doc, "o autor e o autor", "o autor X e o Y", 1))
	if r.alts[0].Conferir || r.alts[1].Conferir {
		t.Errorf("alterações = %+v", r.alts)
	}
}

func TestTrocaSobrepostaViraConferir(t *testing.T) {
	doc := corpoMolde(`<w:p><w:r><w:t>o autor e o réu</w:t></w:r></w:p>`)
	r := moldarEm(t, doc, trocaIA{Paragrafo: 1, Trecho: "o autor", Novo: "A"}, trocaIA{Paragrafo: 1, Trecho: "autor e", Novo: "B"})
	conferirDoc(t, r, strings.Replace(doc, "o autor e o réu", "A e o réu", 1))
	if r.alts[0].Conferir || !r.alts[1].Conferir {
		t.Errorf("alterações = %+v", r.alts)
	}
}

func TestGrafiaDiferenteDoMesmoDadoNaoViraConferir(t *testing.T) {
	doc := corpoMolde(`<w:p><w:r><w:t>Autor: MARIA SOUZA, CPF 52998224725, e 529.982.247-25.</w:t></w:r></w:p>`)
	r := moldarEm(t, doc,
		trocaIA{Paragrafo: 1, Trecho: "maria souza", Novo: "Maria Souza Lima"},
		trocaIA{Paragrafo: 1, Trecho: "529.982.247-25", Novo: "111.444.777-35"},
		trocaIA{Paragrafo: 1, Trecho: "52998224725", Novo: "11144477735"})
	conferirDoc(t, r, strings.Replace(doc, "MARIA SOUZA, CPF 52998224725, e 529.982.247-25.", "Maria Souza Lima, CPF 111.444.777-35, e 11144477735.", 1))
	quero := []string{"MARIA SOUZA", "52998224725", "529.982.247-25"}
	for i, a := range r.alts {
		if a.Conferir || a.Antes != quero[i] {
			t.Errorf("alteração %d = %+v; quero o trecho real %q", i, a, quero[i])
		}
	}
}

func TestXMLSpaceComOutroValorEReescrito(t *testing.T) {
	doc := corpoMolde(`<w:p><w:r><w:t xml:space="default">abc</w:t></w:r></w:p>`)
	r := moldarEm(t, doc, trocaIA{Paragrafo: 1, Trecho: "abc", Novo: "abc "})
	conferirDoc(t, r, strings.Replace(doc, `<w:t xml:space="default">abc</w:t>`, `<w:t xml:space="preserve">abc </w:t>`, 1))
}

func TestParagrafoAninhadoEquacaoEDesenhoTravam(t *testing.T) {
	doc := corpoMolde(`<w:p><w:r><w:t>fora</w:t></w:r><w:p><w:r><w:t>dentro</w:t></w:r></w:p></w:p>` +
		`<w:p><w:r><w:t>x</w:t></w:r><m:oMath><m:r><m:t>a+b</m:t></m:r></m:oMath></w:p>` +
		`<w:p><w:r><w:t>y</w:t></w:r><a:p><a:r><a:t>z</a:t></a:r></a:p></w:p>`)
	r := moldarEm(t, doc, trocaIA{Paragrafo: 1, Trecho: "fora", Novo: "1"}, trocaIA{Paragrafo: 2, Trecho: "dentro", Novo: "2"},
		trocaIA{Paragrafo: 3, Trecho: "x", Novo: "3"}, trocaIA{Paragrafo: 4, Trecho: "y", Novo: "4"})
	conferirDoc(t, r, strings.Replace(doc, "<w:t>y</w:t>", "<w:t>4</w:t>", 1))
	textos := []string{"fora", "dentro", "x", "y"}
	for i, p := range r.ps {
		if p.texto() != textos[i] || p.travado != (i < 3) {
			t.Errorf("parágrafo %d = %q travado %v", i+1, p.texto(), p.travado)
		}
	}
}

func TestTrechoQueAtravessaTabulacaoViraConferir(t *testing.T) {
	doc := corpoMolde(`<w:p><w:pPr><w:tabs><w:tab w:val="left" w:pos="720"/></w:tabs></w:pPr>` +
		`<w:r><w:t>Nome:</w:t><w:tab/><w:t>Fulano</w:t><w:br/><w:t>fim</w:t></w:r></w:p>`)
	r := moldarEm(t, doc, trocaIA{Paragrafo: 1, Trecho: "Nome:\tFulano", Novo: "X"}, trocaIA{Paragrafo: 1, Trecho: "fim", Novo: "FIM"})
	conferirDoc(t, r, strings.Replace(doc, "<w:t>fim</w:t>", "<w:t>FIM</w:t>", 1))
	if r.ps[0].texto() != "Nome:\tFulano\nfim" || !r.alts[0].Conferir || r.alts[1].Conferir {
		t.Errorf("texto %q, alterações %+v", r.ps[0].texto(), r.alts)
	}
}

func TestConferirMarcadoNaOcorrenciaCerta(t *testing.T) {
	doc := corpoMolde(`<w:tbl><w:tr><w:tc><w:p><w:r><w:t>Célula e Célula</w:t></w:r></w:p></w:tc></w:tr></w:tbl>`)
	r := moldarEm(t, doc, trocaIA{Paragrafo: 1, Trecho: "Célula", Novo: "A"}, trocaIA{Paragrafo: 1, Trecho: "célula", Novo: "B"})
	if got := documentoMolde(r.ps, r.versao).Content[0].Content[0].Text; got != "[CONFERIR: Célula] e [CONFERIR: Célula]" {
		t.Errorf("versão = %q", got)
	}
	conferirDoc(t, r, doc)
	vazio := documentoMolde(nil, nil)
	b, _ := json.Marshal(vazio)
	if len(vazio.Content) != 1 || vazio.Content[0].Type != "paragraph" || !documentoValido(b) {
		t.Errorf("documento vazio = %+v", vazio)
	}
}

func TestModeloGrandeDemaisParaOMolde(t *testing.T) {
	ps := []*paragrafoMolde{{numero: 1, ts: []*textoW{{texto: strings.Repeat("a", maxCharsMolde)}}}}
	if _, err := listarParagrafos(ps, func(s string) (string, error) { return s, nil }); !errors.Is(err, motivoMoldeGrande) {
		t.Errorf("err = %v, quero motivoMoldeGrande", err)
	}
}

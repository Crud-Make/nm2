package minutas

import (
	"archive/zip"
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
)

// docMolde tem runs de formatação diferente (p1), entidade XML (p2), tabela (p3), um run simples (p4) e campo (p5).
const docMolde = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` + "\n" +
	`<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"><w:body>` +
	`<w:p><w:r><w:rPr><w:b/></w:rPr><w:t xml:space="preserve">Autor: </w:t></w:r><w:r><w:rPr><w:i/></w:rPr><w:t>Fulano de Tal</w:t></w:r></w:p>` +
	`<w:p><w:r><w:t xml:space="preserve">Valor: R$ 1.000,00 &amp; juros</w:t></w:r></w:p>` +
	`<w:tbl><w:tr><w:tc><w:p><w:r><w:t>Célula</w:t></w:r></w:p></w:tc></w:tr></w:tbl>` +
	`<w:p><w:r><w:rPr><w:sz w:val="28"/></w:rPr><w:t>Data: 01/01/2020</w:t></w:r></w:p>` +
	`<w:p><w:fldSimple w:instr="PAGE"><w:r><w:t>1</w:t></w:r></w:fldSimple></w:p>` +
	`<w:sectPr/></w:body></w:document>`

const estilosMolde = `<w:styles xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"><w:style w:styleId="Normal"/></w:styles>`

// zipMolde monta o .docx em memória.
func zipMolde(t *testing.T, doc string) []byte {
	t.Helper()
	var b bytes.Buffer
	w := zip.NewWriter(&b)
	for _, p := range []struct{ nome, conteudo string }{
		{"[Content_Types].xml", `<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"/>`},
		{parteDocumento, doc}, {"word/styles.xml", estilosMolde},
	} {
		f, err := w.Create(p.nome)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := f.Write([]byte(p.conteudo)); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func partesZip(t *testing.T, arquivo []byte) map[string]string {
	t.Helper()
	z, err := zip.NewReader(bytes.NewReader(arquivo), int64(len(arquivo)))
	if err != nil {
		t.Fatalf("docx não abre: %v", err)
	}
	partes := map[string]string{}
	for _, f := range z.File {
		r, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		c, err := io.ReadAll(r)
		_ = r.Close()
		if err != nil {
			t.Fatal(err)
		}
		partes[f.Name] = string(c)
	}
	return partes
}

func semTarja(s string) string { return s }

// moldado é o resultado de aplicar as trocas num .docx de teste.
type moldado struct {
	alts   []AlteracaoMolde
	ps     []*paragrafoMolde
	versao map[int][]edicao
	partes map[string]string
}

// moldarEm aplica as trocas no .docx com o document.xml dado.
func moldarEm(t *testing.T, doc string, trocas ...trocaIA) moldado {
	t.Helper()
	z, xmlDoc, ps, err := abrirMolde(zipMolde(t, doc))
	if err != nil {
		t.Fatal(err)
	}
	alts, versao := aplicarTrocas(ps, trocas, semTarja)
	novo, err := regravarDocx(z, escreverMolde(xmlDoc, ps))
	if err != nil {
		t.Fatal(err)
	}
	return moldado{alts: alts, ps: ps, versao: versao, partes: partesZip(t, novo)}
}

// moldar aplica as trocas no docMolde e devolve as alterações e as partes do .docx novo.
func moldar(t *testing.T, trocas ...trocaIA) ([]AlteracaoMolde, map[string]string) {
	t.Helper()
	r := moldarEm(t, docMolde, trocas...)
	return r.alts, r.partes
}

func TestParagrafosDoMolde(t *testing.T) {
	_, _, ps, err := abrirMolde(zipMolde(t, docMolde))
	if err != nil {
		t.Fatal(err)
	}
	quero := []struct {
		texto   string
		travado bool
	}{{"Autor: Fulano de Tal", false}, {"Valor: R$ 1.000,00 & juros", false}, {"Célula", true}, {"Data: 01/01/2020", false}, {"1", true}}
	if len(ps) != len(quero) {
		t.Fatalf("parágrafos = %d, quero %d", len(ps), len(quero))
	}
	for i, q := range quero {
		if ps[i].numero != i+1 || ps[i].texto() != q.texto || ps[i].travado != q.travado {
			t.Errorf("parágrafo %d = %d %q travado %v; quero %+v", i+1, ps[i].numero, ps[i].texto(), ps[i].travado, q)
		}
	}
}

func TestTrocaDentroDeUmRunMudaSoOTrecho(t *testing.T) {
	alts, partes := moldar(t, trocaIA{Paragrafo: 4, Trecho: "01/01/2020", Novo: "05/11/2026"}, trocaIA{Paragrafo: 2, Trecho: "1.000,00", Novo: "2.500,00"})
	quero := strings.NewReplacer("01/01/2020", "05/11/2026", "1.000,00", "2.500,00").Replace(docMolde)
	if partes[parteDocumento] != quero {
		t.Errorf("document.xml =\n%s\nquero\n%s", partes[parteDocumento], quero)
	}
	for _, a := range alts {
		if a.Conferir {
			t.Errorf("troca segura marcada conferir: %+v", a)
		}
	}
}

func TestTrocaQueAtravessaRunsGuardaAFormatacaoDoPrimeiro(t *testing.T) {
	_, partes := moldar(t, trocaIA{Paragrafo: 1, Trecho: "Autor: Fulano", Novo: "Requerente: Beltrano"})
	quero := strings.NewReplacer(`<w:t xml:space="preserve">Autor: </w:t>`, `<w:t xml:space="preserve">Requerente: Beltrano</w:t>`,
		`<w:t>Fulano de Tal</w:t>`, `<w:t xml:space="preserve"> de Tal</w:t>`).Replace(docMolde)
	if partes[parteDocumento] != quero {
		t.Errorf("document.xml =\n%s\nquero\n%s", partes[parteDocumento], quero)
	}
}

func TestEspacoNaPontaGanhaPreserve(t *testing.T) {
	_, partes := moldar(t, trocaIA{Paragrafo: 1, Trecho: "Fulano de Tal", Novo: "Beltrano "}, trocaIA{Paragrafo: 4, Trecho: "Data: ", Novo: " "})
	quero := strings.NewReplacer(`<w:t>Fulano de Tal</w:t>`, `<w:t xml:space="preserve">Beltrano </w:t>`,
		`<w:t>Data: 01/01/2020</w:t>`, `<w:t xml:space="preserve"> 01/01/2020</w:t>`).Replace(docMolde)
	if partes[parteDocumento] != quero {
		t.Errorf("document.xml =\n%s\nquero\n%s", partes[parteDocumento], quero)
	}
}

func TestTrocaInseguraViraConferirSemMudarOArquivo(t *testing.T) {
	r := moldarEm(t, docMolde,
		trocaIA{Paragrafo: 3, Trecho: "Célula", Novo: "Outra"},
		trocaIA{Paragrafo: 1, Trecho: "não existe", Novo: "x"},
		trocaIA{Paragrafo: 5, Trecho: "1", Novo: "2"},
		trocaIA{Paragrafo: 99, Trecho: "Data", Novo: "x"},
	)
	alts, partes := r.alts, r.partes
	if partes[parteDocumento] != docMolde || partes["word/styles.xml"] != estilosMolde {
		t.Errorf("arquivo mudou com troca insegura:\n%s", partes[parteDocumento])
	}
	for _, a := range alts {
		if !a.Conferir {
			t.Errorf("troca insegura sem conferir: %+v", a)
		}
	}
	doc := documentoMolde(r.ps, r.versao)
	if got := doc.Content[2].Content[0].Text; got != "[CONFERIR: Célula]" {
		t.Errorf("parágrafo da tabela na versão = %q", got)
	}
}

func TestRestoDoDocxIdentico(t *testing.T) {
	_, partes := moldar(t, trocaIA{Paragrafo: 4, Trecho: "Data", Novo: "Em"})
	if partes["word/styles.xml"] != estilosMolde || !strings.HasPrefix(partes["[Content_Types].xml"], "<Types") || len(partes) != 3 {
		t.Errorf("partes = %v", partes)
	}
}

func TestDocxCorrompidoNaoAbre(t *testing.T) {
	for nome, arquivo := range map[string][]byte{
		"zip": []byte("isto não é um zip"),
		"xml": zipMolde(t, `<w:document><w:body><w:p>`),
		"sem parte": func() []byte {
			b := zipMolde(t, docMolde)
			return bytes.ReplaceAll(b, []byte(parteDocumento), []byte("word/documenx.xml"))
		}(),
	} {
		if _, _, _, err := abrirMolde(arquivo); !errors.Is(err, errDocxNaoAbre) {
			t.Errorf("%s: err = %v, quero errDocxNaoAbre", nome, err)
		}
	}
}

func TestLerTrocas(t *testing.T) {
	trocas, err := lerTrocas("Seguem as trocas:\n```json\n{\"trocas\":[{\"paragrafo\":1,\"trecho\":\"a\",\"novo\":\"b\",\"motivo\":\"x\"}]}\n```\nPronto.")
	if err != nil || len(trocas) != 1 || trocas[0].Novo != "b" {
		t.Errorf("trocas = %+v, %v", trocas, err)
	}
	for _, ruim := range []string{"não é json", `{"trocas":[{"paragrafo":"1"}]}`, `{"outra":1}`, "{sem fim"} {
		if _, err := lerTrocas(ruim); !errors.Is(err, motivoTrocasInvalidas) {
			t.Errorf("%s: err = %v", ruim, err)
		}
	}
}

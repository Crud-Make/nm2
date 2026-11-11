package minutas

import (
	"archive/zip"
	"bytes"
	"strings"
	"testing"
)

// docMala tem campo partido em dois runs com formatação (p1), campo com acento e maiúscula numa tabela (p2), campo
// repetido no mesmo parágrafo (p3) e texto sem campo (p4).
const docMala = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` + "\n" +
	`<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"><w:body>` +
	`<w:p><w:r><w:rPr><w:b/></w:rPr><w:t xml:space="preserve">Ao Sr. {{no</w:t></w:r><w:r><w:rPr><w:i/></w:rPr><w:t>me}}, </w:t></w:r></w:p>` +
	`<w:tbl><w:tr><w:tc><w:p><w:r><w:t>CPF: {{ Número CPF }}</w:t></w:r></w:p></w:tc></w:tr></w:tbl>` +
	`<w:p><w:r><w:t>{{nome}} e {{nome}}</w:t></w:r></w:p>` +
	`<w:p><w:r><w:t>Atenciosamente</w:t></w:r></w:p>` +
	`<w:sectPr/></w:body></w:document>`

func camposDe(t *testing.T, doc string) []campoMala {
	t.Helper()
	ps, err := lerParagrafosMolde([]byte(doc))
	if err != nil {
		t.Fatal(err)
	}
	return camposDoModelo(ps)
}

func TestCamposDoModelo(t *testing.T) {
	cs := camposDe(t, docMala)
	var nomes []string
	for _, c := range cs {
		nomes = append(nomes, c.nome)
		if !c.seguro {
			t.Errorf("campo %s saiu inseguro", c.nome)
		}
	}
	if strings.Join(nomes, "|") != "nome|Número CPF|nome|nome" {
		t.Errorf("campos = %q", nomes)
	}
	if fora := camposFaltando(cs, []string{"NOME", "numero cpf"}); len(fora) != 0 {
		t.Errorf("faltando = %q, quero nenhum (sem maiúscula e acento)", fora)
	}
	if fora := camposFaltando(cs, []string{"cpf"}); strings.Join(fora, ",") != "nome,Número CPF" {
		t.Errorf("faltando = %q", fora)
	}
}

func TestCampoInseguro(t *testing.T) {
	doc := strings.Replace(docMala, `<w:p><w:r><w:t>Atenciosamente`, `<w:p><w:r><w:t>{{nome</w:t></w:r><w:r><w:tab/><w:t>}}</w:t></w:r></w:p><w:p><w:fldSimple w:instr="X"><w:r><w:t>{{cpf}}</w:t></w:r></w:fldSimple></w:p><w:p><w:r><w:t>Atenciosamente`, 1)
	cs := camposDe(t, doc)
	inseguros := 0
	for _, c := range cs {
		if !c.seguro {
			inseguros++
		}
	}
	if inseguros != 2 {
		t.Fatalf("inseguros = %d, quero 2 (tab no meio e campo do Word)", inseguros)
	}
	pl := planilhaLida{Colunas: []string{"nome", "número cpf", "cpf"}, Linhas: [][]string{{"Ana", "1", "2"}}}
	l := linhasMala(cs, pl)[0]
	if l.Estado != linhaErro || !strings.Contains(l.Motivo, "está partido de um jeito que não dá para trocar") {
		t.Errorf("linha = %+v", l)
	}
}

func TestLinhasMalaColunaVazia(t *testing.T) {
	pl := planilhaLida{Colunas: []string{"Nome", "Número CPF", "Obs"}, Linhas: [][]string{{"Ana", "111", ""}, {"Bia", "", "x"}}}
	ls := linhasMala(camposDe(t, docMala), pl)
	if ls[0].Estado != EstadoPronta || ls[0].Numero != 1 || ls[0].Valores["Obs"] != "" {
		t.Errorf("linha 1 = %+v", ls[0])
	}
	if ls[1].Estado != linhaErro || ls[1].Motivo != "a coluna Número CPF está vazia" || ls[1].Numero != 2 {
		t.Errorf("linha 2 = %+v", ls[1])
	}
}

func TestDocxDaLinhaPreservaRunsEResto(t *testing.T) {
	arquivo := zipMolde(t, docMala)
	z, doc, _, err := abrirMolde(arquivo)
	if err != nil {
		t.Fatal(err)
	}
	b, err := docxDaLinha(doc, func(d []byte) ([]byte, error) { return regravarDocx(z, d) }, map[string]string{"Nome": "Ana & Cia", "número cpf": "123"})
	if err != nil {
		t.Fatal(err)
	}
	partes := partesZip(t, b)
	got := partes[parteDocumento]
	for _, quero := range []string{
		`<w:rPr><w:b/></w:rPr><w:t xml:space="preserve">Ao Sr. Ana &amp; Cia</w:t></w:r><w:r><w:rPr><w:i/></w:rPr><w:t xml:space="preserve">, </w:t>`,
		`<w:t>CPF: 123</w:t>`, `<w:t>Ana &amp; Cia e Ana &amp; Cia</w:t>`, `<w:t>Atenciosamente</w:t>`,
	} {
		if !strings.Contains(got, quero) {
			t.Errorf("document.xml sem %s:\n%s", quero, got)
		}
	}
	if partes["word/styles.xml"] != estilosMolde {
		t.Error("styles.xml mudou")
	}
	if _, err := zip.NewReader(bytes.NewReader(b), int64(len(b))); err != nil {
		t.Errorf("docx não abre: %v", err)
	}
}

func TestNomeDocMala(t *testing.T) {
	casos := map[string]string{"Ana/Silva: *ok*": "007-AnaSilva ok.docx", "  ..  ": "007.docx", "Jo\x01ão": "007-João.docx"}
	for valor, quero := range casos {
		if got := nomeDocMala(LinhaLote{Numero: 7, Valores: map[string]string{"nome": valor}}, []string{"nome"}); got != quero {
			t.Errorf("nome(%q) = %q, quero %q", valor, got, quero)
		}
	}
}

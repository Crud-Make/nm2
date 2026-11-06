package minutas

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"errors"
	"io"
	"io/fs"
	"path"
	"strconv"
	"strings"
)

const (
	parteWorkbook   = "xl/workbook.xml"
	parteRelsBook   = "xl/_rels/workbook.xml.rels"
	parteSharedStrs = "xl/sharedStrings.xml"
)

// textoRico é o texto de uma string compartilhada ou inlineStr: um t só, ou vários runs (o rPh fonético fica de fora).
type textoRico struct {
	T    string `xml:"t"`
	Runs []struct {
		T string `xml:"t"`
	} `xml:"r"`
}

func (t textoRico) String() string {
	var b strings.Builder
	b.WriteString(t.T)
	for _, r := range t.Runs {
		b.WriteString(r.T)
	}
	return b.String()
}

// celulaXLSX é um c da aba; v é o último valor salvo (também o da fórmula), como gravado.
type celulaXLSX struct {
	Ref    string    `xml:"r,attr"`
	Tipo   string    `xml:"t,attr"`
	Valor  string    `xml:"v"`
	Inline textoRico `xml:"is"`
}

// lerXLSX lê a primeira aba; zip que não é planilha do Excel (um .docx, por exemplo) não é XLSX.
func lerXLSX(b []byte) ([][]string, error) {
	z, err := zip.NewReader(bytes.NewReader(b), int64(len(b)))
	if err != nil {
		return nil, errPlanilhaNaoAbre
	}
	if err := conferirZip(z); err != nil {
		return nil, err
	}
	aba, err := primeiraAba(z)
	if err != nil {
		return nil, err
	}
	compartilhadas, err := lerCompartilhadas(z)
	if err != nil {
		return nil, err
	}
	return lerAba(z, aba, compartilhadas)
}

// primeiraAba segue workbook.xml → r:id da 1ª sheet → Target no workbook.xml.rels.
func primeiraAba(z *zip.Reader) (string, error) {
	var wb struct {
		Abas []struct {
			Attrs []xml.Attr `xml:",any,attr"`
		} `xml:"sheets>sheet"`
	}
	if err := lerXMLParte(z, parteWorkbook, &wb); err != nil || len(wb.Abas) == 0 {
		return "", errPlanilhaNaoAbre
	}
	rid := ""
	for _, a := range wb.Abas[0].Attrs {
		if a.Name.Local == "id" && a.Name.Space != "" {
			rid = a.Value
		}
	}
	var rels struct {
		Rels []struct {
			ID     string `xml:"Id,attr"`
			Target string `xml:"Target,attr"`
		} `xml:"Relationship"`
	}
	if err := lerXMLParte(z, parteRelsBook, &rels); err != nil {
		return "", errPlanilhaNaoAbre
	}
	for _, r := range rels.Rels {
		if r.ID == rid && rid != "" {
			if strings.HasPrefix(r.Target, "/") {
				return path.Clean(strings.TrimPrefix(r.Target, "/")), nil
			}
			return path.Join("xl", r.Target), nil
		}
	}
	return "", errPlanilhaNaoAbre
}

// lerCompartilhadas lê o sharedStrings.xml; planilha só com números ou inlineStr não tem essa parte.
func lerCompartilhadas(z *zip.Reader) ([]string, error) {
	var sst struct {
		Itens []textoRico `xml:"si"`
	}
	err := lerXMLParte(z, parteSharedStrs, &sst)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	out := make([]string, len(sst.Itens))
	for i, s := range sst.Itens {
		out[i] = s.String()
	}
	return out, nil
}

// lerAba percorre as linhas em fluxo e para depois do teto; cada célula vai para a coluna da referência (A1, AB7).
func lerAba(z *zip.Reader, nome string, compartilhadas []string) ([][]string, error) {
	f, err := abrirParte(z, nome)
	if err != nil {
		return nil, errPlanilhaNaoAbre
	}
	defer f.Close() //nolint:errcheck // só leitura
	dec := xml.NewDecoder(f)
	var linhas [][]string
	for cabeLinhas(len(linhas)) {
		tok, err := dec.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, erroDeLeitura(err)
		}
		if se, ok := tok.(xml.StartElement); ok && se.Name.Local == "row" {
			l, err := lerLinhaXLSX(dec, se, compartilhadas)
			if err != nil {
				return nil, err
			}
			if !linhaVazia(l) {
				linhas = append(linhas, l)
			}
		}
	}
	return linhas, nil
}

func lerLinhaXLSX(dec *xml.Decoder, se xml.StartElement, compartilhadas []string) ([]string, error) {
	var row struct {
		Celulas []celulaXLSX `xml:"c"`
	}
	if err := dec.DecodeElement(&row, &se); err != nil {
		return nil, erroDeLeitura(err)
	}
	var l []string
	for i, c := range row.Celulas {
		col := colunaDaRef(c.Ref, i)
		v, err := valorCelula(c, compartilhadas)
		if err != nil {
			return nil, err
		}
		if col >= maxColunasPlanilha {
			if strings.TrimSpace(v) != "" {
				return nil, errPlanilhaColunas
			}
			continue
		}
		for len(l) <= col {
			l = append(l, "")
		}
		l[col] = v
	}
	return l, nil
}

// valorCelula: s aponta para a string compartilhada; inlineStr traz o texto; o resto vale como está em v.
func valorCelula(c celulaXLSX, compartilhadas []string) (string, error) {
	switch c.Tipo {
	case "s":
		i, err := strconv.Atoi(strings.TrimSpace(c.Valor))
		if err != nil || i < 0 || i >= len(compartilhadas) {
			return "", errPlanilhaNaoAbre
		}
		return compartilhadas[i], nil
	case "inlineStr":
		return c.Inline.String(), nil
	}
	return c.Valor, nil
}

// colunaDaRef converte as letras da referência (A=0, Z=25, AA=26); sem referência, vale a posição na linha.
func colunaDaRef(ref string, posicao int) int {
	col, letras := 0, 0
	for _, r := range ref {
		if r < 'A' || r > 'Z' {
			break
		}
		col = col*26 + int(r-'A') + 1
		if letras++; letras > 3 {
			return maxColunasPlanilha
		}
	}
	if letras == 0 {
		return posicao
	}
	return col - 1
}

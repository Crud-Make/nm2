package conhecimento

import (
	"archive/zip"
	"encoding/xml"
	"fmt"
	"strconv"
	"strings"
)

// colunasMaximas é a última coluna do Excel (XFD).
const colunasMaximas = 16384

// atributo devolve o valor do atributo pelo nome local ("" sem ele).
func atributo(e xml.StartElement, nome string) string {
	for _, a := range e.Attr {
		if a.Name.Local == nome {
			return a.Value
		}
	}
	return ""
}

// textosDaPlanilha lê os textos que as células do Excel citam pelo número (xl/sharedStrings.xml).
func textosDaPlanilha(partes []*zip.File) ([]string, error) {
	var textos []string
	for _, f := range partes {
		if f.Name != "xl/sharedStrings.xml" {
			continue
		}
		r, err := f.Open()
		if err != nil {
			return nil, fmt.Errorf("abrir %s: %w", f.Name, err)
		}
		defer r.Close() //nolint:errcheck // só leitura
		d := xml.NewDecoder(r)
		var b strings.Builder
		total, lendo := 0, false
		for {
			t, err := d.Token()
			if err != nil {
				break // fim da parte ou XML quebrado: fica o que já saiu
			}
			switch v := t.(type) {
			case xml.StartElement:
				lendo = v.Name.Local == "t"
			case xml.CharData:
				if lendo {
					b.Write(v)
				}
			case xml.EndElement:
				lendo = false
				if v.Name.Local == "si" {
					textos = append(textos, b.String())
					total += b.Len()
					b.Reset()
				}
			}
			if total+b.Len() > textoMaximo {
				return nil, errTextoGrande
			}
		}
	}
	return textos, nil
}

// folha monta as linhas de uma planilha do Excel ou do OpenDocument, uma por linha, com as células separadas por " | ";
// a célula vazia no meio fica, para o valor não cair na coluna do lado.
// shortcut: o valor sai como está gravado (data do Excel em número de série, percentual em fração); ler o xl/styles.xml
// se alguém perguntar por data de planilha.
type folha struct {
	textos  []string
	saida   *strings.Builder
	celulas []string
	coluna  int
	repete  int    // colunas que a célula do OpenDocument ocupa
	tipo    string // "s": o valor é o número do texto em textos
	valor   strings.Builder
	lendo   int
}

// lerFolha segue o decodificador até o fim da parte.
func lerFolha(d *xml.Decoder, textos []string, saida *strings.Builder) error {
	f := folha{textos: textos, saida: saida}
	for {
		t, err := d.Token()
		if err != nil {
			saida.WriteByte('\n')
			return nil //nolint:nilerr // fim da parte ou XML quebrado: fica o que já saiu
		}
		switch v := t.(type) {
		case xml.StartElement:
			f.abrir(v)
		case xml.CharData:
			if f.lendo > 0 {
				f.valor.Write(v)
			}
		case xml.EndElement:
			f.fechar(v.Name.Local)
		}
		if saida.Len()+f.valor.Len() > textoMaximo {
			return errTextoGrande
		}
	}
}

func (f *folha) abrir(e xml.StartElement) {
	switch e.Name.Local {
	case "row", "table-row":
		f.celulas, f.coluna = f.celulas[:0], 0
	case "c":
		f.tipo, f.repete = atributo(e, "t"), 1
		if n := numeroDaColuna(atributo(e, "r")); n > 0 {
			f.coluna = n - 1
		}
	case "table-cell", "covered-table-cell":
		n, _ := strconv.Atoi(atributo(e, "number-columns-repeated"))
		f.tipo, f.repete = "", max(n, 1)
	case "v", "t", "p":
		if f.valor.Len() > 0 {
			f.valor.WriteByte(' ')
		}
		f.lendo++
	}
}

func (f *folha) fechar(nome string) {
	switch nome {
	case "v", "t", "p":
		f.lendo--
	case "c", "table-cell", "covered-table-cell":
		f.guardar()
	case "row", "table-row":
		if len(f.celulas) > 0 {
			linha := strings.Join(f.celulas, separadorCelulas)
			if !linhaComBarras(linha) { // uma célula só é título ou subtítulo
				linha = strings.Trim(linha, " |")
			}
			f.saida.WriteString(strings.TrimSpace(linha) + "\n")
		}
	}
}

// guardar põe a célula na coluna dela; a vazia só avança, e a linha não cresce com o resto em branco da planilha.
func (f *folha) guardar() {
	valor := f.valor.String()
	f.valor.Reset()
	if f.tipo == "s" {
		if i, err := strconv.Atoi(strings.TrimSpace(valor)); err == nil && i >= 0 && i < len(f.textos) {
			valor = f.textos[i]
		}
	}
	valor = strings.ReplaceAll(strings.Join(strings.Fields(valor), " "), "|", "/")
	fim := min(f.coluna+f.repete, colunasMaximas)
	if valor != "" {
		for len(f.celulas) < f.coluna {
			f.celulas = append(f.celulas, "")
		}
		for len(f.celulas) < fim {
			f.celulas = append(f.celulas, valor)
		}
	}
	f.coluna = fim
}

// numeroDaColuna lê a coluna de "AB12" (28); 0 sem letra ou além da última do Excel.
func numeroDaColuna(ref string) int {
	n := 0
	for _, r := range ref {
		if r < 'A' || r > 'Z' {
			break
		}
		if n = n*26 + int(r-'A') + 1; n > colunasMaximas {
			return 0
		}
	}
	return n
}

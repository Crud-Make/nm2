package minutas

import (
	"bytes"
	"encoding/csv"
	"errors"
	"io"
	"strings"
)

// bomUTF8 é a marca que o Excel põe no começo do "CSV UTF-8".
var bomUTF8 = []byte{0xEF, 0xBB, 0xBF}

// lerCSV lê as linhas não vazias; byte nulo ou cabeça de PDF não é texto, então não é CSV.
func lerCSV(b []byte) ([][]string, error) {
	if bytes.IndexByte(b, 0) >= 0 || bytes.HasPrefix(b, []byte("%PDF-")) {
		return nil, errPlanilhaTipo
	}
	texto := paraUTF8(bytes.TrimPrefix(b, bomUTF8))
	r := csv.NewReader(strings.NewReader(texto))
	r.Comma = separadorCSV(texto)
	r.FieldsPerRecord = -1
	r.LazyQuotes = true
	var linhas [][]string
	for cabeLinhas(len(linhas)) {
		l, err := r.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, errPlanilhaNaoAbre
		}
		if err := conferirLargura(l); err != nil {
			return nil, err
		}
		if !linhaVazia(l) {
			linhas = append(linhas, l)
		}
	}
	return linhas, nil
}

// separadorCSV é o que mais aparece na primeira linha entre ;, vírgula e tab; no empate, o ; do Excel em pt-BR.
func separadorCSV(texto string) rune {
	primeira, _, _ := strings.Cut(texto, "\n")
	melhor, vezes := ';', strings.Count(primeira, ";")
	for _, s := range []rune{',', '\t'} {
		if n := strings.Count(primeira, string(s)); n > vezes {
			melhor, vezes = s, n
		}
	}
	return melhor
}

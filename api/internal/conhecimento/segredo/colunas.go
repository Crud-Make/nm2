package segredo

import (
	"encoding/csv"
	"regexp"
	"slices"
	"strings"
)

var (
	// colunaDeSenha é o cabeçalho que põe uma senha em cada linha de baixo: "Senha", "SENHA DO INSS (short text)", "PIN / senha".
	colunaDeSenha = regexp.MustCompile(`(?i)^(?:[^|\n]{0,30}[\s*_/(-])?(?:senhas?|password|token|pin)(?:[\s_*/)?-][^|\n]{0,30})?$|^\s*acessos?\s*$`)
	citaSenha     = regexp.MustCompile(`(?i)senha|password|token|pin|acesso`)
)

// colunasDeSenha diz em que colunas o cabeçalho anuncia senha. A linha que já traz número (fora ano) não é cabeçalho.
func colunasDeSenha(celulas []string) []int {
	var is []int
	for i, c := range celulas {
		if colunaDeSenha.MatchString(c) {
			is = append(is, i)
		}
		if slices.ContainsFunc(strings.Fields(c), func(p string) bool { return strings.ContainsAny(p, digitos) && !ano.MatchString(p) }) {
			return nil
		}
	}
	return is
}

// senhasDaCelula acha as palavras com cara de senha; "ok", "pendente" e data ficam na tabela.
func senhasDaCelula(celula string) []string {
	var senhas []string
	for _, p := range palavras(celula) {
		v := strings.Trim(celula[p[0]:p[1]], pontas)
		if !naoEhValor(v, v) && !numeroComum.MatchString(v) && (&rastro{classe: daSenha, ligado: true}).guarda(v) {
			senhas = append(senhas, v)
		}
	}
	return senhas
}

// tabela lembra, enquanto as linhas têm "|", em que colunas a primeira delas diz "Senha".
type tabela struct {
	dentro bool
	senhas []int
}

func (t *tabela) linha(linha string) string {
	if !strings.Contains(linha, "|") {
		*t = tabela{}
		return linha
	}
	celulas := strings.Split(linha, "|")
	if !t.dentro {
		celulas[0] = celulas[0][strings.LastIndex(celulas[0], `"`)+1:] // dentro do JSON, a tabela começa depois da aspa
		*t = tabela{dentro: true, senhas: colunasDeSenha(celulas)}
		return linha
	}
	for _, i := range t.senhas {
		if i < len(celulas) {
			for _, v := range senhasDaCelula(celulas[i]) {
				celulas[i] = strings.Replace(celulas[i], v, Marca, 1)
			}
		}
	}
	return strings.Join(celulas, "|")
}

// trocarCSV troca o que está sob o cabeçalho de senha num texto que é um CSV, como o que o ClickUp exporta. O resto do
// registro fica como está; onde o texto deixa de ser CSV, a troca para.
func trocarCSV(texto string) string {
	primeira, resto, ok := strings.Cut(texto, "\n")
	if !ok || !strings.ContainsAny(primeira, ";\t,") && !strings.ContainsAny(resto, ";\t,") {
		return texto
	}
	if !strings.ContainsAny(primeira, ";\t,") { // o título da planilha
		return primeira + "\n" + trocarCSV(resto)
	}
	if !citaSenha.MatchString(primeira) {
		return texto
	}
	for _, sep := range ";\t," {
		if strings.Contains(primeira, string(sep)+" ") {
			continue // separador seguido de espaço é frase, não coluna
		}
		r := csv.NewReader(strings.NewReader(texto))
		r.Comma = sep
		cabecalho, err := r.Read()
		if err != nil || len(cabecalho) < 2 {
			continue
		}
		if senhas := colunasDeSenha(cabecalho); len(senhas) > 0 {
			return trocarRegistros(texto, r, senhas)
		}
	}
	return texto
}

func trocarRegistros(texto string, r *csv.Reader, senhas []int) string {
	var b strings.Builder
	de := r.InputOffset()
	b.WriteString(texto[:de])
	for {
		campos, err := r.Read()
		if err != nil {
			b.WriteString(texto[de:])
			return b.String()
		}
		registro := texto[de:r.InputOffset()]
		de = r.InputOffset()
		for _, i := range senhas {
			for _, v := range senhasDaCelula(campos[i]) {
				registro = strings.ReplaceAll(registro, v, Marca)
			}
		}
		b.WriteString(registro)
	}
}

package minutas

import (
	"fmt"
	"regexp"
	"strings"
)

// padrao é um tipo de dado pessoal achado por regex; valido confere o dígito verificador quando o documento tem.
type padrao struct {
	tipo   string
	re     *regexp.Regexp
	valido func(digitos string) bool
}

// A ordem importa: e-mail antes dos números, CNPJ antes do CPF, telefone por último (o mais frouxo).
var padroes = []padrao{
	{tipo: "EMAIL", re: regexp.MustCompile(`[A-Za-z0-9._%+\-]+@[A-Za-z0-9.\-]+\.[A-Za-z]{2,}`)},
	{tipo: "CNPJ", re: regexp.MustCompile(`\d{2}\.?\d{3}\.?\d{3}/?\d{4}-?\d{2}`), valido: cnpjValido},
	{tipo: "CPF", re: regexp.MustCompile(`\d{3}\.?\d{3}\.?\d{3}-?\d{2}`), valido: cpfValido},
	{tipo: "CEP", re: regexp.MustCompile(`\d{2}\.?\d{3}-\d{3}`)},
	{tipo: "RG", re: regexp.MustCompile(`\d{1,2}\.\d{3}\.\d{3}-?[\dXx]`)},
	{tipo: "TELEFONE", re: regexp.MustCompile(`(?:\+?55[\s-]?)?\(?\d{2}\)?[\s-]?9?\d{4}[\s-]?\d{4}`)},
}

// rgRotulado pega o RG escrito sem pontos quando vem rotulado ("RG nº 1234567").
var rgRotulado = regexp.MustCompile(`(?i)\bRG\b[\s:nº°o.]*(\d[\d.\-]{4,12}[\dXx])`)

// anonimizador troca dado pessoal por marcador; a tabela de volta vive só na memória da geração.
type anonimizador struct {
	ida   map[string]string
	volta map[string]string
	conta map[string]int
	nomes []*regexp.Regexp
	// cadastrados são os nomes do escritório que a pergunta pode trazer, em qualquer caixa (tarja.go).
	cadastrados [][]palavra
	// pessoas liga a tarja dos nomes de terceiros (minuta sigilosa e revisão de peça).
	pessoas bool
}

// novoAnonimizador recebe os nomes da ficha, achados por correspondência exata (sem diferenciar caixa).
func novoAnonimizador(fichas ...string) *anonimizador {
	a := &anonimizador{ida: map[string]string{}, volta: map[string]string{}, conta: map[string]int{}}
	for _, f := range fichas {
		if f = strings.TrimSpace(f); len([]rune(f)) >= 3 {
			// O \b do RE2 é só ASCII ("José" escaparia); a borda é qualquer coisa que não seja letra ou número.
			a.nomes = append(a.nomes, regexp.MustCompile(`(?i)(^|[^\p{L}\p{N}])(`+regexp.QuoteMeta(f)+`)([^\p{L}\p{N}]|$)`))
		}
	}
	return a
}

// tarjar devolve o texto sem os dados pessoais que reconhece.
func (a *anonimizador) tarjar(texto string) string {
	texto = a.trocarCadastrados(texto)
	for _, re := range a.nomes {
		texto = a.trocarNome(texto, re)
	}
	texto = a.trocarTodos(texto, "ENDERECO", reEndereco)
	texto = a.trocarTodos(texto, "VALOR", reValor)
	texto = rgRotulado.ReplaceAllStringFunc(texto, func(s string) string {
		g := rgRotulado.FindStringSubmatchIndex(s)
		return s[:g[2]] + a.marcador("RG", s[g[2]:g[3]])
	})
	for _, p := range padroes {
		texto = a.trocar(texto, p)
	}
	if a.pessoas {
		texto = a.trocarPessoas(texto)
	}
	return texto
}

// trocarNome preserva as bordas; repete porque nomes colados ("Ana, Ana") dividem o mesmo separador.
func (a *anonimizador) trocarNome(texto string, re *regexp.Regexp) string {
	for {
		novo := re.ReplaceAllStringFunc(texto, func(s string) string {
			g := re.FindStringSubmatchIndex(s)
			return s[:g[4]] + a.marcador("NOME", s[g[4]:g[5]]) + s[g[5]:]
		})
		if novo == texto {
			return texto
		}
		texto = novo
	}
}

// trocar só aceita o achado isolado: número colado em outro (como no CNJ) não é documento.
func (a *anonimizador) trocar(texto string, p padrao) string {
	var b strings.Builder
	ultimo := 0
	for _, loc := range p.re.FindAllStringIndex(texto, -1) {
		achado := texto[loc[0]:loc[1]]
		if !isolado(texto, loc[0], loc[1]) || (p.valido != nil && !p.valido(soDigitos(achado))) {
			continue
		}
		b.WriteString(texto[ultimo:loc[0]])
		b.WriteString(a.marcador(p.tipo, achado))
		ultimo = loc[1]
	}
	b.WriteString(texto[ultimo:])
	return b.String()
}

func (a *anonimizador) marcador(tipo, original string) string {
	chave := tipo + "\x00" + strings.ToLower(original)
	if m, ok := a.ida[chave]; ok {
		return m
	}
	a.conta[tipo]++
	m := fmt.Sprintf("[%s_%04d]", tipo, a.conta[tipo])
	a.ida[chave], a.volta[m] = m, original
	return m
}

var reMarcador = regexp.MustCompile(`\[[A-Z]+_\d{4}\]`)

// devolver põe o texto real no lugar dos marcadores; marcador que o modelo inventou fica como veio.
func (a *anonimizador) devolver(texto string) string {
	return reMarcador.ReplaceAllStringFunc(texto, func(m string) string {
		if o, ok := a.volta[m]; ok {
			return o
		}
		return m
	})
}

func isolado(s string, i, j int) bool {
	antes := i == 0 || !colado(s[i-1], s, i-2)
	depois := j == len(s) || !colado(s[j], s, j+1)
	return antes && depois
}

// colado diz se o byte c junta o achado a outro número ou palavra (dígito, letra, ou pontuação seguida de dígito).
func colado(c byte, s string, k int) bool {
	if digito(c) || c == '@' || (c|0x20 >= 'a' && c|0x20 <= 'z') {
		return true
	}
	return (c == '.' || c == '-' || c == '/') && k >= 0 && k < len(s) && digito(s[k])
}

func digito(c byte) bool { return c >= '0' && c <= '9' }

func soDigitos(s string) string {
	var b strings.Builder
	for i := range len(s) {
		if digito(s[i]) {
			b.WriteByte(s[i])
		}
	}
	return b.String()
}

func cpfValido(d string) bool {
	if len(d) != 11 || strings.Count(d, d[:1]) == 11 {
		return false
	}
	return dv(d[:9], 10) == d[9] && dv(d[:10], 11) == d[10]
}

// dv é o dígito do módulo 11 do CPF: pesos decrescentes a partir de peso.
func dv(d string, peso int) byte {
	soma := 0
	for i := range len(d) {
		soma += int(d[i]-'0') * (peso - i)
	}
	r := soma * 10 % 11
	if r == 10 {
		r = 0
	}
	return byte('0' + r)
}

func cnpjValido(d string) bool {
	if len(d) != 14 || strings.Count(d, d[:1]) == 14 {
		return false
	}
	pesos := []int{6, 5, 4, 3, 2, 9, 8, 7, 6, 5, 4, 3, 2}
	return dvCNPJ(d[:12], pesos[1:]) == d[12] && dvCNPJ(d[:13], pesos) == d[13]
}

func dvCNPJ(d string, pesos []int) byte {
	soma := 0
	for i := range len(d) {
		soma += int(d[i]-'0') * pesos[i]
	}
	r := soma % 11
	if r < 2 {
		return '0'
	}
	return byte('0' + 11 - r)
}

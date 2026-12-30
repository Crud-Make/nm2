package segredo

import (
	"regexp"
	"strings"
)

const (
	pontas   = "*_~:=.!?…-–—/" // pontuação e negrito que encostam na palavra
	simbolos = "@#$!%&*_"
	digitos  = "0123456789"
)

var (
	// separador fica entre duas palavras; o "\n" e a aspa escapados dentro do JSON também separam.
	separador = regexp.MustCompile("(?i)(?:" + etiquetaHTML + "|\\\\+(?:[nrt\"]|u[0-9a-f]{4})|[\\s\"“”'‘’,;|<>{}()\\[\\]`" + cadeado + "])+")
	// endereco é link, e-mail ou arquivo: nunca é rótulo nem senha.
	endereco = regexp.MustCompile(`(?i)://|^www\.|@[\w-]+\.\w|\.(?:com|gov|jus|org|net|br|pdf|docx?|xlsx?|md|jsonl?|png|jpe?g)$`)
	// comum mistura número com letra ou símbolo e não é senha: hora, dinheiro, ordinal, ID do ClickUp, nome de sistema.
	comum = regexp.MustCompile(`(?i)^(?:\d{1,2}h\d{0,2}(?:min)?|(?:r|us)\$.*|\d+[ªº°].*|86[0-9a-z]{7}|17[a-z]{4}[0-9a-z]{5}|(?:arts?|incs?|fls?|docs?|procs?|p[áa]gs?|cap|lei|dec|res|id|n)\.\d.*|` +
		`(?:office|windows|microsoft|trt|trf|tj[a-z]{2}|pje|covid|cid|nr|lc|ec)-?\d+\w?)$`)
	// numerado é a palavra que diz de que é o número seguinte.
	numerado = regexp.MustCompile(`(?i)^(?:processo|protocolo|requerimento|benef[íi]cio|nb|cpf|cnpj|rg|oab|pis|nit|ctps|cep|matr[íi]cula|inscri[çc][ãa]o|n[ºo°]|` +
		`s[ée]rie|tel|telefone|fone|cel|celular|whats(?:app)?|zap|ramal|conta|ag|ag[êe]ncia|guich[êe]|sala|ids?|art|artigo|fls?|lote|lei|nbr|nota|nf|boleto|pedido|chamado|r\$)$`)
	soNumeros    = regexp.MustCompile(`^\d+$`)
	letraENumero = regexp.MustCompile(`^[\pL\d.]+$`)
	// palavraDeSenha só tem o que cabe numa senha: "Rg:00.000" e "[link](x)" não têm.
	palavraDeSenha = regexp.MustCompile(`^[\pL\d.@#$!%&*_+]+$`)
)

// quebra é o fim da linha, também escapado dentro do JSON ou em etiqueta do HTML.
var quebra = regexp.MustCompile(`(?i)\n|\\+n|` + blocoHTML)

// trocarSoltos troca pela Marca a senha anotada sem ":" ("a senha do INSS é X", "senha; X"), a que está na coluna "Senha"
// e a palavra com cara de senha forte sem rótulo ("Abc@123" sozinha num comentário). Senha só de letras e sem ":" não dá
// para separar da frase.
func trocarSoltos(texto string) string {
	var (
		b          strings.Builder
		r          rastro
		t          tabela
		c          conversa
		comentario bool
		ini        int
	)
	for _, q := range append(quebra.FindAllStringIndex(texto, -1), []int{len(texto), len(texto)}) {
		linha := texto[ini:q[0]]
		if strings.HasPrefix(strings.TrimSpace(linha), "```") {
			comentario = blocoDeTexto.MatchString(linha)
		}
		linha = r.linha(c.linha(t.linha(linha)))
		if comentario {
			linha = sozinha.ReplaceAllString(linha, "${1}"+Marca+"${2}")
		}
		b.WriteString(linha)
		b.WriteString(texto[q[0]:q[1]])
		ini = q[1]
	}
	return b.String()
}

// palavras devolve o começo e o fim de cada palavra da linha.
func palavras(linha string) [][2]int {
	var ps [][2]int
	ini := 0
	for _, s := range append(separador.FindAllStringIndex(linha, -1), []int{len(linha), len(linha)}) {
		if s[0] > ini {
			ps = append(ps, [2]int{ini, s[0]})
		}
		ini = s[1]
	}
	return ps
}

// conhecida é a palavra que mistura letra, número e símbolo e que se sabe não ser senha.
func conhecida(p string) bool { return comum.MatchString(p) || endereco.MatchString(p) }

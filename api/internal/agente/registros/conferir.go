package registros

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"
)

// Falhas da conferência, gravadas na auditoria (nunca o texto do modelo).
const (
	FalhaNumero      = "numero"
	FalhaData        = "data"
	FalhaResponsavel = "responsavel"
	FalhaSemConsulta = "sem_consulta"
	// FalhaHashInventado: hex de 8 ou mais caracteres que não é prefixo de assinatura nem de sha256 devolvido.
	FalhaHashInventado = "hash_inventado"
	// FalhaFotografiaEquipe: o modelo escreveu à equipe o sha256 da fotografia, que é só do admin.
	FalhaFotografiaEquipe = "fotografia_para_equipe"
	// FalhaTecnicaDoModelo: o modelo escreveu "tente de novo" ou "não consegui consultar"; falha técnica só o código diz.
	FalhaTecnicaDoModelo = "falha_tecnica_do_modelo"
	// FalhaRecusaPerdida: houve recusa com classe e o modelo não disse a frase dela (ou pôs número junto).
	FalhaRecusaPerdida = "recusa_perdida"
	// FalhaNumeroSemFonte: com mais de uma fonte, número sem o [n] da fonte dele, ou de outra fonte.
	FalhaNumeroSemFonte = "numero_sem_fonte"
)

var (
	reHex      = regexp.MustCompile(`(?i)\b[0-9a-f]{8,64}\b`)
	reUUID     = regexp.MustCompile(`(?i)\b[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}\b`)
	reDiaBR    = regexp.MustCompile(`\b(\d{1,2})/(\d{1,2})/(\d{4})\b`)
	reDiaISO   = regexp.MustCompile(`\b(\d{4})-(\d{2})-(\d{2})\b`)
	reMesISO   = regexp.MustCompile(`\b(\d{4})-(\d{2})\b`)
	reMesBR    = regexp.MustCompile(`\b(\d{1,2})/(\d{4})\b`)
	reMesNome  = regexp.MustCompile(`\b(janeiro|fevereiro|marco|abril|maio|junho|julho|agosto|setembro|outubro|novembro|dezembro)( de|/| ) ?(\d{4})\b`)
	reOrdinal  = regexp.MustCompile(`(?m)^\s*\d{1,3}[.)]\s`)
	reToken    = regexp.MustCompile(`[\p{L}\p{N}_]+(?:[.,]\p{N}+)*`)
	reMilhar   = regexp.MustCompile(`^\d{1,3}(?:\.\d{3})+$`)
	reNome     = regexp.MustCompile(`\p{Lu}[\p{L}'-]+(?:\s+(?:(?:de|da|do|dos|das)\s+)?\p{Lu}[\p{L}'-]+)+`)
	reMarcador = regexp.MustCompile(`(?:^|\n)\s*\d{1,3}[.)]$`)
	// reMarcadorSimbolo: item de lista com "-" ou "*" no fim do que vem antes.
	reMarcadorSimbolo = regexp.MustCompile(`(?:^|\n)[ \t]*[-*]$`)
	nomesMeses        = []string{"janeiro", "fevereiro", "marco", "abril", "maio", "junho", "julho", "agosto", "setembro", "outubro", "novembro", "dezembro"}
)

// conferir devolve as falhas da resposta final contra o que as ferramentas devolveram; vazio é resposta mantida.
// Não contam como número: a assinatura e o sha256 da fotografia (inteiros ou um prefixo de 12 ou mais), todo texto
// devolvido pela ferramenta (ID, título, espaço, pasta, lista, status, rótulo; com 4 ou mais letras), os ordinais de
// lista no começo da linha ("1.", "2)") e o ano de uma data devolvida. Número colado em letra ("sha256", "t001") é
// palavra, não número. Além disso, por papel (conferir_papel.go, conferir_prazo.go): número em frase de contagem tem
// de ser total ou contagem devolvidos, mesmo por extenso e mesmo dentro de um título repetido; nome citado como
// responsável tem de ser um responsável devolvido; prazo relativo tem de casar com um prazoEm devolvido.
func conferir(textoComMarcas, pergunta string, c *colhido) []string {
	texto := textoComMarcas
	if !c.chamou {
		return []string{FalhaSemConsulta}
	}
	var falhas []string
	c.pergunta = normalizar(pergunta)
	if !hashesConferem(texto, c) {
		falhas = append(falhas, FalhaHashInventado)
	}
	if !hashesCodificadosConferem(texto, c) {
		falhas = append(falhas, FalhaHashCodificado)
	}
	texto, marcasOk := semMarcas(texto, c)
	if !marcasOk || !fontesAmarradas(textoComMarcas, c) {
		falhas = append(falhas, FalhaNumeroSemFonte)
	}
	falhas = append(falhas, ausenciaSemBase(texto, c)...)
	n, semFuso := normalizarLinhas(texto), semFusos(texto) // fuso e AM/PM são formato de data, não nome
	if !nomesConferem(semFuso, pergunta, c) || !nomesSoltosConferem(semFuso, pergunta, c) ||
		!responsaveisConferem(semFuso, pergunta, c) {
		falhas = append(falhas, FalhaResponsavel)
	}
	semHash, okConta := contasConferem(semHashes(reOrdinal.ReplaceAllString(n, " "), c), c) // "1." de lista não é número
	t, okHora := semHoras(semDevolvidos(semHash, c), c)
	t, okData := semDatas(t, c)
	if !okData || !okHora || !datasDitasConferem(n, c) {
		falhas = append(falhas, FalhaData)
	}
	t = semAnosDePergunta(reOrdinal.ReplaceAllString(t, " "))
	if !okConta || !contagensConferem(semHash, c) || !numerosConferem(t, c) {
		falhas = append(falhas, FalhaNumero)
	}
	return falhas
}

// semHashes tira do texto as assinaturas e os sha256 devolvidos (inteiros ou um prefixo de 8 ou mais).
func semHashes(t string, c *colhido) string {
	return reHex.ReplaceAllStringFunc(t, func(h string) string {
		if c.hashDevolvido(h) {
			return " "
		}
		return h
	})
}

func (c *colhido) hashDevolvido(h string) bool {
	h = strings.ToLower(h)
	return slices.ContainsFunc(c.hashes, func(x string) bool { return strings.HasPrefix(x, h) })
}

// hashesConferem: todo hex de 8 ou mais com letra e dígito (cara de hash) tem de ser prefixo de um hash devolvido ou
// um texto devolvido (ID do ClickUp); UUID devolvido (id da fotografia) não conta.
func hashesConferem(t string, c *colhido) bool {
	t = reUUID.ReplaceAllStringFunc(t, func(u string) string {
		if slices.Contains(c.textos, strings.ToLower(u)) {
			return " "
		}
		return u
	})
	for _, h := range reHex.FindAllString(t, -1) {
		temLetra := strings.IndexFunc(h, unicode.IsLetter) >= 0
		temDigito := strings.IndexFunc(h, unicode.IsDigit) >= 0
		if temLetra && temDigito && !c.hashDevolvido(h) && !slices.Contains(c.textos, strings.ToLower(h)) {
			return false
		}
	}
	return true
}

// semDevolvidos tira do texto os textos que a ferramenta devolveu, do mais longo ao mais curto.
func semDevolvidos(t string, c *colhido) string {
	textos := slices.Clone(c.textos)
	slices.SortFunc(textos, func(a, b string) int { return len(b) - len(a) })
	for _, x := range textos {
		t = semPalavra(t, x)
	}
	return t
}

// semPalavra tira x de t só onde x não está colado em letra ou dígito ("tarefa t1" não sai de "tarefa t10").
func semPalavra(t, x string) string {
	var b strings.Builder
	for {
		i := strings.Index(t, x)
		if i < 0 {
			return b.String() + t
		}
		fim := i + len(x)
		if colado(t[:i], false) || colado(t[fim:], true) {
			b.WriteString(t[:fim])
		} else {
			b.WriteString(t[:i] + " ")
		}
		t = t[fim:]
	}
}

func colado(s string, depois bool) bool {
	r := []rune(s)
	if len(r) == 0 {
		return false
	}
	c := r[len(r)-1]
	if depois {
		c = r[0]
	}
	return unicode.IsLetter(c) || unicode.IsDigit(c)
}

// semDatas confere cada data e mês citados contra os devolvidos e os tira do texto.
func semDatas(t string, c *colhido) (string, bool) {
	ok := true
	checar := func(re *regexp.Regexp, chave func(m []string) (string, bool)) {
		t = re.ReplaceAllStringFunc(t, func(s string) string {
			k, dia := chave(re.FindStringSubmatch(s))
			if (dia && !c.datas[k]) || (!dia && !c.meses[k]) {
				ok = false
			}
			return " "
		})
	}
	checar(reDiaBR, func(m []string) (string, bool) { return m[3] + "-" + dois(m[2]) + "-" + dois(m[1]), true })
	checar(reDiaISO, func(m []string) (string, bool) { return m[1] + "-" + m[2] + "-" + m[3], true })
	checar(reMesISO, func(m []string) (string, bool) { return m[1] + "-" + m[2], false })
	checar(reMesBR, func(m []string) (string, bool) { return m[2] + "-" + dois(m[1]), false })
	checar(reMesNome, func(m []string) (string, bool) {
		return fmt.Sprintf("%s-%02d", m[3], slices.Index(nomesMeses, m[1])+1), false
	})
	return t, ok
}

func dois(s string) string {
	if len(s) == 1 {
		return "0" + s
	}
	return s
}

// numerosConferem: todo número que sobrou tem de ser um número devolvido (total, grupo, quantidade, linha, ano).
func numerosConferem(t string, c *colhido) bool {
	for _, tok := range reToken.FindAllString(t, -1) {
		if strings.IndexFunc(tok, unicode.IsLetter) >= 0 || strings.Contains(tok, "_") {
			continue
		}
		if reMilhar.MatchString(tok) {
			tok = strings.ReplaceAll(tok, ".", "")
		}
		n, err := strconv.Atoi(tok)
		if err != nil || !c.numeros[n] {
			return false
		}
	}
	return true
}

// nomesConferem: nome é uma sequência de duas ou mais palavras com inicial maiúscula (de, da, do, dos, das no meio);
// a primeira palavra de uma frase não conta. Cada nome tem de aparecer, sem acento e sem caixa, num texto devolvido
// pela ferramenta (responsáveis, títulos, listas, candidatos de um nome ambíguo) ou na pergunta da pessoa.
func nomesConferem(texto, pergunta string, c *colhido) bool {
	corpus := normalizar(pergunta) + "\n" + strings.Join(c.textos, "\n")
	for _, idx := range reNome.FindAllStringIndex(texto, -1) {
		nome := texto[idx[0]:idx[1]]
		if inicioDeFrase(texto[:idx[0]]) {
			_, resto, _ := strings.Cut(nome, " ")
			if nome = strings.TrimSpace(resto); reNome.FindString(nome) != nome {
				continue
			}
		}
		if !strings.Contains(corpus, normalizar(nome)) {
			return false
		}
	}
	return true
}

// inicioDeFrase: começo do texto ou depois de ".", "!", "?", ":" ou quebra de linha; negrito e itálico ("**", "_")
// são transparentes. Marcador de lista ("-", "1.") não é começo de frase, para o nome no item ser conferido inteiro,
// mas marcador seguido de negrito ou itálico ("1. **Qual delas?**") é: o item abre uma frase, não um nome.
func inicioDeFrase(antes string) bool {
	antes = strings.TrimRight(antes, " \t")
	sem := strings.TrimRight(antes, "*_")
	marca := antes[len(sem):]
	if marca == "*" && (sem == "" || strings.HasSuffix(sem, "\n")) {
		sem, marca = antes, "" // "* Ana Souza": o asterisco é o marcador do item
	}
	if sem = strings.TrimRight(sem, " \t"); sem == "" || strings.HasSuffix(sem, "\n") {
		return true
	}
	if marca != "" && (reMarcador.MatchString(sem) || reMarcadorSimbolo.MatchString(sem)) {
		return true
	}
	return strings.ContainsAny(sem[len(sem)-1:], ".:!?") && !reMarcador.MatchString(sem)
}

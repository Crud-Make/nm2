package minutas

import (
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

var (
	ligaNome    = conjunto("de da do das dos e")
	santos      = conjunto("sao santa santo")
	normas      = conjunto("lei sumula tema codigo")
	logradouros = conjunto("rua av avenida travessa alameda praca estrada")
	// nomesPublicos têm primeiro nome de gente e são lugar ou campanha.
	nomesPublicos = regexp.MustCompile(`\b(?:joao pessoa|jose bonifacio|vitoria da conquista|gloria do goita|outubro rosa|nossa senhora aparecida)\b`)
	codigoInterno = regexp.MustCompile(`(?i)\b(\p{L}{1,12})-(\d+(?:-\d+)*)\b`)
	// siglasPublicas: "LC-123", "CID-10", "BR-324", "COVID-19" são norma, tributo, tribunal, estrada ou doença.
	siglasPublicas = conjunto("lc ec lei dl mp pl pec cpc cp cpp clt ctn re resp aresp eresp earesp adi adc ado adpf hc rhc ms rms rr airr rcl puil tema sumula nbr nr iso cid rdc in cofins pis icms br covid")
	// classeDeRecurso em maiúscula quando a sigla também é palavra: "RE", nunca "ré".
	classeDeRecurso = regexp.MustCompile(`^(?:(?i:a?resp|ea?resp|rhc|rms|airr|adpf|puil)|RE|ARE|HC|MS|RR|ADI|ADC|ADO|Rcl)$`)
	numeroDeRecurso = regexp.MustCompile(`^(?:\d{1,3}(?:\.\d{3}){1,2}|\d{3,7})(?:[/-][A-Za-z]{2})?$`)
	abreviaNumero   = regexp.MustCompile(`^(?i:n[º°o.]{0,3})$`)
)

// semCodigoInterno marca o código que a conversa traz ("ABC-123"), também quando o tema o escreve sem o hífen.
func semCodigoInterno(tema, conversa string) string {
	for _, m := range codigoInterno.FindAllStringSubmatch(conversa, -1) {
		if siglasPublicas[semAcento(m[1])] {
			continue
		}
		re := regexp.MustCompile(`(?i)\b` + m[1] + `[-\s]?` + strings.ReplaceAll(m[2], "-", `[-\s]?`) + `\b`)
		tema = re.ReplaceAllString(tema, " "+tirado+" ")
	}
	return tema
}

// recursoPublico diz se o campo i é o número de um recurso citado pela classe ("REsp 1.061.530/RS", "RE nº 1234567"): é
// precedente, não o caso de alguém (spec 113, item 1).
func recursoPublico(campos []string, i int) bool {
	antes := i - 1
	if antes > 0 && abreviaNumero.MatchString(campos[antes]) {
		antes--
	}
	return antes >= 0 && numeroDeRecurso.MatchString(aparado(campos[i])) && classeDeRecurso.MatchString(aparado(campos[antes]))
}

// comuns são palavras de assunto público que não são nome de gente: a conversa que as escreve com maiúscula ("o segurado
// Especial", a tarefa "Ana Pedir Prazo de Horas Extras") não as tira do tema (spec 115, item 7). No singular e sem acento;
// a que também é nome ou sobrenome ("saúde", "seguro", "morais", "dias") fica de fora.
// shortcut: lista fechada, e a palavra fora dela que a conversa cita num nome ainda sai; crescer se a recusa por
// dado_do_escritorio aparecer em pergunta pública.
var comuns = conjunto(`acao acoes acidente acordo adicional administrativo administrativa agravo alimento aliquota aluguel ambiental
	ano aplicacao aposentado aposentada aposentadoria apelacao atividade atraso atrasado atual audiencia autonomo auxilio aviso banco
	bancario bancaria beneficio calculo cancelamento carencia carteira cartorio certidao citacao civel cobranca coletivo coletiva
	compra concessao concurso condominio conjuge consulta consumidor contestacao contrato contribuicao contribuicoes credito crime
	criminal crianca cumprimento custa dano data decadencia decisao decisoes defesa deficiencia deficiente demissao demitido demitida
	dependente desconto despejo despesa direito divida divorcio documento doenca domestico domestica eletronico eletronica embargo
	emprego empregado empregada empregador empresa emprestimo especial estabilidade estadual execucao extra extrajudicial falta
	familia familiar federal feriado ferias financiamento fiscal funcionario garantia gestante gratuidade heranca honorario hora idade
	idoso idosa imovel imoveis imposto incapacidade indenizacao indenizacoes indevido indevida insalubridade intimacao inventario
	isencao jornada judicial juizado juro justica legal legislacao licenca licitacao limite liminar locacao maternidade medicamento
	medico medica medida mensalidade minimo moral morte multa municipal nacional negativacao noturno obrigacao pagamento pagar parcela
	parcelamento partilha paternidade pedido pedir pensao pensionista percentual periculosidade pericia periodo permanente prazo
	prescricao prestacao previdencia previdenciario previdenciaria prisao procedimento processo processual professor professora prova
	publico publica receber reclamacao reconhecimento recuperacao recurso recursal reducao registro regra reintegracao requerimento
	requisito rescisao rescisoria responsabilidade restituicao retroativo revisao rural salario sentenca servico servidor servidora
	sindicato social sucessao suspensao tabela taxa tempo temporario temporaria teto trabalhador trabalhadora trabalhista trabalho
	tributo tributario tributaria tutela usucapiao valor veiculo verba vinculo voo`)

func comum(base string) bool { return comuns[base] || comuns[strings.TrimSuffix(base, "s")] }

// identifica diz se há no trecho palavra que pode ser de alguém: nem ligação nem comum.
func identifica(ps []palavra) bool {
	return slices.ContainsFunc(ps, func(p palavra) bool { return !ligacoes[p.base] && !comum(p.base) })
}

// tirarSemCadastro marca o nome próprio e o logradouro que o tema escreve com maiúscula, e os que a conversa cita, de
// qualquer jeito que o tema os escreva.
func tirarSemCadastro(ps, ditas []palavra) {
	noTema := enderecos(ps) // antes dos nomes: "avenida Maria Souza" sai com a avenida
	for _, t := range nomesProprios(ps) {
		for i := t[0]; i <= t[1]; i++ {
			ps[i].sai = !comum(ps[i].base)
		}
	}
	for _, t := range noTema {
		for i := t[0]; i <= t[1]; i++ {
			ps[i].sai = true
		}
	}
	for _, t := range enderecos(ditas) {
		tirarIgual(ps, ditas[t[0]:t[1]+1])
	}
	for _, t := range nomesProprios(ditas) {
		citado := ditas[t[0] : t[1]+1]
		tirarIgual(ps, citado)
		if citado[0].comeca && !ehPrimeiroNome(citado[0]) { // "Pesquise Maria Souza": o verbo não é da pessoa
			citado = citado[1:]
		}
		tirarSoltas(ps, func(p palavra) bool { return doNome(citado, p.base) })
	}
	tirarSoltas(ps, func(p palavra) bool { // "a Joana ligou": o primeiro nome sozinho
		return maiuscula(p) && ehPrimeiroNome(p) && !nomeQueEPalavra[p.base] && citadaCom(ditas, p.base, comoNome)
	})
}

// tirarSoltas marca a palavra que é de alguém, fora do santo, da norma e do lugar que a têm no nome.
func tirarSoltas(ps []palavra, deAlguem func(palavra) bool) {
	for i, p := range ps {
		if utf8.RuneCountInString(p.base) > 2 && !ligacoes[p.base] && !comum(p.base) && deAlguem(p) &&
			(i == 0 || !santos[ps[i-1].base] && !normas[ps[i-1].base]) && !publico(ps, i) {
			ps[i].sai = true
		}
	}
}

// encurtar corta o tema já limpo no teto, sem partir palavra.
func encurtar(tema string) string {
	r := []rune(tema)
	if len(r) <= maxRunasTema {
		return tema
	}
	corte := maxRunasTema
	for corte > 0 && r[corte] != ' ' {
		corte--
	}
	return strings.TrimRight(string(r[:corte]), " ,;:-/(")
}

// tirarIgual marca as palavras do trecho onde o tema as repete em sequência.
func tirarIgual(ps, trecho []palavra) {
	for i := 0; i+len(trecho) <= len(ps); i++ {
		if slices.EqualFunc(ps[i:i+len(trecho)], trecho, func(a, b palavra) bool { return a.base == b.base }) {
			for j := range trecho {
				ps[i+j].sai = true
			}
		}
	}
}

// nomesProprios acha as sequências de duas ou mais palavras com inicial maiúscula que têm um primeiro nome conhecido.
func nomesProprios(ps []palavra) [][2]int {
	var out [][2]int
	for i := 0; i < len(ps); i++ {
		if !maiuscula(ps[i]) {
			continue
		}
		if fim, ok := nomeDaNorma(ps, i); ok {
			i = fim
			continue
		}
		fim := fimDoNome(ps, i)
		conhecido := false
		for j := i; j <= fim; j++ {
			conhecido = conhecido || ehPrimeiroNome(ps[j]) && (j == 0 || !santos[ps[j-1].base]) && !publico(ps, j)
		}
		if fim > i && conhecido {
			out = append(out, [2]int{i, fim})
		}
		i = fim
	}
	return out
}

// nomeDaNorma diz se em i começa o nome que batiza a norma ("Lei Maria da Penha") e onde ele acaba: antes do "e".
func nomeDaNorma(ps []palavra, i int) (fim int, ok bool) {
	if normas[ps[i].base] && i+1 < len(ps) && ps[i+1].junto {
		i++
	}
	if i == 0 || !normas[ps[i-1].base] || !ps[i].junto || !maiuscula(ps[i]) || !ehPrimeiroNome(ps[i]) {
		return 0, false
	}
	fim = fimDoNome(ps, i)
	for j := i; j <= fim; j++ {
		if ps[j].base == "e" {
			return j, true
		}
	}
	return fim, true
}

// fimDoNome anda pelas palavras com maiúscula a partir de i, passando por "de", "da" e "e"; sigla ("INSS") não é nome.
func fimDoNome(ps []palavra, i int) int {
	fim := i
	for j := i + 1; j < len(ps) && ps[j].junto; j++ {
		if maiuscula(ps[j]) && ehSigla(ps[j]) == ehSigla(ps[fim]) {
			fim = j
		} else if !ligaNome[ps[j].base] {
			break
		}
	}
	return fim
}

// enderecos acha o logradouro com o nome próprio que o segue, sem número: "Rua das Flores".
func enderecos(ps []palavra) [][2]int {
	var out [][2]int
	for i := range ps {
		if !logradouros[ps[i].base] {
			continue
		}
		j := i + 1
		for j < len(ps) && (ps[j].junto || ps[i].base == "av") && ligaNome[ps[j].base] {
			j++
		}
		if j < len(ps) && (ps[j].junto || ps[i].base == "av") && maiuscula(ps[j]) {
			out = append(out, [2]int{i, fimDoNome(ps, j)})
		}
	}
	return out
}

func ehPrimeiroNome(p palavra) bool {
	return primeirosNomes[p.base] || primeirosNomes[strings.ToLower(p.texto)]
}

func maiuscula(p palavra) bool {
	r, _ := utf8.DecodeRuneInString(p.texto)
	return !p.sai && unicode.IsUpper(r) && !ligacoes[p.base]
}

// ehSigla é a palavra curta toda em maiúscula que não é primeiro nome: "INSS", "STJ".
func ehSigla(p palavra) bool {
	return utf8.RuneCountInString(p.texto) <= 4 && p.texto == strings.ToUpper(p.texto) && !ehPrimeiroNome(p)
}

// publico diz se a palavra i está num dos nomesPublicos.
func publico(ps []palavra, i int) bool {
	var b strings.Builder
	onde := 0
	for j := max(0, i-3); j < min(len(ps), i+4); j++ {
		if j == i {
			onde = b.Len()
		}
		b.WriteString(ps[j].base + " ")
	}
	return slices.ContainsFunc(nomesPublicos.FindAllStringIndex(b.String(), -1), func(l []int) bool { return l[0] <= onde && onde < l[1] })
}

// assunto conta as palavras diferentes que dizem do que o tema trata.
func assunto(tema string) int {
	vistas := map[string]bool{}
	for _, p := range palavrasDe(tema) {
		if utf8.RuneCountInString(p.base) > 2 && !ligacoes[p.base] && !titulos[p.base] && p.base != "processo" && p.base != "caso" {
			vistas[p.base] = true
		}
	}
	return len(vistas)
}

func semAcento(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.Is(unicode.Mn, r) {
			return -1
		}
		return r
	}, norm.NFD.String(strings.ToLower(s)))
}

// citadaCom diz se a palavra aparece no texto do jeito dado.
func citadaCom(ps []palavra, base string, jeito func([]palavra, int) bool) bool {
	for i := range ps {
		if ps[i].base == base && jeito(ps, i) {
			return true
		}
	}
	return false
}

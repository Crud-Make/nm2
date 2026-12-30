package minutas

import (
	_ "embed" // palavras_da_lei.txt
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

// As palavras que a limpeza do tema conhece, sem acento e em minúscula.
var (
	ligacoes = conjunto("a as o os e de da do das dos em no na nos nas para pra pro por pela pelo com sem sobre ao aos um uma que qual quais como contra entre")
	titulos  = conjunto("sr sra senhor senhora dr dra dona seu doutor doutora cliente clienta autor autora reu requerente requerida requerido testemunha paciente segurado segurada lead")
	rotulos  = conjunto("cpf cnpj rg cep telefone celular fone email endereco id")
	// antesDeLugar: "em Salvador", "São Paulo", "Lei Maria da Penha" não falam da pessoa cadastrada.
	antesDeLugar = conjunto("em no na nos nas sao santa santo lei")
	artigos      = conjunto("o a do da ao para pra pro pela pelo com")
	// nomeQueEPalavra são primeiros nomes que o tema público usa como palavra: só contam com sinal de que é gente.
	nomeQueEPalavra = conjunto("rosa vitoria gloria graca aparecida conceicao cruz luz flor salvador natal jesus augusto socorro")
	// soComSinal começam nome de contato ("Saúde Total") e são assunto: solta, só a maiúscula no meio da frase diz que é nome.
	soComSinal = conjunto("saude seguro seguranca vida amor terra novo nova novos guarda fonte paz brasil brasileiro brasileira bahia internet")
	// antesDoNome abre o nome salvo na agenda: em "Vizinha Quitéria", quem dá o nome é Quitéria.
	antesDoNome = conjunto("mae pai filho filha irmao irma esposa esposo marido tio tia vizinho vizinha amigo amiga")
	// tratamentos só vêm antes de nome; depois dos outros titulos também vem qualidade ("segurado facultativo").
	tratamentos = conjunto("sr sra dr dra dona doutor doutora")
	sufixos     = conjunto("ltda eireli epp")
	// naoENome e reNaoENome são o que vem depois de "cliente", "réu" ou "segurado" e não é nome: qualidade ou verbo.
	// shortcut: pelo fim da palavra, então o nome raro em minúscula com o mesmo fim ("cliente januário quixaba") ainda sai;
	// trocar por lista de nomes se aparecer no registro das pesquisas.
	naoENome = conjunto(`confesso revel recluso preso solto incapaz menor maior terminal cronico renal cardiaco hipertenso ocular estrangeiro
		vip final oculto rico pobre civil nao ja ainda tambem se quer pode podem tem ter teve foi era ser esta estava deve precisa
		vai fez faz recebe recebeu sofre perdeu morreu faleceu mora trabalha ganha pede perde`)
	reNaoENome  = regexp.MustCompile(`(?:[aiu]d|iv|ari|gic|tic|tric)[oa]$|(?:mente|vel|ual|ista|ente|dora?|ou|iu)$`)
	ligaNome    = conjunto("de da do das dos e")
	santos      = conjunto("sao santa santo")
	normas      = conjunto("lei sumula tema codigo")
	logradouros = conjunto("rua av avenida travessa alameda praca estrada")
	emLugar     = conjunto("em no na nos nas")
	// antesDoSanto separa o lugar do verbo: "em são paulo", mas "os herdeiros são Paulo e Ana".
	antesDoSanto = conjunto("em no na de do da para pra a ate por pelo pela")
	// Estado e capital que não começam por santo; "Pará" é a ligação "para", que não fica no nome. O de uma palavra também é
	// sobrenome: só o sinal claro ("em Natal", "governo da Bahia") diz que é o lugar; "o estado de Vitória" é o de saúde dela.
	estadoDeUmaPalavra = `(?:acre|alagoas|amapa|amazonas|bahia|ceara|goias|maranhao|paraiba|parana|pernambuco|piaui|rondonia|roraima|sergipe|tocantins)\b`
	lugarDeUmaPalavra  = `\b(?:` + estadoDeUmaPalavra + `|(?:aracaju|belem|brasilia|cuiaba|curitiba|florianopolis|fortaleza|goiania|macapa|maceio|manaus|natal|palmas|` +
		`recife|salvador|teresina|vitoria)\b)`
	lugarOuSobrenome = regexp.MustCompile(lugarDeUmaPalavra)
	sinalDeLugar     = regexp.MustCompile(`\bestado d[aeo] ` + estadoDeUmaPalavra +
		`|\b(?:em|(?:governo|prefeitura|comarca|municipio|cidade|tribunal de justica|tj|trt|tre) d[aeo]) ` + lugarDeUmaPalavra)
	lugarComposto = regexp.MustCompile(`\b(?:espirito santo|mato grosso|minas gerais|rio (?:branco|de janeiro|grande do (?:sul|norte))|belo horizonte|boa vista|` +
		`campo grande|porto (?:alegre|velho))\b`)
	// nomesPublicos têm primeiro nome de gente e são lugar ou campanha.
	nomesPublicos = regexp.MustCompile(`\b(?:joao pessoa|jose bonifacio|vitoria da conquista|gloria do goita|outubro rosa|nossa senhora aparecida)\b`)
	// siglasPublicas: "LC-123", "CID-10", "BR-324", "COVID-19" são norma, tributo, tribunal, estrada ou doença.
	siglasPublicas = conjunto("lc ec lei dl mp pl pec cpc cp cpp clt ctn re resp aresp eresp earesp adi adc ado adpf hc rhc ms rms rr airr rcl puil tema sumula nbr nr iso cid rdc in cofins pis icms br covid")
	// classeDeRecurso em maiúscula quando a sigla também é palavra: "RE", nunca "ré".
	classeDeRecurso = regexp.MustCompile(`^(?:(?i:a?resp|ea?resp|rhc|rms|airr|adpf|puil)|RE|ARE|HC|MS|RR|ADI|ADC|ADO|Rcl)$`)
)

// comuns são palavras de assunto público que não são nome de gente: a conversa que as escreve com maiúscula ("o segurado
// Especial", a tarefa "Ana Pedir Prazo de Horas Extras") não as tira do tema (spec 115, item 7). No singular e sem acento;
// a que também é nome ou sobrenome ("saúde", "seguro", "morais", "dias") fica de fora.
// É a única que vale no tema longo; ao lado de um nome citado, vale também a daLei.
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
	tributo tributario tributaria tutela usucapiao valor veiculo verba vinculo voo
	inss stf stj tst trt trf tse tre tjba sus fgts bpc loas clt cpc ctn cdc lgpd irpf irpj itcmd itbi iptu ipva iss iof csll dpvat ctps cnis
	ppp procon anvisa anatel aneel ibama incra inpc ipca igpm selic serasa spc pix mei oab cnh cat simples
	administrador advogado advogada agricultor agricultora auxiliar caminhoneiro cooperativa cozinheiro cuidador cuidadora diarista
	enfermeiro enfermeira faxineira motorista pedreiro pescador pescadora porteiro tecnico vigilante socio sociedade
	academia agua associacao caixa clinica colegio comercio companhia construtora correio distribuidora edificio energia escola
	estabelecimento estacionamento faculdade farmacia fazenda financeira fundacao grupo hospital hotel imobiliaria industria instituto
	laboratorio loja mercado oficina operadora padaria plano policia posto rede residencial restaurante seguradora shopping supermercado
	telefonia transportadora transporte universidade
	bolsa casa constitucional estado governo minha ministerio municipio prefeitura programa secretaria superior tribunal uniao
	aplicativo fornecimento whatsapp abertura abrir abusiva abusivo acumulo adocao alimentar assedio atestado autismo autista bem bens cancer capital causa cirurgia
	clausula cobertura companheira companheiro compensacao consignado cota curatela defeito desvio devolucao dissolucao encerramento
	encerrar entrega esposa esposo estavel falencia fraude funcao furto geral golpe grave inadimplente internacao interdicao invalidez laudo lucro mae
	marido molestia mulher multiplo negativa nulidade online pai parcial penhora perito pontos portabilidade produto protesto quota
	reajuste regime renda roubo saque separacao sexual testamento transformacao transicao tratamento urbana urbano venda vicio vitima viuva
	viuvo vizinha vizinho`)

//go:embed palavras_da_lei.txt
var palavrasDaLei string

// daLei é o que a norma federal escreve em minúscula e o Censo não tem como nome de gente, uma palavra por linha; a linha de
// duas é a expressão com uma que também é sobrenome ("plano saude"). Sai de scripts/gera-palavras-da-lei.py e só serve ao
// semAssunto: o tema longo segue pela lista fechada, e o nome cadastrado sai mesmo sendo palavra da lei.
var daLei = linhas(palavrasDaLei)

//go:embed nomes_da_lei.txt
var nomesDaLei string

// nomeNoCenso é a palavra da norma que é nome ou sobrenome de muita gente ("cota", "urbano"); sai do mesmo script.
var nomeNoCenso = linhas(nomesDaLei)

func linhas(texto string) map[string]bool {
	m := map[string]bool{}
	for linha := range strings.SplitSeq(strings.TrimSpace(texto), "\n") {
		m[linha] = true
	}
	return m
}

func semPlural(base string) string { return strings.TrimSuffix(base, "s") }

// expressoes diz de que expressões da lei cada palavra faz parte com a vizinha, sem contar a ligação do meio.
func expressoes(ps []palavra) map[int][]string {
	out, antes := map[int][]string{}, -1
	for i, p := range ps {
		if i > 0 && !p.junto {
			antes = -1
		}
		if ligacoes[p.base] {
			continue
		}
		if antes >= 0 {
			if e := semPlural(ps[antes].base) + " " + semPlural(p.base); daLei[e] {
				out[antes], out[i] = append(out[antes], e), append(out[i], e)
			}
		}
		antes = i
	}
	return out
}

// semAssunto tira do nome citado o que é assunto (spec 115, item 7): a palavra da lei e, da que também é sobrenome, só a que
// forma no nome citado e em todo lugar do tema a mesma expressão da lei. Em "Caio Lima Guarda Compartilhada", fica Caio Lima.
func semAssunto(ps, citado []palavra) []palavra {
	noTema, nele := expressoes(ps), expressoes(citado)
	var nome []palavra
	for k, c := range citado {
		vezes, naExpressao := 0, 0
		for i, p := range ps {
			if p.base != c.base {
				continue
			}
			vezes++
			if slices.ContainsFunc(noTema[i], func(e string) bool { return slices.Contains(nele[k], e) }) {
				naExpressao++
			}
		}
		if !daLei[c.base] && (vezes == 0 || naExpressao < vezes) {
			nome = append(nome, c)
		}
	}
	return nome
}

// tirarDoPapel marca o nome que a conversa cita pelo papel, com ou sem primeiro nome conhecido: "a cliente Nilza Cota".
func tirarDoPapel(ps, ditas, citado []palavra) {
	if !identifica(citado) {
		return
	}
	tirarIgual(ps, citado) // inteiro, como foi dito, sai mesmo sendo só palavra da lei: "o réu Varejo Azul"
	tirarNome(ps, ditas, semAssunto(ps, citado))
	tirarSobrenomeComum(ps, citado[1:], identifica(citado[:1]) && !daLei[citado[0].base])
}

// tirarSobrenomeComum marca no tema o sobrenome que é palavra comum: a que o Censo tem como nome e que o trecho traz depois
// de um primeiro nome (aberto é ele já ter vindo) e antes do assunto. De "Tereza Cota" sai "cota" e fica "cota-parte".
func tirarSobrenomeComum(ps, trecho []palavra, aberto bool) {
	nele, noTema := expressoes(trecho), expressoes(ps)
	for k, c := range trecho {
		switch {
		case ehPrimeiroNome(c):
			aberto = true
		case daLei[c.base] || len(nele[k]) > 0:
			aberto = false
		case aberto && comum(c.base) && nomeNoCenso[c.base]:
			for i := range ps {
				ps[i].sai = ps[i].sai || ps[i].base == c.base && len(noTema[i]) == 0
			}
		}
	}
}

func comum(base string) bool { return comuns[base] || comuns[strings.TrimSuffix(base, "s")] }

// conhecida é a palavra comum e a sigla ou classe que o mundo todo usa: "BPC", "ICMS", "REsp".
func conhecida(p palavra) bool {
	return comum(p.base) || p.texto == strings.ToUpper(p.texto) && siglasPublicas[p.base] || classeDeRecurso.MatchString(p.texto)
}

func conjunto(s string) map[string]bool {
	m := map[string]bool{}
	for _, p := range strings.Fields(s) {
		m[p] = true
	}
	return m
}

func ehPrimeiroNome(p palavra) bool {
	return primeirosNomes[p.base] || primeirosNomes[strings.ToLower(p.texto)]
}

func maiuscula(p palavra) bool {
	r, _ := utf8.DecodeRuneInString(p.texto)
	return !p.sai && unicode.IsUpper(r) && !ligacoes[p.base]
}

// grita é a palavra toda em maiúscula: "QUIXABA".
func grita(p palavra) bool {
	return maiuscula(p) && p.texto == strings.ToUpper(p.texto) && utf8.RuneCountInString(p.texto) > 1
}

// ehSigla é a palavra curta toda em maiúscula que não é primeiro nome: "INSS", "STJ".
func ehSigla(p palavra) bool {
	return utf8.RuneCountInString(p.texto) <= 4 && p.texto == strings.ToUpper(p.texto) && !ehPrimeiroNome(p)
}

// publico diz se a palavra i está num dos nomesPublicos.
func publico(ps []palavra, i int) bool { return noNome(nomesPublicos, ps, i) }

// noNome diz se a palavra i está num dos nomes de re, também nos de mais de uma palavra.
func noNome(re *regexp.Regexp, ps []palavra, i int) bool {
	var b strings.Builder
	onde := 0
	for j := max(0, i-4); j < min(len(ps), i+4); j++ { // "tribunal de justiça da Bahia"
		if j == i {
			onde = b.Len()
		}
		b.WriteString(ps[j].base + " ")
	}
	return slices.ContainsFunc(re.FindAllStringIndex(b.String(), -1), func(l []int) bool { return l[0] <= onde && onde < l[1] })
}

func semAcento(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.Is(unicode.Mn, r) {
			return -1
		}
		return r
	}, norm.NFD.String(strings.ToLower(s)))
}

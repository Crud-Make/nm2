package fatos

// Listas da conferência da interpretação, já normalizadas (minúsculas, sem acento). A regra é "não tem": a
// interpretação não pode trazer dado nenhum, então basta achar um termo destas listas para reprovar.

func conjunto(ps ...string) map[string]bool {
	m := make(map[string]bool, len(ps))
	for _, p := range ps {
		m[p] = true
	}
	return m
}

// numerosExtenso: numerais, ordinais e quantidades. Proporção ("metade", "maioria", "ambas", "única") é quantidade e
// pode ser falsa; comparativo vago ("mais carregado", "concentrada", "poucas") não afirma número e fica permitido.
var numerosExtenso = conjunto(
	"zero", "dois", "duas", "tres", "quatro", "cinco", "seis", "sete", "oito", "nove", "dez", "onze", "doze",
	"treze", "quatorze", "catorze", "quinze", "dezesseis", "dezessete", "dezoito", "dezenove", "vinte", "trinta",
	"quarenta", "cinquenta", "sessenta", "setenta", "oitenta", "noventa", "cem", "cento", "duzentos", "duzentas",
	"trezentos", "trezentas", "quatrocentos", "quatrocentas", "quinhentos", "quinhentas", "seiscentos", "seiscentas",
	"setecentos", "setecentas", "oitocentos", "oitocentas", "novecentos", "novecentas", "mil", "milhao", "milhoes",
	"bilhao", "bilhoes",
	"segundo", "segunda", "terceiro", "terceira", "quarto", "quarta",
	"quinto", "quinta", "sexto", "sexta", "setimo", "setima", "oitavo", "oitava", "nono", "nona", "decimo", "decima",
	"vigesimo", "vigesima", "centesimo", "centesima",
	"dezena", "dezenas", "duzia", "duzias", "centena", "centenas", "milhar", "milhares", "metade", "metades", "dobro",
	"triplo", "quadruplo", "terco", "tercos", "maioria", "minoria", "porcento", "percentual", "porcentagem",
	"ambos", "ambas", "unico", "unica", "unicos", "unicas", "par", "dupla", "trio",
	"todas", "todos", "cada", "nenhum", "nenhuma", "tudo", "nada",
	// em inglês: o modelo às vezes troca de língua no meio ("has three overdue tasks")
	"one", "two", "three", "four", "five", "six", "seven", "eight", "nine", "ten", "eleven", "twelve", "thirteen",
	"fourteen", "fifteen", "sixteen", "seventeen", "eighteen", "nineteen", "twenty", "hundred", "none", "all", "every",
	"most", "half",
)

// antesDeUm: "um"/"uma" são artigo ("definir um responsável") e só viram quantidade depois destes termos ("tem uma",
// "há um", "só uma"; "mais de um" e "menos de uma" à parte).
var antesDeUm = conjunto("tem", "ha", "havia", "houve", "possui", "possuem", "existe", "existem", "resta", "restam",
	"sobra", "sobram", "falta", "faltam", "so", "apenas", "somente", "exatamente", "justamente", "cada", "total",
	"contam", "conta", "soma", "somam", "sao")

// depoisDeUm: "um só", "uma única", "um a mais".
var depoisDeUm = conjunto("so", "unica", "unico", "dos", "das", "delas", "deles")

// palavrasData: mês, dia da semana, datas relativas, unidades de tempo e situação de prazo ("próximo", "apertado",
// "depois do feriado"), que depende do dia de hoje e só o código calcula.
var palavrasData = conjunto(
	"janeiro", "fevereiro", "marco", "abril", "maio", "junho", "julho", "agosto", "setembro", "outubro", "novembro",
	"dezembro",
	"segunda", "terca", "quarta", "quinta", "sexta", "sabado", "sabados", "domingo", "domingos", "feira", "feiras",
	"ontem", "hoje", "amanha", "anteontem", "dia", "dias", "semana", "semanas", "mes", "meses", "ano",
	"anos", "quinzena", "bimestre", "trimestre", "semestre", "hora", "horas", "minuto", "minutos", "anual", "mensal",
	"semanal", "diario", "diaria",
	"vence", "vencem", "venceu", "venceram", "vencera", "vencerao", "vencendo", "vencido", "vencida", "vencidos",
	"vencidas", "vencimento", "vencimentos", "atrasada", "atrasadas", "atrasado", "atrasados", "atraso", "atrasos",
	"expira", "expirou", "expirado", "expirada", "expirados", "expiradas", "pontual", "pontuais",
	"proximo", "proxima", "proximos", "proximas", "apertado", "apertada", "apertados", "apertadas", "feriado",
	"feriados", "curto", "curta", "curtos", "curtas", "logo", "breve", "cedo", "tarde", "imediato", "imediata", "imediatos", "imediatas", "imediatamente",
)

// palavrasAusencia: a ausência só sai de uma Lacuna, escrita pelo código.
var palavrasAusencia = conjunto("nenhum", "nenhuma", "nenhuns", "nenhumas", "inexistente", "inexistentes", "inexiste", "inexistem", "inexistia", "inexistiu",
	"ausente", "ausentes", "ausencia", "ausencias", "vazio", "vazia", "vazios", "vazias", "nada", "ninguem",
	"falta", "faltam", "faltando", "faltante", "faltantes", "sumiu", "sumiram", "nulo", "nula", "nulos", "nulas",
	"carece", "carecem", "careceu", "carecia", "carente", "carentes")

// prefixosAusencia: famílias inteiras de ausência ("desprovida", "orfandade").
var prefixosAusencia = []string{"desprovid", "orfa", "carenc"}

// verbosExistencia: depois de "não", até dois termos adiante ("não há", "não foi encontrada", "não tem").
var verbosExistencia = conjunto("ha", "havia", "houve", "tem", "tinha", "teve", "existe", "existem", "existia",
	"possui", "possuem", "consta", "constam", "aparece", "aparecem", "apareceu", "encontrei", "encontramos",
	"encontrado", "encontrada", "encontrados", "encontradas", "achei", "localizei", "localizado", "localizada",
	"localizados", "localizadas", "resta", "restam", "sobra", "sobram", "retornou", "retornaram", "trouxe",
	"trouxeram", "veio", "vieram", "registra", "registrou", "constou", "recebeu", "receberam", "ganhou", "ganharam",
	"atribuido", "atribuida", "atribuidos", "atribuidas", "definido", "definida", "definidos", "definidas",
	"preenchido", "preenchida", "preenchidos", "preenchidas", "informado", "informada", "informados", "informadas",
	"cadastrado", "cadastrada", "designado", "designada", "previsto", "prevista")

// artigos: pulados entre "sem" e o campo ("sem o responsável").
var artigos = conjunto("o", "a", "os", "as", "um", "uma")

// locucoesSem: "sem" que não nega campo ("sem dúvida", "sem pressa"); fora destas, "sem" é afirmação de ausência.
var locucoesSem = conjunto("duvida", "pressa", "demora", "prejuizo", "sobrecarregar", "atrasar", "perder", "esquecer",
	"deixar", "comprometer")

// recusaDepoisDeSem e recusaDepoisDeNao: a recusa só sai de uma ferramenta; o modelo não a cria na interpretação.
var (
	recusaDepoisDeSem = conjunto("permissao", "informacao", "informacoes", "dado", "dados", "registro", "registros",
		"resultado", "resultados", "acesso", "retorno")
	recusaDepoisDeNao = conjunto("consigo", "consegui", "posso", "tenho", "sei", "permitido", "autorizado",
		"disponivel", "possivel")
)

// palavrasHash: rastreio é do código e só do admin.
var palavrasHash = conjunto("sha", "hash", "hashes", "assinatura", "assinaturas", "checksum", "md5", "sha256",
	"digest", "hex", "hexadecimal")

// iniciaisComuns: palavras que abrem frase com maiúscula sem ser nome. Fora delas e dos rótulos, a palavra que abre a
// frase conta como nome: sem dicionário não há como separar "Carla concentra" de "Convém concentrar".
var iniciaisComuns = conjunto("a", "o", "as", "os", "um", "uma", "uns", "umas", "e", "em", "no", "na", "nos", "nas",
	"ao", "aos", "para", "pra", "com", "de", "da", "do", "das", "dos", "se", "ha", "vale", "como", "quem", "pela",
	"pelo", "pelas", "pelos", "entre", "ja", "mas", "isso", "isto", "esta", "este", "essa", "esse", "estas", "estes",
	"essas", "esses", "nesta", "neste", "nessa", "nesse", "sugiro", "recomendo", "convem", "talvez", "pode", "podem",
	"seria", "parece", "quando", "enquanto", "por", "boa", "bom", "melhor", "tudo", "todas", "todos", "grande",
	"maior", "menor", "parte", "cada", "mais", "menos", "ainda", "tambem", "assim", "logo", "portanto", "entao", "sua",
	"seu", "suas", "seus", "priorize", "priorizar", "distribua", "distribuir", "redistribua", "redistribuir", "revise",
	"revisar", "confira", "conferir", "defina", "definir", "considere", "considerar", "acompanhe", "acompanhar",
	"verifique", "verificar", "atribua", "atribuir", "equilibre", "equilibrar", "concentrar", "carga", "volume",
	"distribuicao", "concentracao", "fila", "situacao", "prioridade", "prioridades", "trabalho", "responsavel",
	"responsaveis", "item", "itens")

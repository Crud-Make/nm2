package contato

import "regexp"

// A regra vem do nm-connect (lib/opt-out/deteccao.ts): verbo de cessação + objeto de comunicação, ou a palavra isolada.
// RE2 não tem lookahead: o freio ("a menos que venha X depois") é uma função sobre o resto do texto.

const (
	verbosDeComunicacao = "mandar|manda|mande|mandem|enviar|envia|envie|enviem|receber|recebe|escrever|escreve|" +
		"chamar|chama|ligar|liga|perturbar|perturba|encher|enche|insistir|insiste|" +
		"recibir|recibe|escribir|escribe|escriban|molestar|molesta|llamar|llama|mandes|envien|" +
		"contactar|contacta|contacte|contacten|contactes|" +
		"contate|contatem|chame|chamem|ligue|liguem|escreva|escrevam|perturbe|perturbem"
	objetosNaoComunicativos = "pedido|pedidos|encomenda|encomendas|pacote|pacotes|entrega|entregas|" +
		"fatura|faturas|boleto|boletos|cobranca|cobrancas|produto|produtos|" +
		"paquete|paquetes|envio|envios|factura|facturas|boleta|boletas|" +
		"cobro|cobros|producto|productos|pauta|pautas|presupuesto|presupuestos"
	determinantesDeObjeto = "o|a|os|as|el|los|la|las|meu|minha|meus|minhas|seu|sua|seus|suas|" +
		"mi|mis|tu|tus|esse|essa|esses|essas|ese|esa|esos|esas|nesse|nessa"
	listasDeEnvio = "contatos?|transmissao|envios?|mensagens|disparos?|divulgacao|promocoes|" +
		"ofertas|whatsapp|zap|voces|vcs"
)

var (
	objetoNaoComunicativo = regexp.MustCompile(`^\s+(?:` + determinantesDeObjeto + `)?\s*(?:` + objetosNaoComunicativos + `)\b`)
	listaDeEnvio          = regexp.MustCompile(`^\s+de\s+(?:` + listasDeEnvio + `)\b`)
	listaQualificada      = regexp.MustCompile(`^\s+de\s+`)
	trocaDeCanal          = regexp.MustCompile(`^\s+(?:ligacao|ligacoes|chamada|chamadas|telefonema|telefonemas|telefone)\b`)
	contatoComOutro       = regexp.MustCompile(`^\s+(?:com|pel[oa]|via)\b`)
	contatoPorAqui        = regexp.MustCompile(`^\s+por\s+(?:aqui|est[ea]|ess[ea])\b`)
	contatoPorOutro       = regexp.MustCompile(`^\s+por\s+`)
	listaDeEsperaEs       = regexp.MustCompile(`^\s+de\s+(?:espera|precios|invitados)\b`)
	objetoDocumentoEs     = regexp.MustCompile(`^\s+(?:la|el|los|las|mi|mis)?\s*(?:factura|facturas|boleta|boletas|presupuesto|` +
		`presupuestos|recibo|recibos|comprobante|comprobantes|llamada|llamadas|contrato|contratos)\b`)
)

// listaDeOutraCoisa: "lista de espera", "lista de presentes": só vale a lista de envio.
func listaDeOutraCoisa(resto string) bool {
	return listaQualificada.MatchString(resto) && !listaDeEnvio.MatchString(resto)
}

// contatoComOutroOuCanal: "em contato com meu marido" ou "por email" mudam destinatário ou canal.
func contatoComOutroOuCanal(resto string) bool {
	return contatoComOutro.MatchString(resto) || (contatoPorOutro.MatchString(resto) && !contatoPorAqui.MatchString(resto))
}

func casa(re *regexp.Regexp) func(string) bool { return re.MatchString }

func re(padrao string) *regexp.Regexp { return regexp.MustCompile(padrao) }

const tirarDaLista = "(?:tira|tire|tirem|tirar|remove|remova|removam|remover|retira|retire|retirar|" +
	"exclui|exclua|excluir|apaga|apague|apagar)"

// regras são os pedidos inequívocos (a palavra isolada fica em optout.go).
var regras = []regra{
	{re: re(`\bpar(?:ar|a|e|em)\s+de\s+(?:me\s+)?(?:` + verbosDeComunicacao + `)\b`), barra: casa(objetoNaoComunicativo)},
	{re: re(`\bnao\s+(?:quero|desejo|gostaria)\s+(?:de\s+)?(?:mais\s+)?receber\b`), barra: casa(trocaDeCanal)},
	{re: re(`\bnao\s+quero\s+receber\s+mais\b`)},
	{re: re(`\bnao\s+quero\s+mais\s+(?:mensagem|mensagens|contato|nada\s+de\s+voces)\b`)},
	{re: re(`\b(?:nao\s+(?:entre|entrem)\s+(?:mais\s+)?|nao\s+(?:volte|voltem)\s+a\s+entrar\s+|` +
		`(?:par|deix)(?:ar|a|e|em)\s+de\s+entrar\s+)em\s+contato\b`), barra: contatoComOutroOuCanal},
	{re: re(`\bme\s+` + tirarDaLista + `\s+(?:da|dessa|desta|de\s+sua|da\s+sua)\s+lista\b`), barra: listaDeOutraCoisa},
	{re: re(`\bsair\s+d(?:a|essa|esta)\s+lista\b`), barra: listaDeOutraCoisa},
	{re: re(`\bcancelar?\s+(?:a\s+)?(?:inscricao|assinatura)\b`)},
	{re: re(`\b(?:me\s+)?descadastr\w*\b`)},
	{re: re(`\bdescadastro\b`)},
	// o rótulo do botão de parar o marketing: só a mensagem inteira, para não pegar frase sobre a promoção de alguém
	{re: re(`^par(?:ar|e|em)\s+(?:(?:com\s+)?as\s+)?(?:mensagens\s+(?:de\s+)?)?` +
		`(?:promocao|promocoes|promocionais|ofertas|publicidade|propagandas?|marketing)[\s.!]*$`)},
	{re: re(`^(?:stop\s+promotions|detener\s+(?:las\s+)?promociones)[\s.!]*$`)},
	// espanhol
	{re: re(`\bno\s+(?:quiero|deseo)\s+(?:mas\s+)?(?:` + verbosDeComunicacao + `)\b`), barra: casa(objetoDocumentoEs)},
	{re: re(`\bno\s+quiero\s+recibir\s+mas\b`)},
	{re: re(`\bno\s+quiero\s+mas\s+(?:mensajes?|publicidad|promociones|nada\s+de\s+ustedes)\b`)},
	{re: re(`\b(?:dame|deme|denme|danos)\s+de\s+baja\b`)},
	{re: re(`\bno\s+quiero\s+que\s+me\s+contact(?:e|en|es)\b`)},
	{re: re(`\b(?:borrame|borrar|eliminame|elimina|sacame|quitame)\s+de\s+(?:tus\s+|mis\s+|la\s+)?(?:contactos|base\s+de\s+datos)\b`)},
	{re: re(`\bno\s+me\s+(?:escriba|escriban|escribas|mande|manden|mandes|llame|llamen|contacte|contacten|contactes)\s+mas\b`),
		barra: casa(objetoNaoComunicativo)},
	{re: re(`\b(?:dej(?:ar|a|e|en)|par(?:ar|a|e|en))\s+de\s+(?:` + verbosDeComunicacao + `)(?:me|nos|le|les)?\b`),
		barra: casa(objetoNaoComunicativo)},
	{re: re(`\b(?:dar|darme|doy)\s+de\s+baja\s+(?:la\s+)?(?:suscripcion|lista|publicidad|promociones)\b`)},
	{re: re(`\bdarme\s+de\s+baja\b`)},
	{re: re(`\bme\s+desuscrib\w*\b`)},
	{re: re(`\b(?:sacame|sacar|quitame|quitar|borrame|borrar|elimina|eliminame)\s+de\s+(?:la\s+)?lista\b`), barra: casa(listaDeEsperaEs)},
	{re: re(`\bsalir\s+de\s+(?:la\s+)?lista\b`), barra: casa(listaDeEsperaEs)},
	{re: re(`\bcancelar\s+(?:la\s+)?(?:suscripcion|inscripcion)\b`)},
}

// ambiguas sugerem que a pessoa quer parar sem nomear a mensagem: passam ao humano, não bloqueiam.
var ambiguas = []*regexp.Regexp{
	re(`\bme\s+deixa?\s+(?:em\s+paz|quieto|quieta)\b`),
	re(`\bja\s+(?:disse|falei)\s+que\s+nao\s+(?:quero|tenho\s+interesse)\b`),
	re(`\bnao\s+(?:me\s+)?interessa\s+mais\b`),
	re(`^chega[\s.!]*$`), // só a palavra sozinha: "chega amanhã?" é outra coisa
	re(`\bpara\s+com\s+isso\b`),
	re(`\b(?:dejame|dejenme)\s+en\s+paz\b`),
	re(`\bya\s+(?:te\s+)?dije\s+que\s+no\s+(?:quiero|me\s+interesa)\b`),
	re(`\b(?:ya\s+no\s+me\s+interesa|no\s+me\s+interesa\s+mas)\b`),
	re(`\b(?:ya\s+basta|basta\s+ya)\b`),
	re(`\bno\s+me\s+molest(?:e|en|es)\b`),
}

var palavrasDeSaida = map[string]bool{
	"stop": true, "parar": true, "pare": true, "sair": true, "cancelar": true, "descadastrar": true,
	"remover": true, "unsubscribe": true, "baja": true, "bajar": true, "salir": true,
	"desuscribir": true, "desuscribirme": true,
}

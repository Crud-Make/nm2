package agente

import "strings"

// VetoRetorno barra a promessa de voltar a falar sem retorno agendado (spec 028, cenário 4).
const VetoRetorno = "promessa_de_retorno"

// promessasDeRetorno são as frases de "volto a falar com você", já normalizadas (minúscula, sem acento). "Te aviso"
// fica de fora: é também "informo" ("te aviso que o escritório fecha às 18 h").
var promessasDeRetorno = []string{
	"te retorno", "retorno para voce", "retorno pra voce", "te dou um retorno", "te dou retorno",
	"te chamo", "te procuro", "te mando mensagem", "te escrevo", "volto a falar",
	"volto a te chamar", "entro em contato", "retomo o contato", "falo com voce amanha", "te ligo",
}

// promessaSemRetorno devolve o veto quando o texto promete voltar e o turno não tem retorno agendado.
func promessaSemRetorno(r Rascunho) *Veto {
	if r.TemRetorno || r.TemConsulta { // com consulta aberta, "volto com a resposta" é a promessa da 021 (cenário 2)
		return nil
	}
	alvo := " " + strings.Join(palavras(r.Texto), " ") + " "
	for _, p := range promessasDeRetorno {
		if strings.Contains(alvo, " "+p+" ") {
			return &Veto{VetoRetorno, "Você prometeu voltar a falar com o cliente sem agendar: " +
				"agende o retorno com agendar_retorno ou não prometa."}
		}
	}
	return nil
}

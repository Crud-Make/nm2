package agente

import (
	"slices"
	"strings"
)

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
	if r.TemRetorno {
		return nil
	}
	ps := palavras(r.Texto)
	if r.ConsultaEsperandoEquipe && !temPrazo(ps) {
		return nil
	}
	alvo := " " + strings.Join(ps, " ") + " "
	for _, p := range promessasDeRetorno {
		if strings.Contains(alvo, " "+p+" ") {
			return &Veto{VetoRetorno, "Você prometeu voltar a falar com o cliente sem agendar: " +
				"agende o retorno com agendar_retorno ou não prometa."}
		}
	}
	return nil
}

// palavrasDePrazo marcam dia ou hora, também vagos ("mais tarde", "logo"); "bom dia" fica de fora por ser saudação.
var palavrasDePrazo = []string{
	"hoje", "amanha", "segunda", "terca", "quarta", "quinta", "sexta", "sabado", "domingo", "semana", "mes",
	"dias", "hora", "horas", "minutos", "breve", "logo", "pouco", "depois", "manha",
}

// periodosDoDia são prazo, salvo depois de "boa" ("boa tarde", "boa noite" são saudação).
var periodosDoDia = []string{"tarde", "noite"}

// temPrazo: palavra de prazo, período do dia fora da saudação ou número (hora, data) no texto.
func temPrazo(ps []string) bool {
	for i, p := range ps {
		saudacao := i > 0 && ps[i-1] == "boa"
		if slices.Contains(palavrasDePrazo, p) || strings.ContainsAny(p, "0123456789") ||
			(slices.Contains(periodosDoDia, p) && !saudacao) {
			return true
		}
	}
	return false
}

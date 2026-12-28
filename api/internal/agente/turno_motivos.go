package agente

import "github.com/Crud-Make/nm2/api/internal/aviso"

// motivo é por que o turno terminou: o código vai ao log (nunca texto livre); o texto, ao registro e à Central.
type motivo struct{ codigo, texto string }

// Textos que o aviso ao cliente distingue (AvisoDaPassagem): falha técnica não é assunto para o advogado.
const (
	motivoChaveRecusou = aviso.TituloChaveIARecusada
	motivoFalhou       = "O atendimento automático falhou"
	motivoCelular      = "A equipe falou com o cliente pelo celular nas últimas 24 horas"
)

// Motivos fixos do turno; o de passar_ao_humano vem do modelo e só o código dele vai ao log.
var (
	fimRespondeu       = motivo{"respondeu", ""}
	fimCanal           = motivo{"canal_desconectado", "canal desconectado"}
	fimForaDaIA        = motivo{"fora_da_ia", "A conversa não está com o atendimento automático"}
	fimBloqueado       = motivo{"contato_bloqueado", "Contato bloqueado"}
	fimCelular         = motivo{"equipe_no_celular", motivoCelular}
	fimCanalRecusou    = motivo{"canal_recusou", "O canal recusou a resposta automática; o cliente não recebeu nada"}
	fimJaRespondida    = motivo{"ja_respondida", "Mensagem já respondida"}
	fimRespondeuAntes  = motivo{"resposta_antes_da_falha", "A resposta saiu antes da falha"}
	fimClienteEscreveu = motivo{"cliente_escreveu_de_novo", "O cliente escreveu de novo antes da resposta"}
	fimAudio           = motivo{"audio_sem_texto", "O cliente mandou áudio; ainda não transcrevemos"}
	fimMudo            = motivo{"modelo_mudo", motivoFalhou}
	fimRecusou         = motivo{"modelo_recusou", "O atendimento automático não soube responder"}
	fimChaveRecusou    = motivo{"chave_recusada", motivoChaveRecusou}
	fimFalhou          = motivo{"falhou", motivoFalhou}
	fimLimite          = motivo{"limite_do_mes", motivoLimite}
)

// motivosDoVeto são os textos da passagem quando o mesmo veto barra 3 vezes (cenário 20).
var motivosDoVeto = map[string]string{
	VetoJanela:         "A janela de 24 h do WhatsApp fechou",
	VetoPromessa:       "O assunto pede promessa que só o advogado pode fazer",
	VetoTermoInterno:   "A resposta automática foi barrada três vezes",
	VetoRepeticao:      "O atendimento automático estava se repetindo",
	VetoNegaAutomatico: "O cliente perguntou se fala com uma pessoa",
	VetoRetorno:        "O atendimento automático prometeu retorno sem agendar",
}

func motivoDoVeto(codigo string) motivo {
	texto, ok := motivosDoVeto[codigo]
	if !ok {
		texto = motivoFalhou
	}
	return motivo{"veto_" + codigo, texto}
}

// motivoDaPessoa dá o código do motivo que o detector sem modelo devolveu (cenários 13 e 32).
func motivoDaPessoa(texto string) motivo {
	if texto == MotivoPediuPessoa {
		return motivo{"pediu_pessoa", texto}
	}
	return motivo{"assunto_advogado", texto}
}

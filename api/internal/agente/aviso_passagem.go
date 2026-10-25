package agente

// avisosPessoa e avisosGeral são as 3 variantes por motivo (cenário 17); nenhuma promete prazo.
var (
	avisosPessoa = []string{
		"Certo! Vou chamar alguém da nossa equipe para continuar com você por aqui.",
		"Combinado, já pedi para uma pessoa da equipe assumir a conversa. Ela responde por aqui mesmo.",
		"Tudo bem! Passei sua conversa para a nossa equipe, e alguém vai continuar o atendimento por aqui.",
	}
	avisosGeral = []string{
		"Esse assunto precisa de um advogado da equipe. Já passei sua conversa, e ele continua por aqui.",
		"Para cuidar disso direito, vou passar sua conversa para um advogado da equipe. Ele responde por aqui mesmo.",
		"Obrigado por explicar. Encaminhei sua conversa para a equipe do escritório, que vai continuar por aqui.",
	}
)

// AvisoDaPassagem escolhe o aviso ao cliente para o motivo, sem repetir o último enviado na conversa.
func AvisoDaPassagem(motivo string, ultimo string) string {
	avisos := avisosGeral
	if motivo == MotivoPediuPessoa {
		avisos = avisosPessoa
	}
	for i, aviso := range avisos {
		if aviso == ultimo {
			return avisos[(i+1)%len(avisos)]
		}
	}
	return avisos[0]
}

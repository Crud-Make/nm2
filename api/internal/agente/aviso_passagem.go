package agente

// avisosPessoa, avisosAssunto, avisosFalha e avisosLimite são as 3 variantes por motivo (cenário 17); nenhuma promete prazo.
var (
	avisosPessoa = []string{
		"Certo! Vou chamar alguém da nossa equipe para continuar com você por aqui.",
		"Combinado, já pedi para uma pessoa da equipe assumir a conversa. Ela responde por aqui mesmo.",
		"Tudo bem! Passei sua conversa para a nossa equipe, e alguém vai continuar o atendimento por aqui.",
	}
	avisosAssunto = []string{
		"Esse assunto precisa de um advogado da equipe. Já passei sua conversa, e ele continua por aqui.",
		"Para cuidar disso direito, vou passar sua conversa para um advogado da equipe. Ele responde por aqui mesmo.",
		"Obrigado por explicar. Encaminhei sua conversa para a equipe do escritório, que vai continuar por aqui.",
	}
	avisosFalha = []string{
		"Tive um problema aqui, então vou chamar alguém da equipe para continuar com você.",
		"Algo deu errado do meu lado. Já passei sua conversa para uma pessoa da equipe, que continua por aqui.",
		"Desculpe, tive uma falha técnica. Chamei alguém da equipe para seguir com o seu atendimento por aqui.",
	}
	// O limite do mês (spec 023) não é falha nem assunto do cliente: só a passagem, sem explicar o motivo.
	avisosLimite = []string{
		"Vou chamar alguém da nossa equipe para continuar com você por aqui.",
		"Já pedi para uma pessoa da equipe assumir a conversa. Ela responde por aqui mesmo.",
		"Passei sua conversa para a nossa equipe, e alguém vai continuar o atendimento por aqui.",
	}
)

// AvisoDaPassagem escolhe o aviso ao cliente para o motivo, sem repetir o último enviado na conversa.
// Motivo que não é pedido de pessoa nem falha técnica (inclusive o do modelo) é assunto para o advogado.
func AvisoDaPassagem(motivo string, ultimo string) string {
	avisos := avisosAssunto
	switch motivo {
	case MotivoPediuPessoa:
		avisos = avisosPessoa
	case motivoFalhou, motivoChaveRecusou:
		avisos = avisosFalha
	case motivoLimite:
		avisos = avisosLimite
	}
	for i, aviso := range avisos {
		if aviso == ultimo {
			return avisos[(i+1)%len(avisos)]
		}
	}
	return avisos[0]
}

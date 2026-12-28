package automacao

import "github.com/Crud-Make/nm2/api/internal/automacao/acao"

// Motivos do próprio motor; os das ações vêm do pacote acao.
const (
	motivoRegraPausada   = "regra_pausada"
	motivoConversaSumiu  = "conversa_sumiu"
	motivoConversaAndou  = "conversa_andou"
	motivoTarefaSumiu    = "tarefa_sumiu"
	motivoNoSumiu        = "no_sumiu"
	motivoErroInterno    = "erro_interno"
	statusAguardando     = "aguardando"
	resultadoEmAndamento = "em_andamento"
	resultadoAguardando  = "aguardando_horario"
	resultadoParcial     = "parcial"
)

var frasesDoMotor = map[string]string{
	motivoRegraPausada:  "A regra foi pausada antes de rodar.",
	motivoConversaSumiu: "A conversa não existe mais.",
	motivoConversaAndou: "A conversa teve mensagem nova antes do envio.",
	motivoTarefaSumiu:   "A tarefa foi apagada ou arquivada.",
	motivoNoSumiu:       "O espaço, a pasta ou a lista da regra não existe mais.",
	motivoErroInterno:   "Não deu para concluir depois de 5 tentativas.",
}

// frase é o que a Atividade mostra para a ação (item 16): o motivo em pt-BR, ou o que aconteceu quando não há motivo.
func frase(status, motivo string) string {
	if f, ok := frasesDoMotor[motivo]; ok {
		return f
	}
	if motivo != "" {
		return acao.Frase(motivo)
	}
	switch status {
	case acao.Sucesso:
		return "Feito."
	case statusAguardando:
		return "Esperando o horário de envio (8h às 20h)."
	case acao.Pulada:
		return "Pulada."
	}
	return "Falhou."
}

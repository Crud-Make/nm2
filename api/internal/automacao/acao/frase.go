package acao

import "github.com/Crud-Make/nm2/api/internal/conversa"

// Motivos estáveis de ação pulada ou que falhou; a Atividade mostra a frase de cada um.
const (
	MotivoSemConversa          = "sem_conversa"
	MotivoContatoBloqueado     = "contato_bloqueado"
	MotivoSemNumero            = "sem_numero"
	MotivoHumanoAtendendo      = "humano_atendendo"
	MotivoReuniaoProxima       = "reuniao_proxima"
	MotivoLimite24h            = "limite_24h"
	MotivoSemTemplate          = "sem_template"
	MotivoTemplateNaoAprovado  = "template_nao_aprovado"
	MotivoTemplateIncompativel = "template_incompativel"
	MotivoTextoLongo           = "texto_longo"
	MotivoMetaRecusou          = "meta_recusou"
	MotivoNumeroDesconectado   = "numero_desconectado"
	MotivoSemConfirmacao       = "sem_confirmacao_da_meta"
	MotivoJaComHumano          = "ja_com_humano"
	MotivoEtiquetasDemais      = "etiquetas_demais"
	MotivoDestinoApagado       = "destino_apagado"
	MotivoDestinoPausado       = "destino_pausado"
	MotivoTipoDesconhecido     = "tipo_desconhecido"
	MotivoSoDeConversa         = "acao_so_de_conversa"
	MotivoSoDeTarefa           = "acao_so_de_tarefa"
	MotivoSemTarefa            = "sem_tarefa"
	MotivoStatusForaDaLista    = "status_fora_da_lista"
	MotivoForaDaEquipe         = "fora_da_equipe"
	MotivoListaSumiu           = "lista_sumiu"
	MotivoTagForaDoEspaco      = "tag_fora_do_espaco"
	MotivoTarefaRecusou        = "tarefa_recusou"
	MotivoSemCandidato         = "sem_candidato"
	MotivoSemSprintAtual       = "sem_sprint_atual"
)

var frases = map[string]string{
	MotivoSemConversa:          "A conversa não existe mais",
	MotivoContatoBloqueado:     "O cliente pediu para não receber mensagens",
	MotivoSemNumero:            "O contato não tem número ou perfil para receber a mensagem",
	MotivoHumanoAtendendo:      "Um atendente está cuidando da conversa",
	MotivoReuniaoProxima:       "O cliente tem reunião marcada nas próximas 24 horas",
	MotivoLimite24h:            "O contato já recebeu uma mensagem de automação nas últimas 24 horas",
	MotivoSemTemplate:          "Fora da janela de 24 horas só sai template, e a regra não tem um que sirva",
	MotivoTemplateNaoAprovado:  "O template não está aprovado na Meta",
	MotivoTemplateIncompativel: "O template pede dados que a automação não preenche",
	MotivoTextoLongo:           "O texto passou do limite do canal",
	MotivoMetaRecusou:          "A Meta recusou a mensagem",
	MotivoNumeroDesconectado:   "O número perdeu a conexão com a Meta; avise o administrador",
	MotivoSemConfirmacao:       conversa.MotivoSemConfirmacao,
	MotivoJaComHumano:          "A conversa já estava com a equipe",
	MotivoEtiquetasDemais:      "A conversa passaria de 20 etiquetas",
	MotivoDestinoApagado:       "O sistema escolhido para avisar foi apagado",
	MotivoDestinoPausado:       "O sistema escolhido para avisar está pausado",
	MotivoTipoDesconhecido:     "Ação desconhecida",
	MotivoSoDeConversa:         "A ação é de conversa e a regra age sobre uma tarefa",
	MotivoSoDeTarefa:           "A ação é de tarefa e a regra age sobre uma conversa",
	MotivoSemTarefa:            "A tarefa não existe mais",
	MotivoStatusForaDaLista:    "O status escolhido não vale na lista da tarefa",
	MotivoForaDaEquipe:         "A pessoa escolhida não está mais na equipe",
	MotivoListaSumiu:           "A lista escolhida foi apagada",
	MotivoTagForaDoEspaco:      "A tag escolhida não é do espaço da tarefa",
	MotivoTarefaRecusou:        "A tarefa não aceitou a mudança pelas regras do ClickNM",
	MotivoSemCandidato:         "Nenhuma das pessoas da triagem está ativa na equipe",
	MotivoSemSprintAtual:       "A pasta de sprints não tem sprint atual",
}

// Frase traduz o motivo para a tela da Atividade; motivo sem frase volta como veio (o teste não deixa existir).
func Frase(motivo string) string {
	if f, ok := frases[motivo]; ok {
		return f
	}
	return motivo
}

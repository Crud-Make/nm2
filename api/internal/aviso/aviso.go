// Package aviso guarda a central de avisos do escritório: o que precisa de uma pessoa.
package aviso

import (
	"slices"

	"github.com/Crud-Make/nm2/api/internal/aviso/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/eventos"
)

// DBTX aceita o pool ou a transação de quem chama, para o aviso nascer junto com o fato.
type DBTX = db.DBTX

// Transacional é o pool ou a transação: o caso de uso que publica no barramento abre a dele (savepoint na pgx.Tx).
type Transacional interface {
	db.DBTX
	eventos.Iniciador
}

// Tipo é a causa do aviso; lista fechada no código.
type Tipo string

// Tipos que o NM 2.0 gera hoje.
const (
	ConversaAguardando Tipo = "conversa_aguardando"
	MensagemPresa      Tipo = "mensagem_presa"
	ConexaoCaiu        Tipo = "conexao_caiu"
	AgendaDesconectada Tipo = "agenda_desconectada"
	TemplateReprovado  Tipo = "template_reprovado"
	// AgenteFalhou: o atendimento automático parou na conversa (chave da IA recusada ou falha repetida, spec 018).
	AgenteFalhou Tipo = "agente_falhou"
	// AgenteLimite: o gasto do mês chegou a 80% ou ao teto (spec 023); separado do AgenteFalhou para um não resolver o outro.
	AgenteLimite      Tipo = "agente_limite"
	WebhookPausado    Tipo = "webhook_pausado"
	AutomacaoFalhando Tipo = "automacao_falhando"
	// MinutaFalhou: a geração da minuta parou (provedor de IA fora, sem chave ou recusou; spec 019).
	MinutaFalhou Tipo = "minuta_falhou"
	// MinutaPronta: a geração terminou e a minuta espera revisão (spec 019); RefID = id da minuta.
	MinutaPronta Tipo = "minuta_pronta"
	// RoteiroPronto: a geração Planejada parou no roteiro e espera o advogado aprovar (spec 056); RefID = id da minuta.
	RoteiroPronto Tipo = "roteiro_pronto"
	// OcrIndisponivel: o servidor está sem o poppler ou o tesseract e não lê PDF (spec 019).
	OcrIndisponivel Tipo = "ocr_indisponivel"
	// ConhecimentoSemChave: a base de conhecimento não indexa sem OPENAI_API_KEY válida (spec 022, cenário 9).
	ConhecimentoSemChave Tipo = "conhecimento_sem_chave"
	// Spec 026: todos com RefID = id do processo.
	PrazoVencendo         Tipo = "prazo_vencendo"
	ProcessoParado        Tipo = "processo_parado"
	MovimentacaoAConferir Tipo = "movimentacao_a_conferir"
	FalarComCliente       Tipo = "falar_com_cliente"
	LigarProcesso         Tipo = "ligar_processo"
	AvisoSemTemplate      Tipo = "aviso_sem_template"
	// ConsultaEquipe: o agente pediu ajuda à equipe sem passar a conversa (spec 021); RefID = id da conversa.
	ConsultaEquipe Tipo = "consulta_equipe"
	// PropostaDoAgente: o Orquestrador propôs uma ação que espera Aprovar ou Recusar (spec 044); RefID = id da proposta.
	PropostaDoAgente Tipo = "proposta_do_agente"
	// Spec 045, item 11: a cobrança diária da tarefa fatal (para o responsável) e da urgente parada há 24 h (para o
	// admin); RefID = id da tarefa.
	TarefaFatal  Tipo = "tarefa_fatal"
	TarefaParada Tipo = "tarefa_urgente_parada"
	// Spec 055-B, item 15: menção e atribuição num comentário de tarefa; RefID = id da tarefa, um aviso aberto por
	// tarefa e tipo, com os nomes de todos os comentários dela no título e o corpo neutro (a Central é do escritório).
	TarefaMencao              Tipo = "tarefa_mencao"
	TarefaComentarioAtribuido Tipo = "tarefa_comentario_atribuido"
	// ImportacaoFalhou: a importação do ClickUp parou (token recusado ou ClickUp fora, spec 055-K); RefID = id da importação.
	ImportacaoFalhou Tipo = "importacao_falhou"
	// SprintFechou: a sprint fechou com tarefas abertas e a pasta pede a escolha (spec 055-J); RefID = id da lista fechada.
	SprintFechou Tipo = "sprint_fechou"
	// PainelMencao: menção na discussão do painel do ClickNM (spec 055-I2); RefID = id do painel (visualização), um
	// aviso aberto por painel com os nomes mencionados nos comentários recentes dele, como o tarefa_mencao.
	PainelMencao Tipo = "painel_mencao"
	// AvisoCaco: o resumo do dia que o Caco manda a cada responsável; RefID = id do usuário, um aberto por pessoa.
	AvisoCaco Tipo = "aviso_caco"
	// ConhecimentoVencido: passou a data de algo ensinado ao Caco (spec 112); RefID = id em conhecimentos_propostos.
	ConhecimentoVencido Tipo = "conhecimento_vencido"
)

var tipos = []Tipo{ConversaAguardando, MensagemPresa, ConexaoCaiu, AgendaDesconectada, TemplateReprovado, AgenteFalhou,
	AgenteLimite, WebhookPausado, AutomacaoFalhando, MinutaFalhou, MinutaPronta, RoteiroPronto, OcrIndisponivel,
	ConhecimentoSemChave, PrazoVencendo, ProcessoParado, MovimentacaoAConferir, FalarComCliente, LigarProcesso,
	AvisoSemTemplate, ConsultaEquipe, PropostaDoAgente, TarefaFatal, TarefaParada, TarefaMencao,
	TarefaComentarioAtribuido, ImportacaoFalhou, SprintFechou, PainelMencao, AvisoCaco, ConhecimentoVencido}

func (t Tipo) valido() bool { return slices.Contains(tipos, t) }

// Gravidade ordena a lista: crítico antes de atenção antes de informação.
type Gravidade string

// Gravidades na ordem em que a lista mostra.
const (
	Critico    Gravidade = "critico"
	Atencao    Gravidade = "atencao"
	Informacao Gravidade = "informacao"
)

var gravidades = []Gravidade{Critico, Atencao, Informacao}

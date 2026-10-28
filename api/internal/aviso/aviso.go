// Package aviso guarda a central de avisos do escritório: o que precisa de uma pessoa.
package aviso

import (
	"slices"

	"github.com/Crud-Make/nm2/api/internal/aviso/internal/db"
)

// DBTX aceita o pool ou a transação de quem chama, para o aviso nascer junto com o fato.
type DBTX = db.DBTX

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
	// OcrIndisponivel: o servidor está sem o poppler ou o tesseract e não lê PDF (spec 019).
	OcrIndisponivel Tipo = "ocr_indisponivel"
	// ConhecimentoSemChave: a base de conhecimento não indexa sem OPENAI_API_KEY válida (spec 022, cenário 9).
	ConhecimentoSemChave Tipo = "conhecimento_sem_chave"
)

var tipos = []Tipo{ConversaAguardando, MensagemPresa, ConexaoCaiu, AgendaDesconectada, TemplateReprovado, AgenteFalhou,
	AgenteLimite, WebhookPausado, AutomacaoFalhando, MinutaFalhou, OcrIndisponivel,
	ConhecimentoSemChave}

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

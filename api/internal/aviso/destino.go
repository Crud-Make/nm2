package aviso

import (
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Destino é para onde o botão do aviso leva; o navegador nunca monta a rota.
type Destino struct {
	Rota         string `json:"rota,omitempty"`
	Rotulo       string `json:"rotulo"`
	SemPermissao bool   `json:"semPermissao"`
}

type alvo struct {
	rota, rotulo string
	minimo       sessao.Papel
}

var alvos = map[Tipo]alvo{
	ConversaAguardando: {"/caixa", "Abrir conversa", sessao.Atendente},
	MensagemPresa:      {"/caixa", "Abrir caixa", sessao.Atendente},
	ConexaoCaiu:        {"/conexoes", "Abrir Conexões", sessao.Admin},
	AgendaDesconectada: {"/agenda", "Abrir agenda", sessao.Admin},
	TemplateReprovado:  {"/templates", "Abrir Templates", sessao.Admin},
	AgenteFalhou:       {"/caixa", "Abrir conversa", sessao.Atendente},
	WebhookPausado:     {"/conexoes?aberto=avisar", "Abrir Conexões", sessao.Admin},
	MinutaFalhou:       {"/minutonm", "Abrir minuta", sessao.Atendente},
	AutomacaoFalhando:  {"/conexoes?aberto=automacoes", "Abrir Automações", sessao.Admin},
	AgenteLimite:       {"/agente", "Abrir Agente", sessao.Atendente},
}

// destino monta o botão pelo (tipo, ref) e corta a rota de quem não alcança a tela.
func destino(t Tipo, ref pgtype.UUID, papel sessao.Papel) Destino {
	a, ok := alvos[t]
	if !ok || !papel.Alcanca(a.minimo) {
		return Destino{Rotulo: "Sem permissão", SemPermissao: true}
	}
	rota := a.rota
	if (t == ConversaAguardando || t == AgenteFalhou) && ref.Valid {
		rota += "?conversa=" + ref.String()
	}
	if t == MinutaFalhou && ref.Valid {
		rota += "?contato=" + ref.String()
	}
	return Destino{Rota: rota, Rotulo: a.rotulo}
}

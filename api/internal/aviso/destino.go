package aviso

import (
	"slices"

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
	MinutaPronta:       {"/minutas", "Abrir minuta", sessao.Atendente},
	RoteiroPronto:      {"/minutas", "Aprovar roteiro", sessao.Atendente},
	AutomacaoFalhando:  {"/conexoes?aberto=automacoes", "Abrir Automações", sessao.Admin},
	AgenteLimite:       {"/agente", "Abrir Agente", sessao.Atendente},
	// Spec 026: a ficha do processo; o template de movimentação se cria em Templates.
	PrazoVencendo:         {"/processos", "Abrir processo", sessao.Atendente},
	ProcessoParado:        {"/processos", "Abrir processo", sessao.Atendente},
	MovimentacaoAConferir: {"/processos", "Abrir processo", sessao.Atendente},
	FalarComCliente:       {"/processos", "Abrir processo", sessao.Atendente},
	LigarProcesso:         {"/processos", "Abrir processo", sessao.Atendente},
	AvisoSemTemplate:      {"/templates", "Abrir Templates", sessao.Admin},
	ConsultaEquipe:        {"/caixa", "Abrir conversa", sessao.Atendente},
	PropostaDoAgente:      {"/caixa", "Ver proposta", sessao.Atendente},
	TarefaFatal:           {"/tarefas", "Abrir tarefa", sessao.Atendente},
	TarefaParada:          {"/tarefas", "Abrir tarefa", sessao.Admin},
	// Spec 055-B: o ClickNM abre a tarefa do comentário.
	TarefaMencao:              {"/clicknm/tarefas", "Abrir tarefa", sessao.Atendente},
	TarefaComentarioAtribuido: {"/clicknm/tarefas", "Abrir tarefa", sessao.Atendente},
	// Spec 055-K: a tela Importar do ClickUp, só do gestor.
	ImportacaoFalhou: {"/clicknm/importar", "Abrir importação", sessao.Gestor},
	// Spec 055-J: a lista da sprint fechada, onde o gestor escolhe mover ou manter as abertas.
	SprintFechou: {"/clicknm/listas", "Abrir sprint", sessao.Gestor},
	// Spec 055-I2: o painel da discussão, pelo id da visualização.
	PainelMencao: {"/clicknm/paineis", "Abrir painel", sessao.Atendente},
	// O resumo do Caco está na conversa da pessoa com ele, no chat.
	AvisoCaco: {"/chat", "Abrir Avisos do Caco", sessao.Atendente},
	// Spec 112: a direção renova ou troca o que venceu na fila da tela Conhecimento.
	ConhecimentoVencido: {"/conhecimento", "Abrir Conhecimento", sessao.Admin},
}

// naConversa são os tipos cuja referência é a conversa: o botão abre a conversa na caixa.
var naConversa = []Tipo{ConversaAguardando, AgenteFalhou, ConsultaEquipe}

// naTarefa são os tipos cuja referência é a tarefa: o botão abre a tarefa.
var naTarefa = []Tipo{TarefaFatal, TarefaParada}

// noClickNM são os avisos de comentário (menção e atribuição): a referência é a tarefa, aberta no painel do ClickNM.
var noClickNM = []Tipo{TarefaMencao, TarefaComentarioAtribuido}

// naFicha são os tipos cuja referência é o processo: o botão abre a ficha dele.
var naFicha = []Tipo{PrazoVencendo, ProcessoParado, MovimentacaoAConferir, FalarComCliente, LigarProcesso}

// suporteAvisado é o destino dos avisos que só a plataforma resolve, para quem não pode resolver: texto, sem botão
// (spec 027, cenário 7).
var suporteAvisado = Destino{Rotulo: "O suporte da plataforma já foi avisado"}

// TituloChaveIARecusada é o título do agente_falhou por chave da IA faltando ou recusada (spec 018, cenário 12).
const TituloChaveIARecusada = "A chave da IA foi recusada"

// destino monta o botão pelo (tipo, ref) e corta a rota de quem não alcança a tela. Aviso de chave leva o dono da
// plataforma à tela Chaves (spec 025, cenário 8).
func destino(t Tipo, ref pgtype.UUID, titulo string, quem sessao.Identidade) Destino {
	if d, ok := daPlataforma(t, titulo, quem); ok {
		return d
	}
	a, ok := alvos[t]
	if !ok || !quem.Papel.Alcanca(a.minimo) {
		return Destino{Rotulo: "Sem permissão", SemPermissao: true}
	}
	rota := a.rota
	if sep := daRef(t); sep != "" && ref.Valid {
		rota += sep + ref.String()
	}
	return Destino{Rota: rota, Rotulo: a.rotulo}
}

// daRef é o que liga a rota ao id da referência; vazio quando a tela não abre pela referência.
func daRef(t Tipo) string {
	switch {
	case slices.Contains(naConversa, t):
		return "?conversa="
	case slices.Contains(naFicha, t), slices.Contains(naTarefa, t):
		return "?aberto="
	case slices.Contains(noClickNM, t):
		return "/"
	case t == PropostaDoAgente:
		return "?proposta="
	case t == MinutaFalhou:
		return "?contato="
	case t == MinutaPronta, t == RoteiroPronto, t == SprintFechou, t == PainelMencao:
		return "/"
	}
	return ""
}

// daPlataforma resolve os avisos que só a plataforma resolve: chave leva o dono a Chaves, o resto mostra o suporte.
func daPlataforma(t Tipo, titulo string, quem sessao.Identidade) (Destino, bool) {
	if quem.DonoPlataforma && (t == ConhecimentoSemChave || (t == AgenteFalhou && titulo == TituloChaveIARecusada)) {
		return Destino{Rota: "/chaves", Rotulo: "Abrir Chaves"}, true
	}
	if t == OcrIndisponivel || t == ConhecimentoSemChave {
		return suporteAvisado, true
	}
	return Destino{}, false
}

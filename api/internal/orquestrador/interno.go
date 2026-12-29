package orquestrador

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/agente/ensino"
	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/conhecimento"
	"github.com/Crud-Make/nm2/api/internal/orquestrador/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/plataforma/temporeal"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
)

// Eventos do agente interno da equipe (spec 057): só ids, domínio e resultado.
var (
	EventoPerguntaInterna   = eventos.Declarar("agente_interno.pergunta.v1")
	EventoPropostaAceita    = eventos.Declarar("agente_interno.proposta_aceita.v1")
	EventoPropostaRejeitada = eventos.Declarar("agente_interno.proposta_rejeitada.v1")
)

// NomeAssinanteInterno é a chave de idempotência da entrega de chat.pergunta_ao_agente.v1.
const NomeAssinanteInterno = "orquestrador.agente_interno"

// Domínios que o classificador escolhe (spec 057, Fluxo item 2).
const (
	dominioFinanceiro = "financeiro"
	dominioAnalise    = "analise"
	dominioTarefas    = "tarefas"
	dominioAgenda     = "agenda"
	dominioProcessos  = "processos"
	dominioComercial  = "comercial"
	dominioAtend      = "atendimento"
	dominioEnsino     = "ensino"
	dominioAcervo     = "acervo"
	dominioEmail      = "email"
	dominioControl    = "controladoria"
	dominioLeis       = "leis"
	dominioJurisp     = "jurisprudencia"
	dominioRegistros  = "registros"   // consulta estruturada (spec 094)
	dominioCoord      = "coordenador" // mais de uma área ou problema jurídico concreto (spec 109); só com a chave ligada
	dominioNenhum     = "nenhum"
)

// tipoTarefa é o tipo da proposta de tarefa da 057; os outros são ações "<dominio>.<acao>" da spec 063.
const tipoTarefa = "tarefa.criar"

// Resultados do pedido (CHECK da 0150).
const (
	resultadoRespondeu    = "respondeu"
	resultadoPropos       = "propos"
	resultadoCriou        = "criou"
	resultadoForaDoEscopo = "fora_do_escopo"
	resultadoFalhou       = "falhou"
)

// Status da proposta do agente interno (enum do contrato e CHECK da 0150).
const (
	internaAberta   = "aberta"
	internaAceita   = "aceita"
	internaRecusada = "recusada"
)

// prazoDoAgente é o teto da pergunta inteira (classificar e responder), spec 057 Fluxo item 5; abaixo do minuto
// teto do job no River (110 s, eventos.Entregador), para sobrar tempo de gravar a resposta.
const prazoDoAgente = 100 * time.Second

// validadeProposta é quanto a proposta aberta vale; depois a limpeza diária a marca expirada (spec 057, Dados).
const validadeProposta = 7 * 24 * time.Hour

// prazoFechar é o teto da transação que grava a resposta; ela roda mesmo com o job cancelado (SIGTERM, prazo).
const prazoFechar = 10 * time.Second

// Textos fixos do agente; nenhum chama modelo.
const (
	textoForaDoEscopo = "Não sei ajudar com isso. Posso consultar recebimentos, mostrar os painéis empresarial e " +
		"jurídico, listar as listas e tarefas do ClickNM e criar tarefas, ver uma ligação, cuidar da agenda de " +
		"reuniões, consultar processos e prazos, ver e mover leads no funil e cuidar das conversas com clientes."
	textoAcao   = "Montei o que você pediu. Confirme no cartão abaixo."
	textoFalhou = "Não consegui responder agora. Tente de novo em instantes."
	textoCriou  = "Criei a tarefa. Ela está no cartão abaixo."
	textoPropos = "Montei a tarefa. Complete no cartão abaixo o que falta para criar."
	// textoPerguntaCortada vai antes da resposta quando a pergunta passou de maxRunasPergunta.
	textoPerguntaCortada = "Atenção: sua mensagem passou de 40.000 caracteres e eu li só o começo. Mande o resto em " +
		"outra mensagem."
	textoSemLimite = "O limite de uso de IA do escritório neste mês acabou. Fale com quem administra o NM."
	// Os dois da chave dizem a causa e a quem pedir: tentar de novo não resolve (spec 025, cenário 13).
	textoSemCredito = "Não consegui responder: a conta do provedor de IA está sem crédito. Fale com quem administra o " +
		"NM para pôr crédito nela ou trocar a chave em Conexões, Chaves de IA."
	textoSemChave = "Não consegui responder: a chave do provedor de IA falta ou foi recusada. Fale com quem administra " +
		"o NM para ajustar a chave em Conexões, Chaves de IA."
)

// AgenteDeDominio é o agente que responde a pergunta da equipe só com as ferramentas do domínio dele (decisão 017).
type AgenteDeDominio interface {
	ResponderEquipe(ctx context.Context, p equipe.Pedido) (equipe.Resposta, error)
}

// Agentes são os agentes de domínio que o Orquestrador chama.
type Agentes struct {
	Financeiro, Analise, Tarefas                      AgenteDeDominio
	Agenda, Processos, Comercial, Atendimento, Ensino AgenteDeDominio
	Acervo, Email, Controladoria                      AgenteDeDominio
	Leis                                              AgenteDeDominio // nil com o leis-mcp desligado (spec 080)
	Jurisprudencia                                    AgenteDeDominio // nil com o mcp-brasil desligado (spec 082)
	Registros                                         AgenteDeDominio // nil sem o módulo historico (spec 094)
}

// Teto é o gasto de IA do mês do escritório (spec 023), que mora no módulo agente.
type Teto struct {
	Estourado func(ctx context.Context, tenant pgtype.UUID) bool
	Somar     func(ctx context.Context, tenant pgtype.UUID, centavos float64)
	// SomarDe é o Somar com outra função no detalhe por dia (ex.: memoria_caco); nil cai no Somar.
	SomarDe func(ctx context.Context, tenant pgtype.UUID, funcao string, centavos float64)
}

func (t Teto) somarDe(ctx context.Context, tenant pgtype.UUID, funcao string, centavos float64) {
	if t.SomarDe != nil {
		t.SomarDe(ctx, tenant, funcao, centavos)
		return
	}
	t.Somar(ctx, tenant, centavos)
}

// Pessoas são as portas do módulo usuario: a identidade de quem perguntou (com o papel) e os nomes da tarefa.
type Pessoas struct {
	Identidade func(ctx context.Context, tenant, usuario pgtype.UUID) (sessao.Identidade, error)
	Donos      tarefa.Donos
}

// Interno é o Orquestrador do agente da equipe (spec 057): recebe a pergunta, escolhe o domínio e guarda a proposta.
type Interno struct {
	pool    *pgxpool.Pool
	modelo  ia.Modelo
	teto    Teto
	agentes Agentes
	pessoas Pessoas
	avisar  func(temporeal.Aviso)

	// consultaLigada é a chave da consulta estruturada (spec 094, cenário 33), lida a cada pedido; nil = desligada.
	consultaLigada func(ctx context.Context, tenant pgtype.UUID) (bool, error)

	// buscarBase acha o material institucional para a pergunta, com a visão de quem pergunta (spec 103); nil = sem base.
	buscarBase BuscarBase

	// nomesDoTema acha os nomes do escritório que o tema da pesquisa na internet pode citar (spec 107); nil = não pesquisa.
	nomesDoTema NomesComPalavra

	coordena bool // o classificador conhece o coordenador das áreas (spec 109)

	anotarCorrecao func(ctx context.Context, quem sessao.Identidade, pergunta, resposta string) error
	// a correção de quem não é da direção espera a decisão dela (spec 112)
	sugerirConhecimento func(ctx context.Context, quem sessao.Identidade, g conhecimento.Sugestao) (bool, error)
	ensinar             ensino.Base // o cartão de ensinar ao Caco na conversa livre; nil = não oferece
}

// AvisoParcial é o texto do Caco ainda sendo escrito, entregue só na memória do hub (sem gravar nem NOTIFY).
const AvisoParcial = "chat.mensagem_parcial"

// ComTempoReal liga o stream da resposta ao hub; sem ele, a resposta só aparece inteira no fim.
func (n *Interno) ComTempoReal(publicar func(temporeal.Aviso)) *Interno {
	n.avisar = publicar
	return n
}

// comParcial faz a chamada final do modelo sair em stream para a tela da conversa do pedido, passando por limpar.
func (n *Interno) comParcial(ctx context.Context, p db.PedidosAgenteInterno, limpar func(string) string) context.Context {
	if n.avisar == nil {
		return ctx
	}
	return ia.ComParcial(ctx, func(texto string) { n.mostrarParcial(p, limpar(texto)) })
}

// mostrarParcial põe o texto na tela da conversa enquanto a resposta não chega; nada é gravado.
func (n *Interno) mostrarParcial(p db.PedidosAgenteInterno, texto string) {
	if n.avisar != nil {
		n.avisar(temporeal.Aviso{TenantID: p.TenantID, ConversaID: p.ConversaID, Tipo: AvisoParcial, UsuarioID: p.UsuarioID,
			MensagemID: p.ID, Texto: texto})
	}
}

// NovoInterno recebe do main o pool, o modelo da plataforma, o teto, os agentes de domínio e as portas do usuario.
func NovoInterno(pool *pgxpool.Pool, modelo ia.Modelo, teto Teto, agentes Agentes, pessoas Pessoas) *Interno {
	return &Interno{pool: pool, modelo: modelo, teto: teto, agentes: agentes, pessoas: pessoas}
}

func (n *Interno) agente(dominio string) AgenteDeDominio {
	switch dominio {
	case dominioFinanceiro:
		return n.agentes.Financeiro
	case dominioAnalise:
		return n.agentes.Analise
	case dominioTarefas:
		return n.agentes.Tarefas
	case dominioAgenda:
		return n.agentes.Agenda
	case dominioProcessos:
		return n.agentes.Processos
	case dominioComercial:
		return n.agentes.Comercial
	case dominioAtend:
		return n.agentes.Atendimento
	case dominioEnsino:
		return n.agentes.Ensino
	case dominioAcervo:
		return n.agentes.Acervo
	case dominioEmail:
		return n.agentes.Email
	case dominioControl:
		return n.agentes.Controladoria
	case dominioLeis:
		return n.agentes.Leis
	case dominioJurisp:
		return n.agentes.Jurisprudencia
	case dominioRegistros:
		return n.agentes.Registros
	}
	return nil
}

// rascunho é o rascunho gravado em jsonb; o responsável vai só pelo id (o nome sai na leitura).
type rascunho struct {
	Descricao     string     `json:"descricao"`
	ResponsavelID string     `json:"responsavelId,omitempty"`
	Prazo         *time.Time `json:"prazo,omitempty"`
	PrazoComHora  bool       `json:"prazoComHora,omitempty"`
	Prioridade    string     `json:"prioridade,omitempty"`
	ListaID       string     `json:"listaId,omitempty"`
}

func rascunhoDe(r equipe.Rascunho) rascunho {
	out := rascunho{Descricao: r.Descricao, Prazo: r.Prazo, PrazoComHora: r.PrazoComHora, Prioridade: r.Prioridade}
	if r.ResponsavelID.Valid {
		out.ResponsavelID = r.ResponsavelID.String()
	}
	if r.ListaID.Valid {
		out.ListaID = r.ListaID.String()
	}
	return out
}

// PropostaInterna é o schema PropostaAgenteInterno do contrato.
type PropostaInterna struct {
	ID         string             `json:"id"`
	Tipo       string             `json:"tipo"`
	Resumo     string             `json:"resumo"`
	Status     string             `json:"status"`
	Rascunho   RascunhoDaProposta `json:"rascunho"`
	Faltando   []string           `json:"faltando"`
	TarefaID   string             `json:"tarefaId,omitempty"`
	CriadaEm   time.Time          `json:"criadaEm"`
	DecididaEm *time.Time         `json:"decididaEm,omitempty"`
}

// RascunhoDaProposta é o rascunho como o cartão mostra.
type RascunhoDaProposta struct {
	Descricao    string       `json:"descricao,omitempty"`
	Responsavel  *Responsavel `json:"responsavel,omitempty"`
	Prazo        *time.Time   `json:"prazo,omitempty"`
	PrazoComHora bool         `json:"prazoComHora,omitempty"`
	Prioridade   string       `json:"prioridade,omitempty"`
	ListaID      string       `json:"listaId,omitempty"`
}

// paraJSONInterna monta a proposta do contrato com o nome do responsável.
func (n *Interno) paraJSONInterna(ctx context.Context, p db.PropostasAgenteInterno) (PropostaInterna, error) {
	out := PropostaInterna{ID: p.ID.String(), Tipo: p.Tipo, Resumo: p.Resumo, Status: p.Status, Faltando: p.Faltando,
		CriadaEm: p.CriadaEm.Time}
	if out.Faltando == nil {
		out.Faltando = []string{}
	}
	if p.DecididaEm.Valid {
		out.DecididaEm = &p.DecididaEm.Time
	}
	if p.Tipo != tipoTarefa { // os Dados da ação não vão para a tela: o cartão mostra o resumo
		return out, nil
	}
	var r rascunho
	if err := json.Unmarshal(p.Rascunho, &r); err != nil {
		return PropostaInterna{}, fmt.Errorf("ler rascunho: %w", err)
	}
	out.Rascunho = RascunhoDaProposta{Descricao: r.Descricao, Prazo: r.Prazo, PrazoComHora: r.PrazoComHora,
		Prioridade: r.Prioridade, ListaID: r.ListaID}
	if p.TarefaID.Valid {
		out.TarefaID = p.TarefaID.String()
	}
	var resp pgtype.UUID
	if r.ResponsavelID != "" && resp.Scan(r.ResponsavelID) == nil {
		nomes, err := n.pessoas.Donos.Nomes(ctx, p.TenantID, []pgtype.UUID{resp})
		if err != nil {
			return PropostaInterna{}, fmt.Errorf("nome do responsável: %w", err)
		}
		out.Rascunho.Responsavel = &Responsavel{ID: r.ResponsavelID, Nome: nomes[resp]}
	}
	return out, nil
}

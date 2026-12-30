// Package reunioes é o agente da Agenda da equipe (spec 063, partes B e C): lê as reuniões marcadas e os horários
// livres e propõe marcar ou desmarcar reunião; só grava em ExecutarAcao, depois do aceite no cartão.
package reunioes

import (
	"context"
	"time"

	"github.com/Crud-Make/nm2/api/internal/agenda"
	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

const prompt = `Você é o agente da Agenda da equipe. Responde sobre as reuniões marcadas do escritório (hoje, amanhã,
na semana) e os horários livres, e propõe marcar ou desmarcar reunião com um cliente quando a pessoa pede.
Para marcar ou desmarcar, chame a ferramenta de proposta uma vez, com o nome do cliente como foi dito; quem confirma é a
pessoa, no cartão. Se a ferramenta disser que há mais de um cliente ou reunião, pergunte qual; nunca escolha.
` + equipe.Regras

// regraDaAgendaInteira vai junto só com a leitura da operação (spec 117, item 3): a reunião da conversa é uma parte da agenda.
const regraDaAgendaInteira = `
O que a pessoa, um colega ou a equipe tem marcado, na agenda ou de compromisso num dia ou período vem de ver_operacao, assunto prazos,
com de e ate e em pessoa eu, o nome ou todos: ela já traz as reuniões. Diga também o que ela avisa que quem perguntou não pode ver, e a
quem pedir. listar_reunioes_do_periodo é só para a reunião com um cliente.
`

// semAcesso volta ao modelo quando quem pediu não tem o papel das rotas da agenda.
const semAcesso = "Isso não dá para fazer por aqui com o acesso de quem pediu; sugira pedir a alguém da equipe."

var fusoSP = func() *time.Location {
	l, err := time.LoadLocation("America/Sao_Paulo")
	if err != nil {
		panic(err)
	}
	return l
}()

// Agente lê e marca pela agenda do escritório e conversa pelo modelo.
type Agente struct {
	agenda *agenda.Modulo
	modelo ia.Modelo
}

// New recebe o módulo da agenda e o modelo da plataforma.
func New(ag *agenda.Modulo, m ia.Modelo) *Agente { return &Agente{agenda: ag, modelo: m} }

// ResponderEquipe responde com a agenda do tenant de quem perguntou; o que grava volta só como resp.Acao.
func (a *Agente) ResponderEquipe(ctx context.Context, p equipe.Pedido) (equipe.Resposta, error) {
	v := &vez{a: a, p: p}
	instrucoes := prompt
	if len(p.Leituras) > 0 {
		instrucoes += regraDaAgendaInteira
	}
	ped, chamar := p.ComLeituras(equipe.Pedir(instrucoes, Ferramentas, p), v.chamar)
	r, err := equipe.Rodar(ctx, a.modelo, ped, chamar)
	r.Acao = v.acao
	return r, err
}

// vez guarda a ação proposta numa resposta: uma só.
type vez struct {
	a    *Agente
	p    equipe.Pedido
	acao *equipe.Acao
}

func (v *vez) chamar(ctx context.Context, ch ia.Chamada) ia.Resultado {
	f, ok := map[string]func(context.Context, ia.Chamada) ia.Resultado{
		ListarReunioesDoPeriodo.Nome: v.listar,
		LerHorariosLivres.Nome:       v.livres,
		ProporMarcarReuniao.Nome:     v.proporMarcar,
		ProporDesmarcarReuniao.Nome:  v.proporDesmarcar,
	}[ch.Nome]
	if !ok {
		return equipe.Recusar(ctx, equipe.Desconhecida, v.p.Quem.TenantID, "Ferramenta desconhecida.")
	}
	if !pode(v.p.Quem) {
		return equipe.Recusar(ctx, ch.Nome, v.p.Quem.TenantID, semAcesso)
	}
	return f(ctx, ch)
}

// pode confere o x-papel das rotas da agenda (atendente), na proposta e de novo ao executar.
func pode(q sessao.Identidade) bool { return q.Papel.Alcanca(sessao.Atendente) }

// quando escreve o instante no horário de Brasília, como o cartão e a resposta mostram.
func quando(t time.Time) string { return t.In(fusoSP).Format("02/01/2006 às 15:04") }

// link é a tela da conversa do cliente na caixa (web/src/app/router.tsx, rota /caixa).
func link(r agenda.ReuniaoMarcada) string {
	return "/caixa?aba=todas&conversa=" + r.ConversaID.String()
}

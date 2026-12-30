package orquestrador

import (
	"cmp"
	"context"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/coordenador"
	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/orquestrador/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

// textoSoOTema volta ao coordenador quando a pergunta à lei ou aos julgados levaria dado do caso para fora.
const textoSoOTema = "Não consultei: esta área só recebe o tema jurídico, em até 200 caracteres, sem nome, documento, número de " +
	"processo nem dado do caso. Se ainda precisar, pergunte de novo só com o tema."

// areaConsultavel é o que o coordenador sabe de cada área e o que ela pode deixar num cartão (spec 111). Ensino fica de fora: só propõe ajuste, não tem o que ler.
type areaConsultavel struct{ dominio, rotulo, sobre, propoe string }

var areasConsultaveis = []areaConsultavel{
	{dominioProcessos, "processos", "processos do escritório, quem responde por cada um, andamentos e prazos em aberto; calcula a data final de um prazo processual a partir dos dias, da data e da forma da comunicação; vê cálculos judiciais já feitos", "documento jurídico, cálculo judicial, relatório de cliente, processo ou operação, concluir prazo"},
	{dominioLeis, "legislação", "texto oficial de lei, artigo, código e Constituição, com a vigência", ""},
	{dominioJurisp, "jurisprudência", "súmulas, temas e julgados do STF, STJ e TST", ""},
	{dominioAcervo, "a base do escritório", "documentos, modelos, procedimentos e histórico de casos do escritório, Google Drive e ClickUp antigo", ""},
	{dominioTarefas, "tarefas", "listas e tarefas do ClickNM e ligações", "criar tarefa, criar prazo, trocar responsável, distribuir tarefas, marcar retornos de acompanhamento"},
	{dominioControl, "a controladoria", "pasta do cliente na controladoria (o que está pendente nas pastas é painéis)", "criar pasta, guardar documento, registrar pendência, atualizar cadastro ou processo"},
	{dominioFinanceiro, "financeiro", "o que cada cliente deve de honorário (parcela, atraso, quanto falta), recebimentos do INSS, RPV e precatório, gasto com a IA e notas fiscais do mês", ""},
	{dominioAgenda, "agenda", "reuniões e horários", "marcar ou desmarcar reunião"},
	{dominioAnalise, "painéis", "como está a operação agora: quem espera atendimento, tarefas atrasadas, urgentes ou paradas, prazos e tarefas que vencem num período, processos que pedem atenção, quem responde por um cliente, processo ou tarefa, quais e quantos clientes, processos ou tarefas, e com quem estão, o que é para hoje, riscos, pendências abertas nas pastas da controladoria, documentos que faltam (nas pastas e nos checklists das tarefas), próximas audiências; painéis e indicadores", ""},
	{dominioComercial, "comercial", "funil e leads", "mover lead de etapa"},
	{dominioAtend, "atendimento", "conversas com clientes, contatos e etiquetas", "etiqueta ou nota no atendimento"},
	{dominioEmail, "e-mail", "caixa de entrada do Gmail", ""},
	{dominioRegistros, "registros do ClickUp", "contagem e lista das tarefas do ClickUp antigo", ""},
}

// ComCoordenador liga o coordenador das áreas (spec 109); sem ele, cada pergunta segue para uma área só.
func (n *Interno) ComCoordenador() *Interno { n.coordena = true; return n }

// consultavel diz se a área pode ser consultada neste pedido; registros depende da chave do escritório.
func (a Agentes) consultavel(dominio string, registros bool) bool {
	return a.de(dominio) != nil && (dominio != dominioRegistros || registros) &&
		slices.ContainsFunc(areasConsultaveis, func(a areaConsultavel) bool { return a.dominio == dominio })
}

// principalDe valida a área principal que o classificador mandou junto; sem uma que sirva, a de leis, se está ligada.
func (a Agentes) principalDe(dominio string, registros bool) string {
	for _, d := range []string{dominio, dominioLeis} {
		if a.consultavel(d, registros) {
			return d
		}
	}
	return ""
}

// coordenar responde pelo coordenador; se ele falha antes de responder, responde a área principal, como se o
// classificador a tivesse escolhido.
func (n *Interno) coordenar(p db.PedidosAgenteInterno, principal string, registros, acao bool) func(context.Context, equipe.Pedido) (equipe.Resposta, error) {
	return func(ctx context.Context, pe equipe.Pedido) (equipe.Resposta, error) {
		var areas []coordenador.Area
		for _, a := range areasConsultaveis {
			if !n.agentes.consultavel(a.dominio, registros) {
				continue
			}
			responder := n.agentes.de(a.dominio).ResponderEquipe
			if a.dominio == dominioLeis || a.dominio == dominioJurisp {
				responder = n.nomesDoTema.soComOTema(p.TenantID, pe.Mensagens, responder)
			}
			if !acao { // só a pessoa, na última mensagem, liga a preparar_acao
				a.propoe = ""
			}
			areas = append(areas, coordenador.Area{Nome: a.dominio, Rotulo: a.rotulo, Sobre: a.sobre, Propoe: a.propoe, Responder: responder})
		}
		resp, err := coordenador.New(n.modelo, areas, func(t string) { n.mostrarParcial(p, t) }).ResponderEquipe(ctx, pe)
		if err == nil && strings.TrimSpace(resp.Texto) != "" || ctx.Err() != nil || !n.agentes.consultavel(principal, registros) {
			return resp, err
		}
		logFalha(ctx, p, "coordenar", err)
		if pt := equipe.DoPortao(ctx); pt != nil {
			pt.Dominio = principal // o cartão que nascer é da área que respondeu
		}
		r, err := n.agentes.de(principal).ResponderEquipe(ctx, pe)
		r.Uso.CustoCentavos += resp.Uso.CustoCentavos
		r.Ferramentas = append(resp.Ferramentas, r.Ferramentas...)
		return r, err
	}
}

// soComOTema limpa a pergunta que sai para o servidor de leis ou para os tribunais, como o tema da internet (spec 107,
// item 2): o coordenador leu dado do escritório e pode tê-lo escrito nela.
func (n NomesComPalavra) soComOTema(tenant pgtype.UUID, conversa []ia.Mensagem, responder func(context.Context, equipe.Pedido) (equipe.Resposta, error)) func(context.Context, equipe.Pedido) (equipe.Resposta, error) {
	if n == nil {
		return responder
	}
	return func(ctx context.Context, pe equipe.Pedido) (equipe.Resposta, error) {
		tema, ok, err := n.TemaLimpo(ctx, tenant, pe.Mensagens[0].Texto, textoDe(conversa))
		if err != nil {
			return equipe.Resposta{}, err
		}
		if !ok {
			return equipe.Resposta{Texto: textoSoOTema}, nil
		}
		pe.Mensagens, pe.Conta = []ia.Mensagem{{Papel: ia.PapelUsuario, Texto: tema}}, "" // nem o nome de quem pergunta sai
		return responder(ctx, pe)
	}
}

func textoDe(conversa []ia.Mensagem) string {
	return strings.Join(textosDe(conversa), "\n")
}

// dominioGravado é o que fica no pedido: a pergunta coordenada grava a área principal, e a ferramenta consultar_area diz
// que passou pelo coordenador (a coluna só aceita as áreas).
func dominioGravado(dominio, principal string) string {
	if dominio == dominioCoord {
		return cmp.Or(principal, dominioNenhum)
	}
	return dominio
}

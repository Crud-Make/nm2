// Package analise é o agente de Análise da equipe (spec 057): lê os painéis Empresarial e Jurídico (049) com a visão de
// quem pergunta, só leitura.
package analise

import (
	"context"
	"encoding/json"
	"slices"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/painel"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

const prompt = `Você é o agente de Análise da equipe. Responde sobre os números do escritório: quanto entrou, a receber e
vendas (ver_painel_empresarial, mensal ou semanal) e tarefas, audiências e produção (ver_painel_juridico). A semana (audiências, o que fazer hoje, pastas e financeiro) vem
de ver_painel_semana.
O resumo do dia de quem pergunta (audiências, tarefas, conversas aguardando) vem de ler_resumo_do_dia.
No painel jurídico, na semana e no resumo, prazo dentro do painel é de tarefa; o de processo vem ao lado, em prazosDeProcesso, do
escritório inteiro e até o dia em lidoAte; o próximo depois dele vem em proximoDepoisDeLidoAte. O que vence hoje ou nesta semana são os dois: diga cada um pelo nome. A regra que vem
com o painel diz o que cada número e cada lista conta: não dê lista cortada como total nem número de todo o histórico como do mês.
"O que eu preciso ver hoje?" do gestor vem de ler_bom_dia (situações com os números e prioridades sugeridas); você não executa nem aprova prioridade.
Como está a operação agora vem de ver_operacao: quem espera atendimento, tarefas atrasadas, as de prioridade urgente ou alta, as
paradas, processos que pedem atenção, quem responde por um cliente, processo ou tarefa, o que é para hoje, os riscos do escritório,
as pendências abertas nas pastas da Controladoria, os documentos que faltam nelas e nos checklists das tarefas abertas, e as próximas
audiências. Pendência de pasta é o assunto pendencias, não tarefa. Demanda ou tarefa prioritária é o assunto prioritarias, não o Bom dia; tarefa parada é paradas, e
processo parado, processos. As listas de pendências e de documentos já vêm da mais antiga para a mais nova. Se a pergunta é de um
cliente, de um processo ou de uma tarefa, mande só o nome ou o número em termo, em qualquer assunto; nada com o termo não quer dizer
que o escritório está sem pendência. Se perguntam se algo já foi feito ou enviado, olhe em responsavel a parte tarefas concluídas:
ela prova que a tarefa foi concluída, quando e por quem, e mais nada. Número, motivo e risco só saem de ver_operacao:
diga o total que veio (nunca conte a lista) e, numa frase só, de quem é a visão e a hora da leitura; leve o link de cada
item. Só conte o que aconteceu: item fora da lista entra na resposta quando ficou algum, nunca para dizer que não ficou. Parte
em naoResponderam é dita como não lida, nunca como zero. Janela é até que dia ela leu prazo e audiência, e qual é o próximo prazo
de processo depois dele: diga esse dia e não conclua mais nada sobre depois dele.
O que vence num período (esta semana, este mês, entre dois dias), do escritório ou de alguém, é o assunto prazos, com de e ate:
traz prazo de processo, tarefa e audiência, cada um na parte dele. Se a pessoa pede o resto de uma lista, repita o pedido com a
parte e com aPartirDe igual ao continuaEm que veio.
Quantos e quais clientes, processos ativos e tarefas abertas há, com quem estão e quais estão sem responsável é o assunto carteira;
com o nome de alguém, só o que está com a pessoa, e "minha carteira" é pessoa eu. Se a pergunta é só quantos, responda com o total
da parte e não liste.
Cite os números como a ferramenta trouxe, sem projeção.
` + equipe.Regras

// Ferramentas do GET /v1/painel/empresarial, /v1/painel/juridico e /v1/painel/semana (decisão 007: nome e descrição do contrato).
var (
	VerPainelEmpresarial = ia.Ferramenta{
		Nivel:     1,
		Nome:      "ver_painel_empresarial",
		Descricao: "Lê os números do painel empresarial (quanto entrou, a receber, vendas) no período, com a visão de quem pergunta; só leitura (spec 057, origem 049)",
		Esquema: json.RawMessage(`{"type":"object","additionalProperties":false,"properties":{
			"periodo":{"type":"string","enum":["mensal","semanal"]}}}`),
	}
	VerPainelJuridico = ia.Ferramenta{
		Nivel:     1,
		Nome:      "ver_painel_juridico",
		Descricao: "Lê o painel jurídico (tarefas com prazo fatal, audiências, produção) com a visão de quem pergunta e, ao lado, os prazos de processo até daqui a 7 dias; só leitura (spec 057, origem 049)",
		Esquema:   json.RawMessage(`{"type":"object","additionalProperties":false,"properties":{}}`),
	}
	VerPainelSemana = ia.Ferramenta{
		Nivel:     1,
		Nome:      "ver_painel_semana",
		Descricao: "Lê os quatro quadros da semana (audiências, o que fazer hoje, pastas, financeiro) com a visão de quem pergunta e, ao lado, os prazos de processo até daqui a 7 dias; só leitura (spec 088)",
		Esquema:   json.RawMessage(`{"type":"object","additionalProperties":false,"properties":{}}`),
	}
	LerResumoDoDia = ia.Ferramenta{
		Nivel:     1,
		Nome:      "ler_resumo_do_dia",
		Descricao: "Lê o resumo inteligente do dia de quem pergunta (audiências, tarefas, movimentações, conversas aguardando) e, ao lado, os prazos de processo até daqui a 7 dias; só leitura",
		Esquema:   json.RawMessage(`{"type":"object","additionalProperties":false,"properties":{}}`),
	}
	LerBomDia = ia.Ferramenta{
		Nivel:     1,
		Nome:      "ler_bom_dia",
		Descricao: "Lê o Bom dia do Caco (situações que pedem atenção hoje, com os números, e as prioridades sugeridas); só leitura, nível 1",
		Esquema:   json.RawMessage(`{"type":"object","additionalProperties":false,"properties":{}}`),
	}
)

// Ferramentas são só as da Análise.
var Ferramentas = []ia.Ferramenta{VerPainelEmpresarial, VerPainelJuridico, VerPainelSemana, LerResumoDoDia, LerBomDia}

// Agente lê os painéis pelo pool, com os nomes da equipe, e conversa pelo modelo.
type Agente struct {
	pool   *pgxpool.Pool
	nomes  painel.Nomes
	resumo *painel.Resumidor
	bomDia *painel.Caco
	op     *painel.Operador
	modelo ia.Modelo
}

// New recebe o pool, os nomes dos usuários (usuario.Modulo.Nomes), o resumo e o Bom dia (os mesmos das rotas) e o modelo.
func New(pool *pgxpool.Pool, nomes painel.Nomes, r *painel.Resumidor, b *painel.Caco, m ia.Modelo) *Agente {
	return &Agente{pool: pool, nomes: nomes, resumo: r, bomDia: b, modelo: m}
}

// ComOperacao liga ver_operacao.
func (a *Agente) ComOperacao(o *painel.Operador) *Agente { a.op = o; return a }

func (a *Agente) ferramentas() []ia.Ferramenta {
	if a.op == nil {
		return Ferramentas
	}
	return slices.Concat(Ferramentas, []ia.Ferramenta{VerOperacao})
}

// ResponderEquipe responde à pergunta com os painéis como quem perguntou os vê.
func (a *Agente) ResponderEquipe(ctx context.Context, p equipe.Pedido) (equipe.Resposta, error) {
	ped, chamar := p.ComLeituras(equipe.Pedir(prompt, a.ferramentas(), p), func(ctx context.Context, c ia.Chamada) ia.Resultado {
		t := p.Quem.TenantID
		switch c.Nome {
		case VerPainelEmpresarial.Nome:
			var e struct{ Periodo string }
			if json.Unmarshal(c.Entrada, &e) != nil || (e.Periodo != "" && e.Periodo != "mensal" && e.Periodo != "semanal") {
				return equipe.Recusar(ctx, c.Nome, t, "Período inválido: mensal ou semanal.")
			}
			if e.Periodo == "" {
				e.Periodo = "mensal"
			}
			v, err := painel.VerEmpresarial(ctx, a.pool, a.nomes, p.Quem, e.Periodo, p.Agora)
			return a.rotular(ctx, c.Nome, p, v, err, "Não consegui ler o painel empresarial agora.")
		case VerPainelJuridico.Nome:
			v, err := painel.VerJuridico(ctx, a.pool, a.nomes, p.Quem, p.Agora)
			return a.rotular(ctx, c.Nome, p, v, err, "Não consegui ler o painel jurídico agora.")
		case VerPainelSemana.Nome:
			v, err := painel.VerSemana(ctx, a.pool, p.Quem, p.Agora)
			return a.rotular(ctx, c.Nome, p, v, err, "Não consegui ler a semana agora.")
		case LerResumoDoDia.Nome:
			if !p.Quem.Papel.Alcanca(sessao.Atendente) {
				return equipe.Recusar(ctx, c.Nome, t, "Isso não dá para ver com o seu acesso.")
			}
			v, err := a.resumo.Ver(ctx, p.Quem, false)
			return a.rotular(ctx, c.Nome, p, v, err, "Não consegui gerar o resumo do dia agora.")
		case LerBomDia.Nome:
			if !p.Quem.Papel.Alcanca(sessao.Admin) {
				return equipe.Recusar(ctx, c.Nome, t, "O Bom dia é só da administração.")
			}
			v, err := a.bomDia.Ver(ctx, p.Quem, p.Agora)
			return equipe.DevolverConteudo(ctx, c.Nome, t, "Bom dia do escritório", v, err, "Não consegui ler o Bom dia agora.")
		case VerOperacao.Nome:
			if a.op != nil {
				return a.verOperacao(ctx, c, p, nil)
			}
		}
		return equipe.Recusar(ctx, equipe.Desconhecida, t, "Ferramenta desconhecida.")
	})
	return equipe.Rodar(ctx, a.modelo, ped, chamar)
}

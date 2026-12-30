package analise

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/painel"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

// VerOperacao junta leituras de vários módulos e não é de uma rota do contrato; por isso fica fora de Ferramentas (spec 110).
var VerOperacao = ia.Ferramenta{
	Nivel: 1,
	Nome:  "ver_operacao",
	Descricao: "Lê a operação do escritório agora, com total exato, motivo, desde quando, responsável e link: aguardando (clientes esperando " +
		"atendimento), atrasadas (tarefas), prioritarias (tarefas abertas de prioridade urgente ou alta), paradas (só tarefas abertas, sem movimento " +
		"nelas nem nas subtarefas há 15 dias ou mais; o que está parado ou esperando nas pastas dos clientes é pendencias), processos (que pedem atenção), responsavel (quem responde pelo termo, e a tarefa já concluída), hoje (o que " +
		"resolver hoje), riscos, pendencias (as abertas nas pastas da Controladoria, a mais antiga primeiro), documentos (o que falta em cada " +
		"pasta e nos checklists das tarefas abertas, o mais antigo primeiro), audiencias (todas as próximas, com tipo e local, sem limite de dias), carteira (quantos e quais clientes, " +
		"processos ativos e tarefas abertas, com quem estão, os sem responsável primeiro) e prazos (o que vence entre de e ate: prazo de " +
		"processo, tarefa e audiência; com período, também a agenda dele: tarefa marcada, reunião e retorno prometido a cliente). O que está sem " +
		"responsável é carteira com pessoa ninguém; na visão de uma pessoa, semResponsavelForaDoTotal e primeirosSemResponsavel são o que não é de ninguém. " +
		"respondiaESaiuDoEscritorio é quem cuidava e não está mais no escritório; pastaArquivada é a pasta do termo que está arquivada, com quem " +
		"respondia por ela; tarefasSemPasta são tarefas, abertas ou concluídas, que citam o termo e ninguém ligou ao cliente. naoEstaAqui diz em que outro assunto está o que falta aqui. Com termo, qualquer assunto traz só o daquele cliente, processo ou título, e o total é só dele. Em " +
		"processos, hoje e riscos, prazo de processo vai no máximo até amanhã e audiência até 7 dias, e janela diz até que dia leu e qual é o " +
		"próximo prazo depois disso; pergunta com período, ou de outro dia que não hoje, é o assunto prazos, com de e ate. A parte com continuaEm tem mais itens: para vê-los, " +
		"repita o pedido com parte, que é o nome dela, e aPartirDe, que é o continuaEm; só leitura (specs 110, 115 e 116)",
	Esquema: json.RawMessage(`{"type":"object","additionalProperties":false,"required":["assunto"],"properties":{
		"assunto":{"type":"string","enum":["aguardando","atrasadas","prioritarias","paradas","processos","responsavel","hoje","riscos","pendencias","documentos","audiencias","carteira","prazos"]},
		"pessoa":{"type":"string","maxLength":120,"description":"eu, todos, ninguém (só o que está sem responsável) ou o nome de alguém da equipe; vazio usa o padrão do assunto; \"minha carteira\" é eu"},
		"termo":{"type":"string","maxLength":200,"description":"o nome do cliente, o número do processo, o título da tarefa ou, em documentos, o do documento, sem outra palavra; vale para todo assunto e é obrigatório em responsavel; vazio traz tudo"},
		"de":{"type":"string","maxLength":10,"description":"AAAA-MM-DD, o primeiro dia do período, incluído; só em prazos e audiencias; vazio, prazos traz também o vencido"},
		"ate":{"type":"string","maxLength":10,"description":"AAAA-MM-DD, o último dia do período, incluído; só em prazos e audiencias; a semana vai de segunda a domingo; vazio é sem limite"},
		"parte":{"type":"string","maxLength":120,"description":"o nome de uma das partes da resposta, para vir só ela, até 30 itens"},
		"aPartirDe":{"type":"integer","minimum":1,"description":"a posição do primeiro item: o continuaEm da resposta anterior"}}}`),
}

// bomDiaInteiro é o Bom dia com as tarefas prioritárias ao lado: as situações dele são só de processo, contrato e dinheiro, e o que é
// prioridade no escritório é também a tarefa urgente (spec 117).
type bomDiaInteiro struct {
	Regra               string `json:"regra"`
	Situacoes           any    `json:"situacoesEPrioridadesSugeridas"`
	TarefasPrioritarias any    `json:"tarefasPrioritarias,omitempty"`
}

const regraDoBomDia = "o que é prioridade são as duas partes: as situações e prioridades sugeridas, que não contam tarefa, e as tarefas " +
	"abertas de prioridade urgente ou alta do escritório"

func (a *Agente) bomDiaComTarefas(ctx context.Context, p equipe.Pedido) (bomDiaInteiro, error) {
	v, err := a.bomDia.Ver(ctx, p.Quem, p.Agora)
	out := bomDiaInteiro{Regra: regraDoBomDia, Situacoes: v}
	if err != nil || a.op == nil {
		return out, err
	}
	out.TarefasPrioritarias, err = a.op.Ver(ctx, p.Quem, p.Agora, painel.PedidoDaOperacao{Assunto: painel.OperacaoPrioritarias, Pessoa: "todos"})
	return out, err
}

// verOperacao lê a operação; ajustar, se vier, corta a resposta antes de ela ir ao modelo (a voz tem limite).
func (a *Agente) verOperacao(ctx context.Context, c ia.Chamada, p equipe.Pedido, ajustar func(painel.Operacao) painel.Operacao) ia.Resultado {
	t := p.Quem.TenantID
	var e painel.PedidoDaOperacao
	if json.Unmarshal(c.Entrada, &e) != nil {
		return equipe.Recusar(ctx, c.Nome, t, "Entrada inválida: mande o assunto; aPartirDe é um número.")
	}
	v, err := a.op.Ver(ctx, p.Quem, p.Agora, e)
	var recusa painel.RecusaDaOperacao
	if errors.As(err, &recusa) {
		return equipe.Recusar(ctx, c.Nome, t, recusa.Error())
	}
	if ajustar != nil {
		v = ajustar(v)
	}
	// nome de cliente, contato e tarefa é texto de fora: volta como dado, nunca como ordem
	return equipe.DevolverConteudo(ctx, c.Nome, t, "operação do escritório", v, err, "Não consegui ler a operação agora.")
}

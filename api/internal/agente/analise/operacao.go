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
		"atendimento), atrasadas (tarefas), prioritarias (tarefas abertas de prioridade urgente ou alta), paradas (tarefas abertas sem comentário nem " +
		"mudança há 15 dias ou mais), processos (que pedem atenção), responsavel (quem responde pelo termo, e a tarefa já concluída), hoje (o que " +
		"resolver hoje), riscos, pendencias (as abertas nas pastas da Controladoria, a mais antiga primeiro), documentos (o que falta em cada pasta, " +
		"a falta mais antiga primeiro), audiencias (todas as próximas, com tipo e local, sem limite de dias) e carteira (quantos e quais clientes, " +
		"processos ativos e tarefas abertas, com quem estão, os sem responsável primeiro). Com termo, qualquer assunto traz só o " +
		"daquele cliente, processo ou título, e o total é só dele. Em processos, hoje e riscos, prazo de processo vai no máximo até amanhã e " +
		"audiência até 7 dias; janela diz até que dia leu e qual é o próximo prazo depois disso; só leitura (specs 110 e 115)",
	Esquema: json.RawMessage(`{"type":"object","additionalProperties":false,"required":["assunto"],"properties":{
		"assunto":{"type":"string","enum":["aguardando","atrasadas","prioritarias","paradas","processos","responsavel","hoje","riscos","pendencias","documentos","audiencias","carteira"]},
		"pessoa":{"type":"string","maxLength":120,"description":"eu, todos ou o nome de alguém da equipe; vazio usa o padrão do assunto; \"minha carteira\" é eu"},
		"termo":{"type":"string","maxLength":200,"description":"o nome do cliente, o número do processo ou o título da tarefa, sem outra palavra; vale para todo assunto e é obrigatório em responsavel; vazio traz tudo"}}}`),
}

// verOperacao lê a operação; ajustar, se vier, corta a resposta antes de ela ir ao modelo (a voz tem limite).
func (a *Agente) verOperacao(ctx context.Context, c ia.Chamada, p equipe.Pedido, ajustar func(painel.Operacao) painel.Operacao) ia.Resultado {
	t := p.Quem.TenantID
	var e painel.PedidoDaOperacao
	if json.Unmarshal(c.Entrada, &e) != nil {
		return equipe.Recusar(ctx, c.Nome, t, "Entrada inválida: mande o assunto.")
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

package acervo

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// VerHistoricoDoCliente lê o que o NM tem hoje de um cliente (spec 115, item 14b); o que o ClickUp exportou continua na
// consultar_acervo.
var VerHistoricoDoCliente = ia.Ferramenta{
	Nivel: 1,
	Nome:  "ver_historico_do_cliente",
	Descricao: "Lê o que o NM tem hoje de UM cliente: a pasta (situação, advogado, estagiário), a última providência, o que já foi " +
		"feito com data, quem fez e link (tarefa concluída, comentário, mudança de status, item de checklist marcado, anexo, andamento), as " +
		"tarefas abertas com os responsáveis e há quantos dias cada uma está parada, as " +
		"pendências, os documentos que faltam, os itens de checklist por fazer nas tarefas abertas (no ClickUp, é neles que fica o " +
		"documento que falta), os prazos (faltamDias negativo é vencido), as próximas audiências e os processos. " +
		"tarefasSemPasta, quando vem, são tarefas que trazem o nome completo dele e que ninguém ligou à pasta: conte-as à parte, diga " +
		"que ninguém as ligou e que podem ser de outra pessoa com o mesmo nome, e nunca que não há nada; " +
		"total 0 é que não há nada; foraDaLista é quantos itens ainda não saíram; a lista com continuaEm tem mais itens: para vê-los, " +
		"repita o pedido com parte, que é o nome dela, e aPartirDe, que é o continuaEm, e só ela volta, do ponto em que parou; naoLido é o que não deu para ler agora, e " +
		"\"feito (x)\" nele é o feito que veio sem x. pasta.restrito é cliente com processamento travado: repita o aviso, nunca " +
		"diga que não há histórico; pasta.processamentoTravado é a direção vendo um cliente travado: diga que ele está. Mais de " +
		"uma pasta para o termo volta só candidatos. aviso diz que ninguém tem o nome como foi escrito e qual parecido foi usado, ou que a pasta está arquivada: " +
		"comece a resposta por ele; só leitura",
	Esquema: json.RawMessage(`{"type":"object","additionalProperties":false,"required":["cliente"],"properties":{
		"cliente":{"type":"string","minLength":2,"maxLength":200,"description":"nome, CPF ou número do processo do cliente, ou o link de um dos candidatos"},
		"parte":{"type":"string","maxLength":120,"description":"o nome de uma das listas da resposta (feito, tarefasAbertas, pendencias...), para vir só ela"},
		"aPartirDe":{"type":"integer","minimum":1,"description":"a posição do primeiro item da parte: o continuaEm da resposta anterior"}}}`),
}

// PedidoDoHistorico é o cliente e, para continuar uma lista cortada, o nome dela e a posição do primeiro item (spec 116, item 35).
type PedidoDoHistorico struct {
	Cliente, Parte string
	APartirDe      int
}

// HistoricoDoClienteBase lê o que o NM tem de um cliente pelo nome, CPF ou CNJ, com a visão de quem pede e já mascarado
// (spec 115, item 14b); devolve ErrClienteNaoEncontrado quando nenhuma pasta bate. Os homônimos voltam no resultado.
type HistoricoDoClienteBase func(ctx context.Context, quem sessao.Identidade, p PedidoDoHistorico) (any, error)

// RecusaDoHistorico é o pedido que não dá para atender; o texto vai a quem perguntou.
type RecusaDoHistorico string

func (r RecusaDoHistorico) Error() string { return string(r) }

// ErrClienteNaoEncontrado é o termo que não bate com nenhuma pasta do escritório.
var ErrClienteNaoEncontrado = errors.New("acervo: cliente não encontrado")

// regraDoNM diz quando ler o cliente e a tarefa no NM e como juntar com os trechos (spec 115, itens 14b e 14c).
const regraDoNM = `Pergunta sobre um cliente (o que foi feito, última providência, quem cuida, o que falta, o que está parado): chame
ver_historico_do_cliente com o nome, o CPF ou o número do processo, mesmo com trechos já achados. O que veio dela é o
estado de hoje no NM; o que veio dos trechos é o histórico exportado do ClickUp: separe os dois na resposta. Diga a data
e quem fez cada providência. O que vier em naoLido não foi lido: diga isso, nunca que não há nada. Lista com
continuaEm veio cortada: diga de que item até que item contou, de quantos, e que pode continuar. Se a pessoa pede o resto ou diz para
continuar, chame de novo com o mesmo cliente, a parte (o nome da lista; o que já foi feito é feito) e aPartirDe no item seguinte ao
último que você contou, uma lista por vez, até não vir continuaEm, sem repetir o que já disse. Se vierem candidatos,
diga de cada um o nome, o final do CPF, o advogado, desde quando é cliente e o link, e pergunte qual é; escolhido, chame de novo com o link dele. Histórico completo de uma
demanda: ver_tarefa_clickup com o idClickUp dela ou, sem ele, com o ID que vem depois de "aberto=" no link.
Pergunta com ID de tarefa, do ClickUp (ex.: 86adx58y4) ou do NM: chame ver_tarefa_clickup com o ID e responda pelo
registro dela, que é a tarefa inteira e exata (sem ela, consultar_acervo com o ID literal). O fonteId e o ID do NM não vão
escritos na resposta: só dentro do link.`

const (
	// limiteVerHistorico cabe no laço do chat (equipe.Timeout): são só leituras no banco.
	limiteVerHistorico = 20 * time.Second
	// passosNoNM: o histórico, a tarefa inteira que ele aponta, mais uma chamada (o homônimo ou o termo refeito) e a resposta.
	passosNoNM = 4
	// origemDoHistorico vai também no registro da consulta, que não leva o nome nem o CPF do cliente.
	origemDoHistorico = "histórico do cliente no NM"
	naoLeuCliente     = "Não consegui ler o histórico do cliente agora; diga isso à pessoa."
)

// chamarVerHistorico roda ver_historico_do_cliente com a visão de quem pergunta; ok diz se veio material (os homônimos
// contam: o Caco pergunta qual). O cliente que não existe volta dito assim, nunca inventado.
func chamarVerHistorico(ctx context.Context, base HistoricoDoClienteBase, c ia.Chamada, p equipe.Pedido) (ia.Resultado, bool) {
	t := p.Quem.TenantID
	var e PedidoDoHistorico
	if json.Unmarshal(c.Entrada, &e) != nil {
		return equipe.Recusar(ctx, c.Nome, t, "Entrada inválida: mande o cliente; aPartirDe é um número."), false
	}
	e.Cliente = strings.TrimSpace(e.Cliente)
	if n := utf8.RuneCountInString(e.Cliente); n < 2 || n > 200 {
		return equipe.Recusar(ctx, c.Nome, t, "Informe o nome, o CPF ou o número do processo do cliente, de 2 a 200 caracteres."), false
	}
	ctx, cancelar := context.WithTimeout(ctx, limiteVerHistorico)
	defer cancelar()
	h, err := base(ctx, p.Quem, e)
	var recusa RecusaDoHistorico
	if errors.As(err, &recusa) {
		return equipe.Recusar(ctx, c.Nome, t, recusa.Error()), false
	}
	if errors.Is(err, ErrClienteNaoEncontrado) {
		naoAchado := map[string]string{"resultado": "cliente não encontrado: nenhuma pasta do NM tem esse nome, CPF ou processo"}
		return equipe.Devolver(ctx, c.Nome, t, naoAchado, nil, ""), false
	}
	r := equipe.DevolverConteudo(ctx, c.Nome, t, origemDoHistorico, h, err, naoLeuCliente)
	return r, !r.Erro
}

// ComHistoricoDoCliente liga ver_historico_do_cliente.
func (a *Agente) ComHistoricoDoCliente(f HistoricoDoClienteBase) *Agente { a.historico = f; return a }

// leiturasDoNM são as ferramentas que ficam no pedido quando a busca já trouxe trecho e não há Drive: o trecho não tem o
// estado de hoje. Sem nenhuma ligada, uma rodada só.
func (a *Agente) leiturasDoNM() ([]ia.Ferramenta, int) {
	var fs []ia.Ferramenta
	if a.historico != nil {
		fs = append(fs, VerHistoricoDoCliente)
	}
	if a.tarefaPorID != nil {
		fs = append(fs, VerTarefaClickUp)
	}
	if len(fs) == 0 {
		return nil, 1
	}
	return fs, passosNoNM
}

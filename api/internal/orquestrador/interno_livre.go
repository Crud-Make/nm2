package orquestrador

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/Crud-Make/nm2/api/internal/agente"
	"github.com/Crud-Make/nm2/api/internal/agente/ensino"
	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/orquestrador/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

const tetoDaConversaLivre = 2048

const instrucoesDaConversaLivre = `Este é o chat de IA do escritório, usado pela equipe e pelo Dr. Carlos no celular.
Responda em português do Brasil, direto e curto, a qualquer pergunta: dúvida jurídica geral, texto, ideia, explicação.
Use a memória do escritório abaixo (quem é o Dr. Carlos, o método, o jeito de falar) sempre que ajudar.
O material do escritório achado para a pergunta já vem no fim das instruções. Fora ele, você não consulta nem muda
dados do sistema nesta resposta: para números, tarefas, agenda, processos, leads ou conversas de clientes, diga que a
pessoa pode pedir isso diretamente que você busca.
Não invente fatos sobre clientes, processos ou valores do escritório.
` + equipe.RegraRespostaAnterior

// instrucoesDeAprender vão junto só quando a ferramenta é oferecida (spec 112, item 2).
const instrucoesDeAprender = `
Se a pessoa conta um procedimento, uma regra ou uma decisão nova do escritório que a equipe toda deve saber, use
propor_conhecimento, com as palavras dela: vira um cartão que ela confirma e, se ela não é da direção, a direção
ainda aprova; não diga que já guardou. Se em vez do cartão voltar uma regra que já vale, chame de novo dizendo qual sai. Pergunta, opinião, conta do momento e informação de cliente, processo ou tarefa não entram.
`

// conversaLivre responde o que não é de nenhum domínio, como um chat de IA com a memória do escritório (manual do
// Dr. Carlos, spec 062), quem pergunta e o material dele achado para a pergunta (base, spec 103). As ferramentas são o cartão de
// ensinar ao Caco, que não grava dado, e lembrar (spec 115). A pergunta que pesquisou na internet vem com lembrar nil e fica sem
// as duas: o que veio de página não vira conhecimento (spec 112, item 11) nem memória.
// Falhou, vale o texto fixo de fora do escopo, menos na chave recusada, que diz a causa.
func (n *Interno) conversaLivre(ctx context.Context, p db.PedidosAgenteInterno, quem sessao.Identidade, conversa []ia.Mensagem, base string, custo float64, lembrar func(context.Context, ia.Chamada) ia.Resultado) saida {
	fora := saida{dominio: dominioNenhum, resultado: resultadoForaDoEscopo, texto: textoForaDoEscopo, custo: custo}
	memoria, err := agente.IdentidadePublicada(ctx, n.pool, p.TenantID)
	if err != nil {
		logFalha(ctx, p, "identidade do escritorio", err)
		return fora
	}
	instrucoes, ferramentas := ferramentasDaLivre(lembrar != nil, n.ensinar != nil)
	if len(ferramentas) > 0 {
		ctx = equipe.ComPortao(ctx, n.portao(ctx, p.TenantID, dominioEnsino))
	}
	var cartao *equipe.Acao
	texto, uso, usadas, err := equipe.Laco(ctx, n.modelo, ia.Pedido{
		Modelo: ia.ModeloConversa,
		Estavel: equipe.ContextoInterno + instrucoes + "\n\n## Memória do escritório\n" + memoria + blocoDoContexto(ctx, n.pool, p, quem, conversa) +
			"\n\n" + ia.InstrucaoConteudo,
		Volatil:     equipe.Agora(time.Now()) + base,
		Mensagens:   conversa,
		Ferramentas: ferramentas,
		MaxTokens:   tetoDaConversaLivre,
		Esforco:     ia.EsforcoBaixo,
	}, n.atenderLivre(p, quem, lembrar, &cartao), equipe.MaxPassos)
	fora.custo += uso.CustoCentavos
	if cartao != nil {
		s := n.semCartaoDeCaso(ctx, p, saidaDoDominio(equipe.Resposta{Texto: texto, Acao: cartao}, err))
		s.dominio, s.ferramentas, s.custo = dominioNenhum, usadas, fora.custo
		return s
	}
	if err != nil || strings.TrimSpace(texto) == "" {
		if err != nil {
			logFalha(ctx, p, "conversa livre", err)
		}
		if errors.Is(err, ia.ErrChaveRecusada) {
			fora.resultado, fora.texto = resultadoFalhou, textoDaFalha(err)
		}
		return fora
	}
	return saida{dominio: dominioNenhum, resultado: resultadoRespondeu, texto: texto, ferramentas: usadas, custo: fora.custo}
}

// ferramentasDaLivre são as instruções e as ferramentas da conversa livre; sem aprende, nenhuma ferramenta.
func ferramentasDaLivre(aprende, ensina bool) (string, []ia.Ferramenta) {
	switch {
	case !aprende:
		return instrucoesDaConversaLivre, nil
	case !ensina:
		return instrucoesDaConversaLivre + equipe.InstrucoesDeLembrar, []ia.Ferramenta{equipe.Lembrar}
	}
	return instrucoesDaConversaLivre + equipe.InstrucoesDeLembrar + instrucoesDeAprender, []ia.Ferramenta{equipe.Lembrar, ensino.ProporConhecimento}
}

// atenderLivre atende as ferramentas oferecidas à conversa livre, com um cartão por resposta.
func (n *Interno) atenderLivre(p db.PedidosAgenteInterno, quem sessao.Identidade, lembrar func(context.Context, ia.Chamada) ia.Resultado, cartao **equipe.Acao) func(context.Context, ia.Chamada) ia.Resultado {
	return func(ctx context.Context, c ia.Chamada) (r ia.Resultado) {
		switch {
		case lembrar != nil && c.Nome == equipe.Lembrar.Nome:
			r = lembrar(ctx, c)
			if pt := equipe.DoPortao(ctx); pt != nil && pt.Lembrou {
				*cartao = nil // a memória é a ação da resposta (spec 116, item 20)
			}
			return r
		case lembrar == nil || n.ensinar == nil || c.Nome != ensino.ProporConhecimento.Nome:
			return equipe.Recusar(ctx, equipe.Desconhecida, p.TenantID, "Ferramenta desconhecida.")
		case *cartao != nil:
			return equipe.Recusar(ctx, c.Nome, p.TenantID, "Já montei um cartão nesta resposta; um por vez.")
		}
		if *cartao, r = ensino.ProporAprendizado(ctx, n.ensinar, quem, c); *cartao != nil {
			equipe.Propor(ctx, *cartao)
		}
		return r
	}
}

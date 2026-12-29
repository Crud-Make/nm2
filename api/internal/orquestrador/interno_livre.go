package orquestrador

import (
	"github.com/jackc/pgx/v5/pgtype"

	"context"
	"errors"
	"strings"
	"time"

	"github.com/Crud-Make/nm2/api/internal/agente"
	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/orquestrador/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

const tetoDaConversaLivre = 2048

const instrucoesDaConversaLivre = `Este é o chat de IA do escritório, usado pela equipe e pelo Dr. Carlos no celular.
Responda em português do Brasil, direto e curto, a qualquer pergunta: dúvida jurídica geral, texto, ideia, explicação.
Use a memória do escritório abaixo (quem é o Dr. Carlos, o método, o jeito de falar) sempre que ajudar.
O material do escritório achado para a pergunta já vem no fim das instruções. Fora ele, você não consulta nem grava
dados do sistema nesta resposta: para números, tarefas, agenda, processos, leads ou conversas de clientes, diga que a
pessoa pode pedir isso diretamente que você busca.
Não invente fatos sobre clientes, processos ou valores do escritório.
` + equipe.RegraRespostaAnterior

// conversaLivre responde o que não é de nenhum domínio, como um chat de IA com a memória do escritório (manual do
// Dr. Carlos, spec 062) e o material dele achado para a pergunta (base, spec 103). Sem ferramentas: não grava dado.
// Falhou, vale o texto fixo de fora do escopo, menos na chave recusada, que diz a causa.
func (n *Interno) conversaLivre(ctx context.Context, p db.PedidosAgenteInterno, quem sessao.Identidade, conversa []ia.Mensagem, base string, custo float64) saida {
	fora := saida{dominio: dominioNenhum, resultado: resultadoForaDoEscopo, texto: textoForaDoEscopo, custo: custo}
	memoria, err := agente.IdentidadePublicada(ctx, n.pool, p.TenantID)
	if err != nil {
		logFalha(ctx, p, "identidade do escritorio", err)
		return fora
	}
	resp, err := n.modelo.Conversar(ctx, ia.Pedido{
		Modelo: ia.ModeloConversa,
		Estavel: equipe.ContextoInterno + instrucoesDaConversaLivre + "\n\n## Memória do escritório\n" + memoria + n.blocoDoContexto(ctx, p, quem, pgtype.UUID{}) +
			"\n\n" + ia.InstrucaoConteudo,
		Volatil:   "Agora: " + time.Now().Format("02/01/2006 15:04") + base,
		Mensagens: conversa,
		MaxTokens: tetoDaConversaLivre,
		Esforco:   ia.EsforcoBaixo,
	})
	fora.custo += resp.Uso.CustoCentavos
	if err != nil || strings.TrimSpace(resp.Texto) == "" {
		if err != nil {
			logFalha(ctx, p, "conversa livre", err)
		}
		if errors.Is(err, ia.ErrChaveRecusada) {
			fora.resultado, fora.texto = resultadoFalhou, textoDaFalha(err)
		}
		return fora
	}
	return saida{dominio: dominioNenhum, resultado: resultadoRespondeu, texto: resp.Texto, custo: fora.custo}
}

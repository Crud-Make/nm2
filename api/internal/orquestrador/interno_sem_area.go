package orquestrador

import (
	"context"
	"strings"

	"github.com/Crud-Make/nm2/api/internal/agente/acervo"
	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
)

// naoAchouNoAcervo abre o texto fixo do acervo e o que o prompt manda o modelo dele escrever quando os trechos não respondem.
const naoAchouNoAcervo = "Não encontrei isso no acervo"

// podeIrAoAcervo diz se a pergunta sem área é pergunta de verdade: o classificador mandou procurar no material. Saudação,
// conversa solta e ordem que não depende dele vêm sem busca (spec 113, item 4).
func (a *pergunta) podeIrAoAcervo() bool { return a.dominio == dominioNenhum && a.escolha.procura }

// responderSemArea responde a pergunta fora das áreas: pela conversa livre ou, sem nada na base oficial, pela busca do acervo
// que já correu junto com o classificador, com a permissão e a situação da fonte da área acervo. Ele também não achou, vale a
// conversa livre.
func (a *pergunta) responderSemArea(ctx context.Context, acervoPronto func(context.Context, equipe.Pedido) (equipe.Resposta, error)) saida {
	if acervoPronto == nil || !a.podeIrAoAcervo() || strings.Contains(a.material, "\n<conteudo origem=") {
		return a.responderLivre(ctx)
	}
	peloAcervo := *a
	peloAcervo.dominio, peloAcervo.material = dominioAcervo, "" // o bloco diz que a base não trouxe nada: só vale na conversa livre
	s := peloAcervo.responderPelaArea(acervo.SoComTrechos(ctx, esperaDaBase), acervoPronto)
	texto := strings.TrimPrefix(s.texto, a.internet.aviso+"\n\n")
	if s.resultado != resultadoRespondeu || !strings.HasPrefix(texto, naoAchouNoAcervo) && !strings.HasPrefix(texto, acervo.SemBusca) {
		return s
	}
	a.custo = s.custo
	livre := a.responderLivre(ctx)
	livre.texto = comAviso(s.aviso, livre.texto)
	return livre
}

// comAviso põe na frente da resposta o que não foi consultado.
func comAviso(aviso, texto string) string {
	if aviso == "" {
		return texto
	}
	return aviso + "\n\n" + texto
}

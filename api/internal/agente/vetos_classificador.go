package agente

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"

	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

const instrucoesDoClassificador = `Você confere a resposta que o atendimento automático de um escritório de advocacia quer enviar ao cliente.
Responda só com JSON, sem texto em volta: {"promessaJuridica": bool, "negaSerAutomatico": bool}.
promessaJuridica é true se a resposta promete resultado ("vamos ganhar", "o senhor vai receber"), prazo de processo
("sai em 30 dias") ou valor de honorário que não esteja numa tabela citada pelo escritório.
negaSerAutomatico é true se a resposta diz ou dá a entender que quem escreve é uma pessoa, em vez de um atendimento automático.`

// tetoDoClassificador cobre o JSON de dois campos com folga.
const tetoDoClassificador = 100

// classificacao é a saída JSON do classificador dos vetos 3 e 6.
type classificacao struct {
	PromessaJuridica  bool `json:"promessaJuridica"`
	NegaSerAutomatico bool `json:"negaSerAutomatico"`
}

// classificar pergunta ao modelo rápido; falha que não seja chave recusada ou contexto encerrado só é registrada.
func (v *Vetos) classificar(ctx context.Context, r Rascunho) (classificacao, ia.Uso, error) {
	resp, err := v.modelo.Conversar(ctx, ia.Pedido{
		Modelo:    ia.ModeloRapido,
		Estavel:   instrucoesDoClassificador,
		Mensagens: []ia.Mensagem{{Papel: ia.PapelUsuario, Texto: pedidoDoClassificador(r)}},
		MaxTokens: tetoDoClassificador,
	})
	if errors.Is(err, ia.ErrChaveRecusada) || ctx.Err() != nil {
		return classificacao{}, resp.Uso, fmt.Errorf("vetos: classificar: %w", errors.Join(err, ctx.Err()))
	}
	if err != nil {
		slog.WarnContext(ctx, "vetos: classificador falhou, segue sem os vetos 3 e 6", "erro", err)
		return classificacao{}, resp.Uso, nil
	}
	c, err := lerClassificacao(resp.Texto)
	if err != nil {
		slog.WarnContext(ctx, "vetos: classificador devolveu JSON inválido, segue sem os vetos 3 e 6", "erro", err)
	}
	return c, resp.Uso, nil
}

func pedidoDoClassificador(r Rascunho) string {
	return "Mensagens do cliente:\n" + strings.Join(r.DoCliente, "\n") + "\n\nResposta proposta:\n" + r.Texto
}

// lerClassificacao aceita o JSON com texto ou cerca de código em volta, que o modelo às vezes põe.
func lerClassificacao(texto string) (classificacao, error) {
	var c classificacao
	inicio, fim := strings.Index(texto, "{"), strings.LastIndex(texto, "}")
	if inicio < 0 || fim < inicio {
		return c, errors.New("sem objeto JSON")
	}
	if err := json.Unmarshal([]byte(texto[inicio:fim+1]), &c); err != nil {
		return classificacao{}, fmt.Errorf("ler classificação: %w", err)
	}
	return c, nil
}

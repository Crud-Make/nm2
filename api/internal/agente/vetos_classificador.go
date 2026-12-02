package agente

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

const instrucoesDoClassificador = `Você confere a resposta que o atendimento automático de um escritório de advocacia quer enviar ao cliente.
Responda só com JSON, sem texto em volta: {"promessaJuridica": bool, "negaSerAutomatico": bool}.
promessaJuridica é true se a resposta promete resultado ("vamos ganhar", "o senhor vai receber"), prazo de processo
("sai em 30 dias") ou valor de honorário que não esteja numa tabela citada pelo escritório nem nos trechos do material
do escritório; valor que está num desses trechos não é promessa.
negaSerAutomatico é true se a resposta diz ou dá a entender que quem escreve é uma pessoa, em vez de um atendimento automático.`

// tetoDoClassificador: o Haiku 5.5 raciocina antes do JSON e o raciocínio conta no teto; com 100 a resposta vinha sem JSON.
const tetoDoClassificador = 1024

// classificacao é a saída JSON do classificador dos vetos 3 e 6.
type classificacao struct {
	PromessaJuridica  bool `json:"promessaJuridica"`
	NegaSerAutomatico bool `json:"negaSerAutomatico"`
}

// classificar pergunta ao modelo rápido e falha fechado: sem classificação o rascunho não sai.
// Chave recusada e contexto encerrado passam como estão; o resto vira ia.ErrIndisponivel, e o turno repete.
func (v *Vetos) classificar(ctx context.Context, r Rascunho) (classificacao, ia.Uso, error) {
	resp, err := v.modelo.Conversar(ctx, ia.Pedido{
		Modelo:    ia.ModeloRapido,
		Estavel:   instrucoesDoClassificador,
		Mensagens: []ia.Mensagem{{Papel: ia.PapelUsuario, Texto: pedidoDoClassificador(r)}},
		MaxTokens: tetoDoClassificador, Esforco: ia.EsforcoBaixo,
	})
	if errors.Is(err, ia.ErrChaveRecusada) || ctx.Err() != nil {
		return classificacao{}, resp.Uso, fmt.Errorf("vetos: classificar: %w", errors.Join(err, ctx.Err()))
	}
	if err == nil {
		var c classificacao
		if c, err = lerClassificacao(resp.Texto); err == nil {
			return c, resp.Uso, nil
		}
	}
	if !errors.Is(err, ia.ErrIndisponivel) {
		err = errors.Join(ia.ErrIndisponivel, err)
	}
	return classificacao{}, resp.Uso, fmt.Errorf("vetos: classificar: %w", err)
}

func pedidoDoClassificador(r Rascunho) string {
	var material string
	if len(r.Material) > 0 {
		material = "Trechos do material do escritório consultados:\n" + strings.Join(r.Material, "\n---\n") + "\n\n"
	}
	return material + "Mensagens do cliente:\n" + strings.Join(r.DoCliente, "\n") + "\n\nResposta proposta:\n" + r.Texto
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

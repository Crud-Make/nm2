package ia

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
)

// maxVoltasPausa é quantas vezes o pause_turn (laço do servidor na pesquisa web) é retomado antes de desistir.
const maxVoltasPausa = 3

// continuar envia o pedido e, a cada pause_turn, reenvia as mensagens com a resposta do assistente intacta no fim
// (página Server tools, "pause_turn"): o servidor retoma sozinho. Conteúdo e uso das voltas se somam.
func (a *Anthropic) continuar(ctx context.Context, chave string, p Pedido) (corpoResposta, error) {
	total, err := a.chamar(ctx, chave, p)
	if err != nil {
		return corpoResposta{}, err
	}
	for volta := 0; total.StopReason == "pause_turn" && volta < maxVoltasPausa; volta++ {
		seguinte := p
		seguinte.Mensagens = append(slices.Clip(p.Mensagens), Mensagem{Papel: PapelAssistente, Bruto: total.Content})
		r, err := a.chamar(ctx, chave, seguinte)
		if err != nil {
			return corpoResposta{}, err
		}
		if total, err = juntar(total, r); err != nil {
			return corpoResposta{}, err
		}
	}
	return total, nil
}

// juntar emenda os blocos da volta seguinte nos da anterior e soma o uso; a parada é a da última volta.
func juntar(a, b corpoResposta) (corpoResposta, error) {
	var blocosA, blocosB []json.RawMessage
	if err := json.Unmarshal(a.Content, &blocosA); err != nil {
		return corpoResposta{}, fmt.Errorf("ia: ler conteúdo: %w", err)
	}
	if err := json.Unmarshal(b.Content, &blocosB); err != nil {
		return corpoResposta{}, fmt.Errorf("ia: ler conteúdo: %w", err)
	}
	conteudo, err := json.Marshal(append(blocosA, blocosB...))
	if err != nil {
		return corpoResposta{}, fmt.Errorf("ia: juntar conteúdo: %w", err)
	}
	b.Content = conteudo
	b.Usage.Input += a.Usage.Input
	b.Usage.Output += a.Usage.Output
	b.Usage.CacheRead += a.Usage.CacheRead
	b.Usage.CacheCreate += a.Usage.CacheCreate
	b.Usage.Servidor.BuscasWeb += a.Usage.Servidor.BuscasWeb
	return b, nil
}

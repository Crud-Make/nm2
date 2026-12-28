package agente

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"

	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

// errRecomecar: o cliente escreveu de novo antes do 1º envio; o turno recomeça com a mensagem nova (cenário 6).
var errRecomecar = errors.New("agente: cliente escreveu de novo")

// correcaoMudo é a correção única do turno mudo (cenário 9).
const correcaoMudo = "Sua resposta não chegou ao cliente: para falar com ele, use a ferramenta responder_cliente."

// conduzir: pedido de pessoa passa antes de qualquer modelo (cenário 13); senão o modelo responde pelas ferramentas.
func (t *Turno) conduzir(ctx context.Context, e *execucao) error {
	if e.terminou() {
		return nil
	}
	// No teto do mês, passa sem modelo; o turno que já começou abaixo dele termina (spec 023, cenários 6 e 7).
	if !e.ensaio && t.consumo.bloqueado(ctx, e.tenant) {
		return t.passar(ctx, e, fimLimite)
	}
	// A versão 1 antiga ainda guarda as palavras do nicho: repetidas na lista, só casam igual, sem efeito.
	if texto := PediuPessoa(e.rajada, slices.Concat(t.Nicho.Palavras, e.papel.PalavrasPassagem)); texto != "" {
		return t.passar(ctx, e, motivoDaPessoa(texto))
	}
	if e.audio {
		// Áudio ainda não vira texto (spec 018, fora do escopo): o modelo não responderia ao que não leu.
		return t.passar(ctx, e, fimAudio)
	}
	t.digitando(ctx, e)
	if err := t.laco(ctx, e); err != nil {
		return err
	}
	switch {
	case e.terminou():
		return nil
	case e.enviadas == 0 && e.recusadas > 0:
		return t.passar(ctx, e, fimCanalRecusou)
	case e.enviadas == 0:
		// Nunca sem resposta: o modelo calou mesmo depois da correção.
		return t.passar(ctx, e, fimMudo)
	case len(e.represadas) > 0:
		return t.guardarResposta(ctx, e)
	}
	e.encerrar(resultadoRespondeu, fimRespondeu)
	return nil
}

func (t *Turno) digitando(ctx context.Context, e *execucao) {
	if e.ensaio {
		return
	}
	if err := t.Conversas.MostrarDigitando(ctx, e.tenant, e.c); err != nil {
		slog.WarnContext(ctx, "agente: digitando não saiu", "erro", err)
	}
}

// laco chama o modelo até 10 passos; o texto solto ganha uma correção e o turno para quando o modelo não chama nada.
func (t *Turno) laco(ctx context.Context, e *execucao) error {
	identidade, err := IdentidadePublicada(ctx, t.Pool, e.tenant)
	if err != nil {
		return err
	}
	p := t.pedido(e, t.temMaterial(ctx, e), identidade)
	corrigiu := false
	for passo := 0; passo < maxPassos && !e.terminou() && e.envios() < maxEnvios; passo++ {
		r, err := t.Modelo.Conversar(ctx, p)
		e.somar(r.Uso)
		if errors.Is(err, ia.ErrRecusado) {
			return t.passar(ctx, e, fimRecusou)
		}
		if err != nil {
			return fmt.Errorf("conversar com o modelo: %w", err)
		}
		// A mensagem bruta leva o raciocínio do modelo de volta intacto entre as chamadas de ferramenta.
		p.Mensagens = append(p.Mensagens, r.Mensagem())
		if len(r.Chamadas) == 0 {
			if e.envios() > 0 || corrigiu {
				return nil
			}
			corrigiu = true
			p.Mensagens = append(p.Mensagens, ia.Mensagem{Papel: ia.PapelUsuario, Texto: correcaoMudo})
			continue
		}
		resultados, err := t.executar(ctx, e, r.Chamadas)
		if err != nil {
			return err
		}
		p.Mensagens = append(p.Mensagens, ia.Mensagem{Papel: ia.PapelUsuario, Resultados: resultados})
	}
	return nil
}

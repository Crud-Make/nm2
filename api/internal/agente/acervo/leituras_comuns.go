package acervo

import (
	"context"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

// LeiturasDoNM são ver_historico_do_cliente e ver_tarefa_clickup para as outras áreas (spec 117, item 3), as mesmas do acervo.
func LeiturasDoNM(h HistoricoDoClienteBase, t TarefaPorIDBase) []equipe.LeituraComum {
	a := &Agente{historico: h, tarefaPorID: t}
	ler := func(ctx context.Context, c ia.Chamada, p equipe.Pedido) equipe.Lida {
		r, achou, _ := a.chamarConferencia(ctx, c, p)
		return equipe.Lida{Resultado: r, Achou: achou, NaoLeu: semLeitura(c, r)}
	}
	return []equipe.LeituraComum{{Ferramenta: VerHistoricoDoCliente, Ler: ler}, {Ferramenta: VerTarefaClickUp, Ler: ler}}
}

// comLeiturasVistas avisa a cada leitura comum o que ela trouxe, para o texto fixo de quem não achou nada não calar o dado que veio
// dela, e soma um passo por leitura que o acervo não tinha.
func comLeiturasVistas(p equipe.Pedido, fs []ia.Ferramenta, passos int, viu func(ia.Chamada, equipe.Lida)) (equipe.Pedido, int) {
	alem := p.LeiturasAlem(fs)
	if len(alem) == 0 {
		return p, passos
	}
	for i, l := range alem {
		alem[i].Ler = func(ctx context.Context, c ia.Chamada, p equipe.Pedido) equipe.Lida {
			r := l.Ler(ctx, c, p)
			viu(c, r)
			return r
		}
	}
	p.Leituras = alem
	return p, max(passos, passosNoNM) + len(alem)
}

// notaDasLeituras vai junto dos trechos quando há leitura do escritório inteiro: a busca sempre traz algum, e o que não responde passava
// por prova de que o escritório não sabe (spec 117).
func notaDasLeituras(p equipe.Pedido) string {
	if len(p.Leituras) == 0 {
		return ""
	}
	return "\n\nEstes trechos são só de documentos e do que foi exportado. O trabalho do escritório hoje (tarefa, o que ainda falta fazer nela, quem " +
		"responde, prazo) não está neles: se a pergunta pode ser disso e eles não a respondem, faça agora a leitura do escritório inteiro " +
		"que cobre o assunto, e só diga que não encontrou se ela também vier vazia."
}

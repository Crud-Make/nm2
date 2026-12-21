package acervo

import "context"

type chaveContagem struct{}

// ComContagemIndisponivel marca o pedido de contagem que chegou ao acervo com a consulta estruturada desligada (spec
// 094, cenário 32): o prompt ganha o lembrete; o aviso fixo no início da resposta é posto pelo Orquestrador.
func ComContagemIndisponivel(ctx context.Context) context.Context {
	return context.WithValue(ctx, chaveContagem{}, true)
}

// notaContagem entra no fim do prompt do pedido marcado.
const notaContagem = "\n\n## Contagem indisponível\nA pessoa pediu contagem ou lista e a consulta estruturada está " +
	"desativada: não dê total; diga quantos apareceram \"nos trechos encontrados\" e que é uma amostra."

// notaDaContagem é a nota do pedido marcado; vazio no resto.
func notaDaContagem(ctx context.Context) string {
	if marcado, _ := ctx.Value(chaveContagem{}).(bool); marcado {
		return notaContagem
	}
	return ""
}

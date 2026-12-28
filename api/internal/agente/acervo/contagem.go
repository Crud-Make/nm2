package acervo

import "context"

type chaveConsulta struct{}

// ComConsultaEstruturada marca o pedido do escritório com a consulta estruturada ligada (spec 094, cenário 32): o
// acervo passa a sugerir a ela a pergunta de contagem. Sem a marca, o prompt não cita a consulta.
func ComConsultaEstruturada(ctx context.Context) context.Context {
	return context.WithValue(ctx, chaveConsulta{}, true)
}

// notaDaConsulta entra no fim do prompt do pedido marcado; vazio no resto.
func notaDaConsulta(ctx context.Context) string {
	if ligada, _ := ctx.Value(chaveConsulta{}).(bool); ligada {
		return "\n\n## Consulta estruturada\nPara contar, listar ou agrupar tarefas existe a consulta estruturada: sugira a " +
			"pessoa perguntar a contagem por ela."
	}
	return ""
}

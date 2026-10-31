package audiencia

// Rótulos que a tela e o agente reconhecem pelo texto (spec 033, cenários 4 e 10).
const (
	ItemClienteCiente  = "Cliente ciente da audiência"
	ItemDataConfirmada = "Data e horário confirmados"
)

// itemGerado é um passo do barema antes de virar linha.
type itemGerado struct {
	Categoria, Rotulo string
}

var (
	itensGerais = []string{ItemClienteCiente, "Cliente orientado sobre o procedimento", ItemDataConfirmada,
		"Advogado responsável definido", "Processo revisado", "Documentos conferidos", "Estratégia definida"}
	itemDaPosicao    = map[string]string{"reu": "Contestação protocolada", "autor": "Petição inicial protocolada"}
	itensConciliacao = []string{"Verificar possibilidade de acordo com o cliente", "Margem de negociação definida"}
	itensTestemunhas = []string{"Testemunhas identificadas", "Testemunhas orientadas", "Rol de testemunhas preparado",
		"Rol de testemunhas protocolado", "Reunião preparatória realizada"}
	tiposComAcordo      = map[string]bool{"conciliacao": true, "mediacao": true, "una": true}
	tiposComTestemunhas = map[string]bool{"instrucao_julgamento": true, "una": true, "justificacao": true}
)

// gerarBarema monta o barema inicial pelo tipo e pela posição do cliente; posição vazia = sem item de posição (cenários 4 e 6).
func gerarBarema(tipo, posicao string) []itemGerado {
	itens := make([]itemGerado, 0, 16)
	add := func(categoria string, rotulos ...string) {
		for _, r := range rotulos {
			itens = append(itens, itemGerado{categoria, r})
		}
	}
	add("geral", itensGerais...)
	if r, ok := itemDaPosicao[posicao]; ok {
		add("geral", r)
	}
	if tiposComAcordo[tipo] {
		add("conciliacao", itensConciliacao...)
	}
	if tiposComTestemunhas[tipo] {
		add("testemunhas", itensTestemunhas...)
	}
	add("geral", "Roteiro da audiência revisado")
	return itens
}

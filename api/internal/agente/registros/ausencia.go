package registros

import (
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"unicode"
)

// Classes da ausência de informação (rodada 2 do CACO, exigência do Thiago de 20/12/2026): campo inexistente, campo
// vazio e registro não localizado começam por PrefixoSemInformacao; acesso negado é "Sem permissão:" e falha técnica
// é "Falha técnica:" (devolver.go). O registro de espaço restrito sai igual ao inexistente: a frase não revela existência.
const (
	PrefixoCampoInexistente = PrefixoSemInformacao + "o campo "
	FraseAcervo             = "Se esse dado estiver em algum documento, você pode perguntar ao acervo; não sei se ele está lá."
	// FraseNomeNaoConfirmado: sem fonte e só valores_dos_filtros; não ecoa o valor da pergunta, que pode ser injeção.
	FraseNomeNaoConfirmado = PrefixoSemInformacao + "não confirmei nos registros o valor pedido; " +
		"diga o nome exato do espaço, da lista ou do status para eu contar."
	// FraseAmbiguo: o módulo devolveu mais de um candidato para o nome pedido; a montada pede a escolha, sem contar.
	FraseAmbiguo = PrefixoSemInformacao + "o nome pedido corresponde a mais de um nos registros; " +
		"diga qual deles você quis, com o nome exato, para eu contar."
	// FalhaContagemNaAusencia: a resposta de ausência trouxe número que não é ID nem data.
	FalhaContagemNaAusencia = "contagem_na_ausencia"
	// FalhaPermissaoInventada: "Sem permissão:" sem nenhuma ferramenta ter recusado por permissão neste pedido.
	FalhaPermissaoInventada = "permissao_sem_recusa"
	// FalhaAcervoAfirmado: a resposta afirma que o dado está no acervo; só vale a sugestão condicional.
	FalhaAcervoAfirmado = "acervo_afirmado"
	campoPedido         = "pedido"
)

// FraseCampoInexistente diz que o campo não existe nos registros do ClickUp (campo não ecoável vira "pedido").
func FraseCampoInexistente(campo string) string {
	return PrefixoCampoInexistente + ecoado(campo, campoPedido) + " não existe nos registros do ClickUp."
}

// FraseCampoVazio diz que a tarefa existe, mas o campo está vazio no registro.
func FraseCampoVazio(id, campo string) string {
	return PrefixoSemInformacao + "a tarefa " + ecoado(id, "pedida") + " não tem " + ecoado(campo, "o dado pedido") +
		" preenchido no registro."
}

// FraseNaoLocalizado vale para a tarefa inexistente e para a de espaço que a pessoa não vê.
func FraseNaoLocalizado(id string) string {
	return PrefixoSemInformacao + "a tarefa " + ecoado(id, "pedida") + " não foi localizada nos registros que você pode ver."
}

// ecoado devolve o valor limpo e com até 60 runas quando ecoável (devolver.go); senão, o substituto.
func ecoado(v, senao string) string {
	v = limpo(v)
	if v == "" || !ecoavel(v) {
		return senao
	}
	r := []rune(v)
	return string(r[:min(len(r), 60)])
}

// ausenciaDeclarada: a resposta é de ausência quando começa pela classe "Sem informação:".
func ausenciaDeclarada(texto string) bool {
	return strings.HasPrefix(strings.TrimSpace(texto), PrefixoSemInformacao)
}

var (
	// reAusenciaLivre: o modelo disse, sem a frase fixa, que o registro não traz o campo pedido.
	reAusenciaLivre = regexp.MustCompile(`\b(?:campo|registro)\b[^.\n]{0,60}\bnao (?:existe|traz|tem|possui)\b|` +
		`\bnao (?:existe|ha) (?:esse|este|o) campo\b`)
	reAcervoAfirmado = regexp.MustCompile(`\b(?:esta|estao|fica|ficam|consta|constam|existe|existem|ha)\b` +
		`[^.\n:;,]{0,20}\bacervo\b`)
	reNumeroSolto = regexp.MustCompile(`(?:^|[^\p{L}\d])\d+(?:[^\p{L}\d]|$)`)
)

// classeIndevida: a classe que a resposta do modelo se deu e que nenhuma ferramenta sustenta.
func classeIndevida(corpo string, c *colhido) []string {
	var falhas []string
	if strings.HasPrefix(strings.TrimSpace(corpo), PrefixoSemPermissao) && !c.negado {
		falhas = append(falhas, FalhaPermissaoInventada)
	}
	if ausenciaDeclarada(corpo) && contagemNaAusencia(corpo, c) {
		falhas = append(falhas, FalhaContagemNaAusencia)
	}
	if reAcervoAfirmado.MatchString(normalizar(strings.ReplaceAll(corpo, FraseAcervo, " "))) {
		falhas = append(falhas, FalhaAcervoAfirmado)
	}
	return falhas
}

// ambiguo: uma ferramenta recusou por nome ambíguo (a recusa entra normalizada em c.textos, devolver.go).
func (c *colhido) ambiguo() bool {
	return slices.ContainsFunc(c.textos, func(t string) bool { return strings.Contains(t, " e ambiguo. pergunte a pessoa") })
}

// contagemNaAusencia: sobra número solto (não colado em letra, como "c01") depois de tirar hashes e datas devolvidas.
func contagemNaAusencia(texto string, c *colhido) bool {
	t, _ := semDatas(semHashes(normalizar(texto), c), c)
	return reNumeroSolto.MatchString(t)
}

// fraseDeAusencia classifica a ausência que a resposta do modelo trazia, para a montada não apagá-la: "" quando o
// texto não é de ausência. Sem a frase fixa, só vale a ausência dita sobre tarefas pedidas por ID (soPorIDs): numa
// contagem, "o registro não tem" é detalhe, não a resposta. Campo de valor livre não é ecoado: o texto não passou
// na conferência.
func fraseDeAusencia(texto string, c *colhido) string {
	n := normalizar(texto)
	livre := reAusenciaLivre.MatchString(n) && soPorIDs(c)
	if !ausenciaDeclarada(texto) && !livre {
		return ""
	}
	switch {
	case strings.Contains(n, "nao foi localizada"):
		return FraseNaoLocalizado("")
	case strings.Contains(n, "preenchid"):
		return FraseCampoVazio(idUnico(c), "")
	case strings.HasPrefix(n, normalizar(PrefixoCampoInexistente)) || livre:
		return FraseCampoInexistente(campoPedido) + " " + FraseAcervo
	}
	return FraseNomeNaoConfirmado
}

// soPorIDs: houve consulta e toda ela foi listagem de tarefas pedidas por ID.
func soPorIDs(c *colhido) bool {
	return len(c.fontes) > 0 && !slices.ContainsFunc(c.fontes, func(f fonte) bool {
		return f.ferramenta != ListarRegistros.Nome || len(f.ids) == 0
	})
}

// idUnico: o ID da única tarefa listada, devolvido pelo módulo; "" se não houver exatamente uma.
func idUnico(c *colhido) string {
	var ids []string
	for _, f := range c.fontes {
		ids = append(ids, f.itens...)
	}
	if len(ids) != 1 || strings.IndexFunc(ids[0], unicode.IsControl) >= 0 {
		return ""
	}
	return ids[0]
}

// idsDe lê os IDs pedidos no filtro e os devolvidos nos itens.
func idsDe(filtros map[string]any, conteudo string) (ids, itens []string) {
	if vs, ok := filtros["ids"].([]any); ok {
		for _, id := range vs {
			ids = append(ids, fmt.Sprint(id))
		}
	}
	var r struct {
		Itens []struct {
			IDExterno string `json:"idExterno"`
		} `json:"itens"`
	}
	_ = json.Unmarshal([]byte(conteudo), &r) // já lido por anotarFonte; sem itens, a lista fica vazia
	for _, it := range r.Itens {
		itens = append(itens, it.IDExterno)
	}
	return ids, itens
}

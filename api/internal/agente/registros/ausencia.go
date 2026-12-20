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
	// FalhaAusenciaContraditada: a ausência declarada é desmentida pelo que a ferramenta devolveu.
	FalhaAusenciaContraditada = "ausencia_contraditada"
	campoPedido               = "pedido"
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
	if ausenciaContraditada(corpo, c) {
		falhas = append(falhas, FalhaAusenciaContraditada)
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

// contagemNaAusencia: tirados os marcadores de fonte ("[1]", P0.4), sobra número solto (não colado em letra, como "c01") depois de tirar hashes e datas devolvidas.
func contagemNaAusencia(texto string, c *colhido) bool {
	t, _ := semDatas(semHashes(normalizar(reMarcaFonte.ReplaceAllString(texto, " ")), c), c)
	return reNumeroSolto.MatchString(t)
}

// fraseDeAusencia classifica a ausência que a resposta do modelo trazia, para a montada não apagá-la: "" quando o
// texto não é de ausência. Sem a frase fixa, só vale a ausência dita sobre tarefas pedidas por ID (soPorIDs): numa
// contagem, "o registro não tem" é detalhe, não a resposta. Campo de valor livre não é ecoado: o texto não passou
// na conferência.
func fraseDeAusencia(texto string, c *colhido) string {
	n := normalizar(texto)
	livre := reAusenciaLivre.MatchString(n) && soPorIDs(c)
	if (!ausenciaDeclarada(texto) && !livre) || ausenciaContraditada(texto, c) {
		return ""
	}
	switch {
	case strings.Contains(n, "nao foi localizada"):
		return FraseNaoLocalizado("")
	case strings.Contains(n, "preenchid"):
		return campoVazioDito(n, c)
	case strings.HasPrefix(n, normalizar(PrefixoCampoInexistente)) || livre:
		return FraseCampoInexistente(campoPedido) + " " + FraseAcervo
	}
	if l := ValoresListados(texto, c); l != "" {
		return l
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

// idsDe lê os IDs pedidos no filtro, os devolvidos nos itens e, de cada item, as chaves que vieram com valor.
func idsDe(filtros map[string]any, conteudo string) (ids, itens []string, preenchidos map[string]map[string]bool) {
	if vs, ok := filtros["ids"].([]any); ok {
		for _, id := range vs {
			ids = append(ids, fmt.Sprint(id))
		}
	}
	var r struct {
		Itens []map[string]any `json:"itens"`
	}
	_ = json.Unmarshal([]byte(conteudo), &r) // já lido por anotarFonte; sem itens, a lista fica vazia
	preenchidos = map[string]map[string]bool{}
	for _, it := range r.Itens {
		id, _ := it["idExterno"].(string)
		itens, preenchidos[normalizar(id)] = append(itens, id), map[string]bool{}
		for k, v := range it {
			preenchidos[normalizar(id)][k] = comValor(v)
		}
	}
	return ids, itens, preenchidos
}

func comValor(v any) bool {
	switch x := v.(type) {
	case nil:
		return false
	case string:
		return strings.TrimSpace(x) != ""
	case []any:
		return len(x) > 0
	}
	return true
}

// camposDoClickUp: o nome do campo (normalizado, pelo começo) e as chaves de historico.ItemRegistro que o guardam.
var camposDoClickUp = []struct {
	nome   string
	chaves []string
}{
	{"prazo", chavesDoPrazo}, {"vencimento", chavesDoPrazo},
	{"inicio", chavesDoInicio}, {"responsav", []string{"responsaveis"}},
	{"status", []string{"statusHistorico"}}, {"prioridade", []string{"prioridadeHistorica"}}, {"lista", []string{"lista"}},
	{"espaco", []string{"espaco"}}, {"pasta", []string{"pasta"}}, {"titulo", []string{"titulo"}},
	{"link", []string{"linkOriginal"}}, {"arquivad", []string{"arquivadaHistorico"}},
	{"validacao", []string{"validacaoOperacional"}},
}

// chavesDoCampo: as chaves do campo citado; nil quando não é campo do ClickUp.
func chavesDoCampo(campo string) []string {
	campo = strings.TrimPrefix(strings.TrimPrefix(campo, "o "), "a ")
	for _, c := range camposDoClickUp {
		if strings.HasPrefix(campo, c.nome) {
			return c.chaves
		}
	}
	return nil
}

var (
	reNaoLocalizada = regexp.MustCompile(`a tarefa (\S+) nao foi localizada`)
	reNaoPreenchido = regexp.MustCompile(`a tarefa (\S+) nao tem ([^.\n]{1,40}?) preenchid`)
	reNaoExiste     = regexp.MustCompile(`o campo ([^.\n]{1,40}?) nao existe`)
)

// ausenciaContraditada: a ausência declarada que o colhido desmente; tarefa "não localizada" que veio, campo "não
// preenchido" que veio com valor, campo "que não existe" que o ClickUp tem. O título da tarefa não esconde o dado.
func ausenciaContraditada(texto string, c *colhido) bool {
	n := normalizar(texto)
	if m := reNaoExiste.FindStringSubmatch(n); m != nil && chavesDoCampo(m[1]) != nil {
		return true
	}
	if m := reNaoLocalizada.FindStringSubmatch(n); m != nil && c.itemDe(m[1]) != nil {
		return true
	}
	m := reNaoPreenchido.FindStringSubmatch(n)
	if m == nil {
		return false
	}
	item := c.itemDe(m[1])
	return slices.ContainsFunc(chavesDoCampo(m[2]), func(k string) bool { return item[k] })
}

// itemDe: as chaves com valor do item devolvido com esse ID ("pedida": o único item listado); nil se não veio.
func (c *colhido) itemDe(id string) map[string]bool {
	if id == "pedida" {
		id = normalizar(idUnico(c))
	}
	for _, f := range c.fontes {
		if p, ok := f.preenchidos[id]; ok {
			return p
		}
	}
	return nil
}

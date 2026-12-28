package registros

import (
	"encoding/json"
	"regexp"
	"slices"
	"strings"
)

// FalhaAusenciaSemBase marca a resposta que afirma em texto livre uma ausência (tarefa não localizada, campo vazio, nenhuma
// tarefa) que o que as ferramentas devolveram não sustenta (exigência do Thiago de 20/12/2026).
const FalhaAusenciaSemBase = "ausencia_sem_base"

// palavra de campo: o que tem chave no ClickUp é conferido; descrição, etiqueta, conclusão e "campo" sem nome não
// vêm em consulta nenhuma e reprovam.
const campoLivre = `(prazos?|vencimentos?|inicio|datas?|responsav\w*|status|prioridades?|titulos?|descricao|etiquetas?|tags?|conclusao|campo)\b`

var (
	reMiolo = `(?:\s+(?:o|a|os|as|um|uma|nenhum|nenhuma|qualquer|campo|de|do|da|registro|definid\w*|preenchid\w*|informad\w*))*\s+`
	// reCampoAusente: "não tem/há/consta [o] prazo", "não foi definido prazo", "sem responsável", "nenhum status",
	// "o prazo está vazio / em branco / não foi preenchido".
	reCampoAusente = regexp.MustCompile(`\b(?:nao|nem)\s+(?:tem|ha|havia|possui|consta|constam|traz|aparece|veio|vem|existe|` +
		`(?:foi|foram|esta|estao)\s+(?:definid|preenchid|informad|registrad|cadastrad|atribuid)\w*)` + reMiolo + campoLivre +
		`|\b(?:sem|nenhum|nenhuma)(?:\s+(?:o|a|um|uma|campo|de))*\s+` + campoLivre +
		`|\bninguem(?:\s+(?:e|esta|foi|como|era))*\s+` + campoLivre +
		`|\b` + campoLivre + `(?:\s+(?:de|do|da)\s+\w+)?(?:\s+(?:esta|estao|ficou|veio|vem|consta|e))?\s*[:—-]?\s+` +
		`(?:vazi[oa]s?|em branco|ausentes?|inexistentes?|nao (?:foi |esta |estao )?(?:preenchid|informad|definid|cadastrad|atribuid))`)
	reNaoAchado = regexp.MustCompile(`\bnao (?:foi |foram )?(?:localizad|encontrad|achad)\w*|` +
		`\bnao (?:localizei|encontrei|achei|localizamos|encontramos)\b|\binexistentes?\b|` +
		`\bnenhum\w* (?:registro|tarefa|resultado|item)s? (?:foi |foram )?(?:localizad|encontrad|achad)`)
	reZero = regexp.MustCompile(`\b(?:nenhum|nenhuma|zero|0|nao ha|nao tem|nao existem?|nao constam?)(?:\s+\S+){0,2}?\s+` +
		`(?:tarefas?|registros?|itens|item|resultados?)\b`)
	// reEsquema pega "o campo X não existe", que fala do ClickUp, não dos dados; ausenciaContraditada já a confere.
	reEsquema = regexp.MustCompile(`\bcampo\b[^.\n]{0,40}\bnao existe\b|\bnao (?:existe|ha) (?:esse|este|o) campo\b`)
	// reIDCitado: cara de ID depois de "tarefa", "a", "o", ou no começo da linha antes de ":" ("- c07: ...").
	reIDCitado = regexp.MustCompile(`(?:\b(?:tarefa|registro|id|a|o)\s+|^\s*[-*]?\s*)([a-z]+\d[a-z0-9]*)\b`)
	// dimensoesDoCampo: o agrupamento cujo grupo de lacuna sustenta "sem prazo" sem ID citado.
	dimensoesDoCampo = map[string][]string{"prazo": {"mes_prazo", "situacao_prazo"}, "vencimento": {"mes_prazo", "situacao_prazo"},
		"data": {"mes_prazo", "situacao_prazo"}, "responsav": {"responsavel"}, "status": {"status"}, "prioridade": {"prioridade"}}
)

// ausenciaSemBase confere cada frase que afirma ausência contra o colhido; na dúvida, falha.
func ausenciaSemBase(texto string, c *colhido) []string {
	t := texto
	for _, f := range append(slices.Clone(c.recusas), FraseAcervo, FraseNomeNaoConfirmado, FraseAmbiguo) {
		t = strings.ReplaceAll(t, f, " ")
	}
	todo := normalizarLinhas(t)
	for _, f := range frases(todo) {
		if reEsquema.MatchString(f) {
			continue
		}
		ok := !ehAusencia(f) || ausenciaFechada(f, todo, c)
		switch {
		case !ok:
		case reCampoAusente.MatchString(f):
			ok = campoAusenteConfere(f, c)
		case reNaoAchado.MatchString(f):
			ok = naoAchadoConfere(f, c)
		case reZero.MatchString(f):
			ok = zeroConfere(f, c)
		case reNaoExisteValor.MatchString(f):
			ok = naoAchadoConfere(f, c)
		}
		if !ok {
			return []string{FalhaAusenciaSemBase}
		}
	}
	return nil
}

// idsCitados: os IDs devolvidos ou pedidos que a frase cita, e os de cara de ID depois de "tarefa", "a", "o".
func idsCitados(f string, c *colhido) []string {
	var ids []string
	for _, fo := range c.fontes {
		for _, id := range append(slices.Clone(fo.ids), fo.itens...) {
			if n := normalizar(id); n != "" && semPalavra(f, n) != f && !slices.Contains(ids, n) {
				ids = append(ids, n)
			}
		}
	}
	for _, m := range reIDCitado.FindAllStringSubmatch(f, -1) {
		if !slices.Contains(ids, m[1]) {
			ids = append(ids, m[1])
		}
	}
	return ids
}

// naoAchadoConfere: o ID dito não localizado foi pedido por ID e não veio; sem ID, alguma consulta veio vazia ou
// deixou um ID pedido de fora, valores_dos_filtros não trouxe o valor dito (valores_lidos.go), ou o módulo recusou
// o nome com "Sem informação:".
func naoAchadoConfere(f string, c *colhido) bool {
	ids := idsCitados(f, c)
	for _, id := range ids {
		if c.itemDe(id) != nil || !c.pedidoPorID(id) {
			return false
		}
	}
	return len(ids) > 0 || c.consultaVazia() || valoresSustentamAusencia(f, c) || slices.ContainsFunc(c.fontes, func(fo fonte) bool {
		return slices.ContainsFunc(fo.ids, func(id string) bool { return c.itemDe(normalizar(id)) == nil })
	}) || slices.ContainsFunc(c.recusas, func(r string) bool { return strings.HasPrefix(r, PrefixoSemInformacao) })
}

func (c *colhido) pedidoPorID(id string) bool {
	return slices.ContainsFunc(c.fontes, func(fo fonte) bool {
		return slices.ContainsFunc(fo.ids, func(x string) bool { return normalizar(x) == id })
	})
}

// consultaVazia: alguma consulta devolveu total 0 (ou nenhum item, sem total).
func (c *colhido) consultaVazia() bool {
	return slices.ContainsFunc(c.fontes, func(fo fonte) bool {
		return (fo.total != nil && *fo.total == 0) || (fo.total == nil && fo.ferramenta == ListarRegistros.Nome && len(fo.itens) == 0)
	})
}

// zeroConfere: "nenhuma tarefa" pede uma consulta que veio vazia e nenhum grupo citado na frase com total.
func zeroConfere(f string, c *colhido) bool {
	if outrosGruposConferem(f, c) {
		return true
	}
	if !c.consultaVazia() {
		return false
	}
	for _, fo := range c.fontes {
		for _, g := range gruposDaFonte(fo) {
			if r := normalizar(g.Rotulo); g.Total > 0 && len([]rune(r)) >= 4 && semPalavra(f, r) != f {
				return false
			}
		}
	}
	return true
}

type grupoLido struct {
	Chave  *string `json:"chave"`
	Rotulo string  `json:"rotulo"`
	Total  int     `json:"total"`
}

func gruposDaFonte(fo fonte) []grupoLido {
	var r struct {
		Grupos []grupoLido `json:"grupos"`
	}
	_ = json.Unmarshal(fo.dado, &r) // já lido por anotarFonte; sem grupos, a lista fica vazia
	return r.Grupos
}

var reDataDe = regexp.MustCompile(`\bdatas? (?:de|do|da) (\w+)`)

// campoAusenteConfere: o campo dito vazio tem chave no ClickUp e está vazio em cada ID citado (que veio); sem ID,
// em todo item devolvido, um agrupamento ou um filtro pelo campo trouxe a lacuna, ou valores_dos_filtros da base dita
// não trouxe valor nenhum no campo.
func campoAusenteConfere(f string, c *colhido) bool {
	campo := campoDaFrase(f)
	chaves := chavesDoCampo(campo)
	if strings.HasPrefix(campo, "data") {
		chaves = slices.Concat(chavesDoPrazo, chavesDoInicio)
	}
	if len(chaves) == 0 {
		return false
	}
	vazio := func(item map[string]bool) bool {
		return item != nil && !slices.ContainsFunc(chaves, func(k string) bool { return item[k] })
	}
	if ids := idsCitados(f, c); len(ids) > 0 {
		return !slices.ContainsFunc(ids, func(id string) bool { return !vazio(c.itemDe(id)) })
	}
	if c.lacunaDe(campo, f) || valoresSemCampo(campo, f, c) {
		return true
	}
	itens := 0
	for _, fo := range c.fontes {
		for _, item := range fo.preenchidos {
			if itens++; !vazio(item) {
				return false
			}
		}
	}
	return itens > 0
}

// campoDaFrase: o primeiro campo citado na ausência; "data de início" é o início.
func campoDaFrase(f string) string {
	m := reCampoAusente.FindStringSubmatch(f)
	campo := ""
	for _, s := range m[1:] {
		if s != "" {
			campo = s
			break
		}
	}
	if d := reDataDe.FindStringSubmatch(f); strings.HasPrefix(campo, "data") && d != nil {
		return d[1]
	}
	return campo
}

// filtrosDaLacuna: o filtro de situação cujo valor de lacuna sustenta "sem prazo" ou "sem responsável" sem ID citado.
var filtrosDaLacuna = map[string][]string{"prazo": {"situacaoPrazo"}, "vencimento": {"situacaoPrazo"}, "data": {"situacaoPrazo"},
	"responsav": {"situacaoResponsaveis"}}

// lacunaDe: um agrupamento pelo campo trouxe o grupo de lacuna (nulo, lista vazia, sem data) com total, ou um filtro
// de situação pelo campo pediu a lacuna no valor da própria chave (situacaoPrazo, situacaoResponsaveis: nulo,
// texto_nao_data, lista_vazia) com total maior que 0 se a frase afirma a lacuna e 0 se a nega, e a fonte fala do
// recorte da frase (conferir_recorte.go).
func (c *colhido) lacunaDe(campo, f string) bool {
	var dims, filtros []string
	nega := reZero.MatchString(f) || reNaoAchado.MatchString(f)
	for nome, ds := range dimensoesDoCampo {
		if strings.HasPrefix(campo, nome) {
			dims, filtros = ds, filtrosDaLacuna[nome]
		}
	}
	return slices.ContainsFunc(c.fontes, func(fo fonte) bool {
		fs := filtrosLidos(fo)
		pediu := slices.ContainsFunc(filtros, func(k string) bool {
			return slices.ContainsFunc(fs[k], func(v string) bool { return slices.Contains(valoresDeLacuna, v) })
		})
		pediu = pediu && fo.total != nil && (*fo.total == 0) == nega
		agrupou := !nega && slices.Contains(dims, fo.agrupado) && slices.ContainsFunc(gruposDaFonte(fo), func(g grupoLido) bool {
			return g.Total > 0 && (g.Chave == nil || *g.Chave == "nulo" || *g.Chave == "texto_nao_data")
		})
		return (pediu || agrupou) && recorteConfere(f, c.pergunta, fo, false, slices.Concat(filtros, dims)...)
	})
}

// valoresDeLacuna: o valor do filtro de situação que pede a lacuna do campo.
var valoresDeLacuna = []string{"nulo", "texto_nao_data", "lista_vazia"}

// outrosGruposConferem: "não há tarefas dela em outros status" vale quando uma contagem agrupada pela dimensão dita
// veio com total (os grupos devolvidos são todos os que há) e filtrada pelo recorte de que a frase fala.
func outrosGruposConferem(f string, c *colhido) bool {
	if !strings.Contains(f, " outr") {
		return false
	}
	return slices.ContainsFunc(c.fontes, func(fo fonte) bool {
		d := strings.TrimSuffix(strings.ReplaceAll(fo.agrupado, "_", " "), "el")
		return d != "" && fo.total != nil && *fo.total > 0 && strings.Contains(f, d) && len(gruposDaFonte(fo)) > 0 &&
			recorteConfere(f, c.pergunta, fo, true, fo.agrupado)
	})
}

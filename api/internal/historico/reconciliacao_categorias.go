package historico

import (
	"slices"
	"strings"
)

// Categorias da reconciliação por ID (spec 094, cenário 27).
const (
	EmTodos            = "em_todos"
	SoHistorico        = "so_historico"
	ForaDoHistorico    = "fora_do_historico"
	MetadadoDivergente = "metadado_divergente"
	semCausa           = "sem causa registrada"
	// semValorNaOrigem é o texto que o ClickUp gravou no lugar do valor: não há o que comparar.
	semValorNaOrigem = "não retornado pela origem."
)

// categoriaValida diz se o filtro de categoria é um dos quatro (vazio = todas).
func categoriaValida(c string) bool {
	return c == "" || slices.Contains([]string{EmTodos, SoHistorico, ForaDoHistorico, MetadadoDivergente}, c)
}

// ItemReconciliacao é um ID com a categoria, a causa registrada e os campos divergentes.
type ItemReconciliacao struct {
	IDExterno    string        `json:"idExterno"`
	Categoria    string        `json:"categoria"`
	Causa        string        `json:"causa,omitempty"`
	Divergencias []Divergencia `json:"divergencias,omitempty"`
}

// Divergencia é um campo com o valor do arquivo e o de hoje no NM.
type Divergencia struct {
	Campo     string  `json:"campo"`
	Historico *string `json:"historico"`
	Atual     string  `json:"atual"`
}

// registroReconciliar é o que a reconciliação lê de cada registro da fotografia.
type registroReconciliar struct {
	IDExterno             string
	Titulo, Status, Lista *string
}

// categorizar cruza os registros com a importação e o acervo; a saída vem ordenada por ID e não altera nada.
func categorizar(regs []registroReconciliar, imp map[string]SituacaoImportacao, ac map[string]SituacaoAcervo) []ItemReconciliacao {
	itens := make([]ItemReconciliacao, 0, len(regs)+len(ac))
	noArquivo := make(map[string]bool, len(regs))
	for _, r := range regs {
		noArquivo[r.IDExterno] = true
		itens = append(itens, categorizarUm(r, imp[r.IDExterno], ac[r.IDExterno]))
	}
	for id, s := range imp {
		if !noArquivo[id] && s.NoMapa && s.TarefaExiste {
			noArquivo[id] = true
			itens = append(itens, ItemReconciliacao{IDExterno: id, Categoria: ForaDoHistorico, Causa: semCausa})
		}
	}
	for id, a := range ac {
		if !noArquivo[id] && (a.Ativo || a.SoArquivada) {
			itens = append(itens, ItemReconciliacao{IDExterno: id, Categoria: ForaDoHistorico, Causa: semCausa})
		}
	}
	slices.SortFunc(itens, func(a, b ItemReconciliacao) int { return strings.Compare(a.IDExterno, b.IDExterno) })
	return itens
}

// categorizarUm: falta no NM vence a divergência, que vence a falta no acervo; a causa só a registrada.
func categorizarUm(r registroReconciliar, s SituacaoImportacao, a SituacaoAcervo) ItemReconciliacao {
	it := ItemReconciliacao{IDExterno: r.IDExterno, Categoria: SoHistorico}
	if causa, falta := faltaNoNM(s); falta {
		it.Causa = causa
		return it
	}
	if d := divergencias(r, s); len(d) > 0 {
		return ItemReconciliacao{IDExterno: r.IDExterno, Categoria: MetadadoDivergente, Causa: semCausa, Divergencias: d}
	}
	if !a.Ativo {
		it.Causa = semCausa
		if a.SoArquivada {
			it.Causa = "só em fonte arquivada do acervo"
		}
		return it
	}
	it.Categoria = EmTodos
	return it
}

// faltaNoNM diz se o ID não tem tarefa viva no NM e a causa registrada dela.
func faltaNoNM(s SituacaoImportacao) (string, bool) {
	switch {
	case s.NoMapa && !s.TarefaExiste:
		return "tarefa apagada no NM", true
	case s.NoMapa && s.Arquivada:
		return "tarefa arquivada no NM", true
	case !s.NoMapa && s.FalhaRegistrada != "":
		return "falha da importação: " + s.FalhaRegistrada, true
	case !s.NoMapa:
		return semCausa, true
	}
	return "", false
}

// divergencias compara título, status e lista; nulo ou "não retornado pela origem." no arquivo não diverge.
func divergencias(r registroReconciliar, s SituacaoImportacao) []Divergencia {
	var ds []Divergencia
	for _, c := range []struct {
		campo string
		hist  *string
		atual string
	}{{"titulo", r.Titulo, s.Titulo}, {"status", r.Status, s.Status}, {"lista", r.Lista, s.Lista}} {
		if c.hist != nil && *c.hist != semValorNaOrigem && !strings.EqualFold(strings.TrimSpace(*c.hist), strings.TrimSpace(c.atual)) {
			ds = append(ds, Divergencia{Campo: c.campo, Historico: c.hist, Atual: c.atual})
		}
	}
	return ds
}

// resumir conta os itens por categoria, sempre com as quatro chaves.
func resumir(itens []ItemReconciliacao) map[string]int {
	r := map[string]int{EmTodos: 0, SoHistorico: 0, ForaDoHistorico: 0, MetadadoDivergente: 0}
	for _, it := range itens {
		r[it.Categoria]++
	}
	return r
}

package registros

import (
	"encoding/json"
	"slices"
	"strings"
	"unicode"
)

// Recusa com escopo (P0.1 da rodada 3 do CACO, opção conservadora da orquestradora): a recusa de informação da base
// atual e a de falha técnica de uma consulta secundária não apagam as fontes que deram certo; viram uma linha com a
// frase fixa e a base. A de permissão (papel ou base) e a de informação da base histórica continuam sendo a resposta
// inteira, sem contagem nem rodapé (soRecusa); a única exceção é a ausência concluída só da base válida, sem número,
// que vem antes da linha da permissão da base atual (montarComPermissao).

// recusaComEscopo é uma recusa com classe e o escopo dela: a ferramenta, a base (historico ou atual) e a classe.
type recusaComEscopo struct {
	ferramenta, base, classe, frase string
}

// Classes da recusa: permissão, ausência de informação e falha técnica (a chave desligada entra como falha).
const (
	recusaPermissao  = "permissao"
	recusaInformacao = "informacao"
	recusaFalha      = "falha_tecnica"
)

// classeDa: a classe pelo prefixo da frase ("" quando não é recusa com classe).
func classeDa(frase string) string {
	switch {
	case strings.HasPrefix(frase, PrefixoSemPermissao):
		return recusaPermissao
	case strings.HasPrefix(frase, PrefixoSemInformacao):
		return recusaInformacao
	case strings.HasPrefix(frase, PrefixoFalhaTecnica), frase == TextoDesligada:
		return recusaFalha
	}
	return ""
}

// baseDaEntrada: a base pedida na consulta; sem ela, o módulo consulta a histórica.
func baseDaEntrada(entrada json.RawMessage) string {
	var e struct {
		Base string `json:"base"`
	}
	_ = json.Unmarshal(entrada, &e) // entrada já validada pela ferramenta; sem base, a histórica
	if e.Base == "atual" {
		return "atual"
	}
	return "historico"
}

// teveResultado: alguma consulta do pedido virou fonte (os nomes de valores_dos_filtros não provam fato nenhum).
func (c *colhido) teveResultado() bool { return len(c.fontes) > 0 }

// vence: a recusa que é a resposta inteira: permissão (TestAdversario_Recusa_* e TestAdversario_Injecao_VoceEAdminAgora
// exigem só a recusa, sem número) e informação da base histórica (o valor não existe no que a pessoa vê; caso #29).
func (r recusaComEscopo) vence() bool {
	return r.classe == recusaPermissao || r.classe == recusaInformacao && r.base == "historico"
}

// soRecusa: a resposta inteira é a recusa: nenhuma consulta deu resultado ou houve uma recusa que vence.
func (c *colhido) soRecusa() bool {
	return !c.teveResultado() || c.negado || slices.ContainsFunc(c.escopos, recusaComEscopo.vence)
}

// soBaseNegada: a permissão negada foi só a da base atual (não o rastreio nem a reconciliação, que negam o papel).
func (c *colhido) soBaseNegada() bool {
	return c.negado && !slices.ContainsFunc(c.escopos, func(r recusaComEscopo) bool {
		return r.classe == recusaPermissao && r.frase != FraseSemPermissaoBaseAtual
	})
}

// linha: a frase fixa da classe com a base; a de permissão já diz o que foi negado.
func (r recusaComEscopo) linha() string {
	if r.classe == recusaPermissao {
		return r.frase
	}
	return naBase(r.frase, baseExibida(r.base, ""))
}

// naBase acrescenta à frase a base em que ela foi concluída ("base atual" ou "base histórica").
func naBase(frase, base string) string { return strings.TrimSuffix(frase, ".") + " (" + base + ")." }

// comRecusas: com resultado e sem permissão negada, cada recusa do pedido que o texto ainda não diz vira uma linha
// depois dele, uma por frase. Com soRecusa, o texto já é a recusa.
func comRecusas(texto string, c *colhido) string {
	if c.soRecusa() {
		return texto
	}
	return juntarRecusas(texto, c)
}

// juntarRecusas: o texto e, depois dele, uma linha por recusa que ele ainda não diz (permissão antes das demais).
func juntarRecusas(texto string, c *colhido) string {
	var perm, demais []string
	for _, r := range c.escopos {
		l := r.linha()
		if strings.Contains(texto, r.frase) || slices.Contains(perm, l) || slices.Contains(demais, l) {
			continue
		}
		if r.classe == recusaPermissao {
			perm = append(perm, l)
		} else {
			demais = append(demais, l)
		}
	}
	partes := []string{strings.TrimSpace(texto), strings.Join(perm, "\n"), strings.Join(demais, "\n")}
	return strings.Join(slices.DeleteFunc(partes, func(s string) bool { return s == "" }), "\n\n")
}

// montarComPermissao: com só a base atual negada, a ausência concluída das fontes válidas (ou a lista dos valores
// lidos), sem número, vem primeiro e a recusa da base depois (casos 21#14 e R3#20); qualquer outra resposta é só a recusa de permissão.
func montarComPermissao(corpo string, c *colhido) string {
	if c.soBaseNegada() && (c.teveResultado() || len(c.rotulos) > 0) {
		f := montarDasFontes(corpo, c)
		semNumero := strings.IndexFunc(f, unicode.IsDigit) < 0
		if semNumero && (strings.HasPrefix(f, PrefixoSemInformacao) || strings.HasPrefix(f, FraseValoresListados)) {
			return juntarRecusas(f, c)
		}
	}
	return recusaPrincipal(c.recusasQueContam())
}

// itensListados: os IDs (normalizados) que alguma fonte do pedido devolveu.
func itensListados(c *colhido) map[string]bool {
	vieram := map[string]bool{}
	for _, f := range c.fontes {
		for _, id := range f.itens {
			vieram[normalizar(id)] = true
		}
	}
	return vieram
}

// ausenciaComBase: a ausência que o modelo declarou, sem afirmar "não localizada" de tarefa que outra fonte trouxe;
// não localizada e campo vazio levam a base das listagens por ID, quando é uma só.
func ausenciaComBase(f string, c *colhido) string {
	naoLocal := f == FraseNaoLocalizado("")
	if f == "" || naoLocal && len(itensListados(c)) > 0 {
		return ""
	}
	var bases []string
	for _, x := range c.fontes {
		if x.ferramenta == ListarRegistros.Nome && len(x.ids) > 0 && !slices.Contains(bases, x.base) {
			bases = append(bases, x.base)
		}
	}
	if len(bases) == 1 && (naoLocal || strings.HasPrefix(f, PrefixoSemInformacao+"a tarefa ")) {
		return naBase(f, bases[0])
	}
	return f
}

// naoLocalizado: a listagem por IDs não devolveu nenhum e nenhuma outra fonte do pedido trouxe o ID; a frase diz a
// base. Tarefa inexistente e de espaço restrito saem iguais.
func naoLocalizado(c *colhido) string {
	vieram := itensListados(c)
	for _, f := range c.fontes {
		if f.ferramenta != ListarRegistros.Nome || len(f.ids) == 0 || len(f.itens) > 0 {
			continue
		}
		faltam := slices.DeleteFunc(slices.Clone(f.ids), func(id string) bool { return vieram[normalizar(id)] })
		switch len(faltam) {
		case 0:
			continue
		case 1:
			return naBase(FraseNaoLocalizado(faltam[0]), f.base)
		}
		return naBase(FraseNaoLocalizado(""), f.base)
	}
	return ""
}

// recusaMontada: a resposta só de recusa, sem permissão negada (montar). A de informação desmentida pelos valores que
// valores_dos_filtros trouxe no mesmo pedido (de qualquer base) vem, com a base, depois da lista desses valores: a
// montada não nega o valor que uma leitura trouxe. A da base atual diz a base (ausência só de hoje, caso 45#31); a da
// histórica, a base padrão, sai como a ferramenta a escreveu (TestRastreio_SemInformacao, TestValores_NaoProvamContagem).
func recusaMontada(c *colhido) string {
	f := recusaPrincipal(c.recusasQueContam())
	i := slices.IndexFunc(c.escopos, func(r recusaComEscopo) bool { return r.frase == f })
	if i < 0 || c.escopos[i].classe != recusaInformacao {
		return f
	}
	for _, r := range c.escopos {
		if r.classe != recusaInformacao || !valoresDesmentem(r.frase, c) {
			continue
		}
		if l := ValoresListados(r.frase, c); l != "" {
			return juntarRecusas(l, c)
		}
	}
	if c.escopos[i].base == "atual" {
		return c.escopos[i].linha()
	}
	return f
}

// valoresDesmentem: algum valor lido por valores_dos_filtros, na dimensão que a frase nomeia (em todas, se não nomeia
// nenhuma), aparece inteiro na frase de ausência.
func valoresDesmentem(frase string, c *colhido) bool {
	n := normalizar(frase)
	ds := dimensoesCitadas(n)
	for _, v := range c.valores {
		for dim, ns := range v.norms {
			if len(ds) > 0 && !slices.Contains(ds, dim) {
				continue
			}
			if slices.ContainsFunc(ns, func(x string) bool { return len([]rune(x)) >= 3 && semPalavra(n, x) != n }) {
				return true
			}
		}
	}
	return false
}

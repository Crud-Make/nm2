package fatos

import (
	"strconv"
	"strings"
)

func (f *formatador) contagem() []Fato {
	if len(f.e.Grupos) > 0 {
		return []Fato{f.fato(FatoGrupos, f.grupos())}
	}
	if f.e.Total == nil {
		return nil
	}
	return []Fato{f.fato(FatoContagem, f.total(*f.e.Total))}
}

// total é a frase da contagem simples, com a base e os filtros. Sem filtro, diz que é o total geral: um total da base
// inteira não pode parecer a resposta de uma pergunta com recorte.
func (f *formatador) total(n int) string {
	if f.semFiltro() {
		return f.naBase("com a base inteira e nenhum filtro aplicado, o total geral é de " + f.ent.quantos(n) + ".")
	}
	q := f.ent.quantos(n) + f.filtros()
	b := f.base()
	if b == "" {
		return f.forma(FatoContagem, "Há "+q+".", "O total é de "+q+".", "Contei "+q+".")
	}
	return f.forma(FatoContagem,
		f.naBase("há "+q+"."),
		f.naBase("o total é de "+q+"."),
		"Contei "+q+" "+b+".")
}

// grupos escreve o cabeçalho, uma linha por grupo, o total e o aviso do multiValor.
func (f *formatador) grupos() string {
	dim := f.v.termoDe(f.v.Dimensoes, f.e.Agrupamento)
	plural := f.ent.Plural + f.filtros()
	cab := f.forma(FatoGrupos,
		maiuscula(plural)+f.espBase()+", por "+dim.Singular+":",
		f.naBase(plural+" por "+dim.Singular+":"))
	linhas := []string{cab}
	for _, g := range f.e.Grupos {
		linhas = append(linhas, "- "+rotuloGrupo(g, dim)+": "+strconv.Itoa(g.Total))
	}
	if f.e.Total != nil {
		n := *f.e.Total
		t := "Total: " + f.ent.quantos(n) + " " + f.ent.g("distinto", "distinta")
		if n != 1 {
			t += "s"
		}
		t += "."
		if f.e.MultiValor {
			t += " " + maiuscula(f.ent.um()) + " " + f.ent.Singular + " com mais de " + dim.um() + " " + dim.Singular +
				" conta em cada " + dim.um() + "."
		}
		linhas = append(linhas, t)
	}
	return strings.Join(linhas, "\n")
}

// rotuloGrupo: o rótulo que o domínio deu (o do caminho antigo, ex.: "(nulo)"); grupo especial sem rótulo ganha o
// nome pelo estado, e o nulo não se confunde com o vazio.
func rotuloGrupo(g Grupo, dim termo) string {
	if r := limpo(g.Rotulo, maxValor); r != "" {
		return r
	}
	switch g.Especial {
	case EstadoNulo:
		return "sem " + dim.Singular + " (campo nulo)"
	case EstadoListaVazia:
		return "sem " + dim.Singular + " (lista vazia)"
	case EstadoTextoNaoData:
		return dim.Singular + " em texto que não é data"
	}
	return "(rótulo em branco)"
}

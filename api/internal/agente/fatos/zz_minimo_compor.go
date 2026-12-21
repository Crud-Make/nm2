package fatos

// MÍNIMO PARA COMPILAR (p2-ligacao): substituído na integração por formatar_*.go e compor.go dos donos. Apagar.

import (
	"fmt"
	"strings"
)

// Opcoes da composição.
type Opcoes struct {
	Admin    bool
	Semente  string
	Formatar func(Evidencia, []string) []Fato
}

// Formatar escreve um fato por evidência.
func Formatar(e Evidencia, _ []string, v Vocabulario, _ string) []Fato {
	switch {
	case e.Recusa != nil:
		return []Fato{{Fonte: e.N, Tipo: TipoRecusa, Texto: e.Recusa.Frase}}
	case e.Total != nil:
		return []Fato{{Fonte: e.N, Tipo: TipoContagem, Texto: fmt.Sprintf("%d %s %s.", *e.Total, v.Entidade.Plural, v.Bases[e.Base])}}
	}
	return nil
}

// Compor junta os fatos das fontes escolhidas (todas, sem resposta) e o rodapé.
func Compor(evs []Evidencia, r *Resposta, _ Vocabulario, o Opcoes) (string, []Anotacao) {
	var linhas, fontes []string
	var campos []string
	ns := make([]int, 0, len(evs))
	for _, e := range evs {
		ns = append(ns, e.N)
	}
	if r != nil {
		ns, campos = r.Fontes, r.Campos
	}
	for _, n := range ns {
		e := evs[n-1]
		for _, f := range o.Formatar(e, campos) {
			linhas = append(linhas, fmt.Sprintf("%s [%d]", f.Texto, f.Fonte))
		}
		if e.Recusa == nil {
			fontes = append(fontes, fmt.Sprintf("[%d] %s · base %s", e.N, e.Ferramenta, e.Base))
		}
	}
	if len(fontes) > 0 {
		linhas = append(linhas, "Fontes:\n"+strings.Join(fontes, "\n"))
	}
	return strings.Join(linhas, "\n"), nil
}

package registros

import (
	"encoding/json"
	"slices"
	"strings"
)

// valoresLidos é um resultado de valores_dos_filtros (P0.2, Thiago, 20/12/2026): os VALORES de cada dimensão, só do
// que a identidade vê, provam existência e ausência daquele valor naquela dimensão e base; os NÚMEROS não provam
// contagem (decisão 035, item 5) e não são guardados aqui.
type valoresLidos struct {
	base  string              // "historico" ou "atual"
	dims  map[string][]string // valores como vieram, sem o nulo
	norms map[string][]string // os mesmos, normalizados
}

// dimensoesDosValores: a dimensão de valores_dos_filtros, a palavra (normalizada, pelo começo) que a nomeia numa
// frase e o rótulo na lista montada. As situações (responsáveis, prazo) são lacunas, não valores ditos.
var dimensoesDosValores = []struct{ dim, palavra, rotulo string }{
	{"espacos", "espaco", "Espaços"}, {"pastas", "pasta", "Pastas"}, {"listas", "lista", "Listas"},
	{"status", "status", "Status"}, {"prioridades", "prioridade", "Prioridades"}, {"responsaveis", "responsav", "Responsáveis"},
}

// anotarValores guarda os valores de um resultado de valores_dos_filtros (a base vem da entrada; vazia é a histórica).
func (c *colhido) anotarValores(entrada json.RawMessage, conteudo string) {
	var e struct {
		Base string `json:"base"`
	}
	_ = json.Unmarshal(entrada, &e) // entrada já validada pela ferramenta
	var r struct {
		Dimensoes map[string][]struct {
			Valor *string `json:"valor"`
		} `json:"dimensoes"`
	}
	if json.Unmarshal([]byte(conteudo), &r) != nil || r.Dimensoes == nil {
		return
	}
	v := valoresLidos{base: e.Base, dims: map[string][]string{}, norms: map[string][]string{}}
	if v.base == "" {
		v.base = "historico"
	}
	for dim, vs := range r.Dimensoes {
		for _, x := range vs {
			if x.Valor != nil && strings.TrimSpace(*x.Valor) != "" {
				v.dims[dim], v.norms[dim] = append(v.dims[dim], *x.Valor), append(v.norms[dim], normalizar(*x.Valor))
			}
		}
	}
	c.valores = append(c.valores, v)
}

// dimensoesCitadas: as dimensões de valores_dos_filtros que a frase (normalizada) nomeia.
func dimensoesCitadas(f string) []string {
	var ds []string
	for _, d := range dimensoesDosValores {
		if strings.Contains(f, d.palavra) {
			ds = append(ds, d.dim)
		}
	}
	return ds
}

// valoresSustentamAusencia: "não há a lista X" sem ID citado vale quando houve valores_dos_filtros, a frase nomeia
// uma dimensão dele e não cita inteiro nenhum valor devolvido em dimensão nenhuma (o valor que veio desmente).
func valoresSustentamAusencia(f string, c *colhido) bool {
	ds := dimensoesCitadas(f)
	if len(c.valores) == 0 || len(ds) == 0 {
		return false
	}
	for _, v := range c.valores {
		for _, ns := range v.norms {
			if slices.ContainsFunc(ns, func(n string) bool { return len([]rune(n)) >= 3 && semPalavra(f, n) != f }) {
				return false
			}
		}
	}
	return true
}

// valoresSemCampo: "a base atual não trouxe nenhum responsável" vale quando a leitura de valores da base citada
// (ou de toda base lida, se a frase não cita uma) não trouxe valor nenhum na dimensão do campo.
func valoresSemCampo(campo, f string, c *colhido) bool {
	i := slices.IndexFunc(dimensoesDosValores, func(d struct{ dim, palavra, rotulo string }) bool {
		return strings.HasPrefix(campo, d.palavra)
	})
	if i < 0 {
		return false
	}
	lidas := 0
	for _, v := range c.valores {
		if baseCitada(f) != "" && baseCitada(f) != v.base {
			continue
		}
		if lidas++; len(v.dims[dimensoesDosValores[i].dim]) > 0 {
			return false
		}
	}
	return lidas > 0
}

func baseCitada(f string) string {
	switch {
	case strings.Contains(f, "base atual"), strings.Contains(f, "hoje"):
		return "atual"
	case strings.Contains(f, "histor"), strings.Contains(f, "fotografia"):
		return "historico"
	}
	return ""
}

// ValoresListados é a resposta montada quando só veio valores_dos_filtros (para montar.go): os valores de cada
// dimensão que o texto do modelo cita (de todas, se não cita nenhuma), por base, sem contagem e sem dizer ausência.
// "" quando não houve leitura de valores com algum valor. Valores ecoáveis só (devolver.go).
func ValoresListados(texto string, c *colhido) string {
	ds := dimensoesCitadas(normalizar(texto))
	var linhas []string
	for _, v := range c.valores {
		for _, d := range dimensoesDosValores {
			if len(ds) > 0 && !slices.Contains(ds, d.dim) {
				continue
			}
			var vs []string
			for _, x := range v.dims[d.dim] {
				if e := ecoado(x, ""); e != "" && !slices.Contains(vs, e) {
					vs = append(vs, e)
				}
			}
			l := "- " + d.rotulo + " (" + baseExibida(v.base, v.base) + "): " + strings.Join(vs, "; ")
			if len(vs) > 0 && !slices.Contains(linhas, l) { // a mesma leitura repetida não duplica a linha
				linhas = append(linhas, l)
			}
		}
	}
	if len(linhas) == 0 {
		return ""
	}
	return FraseValoresListados + "\n" + strings.Join(linhas, "\n")
}

// FraseValoresListados abre a lista de valores: o nome existe nos registros; a contagem pede o nome exato.
const FraseValoresListados = "Encontrei estes valores nos registros que você pode ver (sem contagem; diga o nome exato para eu contar):"

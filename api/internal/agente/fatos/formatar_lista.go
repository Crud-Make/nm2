package fatos

import (
	"slices"
	"strings"
	"time"
)

// fusoBrasilia é fixo em -03:00, o mesmo de registros e historico: a base de fusos de America/Sao_Paulo teria horário
// de verão até 2019 e daria uma hora diferente da que o módulo filtrou.
var fusoBrasilia = time.FixedZone("BRT", -3*60*60)

// CampoSoIdentificacao é o campo que, pedido sozinho, faz cada item sair só com a linha de identificação.
const CampoSoIdentificacao = "_identificacao"

func (f *formatador) lista(campos []string) []Fato {
	switch {
	case len(f.e.Itens) > 0 && len(campos) == 1 && campos[0] == CampoSoIdentificacao:
		return f.soIdentificacao()
	case len(f.e.Itens) == 1 && len(campos) > 0 && f.pedidoPorID():
		return f.camposDoItem(f.e.Itens[0], campos)
	case len(f.e.Itens) == 0:
		if len(f.e.Lacunas) > 0 || f.e.Total == nil {
			return nil
		}
		return []Fato{f.fato(FatoContagem, f.total(*f.e.Total))}
	}
	return []Fato{f.fato(FatoLista, f.textoLista(campos))}
}

// soIdentificacao escreve "Localizei a tarefa c07, “título”." por item, sem nenhum outro campo.
func (f *formatador) soIdentificacao() []Fato {
	fs := make([]Fato, 0, len(f.e.Itens))
	for _, it := range f.e.Itens {
		t := "Localizei " + f.registro(it.ID)
		if it.Titulo != nil {
			t += ", " + citar(*it.Titulo)
		}
		fs = append(fs, f.fato(FatoLista, t+"."))
	}
	return fs
}

// pedidoPorID: só a consulta de um registro pelo ID sai campo por campo; a lista filtrada que trouxe um item mantém o
// cabeçalho e o "Total:", que a pergunta pode ter pedido.
func (f *formatador) pedidoPorID() bool {
	if len(f.e.Filtros) == 0 {
		return false
	}
	for _, fl := range f.e.Filtros {
		if len(fl.Valores) == 0 || !f.soIDsDosItens(fl.Valores) {
			return false
		}
	}
	return true
}

// textoLista escreve o cabeçalho, um item por linha com só os campos pedidos e o total da evidência.
func (f *formatador) textoLista(campos []string) string {
	linhas := []string{f.cabecalhoLista()}
	for _, it := range f.e.Itens {
		l := "- " + limpo(it.ID, maxID)
		if it.Titulo != nil {
			l += " " + citar(*it.Titulo)
		}
		for _, c := range campos {
			l += " — " + f.naLinha(c, it.Campos[c])
		}
		linhas = append(linhas, l)
	}
	if f.e.Total != nil {
		t := "Total"
		if f.semFiltro() {
			t += " geral"
		}
		t += ": " + f.ent.quantos(*f.e.Total)
		if *f.e.Total > len(f.e.Itens) {
			t += "; aqui aparecem " + f.ent.quantos(len(f.e.Itens))
		}
		linhas = append(linhas, t+".")
	}
	return strings.Join(linhas, "\n")
}

// cabecalhoLista: sem filtro, diz que a lista é da base inteira, como o total geral da contagem.
func (f *formatador) cabecalhoLista() string {
	if f.semFiltro() {
		return f.naBase("com a base inteira e nenhum filtro aplicado, a lista geral de " + f.ent.Plural + " traz:")
	}
	plural := f.ent.Plural + f.filtros()
	return f.forma(FatoLista,
		maiuscula(plural)+f.espBase()+":",
		f.naBase(plural+":"),
		f.naBase("encontrei "+f.ent.g("estes", "estas")+" "+plural+":"))
}

// naLinha é um campo dentro da linha do item. Campo ausente do item é nao_retornado: a consulta não o trouxe, o que
// não prova ausência.
func (f *formatador) naLinha(chave string, c Campo) string {
	nome := f.v.termoDe(f.v.Campos, chave)
	switch c.Estado {
	case EstadoPreenchido:
		return f.preenchido(nome, c)
	case EstadoNulo:
		return "sem " + nome.Singular
	case EstadoListaVazia:
		return "sem " + nome.Singular + " (lista vazia)"
	case EstadoTextoNaoData:
		return nome.Singular + " em texto da origem: " + citar(texto(c)) + " (não é data)"
	case EstadoInexistente:
		return nome.Singular + " não existe neste registro"
	}
	return nome.Singular + " fora desta consulta"
}

func (f *formatador) preenchido(nome termo, c Campo) string {
	switch {
	case c.Instante != nil:
		return nome.Singular + " " + data(*c.Instante, c.ComHora)
	case len(c.Lista) > 0:
		return nome.forma(len(c.Lista)) + " " + juntar(c.Lista)
	}
	return nome.Singular + " " + limpo(texto(c), maxValor)
}

func texto(c Campo) string {
	if c.Texto == nil {
		return ""
	}
	return *c.Texto
}

// data escreve DD/MM/AAAA no horário de Brasília; a hora só quando a origem tem hora e não é meia-noite.
func data(t time.Time, comHora bool) string {
	l := t.In(fusoBrasilia)
	if !comHora || (l.Hour() == 0 && l.Minute() == 0) {
		return l.Format("02/01/2006")
	}
	return l.Format("02/01/2006") + " às " + l.Format("15:04") + " (horário de Brasília)"
}

// camposDoItem escreve um fato por campo pedido de um registro só; o título entra no primeiro.
func (f *formatador) camposDoItem(it Item, campos []string) []Fato {
	fs := make([]Fato, 0, len(campos))
	for i, chave := range campos {
		ref := f.registro(it.ID)
		if i == 0 && it.Titulo != nil {
			ref += ", " + citar(*it.Titulo) + ","
		}
		fs = append(fs, f.campoDoItem(it.ID, ref, chave, it.Campos[chave]))
	}
	return fs
}

// camposPresentes: sem os campos pedidos (fallback), os campos com valor que os itens trouxeram, em ordem fixa: os do
// vocabulário primeiro, depois os outros, cada grupo em ordem alfabética. Campo vazio, inexistente ou não trazido não
// entra: ausência de campo que ninguém pediu seria frase de ausência sem pedido (adversário IDQueExiste).
func camposPresentes(its []Item, v Vocabulario) []string {
	vistos := map[string]bool{}
	var doVoc, outros []string
	for _, it := range its {
		for k, c := range it.Campos {
			if vistos[k] || (c.Estado != EstadoPreenchido && c.Estado != EstadoTextoNaoData) {
				continue
			}
			vistos[k] = true
			if _, ok := v.Campos[k]; ok {
				doVoc = append(doVoc, k)
			} else {
				outros = append(outros, k)
			}
		}
	}
	slices.Sort(doVoc)
	slices.Sort(outros)
	return append(doVoc, outros...)
}

// soIDsDosItens: todos os valores são IDs de itens mostrados.
func (f *formatador) soIDsDosItens(vs []string) bool {
	if len(f.e.Itens) == 0 {
		return false
	}
	for _, x := range vs {
		if !slices.ContainsFunc(f.e.Itens, func(it Item) bool { return it.ID == x }) {
			return false
		}
	}
	return true
}

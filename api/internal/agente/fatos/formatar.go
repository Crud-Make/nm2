package fatos

import "strings"

// Tipos de fato que o formatador escreve.
const (
	FatoContagem     = "contagem"
	FatoGrupos       = "grupos"
	FatoLista        = "lista"
	FatoCampo        = "campo"
	FatoResponsavel  = "responsavel"
	FatoListaCampo   = "lista_campo"
	FatoPrazo        = "prazo"
	FatoData         = "data"
	FatoTextoNaoData = "texto_nao_data"
	FatoAusencia     = "ausencia"
	FatoRecusa       = "recusa"
	FatoAmbiguidade  = "ambiguidade"
	FatoValores      = "valores"
)

// Formatar escreve os fatos de uma evidência, sem o " [n]": cada fato tem Fonte = e.N. campos são os campos pedidos
// dos itens; semente escolhe a forma de cada template (mesma entrada, mesmo texto). Frase de ausência só sai de uma
// Lacuna ou de um Campo nulo, lista_vazia ou inexistente.
func Formatar(e Evidencia, campos []string, v Vocabulario, semente string) []Fato {
	f := &formatador{e: e, v: v, semente: semente, ent: v.entidade(e.Entidade), cobertas: map[string]bool{}}
	if e.Recusa != nil {
		return []Fato{f.recusa()}
	}
	var fs []Fato
	switch e.Tipo {
	case TipoContagem:
		fs = f.contagem()
	case TipoLista:
		if len(campos) == 0 {
			campos = camposPresentes(e.Itens, v)
		}
		fs = f.lista(campos)
	case TipoValores:
		fs = f.valores()
	case TipoAmbiguidade:
		fs = f.ambiguidade()
	case TipoReconcilia:
		fs = f.reconciliacao()
	}
	return append(fs, f.lacunas()...)
}

type formatador struct {
	e        Evidencia
	v        Vocabulario
	semente  string
	ent      termo
	cobertas map[string]bool // ID|campo já dito como ausência por um campo do item: a lacuna igual não se repete
}

func (f *formatador) fato(tipo, texto string) Fato {
	return Fato{Fonte: f.e.N, Tipo: tipo, Texto: texto}
}

// forma escolhe a variação do template pela semente e pelo tipo.
func (f *formatador) forma(tipo string, formas ...string) string {
	return escolher(f.semente, tipo, formas...)
}

// base é como o vocabulário diz a base ("na fotografia histórica"); base sem nome sai pela chave, nunca omitida.
func (f *formatador) base() string {
	if f.e.Base == "" {
		return ""
	}
	if b, ok := f.v.Bases[f.e.Base]; ok && b != "" {
		return b
	}
	return "na base " + limpo(f.e.Base, maxValor)
}

// espBase é a base precedida de espaço, ou nada.
func (f *formatador) espBase() string {
	if b := f.base(); b != "" {
		return " " + b
	}
	return ""
}

// naBase abre a frase pela base: "Na fotografia histórica, " + frase.
func (f *formatador) naBase(frase string) string {
	if b := f.base(); b != "" {
		return maiuscula(b) + ", " + frase
	}
	return maiuscula(frase)
}

// filtros diz os filtros em palavras: " com lista Trabalhista e status concluída ou em andamento". O filtro só de IDs
// dos itens mostrados sai: cada item já vem com o ID na própria linha, e o cabeçalho não repete o ID fora dela.
func (f *formatador) filtros() string {
	var ps []string
	for _, fl := range f.e.Filtros {
		if len(fl.Valores) == 0 || f.soIDsDosItens(fl.Valores) {
			continue
		}
		vs := make([]string, len(fl.Valores))
		for i, x := range fl.Valores {
			vs[i] = limpo(x, maxValor)
		}
		ps = append(ps, f.v.termoDe(f.v.Dimensoes, fl.Dimensao).Singular+" "+strings.Join(vs, " ou "))
	}
	if len(ps) == 0 {
		return ""
	}
	return " com " + juntarCru(ps)
}

// semFiltro: a consulta não recortou nada, e o fato precisa dizer que é a base inteira.
func (f *formatador) semFiltro() bool {
	for _, fl := range f.e.Filtros {
		if len(fl.Valores) > 0 {
			return false
		}
	}
	return true
}

func juntarCru(ps []string) string {
	if len(ps) == 1 {
		return ps[0]
	}
	return strings.Join(ps[:len(ps)-1], ", ") + " e " + ps[len(ps)-1]
}

// registro diz "a tarefa c07" (artigo pela entidade).
func (f *formatador) registro(id string) string {
	if id == "" {
		return f.ent.o() + " " + f.ent.Singular + " " + f.ent.g("pedido", "pedida")
	}
	return f.ent.o() + " " + f.ent.Singular + " " + limpo(id, maxID)
}

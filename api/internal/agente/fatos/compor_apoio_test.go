package fatos

import (
	"fmt"
	"strconv"
	"strings"
	"testing"
	"time"
)

// Dados sintéticos no espírito de registros/ambiente_db_test.go; frases de recusa do domínio só como texto de teste.
const (
	cpFraseNegadaAtual = "Sem permissão: a base atual só pode ser consultada por administradores. A base histórica continua disponível."
	cpFraseRastreio    = "Sem permissão: o rastreio da fotografia é só para administradores."
	cpFraseFalha       = "Falha técnica: a consulta não respondeu; tente de novo."
	cpShaFoto          = "9e1f0c2a7b3d55aa11bb22cc33dd44ee55ff66aa77bb88cc99dd00ee11ff2233"
	cpAssinatura1      = "a1b2c3d4e5f6a7b8c9d0"
)

var cpVocabTeste = Vocabulario{
	Dominio:   "teste",
	Entidade:  Nome{Singular: "tarefa", Plural: "tarefas"},
	Bases:     map[string]string{"historico": "na fotografia histórica", "atual": "na base atual"},
	NomesBase: map[string]string{"historico": "base histórica", "atual": "base atual"},
}

// formatarFalso devolve um texto simples por tipo e guarda os campos pedidos; o Formatar de verdade é de outro arquivo.
type cpFormatarFalso struct{ campos map[int][]string }

func (f *cpFormatarFalso) formatar(e Evidencia, campos []string) []Fato {
	if f.campos == nil {
		f.campos = map[int][]string{}
	}
	f.campos[e.N] = campos
	switch {
	case e.Recusa != nil:
		return []Fato{{Fonte: e.N, Tipo: TipoRecusa, Texto: e.Recusa.Frase}}
	case e.Tipo == TipoAmbiguidade:
		return []Fato{{Fonte: e.N, Tipo: TipoAmbiguidade, Texto: "Encontrei mais de um valor: " + strings.Join(e.Candidatos, " e ") + ".\nQual deles?"}}
	case e.Tipo == TipoValores:
		return []Fato{{Fonte: e.N, Tipo: "valores", Texto: "Os nomes são: " + strings.Join(e.Valores[0].Valores, " e ") + "."}}
	case len(e.Lacunas) > 0:
		return []Fato{{Fonte: e.N, Tipo: "ausencia", Texto: "Sem informação: " + e.Lacunas[0].Valor + " não aparece " + cpVocabTeste.Bases[e.Base] + "."}}
	case len(e.Grupos) > 0:
		linhas := []string{"Por " + e.Agrupamento + " " + cpVocabTeste.Bases[e.Base] + ":"}
		for _, g := range e.Grupos {
			linhas = append(linhas, fmt.Sprintf("- %s: %d", g.Rotulo, g.Total))
		}
		return []Fato{{Fonte: e.N, Tipo: "grupos", Texto: strings.Join(append(linhas, fmt.Sprintf("Total: %d tarefas.", *e.Total)), "\n")}}
	case e.Tipo == TipoLista:
		linhas := []string{"Tarefas " + cpVocabTeste.Bases[e.Base] + ":"}
		for _, it := range e.Itens {
			linhas = append(linhas, "- "+it.ID)
		}
		return []Fato{{Fonte: e.N, Tipo: "lista", Texto: strings.Join(linhas, "\n")}}
	}
	return []Fato{{Fonte: e.N, Tipo: "contagem", Texto: fmt.Sprintf("%s há %d tarefas.", cpVocabTeste.Bases[e.Base], *e.Total)}}
}

func cpOpcoes(admin bool) (Opcoes, *cpFormatarFalso) {
	f := &cpFormatarFalso{}
	return Opcoes{Admin: admin, Semente: "pedido", Formatar: f.formatar}, f
}

func cpTotal(n int) *int { return &n }

func cpValidada() *time.Time {
	t := time.Date(2026, 12, 20, 15, 0, 0, 0, time.UTC)
	return &t
}

func cpContagem(n int, base string, tot int, filtros ...Filtro) Evidencia {
	e := Evidencia{N: n, Tipo: TipoContagem, Dominio: "teste", Ferramenta: "contar_registros", Base: base,
		Filtros: filtros, Total: cpTotal(tot), Assinatura: cpAssinatura1 + strconv.Itoa(n)}
	if base == "historico" {
		e.Fotografia = &Fotografia{ID: "f1", Sha256: cpShaFoto, ValidadaEm: cpValidada()}
	}
	return e
}

func cpLista(n int, base string, ids ...string) Evidencia {
	e := cpContagem(n, base, len(ids))
	e.Tipo, e.Ferramenta = TipoLista, "listar_registros"
	for _, id := range ids {
		e.Itens = append(e.Itens, Item{ID: id})
	}
	return e
}

func cpRecusa(n int, base, ferramenta, classe, frase string, porPapel bool) Evidencia {
	return Evidencia{N: n, Tipo: TipoRecusa, Dominio: "teste", Ferramenta: ferramenta, Base: base,
		Recusa: &Recusa{Classe: classe, Escopo: base, Frase: frase, PorPapel: porPapel}}
}

func cpNegadaAtual(n int) Evidencia {
	return cpRecusa(n, "atual", "contar_registros", RecusaSemPermissao, cpFraseNegadaAtual, false)
}

func cpFiltro(dim string, vs ...string) Filtro { return Filtro{Dimensao: dim, Valores: vs} }

// partesDoTexto separa os fatos (primeiro bloco), o resto do corpo e o rodapé por [n].
func cpPartesDoTexto(texto string) (fatos []string, corpo string, rodape map[int]string) {
	rodape = map[int]string{}
	antes, depois, _ := strings.Cut(texto, "\n\n"+TituloFontes+"\n")
	blocos := strings.Split(antes, "\n\n")
	fatos = strings.Split(blocos[0], "\n")
	for _, l := range strings.Split(depois, "\n") {
		if m, resto, ok := strings.Cut(l, "] "); ok && strings.HasPrefix(m, "[") {
			n, _ := strconv.Atoi(m[1:])
			rodape[n] = resto
		}
	}
	return fatos, strings.Join(blocos[1:], "\n\n"), rodape
}

// conferirRastreio: toda linha de fato termina em [n] (antes do ponto final) que aponta para uma linha do rodapé com
// assinatura; as linhas sem [n] só podem ser recusa, ambiguidade ou a frase das bases.
func cpConferirRastreio(t *testing.T, texto string, semMarca ...string) {
	t.Helper()
	fatos, _, rodape := cpPartesDoTexto(texto)
	for _, l := range fatos {
		corpo := strings.TrimRight(l, ".:")
		i := strings.LastIndex(corpo, " [")
		if i < 0 || !strings.HasSuffix(corpo, "]") {
			if !cpPermitidaSemMarca(l, semMarca) {
				t.Errorf("linha de fato sem [n]: %q\n%s", l, texto)
			}
			continue
		}
		n, err := strconv.Atoi(corpo[i+2 : len(corpo)-1])
		if err != nil || !strings.Contains(rodape[n], "assinatura ") {
			t.Errorf("[n] de %q não aponta para rodapé com assinatura\n%s", l, texto)
		}
	}
}

func cpPermitidaSemMarca(l string, semMarca []string) bool {
	if strings.HasPrefix(l, "As duas bases não se somam: ") || strings.HasPrefix(l, "Qual deles") {
		return true
	}
	for _, s := range semMarca {
		if strings.HasPrefix(l, s) {
			return true
		}
	}
	return false
}

func cpTemAnotacao(as []Anotacao, motivo string) bool {
	for _, a := range as {
		if a.Motivo == motivo {
			return true
		}
	}
	return false
}

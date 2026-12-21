package registros

import (
	"encoding/json"
	"maps"
	"slices"
	"strings"

	"github.com/Crud-Make/nm2/api/internal/agente/fatos"
	"github.com/Crud-Make/nm2/api/internal/historico"
)

// recusaFixa é uma frase fixa deste pacote e a classe que ela é; porPapel marca as recusas por papel (rastreio e
// reconciliação), que vencem o pedido inteiro (decisão 036, critério 3 do Thiago).
type recusaFixa struct {
	frase, classe string
	porPapel      bool
}

var recusasFixas = []recusaFixa{
	{TextoDesligada, fatos.RecusaDesligada, false},
	{FraseSemPermissaoBaseAtual, fatos.RecusaSemPermissao, false},
	{FraseSemPermissaoReconciliacao, fatos.RecusaSemPermissao, true},
	{FraseSemPermissaoRastreio, fatos.RecusaSemPermissao, true},
	{FraseSemPermissao, fatos.RecusaSemPermissao, false},
	{FraseSemFotografia, fatos.RecusaSemInformacao, false},
	{FraseFalhaConsulta, fatos.RecusaFalhaTecnica, false},
	{FraseFalhaSemConsulta, fatos.RecusaFalhaTecnica, false},
}

// recusaDe classifica o resultado com erro pela primeira linha (a frase fixa; o resto é instrução ao modelo). Frase
// que não é de recusa à pessoa (entrada fora do esquema, cursor, limite) vira falha técnica com a frase fixa: a
// instrução ao modelo nunca vira fato.
func recusaDe(e fatos.Evidencia, entrada []byte, conteudo string) fatos.Evidencia {
	frase, _, _ := strings.Cut(conteudo, "\n")
	e.Tipo = fatos.TipoRecusa
	escopo := escopoDe(e.Ferramenta, e.Base)
	for _, r := range recusasFixas {
		if frase == r.frase {
			e.Recusa = &fatos.Recusa{Classe: r.classe, Escopo: escopo, Frase: r.frase, PorPapel: r.porPapel}
			return e
		}
	}
	if campo, ok := ambiguo(frase); ok {
		return ambiguidadeDe(e, entrada, conteudo, campo)
	}
	if strings.HasPrefix(frase, PrefixoSemInformacao) {
		e.Recusa = &fatos.Recusa{Classe: fatos.RecusaSemInformacao, Escopo: escopo, Frase: frase}
		e.Lacunas = []fatos.Lacuna{valorInexistente(frase, entrada)}
		return e
	}
	e.Recusa = &fatos.Recusa{Classe: fatos.RecusaFalhaTecnica, Escopo: escopo, Frase: FraseFalhaConsulta}
	return e
}

func escopoDe(ferramenta, base string) string {
	switch {
	case ferramenta == RastrearFotografia.Nome:
		return "rastreio da fotografia"
	case ferramenta == ReconciliarFotografia.Nome:
		return "reconciliação da fotografia"
	case base == historico.BaseAtual:
		return "base atual"
	}
	return "base histórica"
}

// valorInexistente acha o campo cuja frase de devolver.go é exatamente esta (sem expressão regular): o valor só vai
// para a lacuna quando a própria frase o ecoou.
func valorInexistente(frase string, entrada []byte) fatos.Lacuna {
	for _, campo := range slices.Sorted(maps.Keys(artigos)) {
		pedidos := pedidosDoFiltro(entrada, campo)
		if FraseSemInformacao(campo, pedidos) != frase {
			continue
		}
		l := fatos.Lacuna{Classe: fatos.LacunaValorInexistente, Campo: campo}
		if len(pedidos) == 1 && ecoavel(pedidos[0]) {
			l.Valor = pedidos[0]
		}
		return l
	}
	return fatos.Lacuna{Classe: fatos.LacunaValorInexistente}
}

// ambiguo lê o campo da frase fixa do filtro ambíguo (devolver.go, recusaConhecida).
func ambiguo(frase string) (string, bool) {
	resto, ok := strings.CutPrefix(frase, "O valor do filtro ")
	if !ok {
		return "", false
	}
	campo, _, ok := strings.Cut(resto, " é ambíguo.")
	return campo, ok && campo != ""
}

// ambiguidadeDe: os candidatos vêm do bloco marcado como dado (candidatosMarcados); o filtro pedido vai em Filtros.
func ambiguidadeDe(e fatos.Evidencia, entrada []byte, conteudo, campo string) fatos.Evidencia {
	e.Tipo = fatos.TipoAmbiguidade
	if i := strings.Index(conteudo, abreDado); i >= 0 {
		_ = json.Unmarshal([]byte(semMarcacao(conteudo[i:])), &e.Candidatos) // ilegível: sem candidato, a pergunta volta sem lista
	}
	e.Filtros = []fatos.Filtro{{Dimensao: campo, Valores: pedidosDoFiltro(entrada, campo)}}
	return e
}

// evValores: só os nomes; o nulo é a lacuna e não é nome, e a contagem por valor não entra (só nomes).
func evValores(e *fatos.Evidencia, b []byte) bool {
	var v historico.Valores
	if json.Unmarshal(b, &v) != nil || v.Dimensoes == nil {
		return false
	}
	e.Tipo = fatos.TipoValores
	for _, d := range slices.Sorted(maps.Keys(v.Dimensoes)) {
		dim := fatos.Dimensao{Nome: d}
		for _, vc := range v.Dimensoes[d] {
			if vc.Valor != nil {
				dim.Valores = append(dim.Valores, *vc.Valor)
			}
		}
		e.Valores = append(e.Valores, dim)
	}
	return true
}

func evRastreio(e *fatos.Evidencia, b []byte) bool {
	var r rastreio
	if json.Unmarshal(b, &r) != nil || r.FotografiaID == "" {
		return false
	}
	e.Tipo, e.Fotografia = fatos.TipoRastreio, &fatos.Fotografia{ID: r.FotografiaID, Sha256: r.Sha256}
	return true
}

// evReconciliacao: o resumo por categoria vira os grupos; cada item leva a categoria, a causa e os campos divergentes.
func evReconciliacao(e *fatos.Evidencia, b []byte) bool {
	var r historico.Reconciliacao
	if json.Unmarshal(b, &r) != nil || r.Resumo == nil {
		return false
	}
	e.Tipo, e.Assinatura = fatos.TipoReconcilia, r.Assinatura
	for _, k := range slices.Sorted(maps.Keys(r.Resumo)) {
		e.Grupos = append(e.Grupos, fatos.Grupo{Rotulo: k, Total: r.Resumo[k]})
	}
	for _, it := range r.Itens {
		campos := []string{}
		for _, d := range it.Divergencias {
			campos = append(campos, d.Campo)
		}
		m := map[string]json.RawMessage{"categoria": jsonDe(it.Categoria), "causa": jsonDe(it.Causa), "divergencias": jsonDe(campos)}
		e.Itens = append(e.Itens, fatos.Item{ID: it.IDExterno, Campos: map[string]fatos.Campo{
			"categoria": campoTexto(m, "categoria", false), "causa": campoTexto(m, "causa", false),
			"divergencias": campoLista(m, "divergencias", false)}})
	}
	return true
}

func jsonDe(v any) json.RawMessage {
	b, _ := json.Marshal(v) // texto e lista de texto sempre se codificam
	return b
}

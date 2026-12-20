package historico

import (
	"fmt"
	"slices"
	"time"
)

var (
	situacoesResponsaveis = []string{"com_responsavel", "lista_vazia", "nulo"}
	situacoesPrazo        = []string{"valido", "nulo", "texto_nao_data"}
)

// validarFiltros confere limites e enums do contrato antes de qualquer leitura.
func validarFiltros(f Filtros) error {
	listas := map[string][]string{"responsaveis": f.Responsaveis}
	for _, d := range dimensoesTexto {
		listas[d.nome] = d.pedir(f)
	}
	for nome, valores := range listas {
		if len(valores) > limiteValoresTxt {
			return fmt.Errorf("%w: %s com mais de %d valores", ErrConsultaInvalida, nome, limiteValoresTxt)
		}
		for _, v := range valores {
			if len(v) > limiteTextoFiltro {
				return fmt.Errorf("%w: %s longo demais", ErrConsultaInvalida, nome)
			}
		}
	}
	if len(f.IDs) > limiteIDs {
		return fmt.Errorf("%w: ids com mais de %d valores", ErrConsultaInvalida, limiteIDs)
	}
	for _, id := range f.IDs {
		if id == "" || len(id) > 40 {
			return fmt.Errorf("%w: id fora do tamanho", ErrConsultaInvalida)
		}
	}
	if !dentro(f.SituacaoResponsaveis, situacoesResponsaveis) || !dentro(f.SituacaoPrazo, situacoesPrazo) {
		return fmt.Errorf("%w: situação desconhecida", ErrConsultaInvalida)
	}
	return nil
}

func dentro(pedidos, aceitos []string) bool {
	for _, p := range pedidos {
		if !slices.Contains(aceitos, p) {
			return false
		}
	}
	return true
}

// situacaoResponsaveis distingue nulo (NULL) de lista vazia ('{}').
func situacaoResponsaveis(i ItemRegistro) string {
	switch {
	case i.Responsaveis == nil:
		return "nulo"
	case len(i.Responsaveis) == 0:
		return "lista_vazia"
	}
	return "com_responsavel"
}

// situacaoDoPrazo distingue data lida, nulo e texto que não é data (o texto aparece como veio).
func situacaoDoPrazo(texto *string, em *time.Time) string {
	switch {
	case em != nil:
		return "valido"
	case texto == nil:
		return "nulo"
	}
	return "texto_nao_data"
}

// permitidosDe são os valores de cada filtro de texto no conjunto que a pessoa vê (base atual e oráculo).
func permitidosDe(linhas []linhaConsulta) map[string][]string {
	p := map[string][]string{"responsaveis": valoresResponsaveis(linhas)}
	for _, d := range dimensoesTexto {
		p[d.nome] = valoresTexto(linhas, d.valor)
	}
	return p
}

// valoresTexto são os valores não nulos distintos da dimensão, ordenados.
func valoresTexto(linhas []linhaConsulta, valor func(ItemRegistro) *string) []string {
	var v []string
	for _, l := range linhas {
		if p := valor(l.item); p != nil {
			v = append(v, *p)
		}
	}
	return ordenados(v)
}

func valoresResponsaveis(linhas []linhaConsulta) []string {
	var v []string
	for _, l := range linhas {
		v = append(v, l.item.Responsaveis...)
	}
	return ordenados(v)
}

// aceita diz se o registro passa em todos os filtros resolvidos.
func (r filtroResolvido) aceita(i ItemRegistro) bool {
	for _, d := range dimensoesTexto {
		exatos, pedido := r.Textos[d.nome]
		if pedido && (d.valor(i) == nil || !slices.Contains(exatos, *d.valor(i))) {
			return false
		}
	}
	if len(r.Responsaveis) > 0 && !slices.ContainsFunc(i.Responsaveis, func(n string) bool {
		return slices.Contains(r.Responsaveis, n)
	}) {
		return false
	}
	if len(r.SitResp) > 0 && !slices.Contains(r.SitResp, situacaoResponsaveis(i)) {
		return false
	}
	if len(r.SitPrazo) > 0 && !slices.Contains(r.SitPrazo, situacaoDoPrazo(i.PrazoTexto, i.PrazoEm)) {
		return false
	}
	if len(r.IDs) > 0 && !slices.Contains(r.IDs, i.IDExterno) {
		return false
	}
	return r.Prazo.contem(i.PrazoEm) && r.Inicio.contem(i.InicioEm)
}

// contem vale para período ausente; com período, registro sem data não entra.
func (p *periodo) contem(t *time.Time) bool {
	if p == nil {
		return true
	}
	if t == nil {
		return false
	}
	return (p.De == nil || !t.Before(*p.De)) && (p.Ate == nil || t.Before(*p.Ate))
}

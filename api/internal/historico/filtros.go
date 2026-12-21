package historico

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
)

// ErrConsultaInvalida é o pedido fora do contrato (enum, limite, data); a rota responde 400.
var ErrConsultaInvalida = errors.New("historico: consulta inválida")

var semAcentoFiltro = strings.NewReplacer(
	"á", "a", "à", "a", "â", "a", "ã", "a", "ä", "a", "é", "e", "è", "e", "ê", "e", "ë", "e",
	"í", "i", "ì", "i", "î", "i", "ï", "i", "ó", "o", "ò", "o", "ô", "o", "õ", "o", "ö", "o",
	"ú", "u", "ù", "u", "û", "u", "ü", "u", "ç", "c", "ñ", "n",
)

// normalizarFiltro compara nomes sem acento, sem caixa e sem espaço nas pontas; nunca por aproximação.
func normalizarFiltro(s string) string {
	return strings.TrimSpace(semAcentoFiltro.Replace(strings.ToLower(s)))
}

// dimensaoTexto é um filtro de texto: o nome no contrato e o valor do registro.
type dimensaoTexto struct {
	nome  string
	pedir func(Filtros) []string
	valor func(ItemRegistro) *string
}

var dimensoesTexto = []dimensaoTexto{
	{"espacos", func(f Filtros) []string { return f.Espacos }, func(i ItemRegistro) *string { return i.Espaco }},
	{"pastas", func(f Filtros) []string { return f.Pastas }, func(i ItemRegistro) *string { return i.Pasta }},
	{"listas", func(f Filtros) []string { return f.Listas }, func(i ItemRegistro) *string { return i.Lista }},
	{"status", func(f Filtros) []string { return f.Status }, func(i ItemRegistro) *string { return i.StatusHistorico }},
	{"prioridades", func(f Filtros) []string { return f.Prioridades }, func(i ItemRegistro) *string { return i.PrioridadeHistorica }},
	{"arquivada", func(f Filtros) []string { return f.Arquivada }, func(i ItemRegistro) *string { return i.ArquivadaHistorico }},
	{"validacaoOperacional", func(f Filtros) []string { return f.ValidacaoOperacional }, func(i ItemRegistro) *string { return i.ValidacaoOperacional }},
}

// filtroResolvido tem os valores exatos do arquivo e o período em instantes; é o que entra na assinatura.
type filtroResolvido struct {
	Textos       map[string][]string `json:"textos,omitempty"`
	Responsaveis []string            `json:"responsaveis,omitempty"`
	SitResp      []string            `json:"situacaoResponsaveis,omitempty"`
	SitPrazo     []string            `json:"situacaoPrazo,omitempty"`
	Prazo        *periodo            `json:"prazo,omitempty"`
	Inicio       *periodo            `json:"inicio,omitempty"`
	IDs          []string            `json:"ids,omitempty"`
	pessoas      identificacao       // responsáveis visíveis por pessoa: rótulos dos grupos e dos valores
}

// periodo vai de De (inclusive) a Ate (exclusivo, o dia seguinte à data pedida às 00:00 de Brasília).
type periodo struct {
	De  *time.Time `json:"de,omitempty"`
	Ate *time.Time `json:"ate,omitempty"`
}

// resolver valida os filtros e troca cada nome pedido pelos valores exatos do conjunto permitido.
func resolver(f Filtros, permitidos map[string][]string) (filtroResolvido, error) {
	if err := validarFiltros(f); err != nil {
		return filtroResolvido{}, err
	}
	r := filtroResolvido{Textos: map[string][]string{}, SitResp: ordenados(f.SituacaoResponsaveis),
		SitPrazo: ordenados(f.SituacaoPrazo), IDs: ordenados(f.IDs)}
	for _, d := range dimensoesTexto {
		if len(d.pedir(f)) == 0 {
			continue
		}
		exatos, err := casar(d.nome, d.pedir(f), permitidos[d.nome])
		if err != nil {
			return filtroResolvido{}, err
		}
		r.Textos[d.nome] = exatos
	}
	r.pessoas = identificar(permitidos["responsaveis"])
	if len(f.Responsaveis) > 0 {
		exatos, err := r.pessoas.resolver(f.Responsaveis)
		if err != nil {
			return filtroResolvido{}, err
		}
		r.Responsaveis = exatos
	}
	var err error
	if r.Prazo, err = lerPeriodo(f.Prazo); err != nil {
		return filtroResolvido{}, err
	}
	if r.Inicio, err = lerPeriodo(f.Inicio); err != nil {
		return filtroResolvido{}, err
	}
	return r, nil
}

// casar acha, para cada nome pedido, os valores permitidos iguais depois de normalizar; nenhum é ErrFiltroAmbiguo.
func casar(campo string, pedidos, permitidos []string) ([]string, error) {
	var exatos []string
	for _, p := range pedidos {
		n := normalizarFiltro(p)
		achou := false
		for _, v := range permitidos {
			if normalizarFiltro(v) == n {
				exatos, achou = append(exatos, v), true
			}
		}
		if !achou {
			return nil, ErrFiltroAmbiguo{Campo: campo, Candidatos: candidatos(n, permitidos)}
		}
	}
	return ordenados(exatos), nil
}

// candidatos são até 20 valores permitidos que contêm o termo; nunca de fora do conjunto da pessoa.
func candidatos(termo string, permitidos []string) []string {
	saida := []string{}
	for _, v := range permitidos {
		if termo != "" && strings.Contains(normalizarFiltro(v), termo) && len(saida) < limiteCandidatos {
			saida = append(saida, v)
		}
	}
	return saida
}

// lerPeriodo lê de/ate (AAAA-MM-DD) no fuso de Brasília; ate vira o dia seguinte às 00:00, exclusivo.
func lerPeriodo(in *Intervalo) (*periodo, error) {
	if in == nil || (in.De == "" && in.Ate == "") {
		return nil, nil
	}
	fuso := fusoBrasilia()
	p := &periodo{}
	if in.De != "" {
		de, err := time.ParseInLocation(time.DateOnly, in.De, fuso)
		if err != nil {
			return nil, fmt.Errorf("%w: data de inválida", ErrConsultaInvalida)
		}
		p.De = &de
	}
	if in.Ate != "" {
		ate, err := time.ParseInLocation(time.DateOnly, in.Ate, fuso)
		if err != nil {
			return nil, fmt.Errorf("%w: data ate inválida", ErrConsultaInvalida)
		}
		ate = ate.AddDate(0, 0, 1)
		p.Ate = &ate
	}
	if p.De != nil && p.Ate != nil && !p.De.Before(*p.Ate) {
		return nil, fmt.Errorf("%w: de depois de ate", ErrConsultaInvalida)
	}
	return p, nil
}

func ordenados(v []string) []string {
	if len(v) == 0 {
		return nil
	}
	s := slices.Clone(v)
	slices.Sort(s)
	return slices.Compact(s)
}

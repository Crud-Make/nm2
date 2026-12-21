package fatos

import (
	"fmt"
	"slices"
)

// esclarecimento devolve as evidências de ambiguidade só com os candidatos do modelo que vieram de uma evidência de
// ambiguidade ou de valores; candidato que não veio de nenhuma é inventado e sai.
func (c *composicao) esclarecimento(cands []string) []Evidencia {
	pedidos := map[string]bool{}
	for _, s := range cands {
		pedidos[s] = true
	}
	achados := map[string]bool{}
	var amb []Evidencia
	for _, e := range c.todas {
		switch e.Tipo {
		case TipoAmbiguidade:
			if k := mantidos(e.Candidatos, pedidos, achados); len(k) > 0 {
				e.Candidatos = k
				amb = append(amb, e)
			}
		case TipoValores:
			for _, d := range e.Valores {
				if k := mantidos(d.Valores, pedidos, achados); len(k) > 0 {
					amb = append(amb, Evidencia{N: e.N, Tipo: TipoAmbiguidade, Dominio: e.Dominio, Entidade: e.Entidade,
						Ferramenta: e.Ferramenta, Base: e.Base, Filtros: []Filtro{{Dimensao: d.Nome}}, Candidatos: k})
				}
			}
		}
	}
	for _, s := range cands {
		if !achados[s] {
			c.anotar("candidato_inventado", s)
		}
	}
	return amb
}

// mantidos são os valores da evidência que o modelo pediu, na ordem da evidência.
func mantidos(daEvidencia []string, pedidos, achados map[string]bool) []string {
	var k []string
	for _, s := range daEvidencia {
		if pedidos[s] && !slices.Contains(k, s) {
			k, achados[s] = append(k, s), true
		}
	}
	return k
}

// filtrarSeguranca tira as partes que não se provam independentes de uma recusa de qualquer evidência do pedido (não
// só das escolhidas pelo modelo) e mantém sempre a recusa por papel: na dúvida, prevalece a segurança.
func (c *composicao) filtrarSeguranca(partes []Evidencia) []Evidencia {
	var negadas, papel []Evidencia
	for _, e := range c.todas {
		switch {
		case e.Recusa != nil && e.Recusa.PorPapel:
			papel = append(papel, e)
		case e.Recusa != nil && e.Recusa.Classe == RecusaSemPermissao:
			negadas = append(negadas, e)
		}
	}
	var ficam []Evidencia
	for _, p := range partes {
		if motivo := dependente(p, negadas, papel); motivo != "" {
			c.anotar(motivo, fmt.Sprint(p.N))
			continue
		}
		ficam = append(ficam, p)
	}
	for _, pp := range papel {
		if !slices.ContainsFunc(ficam, func(e Evidencia) bool { return e.N == pp.N }) {
			c.anotar("recusa_por_papel_mantida", fmt.Sprint(pp.N))
			ficam = append(ficam, pp)
		}
	}
	return ficam
}

// dependente diz por que uma parte não pode ficar ao lado de uma recusa. Sem permissão numa base: sai toda parte da
// mesma base (nada de número, nome, ID ou "não há" dela) e, sem base de um dos lados, sai a parte. Recusa por papel: só fica a
// parte de consulta (contagem, lista, valores, ambiguidade) de outra ferramenta, as duas ferramentas conhecidas;
// rastreio e reconciliação são o próprio recurso que o papel restringe.
func dependente(p Evidencia, negadas, papel []Evidencia) string {
	if p.Recusa != nil {
		return ""
	}
	for _, n := range negadas {
		if n.Base == "" || p.Base == "" {
			return "parte_sem_independencia_provada"
		}
		if p.Base == n.Base {
			return "parte_da_base_negada"
		}
	}
	consulta := slices.Contains([]string{TipoContagem, TipoLista, TipoValores, TipoAmbiguidade}, p.Tipo)
	for _, pp := range papel {
		if !consulta || pp.Ferramenta == "" || p.Ferramenta == "" || p.Ferramenta == pp.Ferramenta {
			return "parte_dependente_da_recusa_por_papel"
		}
	}
	return ""
}

// completar mostra a recusa principal quando nenhuma parte sobrou e anota as recusas que ficaram fora do texto.
func (c *composicao) completar(partes []Evidencia) []Evidencia {
	if len(partes) == 0 {
		if p, ok := c.recusaPrincipal(); ok {
			partes = []Evidencia{p}
		}
	}
	for _, e := range c.todas {
		if e.Recusa != nil && !slices.ContainsFunc(partes, func(x Evidencia) bool { return x.N == e.N }) {
			c.anotar("recusa_nao_escolhida", fmt.Sprint(e.N))
		}
	}
	return partes
}

// recusaPrincipal: permissão antes de ausência, ausência antes de falha técnica e de chave desligada (como montar.go).
func (c *composicao) recusaPrincipal() (Evidencia, bool) {
	for _, classe := range []string{RecusaSemPermissao, RecusaSemInformacao, ""} {
		for _, e := range c.todas {
			if e.Recusa != nil && (classe == "" || e.Recusa.Classe == classe) {
				return e, true
			}
		}
	}
	return Evidencia{}, false
}

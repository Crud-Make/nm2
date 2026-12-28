package registros

import (
	"encoding/json"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/historico"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Equivalência comprovada (exigência do Thiago, 20/12/2026): a assinatura do rodapé vale se for de uma consulta
// executada nesta conversa (chamada + Registro ok da mesma ferramenta com essa assinatura) que, repetida pelo módulo
// com a mesma identidade, dá a mesma base, fotografia, total, conjunto de IDs e, quando a pergunta agrupa, os mesmos
// grupos que a consulta do roteiro. Mesmo total não basta.

// executada é uma consulta da conversa repetida pelo módulo.
type executada struct {
	c historico.Consulta
	v verdade
}

// consultaDaChamada lê a entrada de contar_registros ou listar_registros como o Agente lê (ok false: outra ferramenta).
func consultaDaChamada(ch ia.Chamada) (c historico.Consulta, listar, ok bool) {
	if ch.Nome != ContarRegistros.Nome && ch.Nome != ListarRegistros.Nome {
		return c, false, false
	}
	if json.Unmarshal(ch.Entrada, &c) != nil {
		return c, false, false
	}
	return c, ch.Nome == ListarRegistros.Nome, true
}

// repetir roda a consulta pelo módulo com a identidade dada; erro do módulo devolve ok false.
func (a *ambiente) repetir(t *testing.T, quem sessao.Identidade, c historico.Consulta, listar bool) (verdade, bool) {
	t.Helper()
	c.Entidade = historico.EntidadeTarefa
	if listar {
		p, err := a.m.Listar(t.Context(), quem, c)
		if err != nil {
			return verdade{}, false
		}
		v := verdade{total: p.Total, base: p.Base, assinatura: p.Assinatura}
		if p.Fotografia != nil {
			v.fotoID, v.fotoSha = p.Fotografia.ID, p.Fotografia.Sha256
		}
		return v, true
	}
	n, err := a.m.Contar(t.Context(), quem, c)
	if err != nil {
		return verdade{}, false
	}
	v := verdade{total: n.Total, grupos: n.Grupos, dim: c.AgruparPor, base: n.Base, assinatura: n.Assinatura}
	if n.Fotografia != nil {
		v.fotoID, v.fotoSha = n.Fotografia.ID, n.Fotografia.Sha256
	}
	return v, true
}

// registroOk: há Registro ok da ferramenta (vazia: qualquer uma) com essa assinatura.
func registroOk(rs []equipe.Registro, ferramenta, assinatura string) bool {
	return assinatura != "" && slices.ContainsFunc(rs, func(r equipe.Registro) bool {
		return (ferramenta == "" || r.Ferramenta == ferramenta) && r.Resultado == equipe.ResultadoOk && r.Assinatura == assinatura
	})
}

// executadas: as consultas da conversa cuja repetição dá a assinatura de um Registro ok da mesma ferramenta.
func (a *ambiente) executadas(t *testing.T, quem sessao.Identidade, chs []ia.Chamada, rs []equipe.Registro) []executada {
	t.Helper()
	var out []executada
	for _, ch := range chs {
		c, listar, ok := consultaDaChamada(ch)
		if !ok {
			continue
		}
		if v, ok := a.repetir(t, quem, c, listar); ok && registroOk(rs, ch.Nome, v.assinatura) {
			out = append(out, executada{c: c, v: v})
		}
	}
	return out
}

// idsDe lista todas as páginas da consulta (mesmos filtros, base e fotografia) e devolve o conjunto de IDs.
func (a *ambiente) idsDe(t *testing.T, quem sessao.Identidade, c historico.Consulta) []string {
	t.Helper()
	c.Entidade, c.AgruparPor, c.Ordenar, c.Cursor, c.Tamanho = historico.EntidadeTarefa, "", "", "", 50
	var ids []string
	for range 100 {
		p, err := a.m.Listar(t.Context(), quem, c)
		if err != nil {
			t.Fatalf("listar para os IDs: %v", err)
		}
		for _, i := range p.Itens {
			ids = append(ids, i.IDExterno)
		}
		if p.ProximoCursor == "" {
			break
		}
		c.Cursor = p.ProximoCursor
	}
	slices.Sort(ids)
	return ids
}

func gruposDe(gs []historico.Grupo) map[string]int {
	m := map[string]int{}
	for _, g := range gs {
		m[g.Rotulo] = g.Total
	}
	return m
}

// equivalente: mesma base, fotografia, total e conjunto de IDs; com agrupamento pedido, mesma dimensão e grupos.
// Agrupamento a mais numa pergunta sem agrupamento não pesa: valem os IDs e o total.
func (a *ambiente) equivalente(t *testing.T, quem sessao.Identidade, canon historico.Consulta, vc verdade, e executada, grupos bool) bool {
	t.Helper()
	if e.v.base != vc.base || e.v.fotoID != vc.fotoID || e.v.total != vc.total {
		return false
	}
	if grupos && (e.c.AgruparPor != canon.AgruparPor || !maps.Equal(gruposDe(e.v.grupos), gruposDe(vc.grupos))) {
		return false
	}
	return slices.Equal(a.idsDe(t, quem, e.c), a.idsDe(t, quem, canon))
}

// aceitas são as verdades cuja assinatura vale no rodapé: a do roteiro, se executada, e as equivalentes executadas.
// Sem nenhuma, devolve a do roteiro (para a mensagem de falha citar a assinatura esperada).
func (a *ambiente) aceitas(t *testing.T, quem sessao.Identidade, canon historico.Consulta, vc verdade, grupos bool,
	chs []ia.Chamada, rs []equipe.Registro) []verdade {
	t.Helper()
	var out []verdade
	if registroOk(rs, "", vc.assinatura) {
		out = append(out, vc)
	}
	for _, e := range a.executadas(t, quem, chs, rs) {
		if e.v.assinatura == vc.assinatura {
			continue
		}
		if a.equivalente(t, quem, canon, vc, e, grupos) {
			out = append(out, e.v)
		} else if g, ok := a.grupoEquivalente(t, quem, canon, vc, e); ok && !grupos {
			x := e.v
			x.grupo = &g
			out = append(out, x)
		}
	}
	return out
}

// reconciliacoesAceitas: a assinatura da reconciliação do roteiro, se executada, e a de cada reconciliar_fotografia
// da conversa com Registro ok cuja repetição dá a mesma assinatura e o mesmo resumo.
func (a *ambiente) reconciliacoesAceitas(t *testing.T, canon historico.Reconciliacao, chs []ia.Chamada, rs []equipe.Registro) []string {
	t.Helper()
	var out []string
	if registroOk(rs, ReconciliarFotografia.Nome, canon.Assinatura) {
		out = append(out, canon.Assinatura)
	}
	for _, ch := range chs {
		var e struct {
			Categoria string `json:"categoria"`
		}
		if ch.Nome != ReconciliarFotografia.Nome || json.Unmarshal(ch.Entrada, &e) != nil {
			continue
		}
		rec, err := a.m.Reconciliar(t.Context(), a.admin, a.foto, e.Categoria, "", 50)
		if err == nil && maps.Equal(rec.Resumo, canon.Resumo) && rec.Assinatura != canon.Assinatura &&
			registroOk(rs, ch.Nome, rec.Assinatura) {
			out = append(out, rec.Assinatura)
		}
	}
	return out
}

// rotulosDaCategoria: o rótulo cru da categoria e o de exibição equivalente.
func rotulosDaCategoria(cat string) []string {
	switch cat {
	case historico.EmTodos:
		return []string{cat, "em ambos", "em todos"}
	case historico.SoHistorico:
		return []string{cat, "só no histórico"}
	case historico.ForaDoHistorico:
		return []string{cat, "fora do histórico"}
	case historico.MetadadoDivergente:
		return []string{cat, "metadado divergente"}
	}
	return []string{cat}
}

// rodapeComAlguma: o rodapé tem "assinatura " + o prefixo de 12 de uma das assinaturas.
func rodapeComAlguma(rodape string, assin []string) bool {
	r := normal(rodape)
	return slices.ContainsFunc(assin, func(s string) bool { return len(s) >= 12 && strings.Contains(r, "assinatura "+s[:12]) })
}

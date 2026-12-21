package registros

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"
)

// f3Dimensoes são os agrupamentos conferidos contra o contador independente.
var f3Dimensoes = []string{"espaco", "lista", "pasta", "status", "responsavel", "mes_prazo", "situacao_prazo"}

// f3Contagens é o bloco 4: o total, cada agrupamento e 10 combinações fixas tiradas do próprio arquivo, contra
// contar_registros (admin, base histórica).
func (a *f3Ambiente) f3Contagens(t *testing.T, br f3Bruto) *f3Bloco {
	b := &f3Bloco{n: 4, nome: "Contagens, filtros e agrupamentos"}
	ctx := t.Context()
	total := f3Total(a.chamar(ctx, a.admin, ContarRegistros.Nome, f3Historico))
	b.igual("total", total, len(br.ids))
	b.detalhe("total: %d (independente %d)", total, len(br.ids))
	grupos := 0
	for _, dim := range f3Dimensoes {
		esperado := f3Agrupar(br.regs, dim)
		s := a.chamar(ctx, a.admin, ContarRegistros.Nome, map[string]any{"entidade": f3Entidade, "base": "historico", "agruparPor": dim})
		if s.erro {
			b.falha("agrupar por %s: recusado", dim)
			continue
		}
		obtido := map[string]int{}
		for _, g := range s.Grupos {
			obtido[f3ChaveDoGrupo(dim, g.Chave, g.Rotulo)] += g.Total
		}
		for _, k := range f3UniaoChaves(esperado, obtido) {
			grupos++
			rot := dim + " = " + f3RotuloLegivel(dim, k)
			b.detalhe("%s: %d (independente %d)", rot, obtido[k], esperado[k])
			if obtido[k] != esperado[k] {
				b.falha("%s: contar_registros %d, contador independente %d", rot, obtido[k], esperado[k])
			}
		}
	}
	combos := f3Combinacoes(br)
	for _, c := range combos {
		e := map[string]any{"entidade": f3Entidade, "base": "historico", "filtros": c.filtros}
		obtido, esperado := f3Total(a.chamar(ctx, a.admin, ContarRegistros.Nome, e)), c.contar(br.regs)
		b.detalhe("combinação %s: %d (independente %d)", c.rotulo, obtido, esperado)
		if obtido != esperado {
			b.falha("combinação %s: contar_registros %d, contador independente %d", c.rotulo, obtido, esperado)
		}
	}
	b.conta("grupos_conferidos", grupos)
	b.conta("combinacoes", len(combos))
	b.conta("diferencas", len(b.falhas))
	return b
}

// f3ChaveDoGrupo traz o grupo da ferramenta para a chave do contador: valor como veio; sem valor, pelo rótulo.
func f3ChaveDoGrupo(dim string, chave *string, rotulo string) string {
	if chave != nil {
		return *chave
	}
	for _, k := range []string{f3Nulo, f3Vazia, f3NaoDat} {
		if RotuloExibicao(dim, strings.TrimPrefix(k, "\x00")) == rotulo {
			return k
		}
	}
	return "\x00" + rotulo
}

func f3RotuloLegivel(dim, k string) string {
	if t, ok := strings.CutPrefix(k, "\x00"); ok {
		return RotuloExibicao(dim, t)
	}
	return k
}

func f3UniaoChaves(a, b map[string]int) []string {
	var ks []string
	for k := range a {
		ks = append(ks, k)
	}
	for k := range b {
		if _, ok := a[k]; !ok {
			ks = append(ks, k)
		}
	}
	slices.Sort(ks)
	return ks
}

// f3Combinacao é um filtro do contrato e a mesma regra aplicada ao arquivo bruto.
type f3Combinacao struct {
	rotulo  string
	filtros map[string]any
	aceita  func(f3Linha) bool
}

func (c f3Combinacao) contar(regs []f3Linha) int {
	vistos := map[string]bool{}
	for _, r := range regs {
		if !vistos[r.id] && c.aceita(r) {
			vistos[r.id] = true
		}
	}
	return len(vistos)
}

// f3Maiores são os valores (não vazios) mais frequentes da dimensão: total decrescente, depois o nome.
func f3Maiores(regs []f3Linha, dim string, n int) []string {
	cont := f3Agrupar(regs, dim)
	var ks []string
	for k := range cont {
		if !strings.HasPrefix(k, "\x00") {
			ks = append(ks, k)
		}
	}
	slices.SortFunc(ks, func(x, y string) int { return cmp.Or(cmp.Compare(cont[y], cont[x]), cmp.Compare(x, y)) })
	return ks[:min(n, len(ks))]
}

// f3Combinacoes: 3 listas maiores × status maior; responsável maior × 3 status maiores; os 2 meses de prazo mais
// cheios; sem responsável; a primeira quinzena do mês mais cheio.
func f3Combinacoes(br f3Bruto) []f3Combinacao {
	var cs []f3Combinacao
	status := f3Maiores(br.regs, "status", 3)
	if len(status) > 0 {
		for _, l := range f3Maiores(br.regs, "lista", 3) {
			cs = append(cs, f3Combinacao{fmt.Sprintf("lista %q e status %q", l, status[0]),
				map[string]any{"listas": []string{l}, "status": []string{status[0]}},
				func(r f3Linha) bool { return f3Casa(r.lista, l) && f3Casa(r.status, status[0]) }})
		}
	}
	if resp := f3Maiores(br.regs, "responsavel", 1); len(resp) == 1 {
		for _, s := range status {
			cs = append(cs, f3Combinacao{fmt.Sprintf("responsável %q e status %q", resp[0], s),
				map[string]any{"responsaveis": []string{resp[0]}, "status": []string{s}},
				func(r f3Linha) bool { return f3CasaAlgum(r.responsaveis, resp[0]) && f3Casa(r.status, s) }})
		}
	}
	meses := f3Maiores(br.regs, "mes_prazo", 2)
	for _, m := range meses {
		de, _ := time.ParseInLocation("2006-01", m, f3Fuso)
		cs = append(cs, f3Intervalo("prazo no mês "+m, de, de.AddDate(0, 1, -1)))
	}
	cs = append(cs, f3Combinacao{"sem responsável (nulo ou lista vazia)",
		map[string]any{"situacaoResponsaveis": []string{"lista_vazia", "nulo"}},
		func(r f3Linha) bool { return len(r.responsaveis) == 0 }})
	if len(meses) > 0 {
		de, _ := time.ParseInLocation("2006-01", meses[0], f3Fuso)
		cs = append(cs, f3Intervalo("prazo de 01 a 15 de "+meses[0], de, de.AddDate(0, 0, 14)))
	}
	return cs
}

// f3Intervalo filtra o prazo de "de" a "ate", as duas pontas inclusive, em datas de Brasília.
func f3Intervalo(rotulo string, de, ate time.Time) f3Combinacao {
	fim := ate.AddDate(0, 0, 1)
	return f3Combinacao{rotulo, map[string]any{"prazo": map[string]string{"de": de.Format(time.DateOnly), "ate": ate.Format(time.DateOnly)}},
		func(r f3Linha) bool { return r.prazo != nil && !r.prazo.Before(de) && r.prazo.Before(fim) }}
}

// f3Norm é a comparação de nome que o contrato promete: sem acento, sem caixa e sem espaço nas pontas.
var f3SemAcento = strings.NewReplacer("á", "a", "à", "a", "â", "a", "ã", "a", "ä", "a", "é", "e", "è", "e", "ê", "e",
	"ë", "e", "í", "i", "ì", "i", "î", "i", "ï", "i", "ó", "o", "ò", "o", "ô", "o", "õ", "o", "ö", "o", "ú", "u", "ù", "u",
	"û", "u", "ü", "u", "ç", "c", "ñ", "n")

func f3Norm(s string) string { return strings.TrimSpace(f3SemAcento.Replace(strings.ToLower(s))) }

func f3Casa(v *string, nome string) bool { return v != nil && f3Norm(*v) == f3Norm(nome) }

func f3CasaAlgum(vs []string, nome string) bool {
	return slices.ContainsFunc(vs, func(v string) bool { return f3Norm(v) == f3Norm(nome) })
}

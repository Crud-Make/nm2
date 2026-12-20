package civel

import (
	"context"
	"fmt"
	"maps"
	"math/big"
	"slices"

	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
)

type descricaoSerie struct{ nome, codigo string }

var descricoes = map[string]descricaoSerie{
	motor.SerieINPC:      {"INPC (IBGE), variação mensal %", "188"},
	motor.SerieIPCA:      {"IPCA (IBGE), variação mensal %", "433"},
	motor.SerieIPCAE:     {"IPCA-E (IBGE), variação mensal %", "10764"},
	motor.SerieTR:        {"TR, % no mês", "7811"},
	motor.SerieSELIC:     {"SELIC acumulada no mês %", "4390"},
	motor.SerieTaxaLegal: {"Taxa legal (Res. CMN 5.171/2024), % a.m.", "29543"},
}

// pedido é um trecho de meses [de, ate] de uma série; o opcional só falta de verdade se algum saldo usar o mês,
// e aí quem acusa é o Atualizar.
type pedido struct {
	serie    string
	de, ate  mes
	opcional bool
}

// faltas junta os meses sem valor por série, para um só ErroDeIndices (regra geral 4).
type faltas map[string]map[string]bool

func (f faltas) anotar(serie string, m mes) {
	if f[serie] == nil {
		f[serie] = map[string]bool{}
	}
	f[serie][m.String()] = true
}

func (f faltas) erro() error {
	if len(f) == 0 {
		return nil
	}
	e := &motor.ErroDeIndices{}
	for _, s := range slices.Sorted(maps.Keys(f)) {
		e.Faltando = append(e.Faltando, motor.Faltando{Serie: s, Meses: slices.Sorted(maps.Keys(f[s]))})
	}
	return e
}

// ler busca cada pedido no Leitor e confere mês a mês; o que falta volta junto no erro.
func (t *Tabela) ler(ctx context.Context, l motor.Leitor, pedidos []pedido) error {
	falta := faltas{}
	for _, p := range pedidos {
		lidos, err := l.Serie(ctx, p.serie, p.de.String(), p.ate.String())
		if err != nil {
			return fmt.Errorf("ler série %s: %w", p.serie, err)
		}
		if t.valores[p.serie] == nil {
			t.valores[p.serie] = map[mes]*big.Rat{}
		}
		for m := p.de; m <= p.ate; m++ {
			v, ok := lidos[m.String()]
			if !ok || t.parcial(p.serie, m) {
				if !p.opcional {
					falta.anotar(p.serie, m)
				}
				continue
			}
			t.valores[p.serie][m] = v
		}
	}
	return falta.erro()
}

// parcial diz se o mês ainda não fechou: o SGS 4390 publica o mês corrente parcial (conferido em 20/12/2026).
func (t *Tabela) parcial(serie string, m mes) bool {
	return serie == motor.SerieSELIC && !t.criterios.Hoje.IsZero() && m >= mesDe(t.criterios.Hoje)
}

// consulta lê os valores da Tabela numa atualização e anota o que faltar.
type consulta struct {
	t     *Tabela
	falta faltas
	usou  map[string]bool
}

func (c *consulta) valor(serie string, m mes) *big.Rat {
	c.usou[serie] = true
	if v, ok := c.t.valores[serie][m]; ok {
		return v
	}
	c.falta.anotar(serie, m)
	return ratZero
}

// Indices devolve os índices usados, para a aba Índices da planilha.
func (t *Tabela) Indices() []motor.Indice {
	out := []motor.Indice{}
	for _, s := range slices.Sorted(maps.Keys(t.valores)) {
		d := descricoes[s]
		ind := motor.Indice{Serie: s, Nome: d.nome, Codigo: d.codigo, Fonte: "Banco Central do Brasil, SGS " + d.codigo}
		for _, m := range slices.Sorted(maps.Keys(t.valores[s])) {
			ind.Valores = append(ind.Valores, motor.ValorDoMes{Mes: m.String(), Valor: textoExato(t.valores[s][m])})
		}
		if len(ind.Valores) > 0 {
			out = append(out, ind)
		}
	}
	return out
}

// textoExato escreve o racional em decimal exato quando cabe em até 8 casas.
func textoExato(r *big.Rat) string {
	for casas := 2; casas < 8; casas++ {
		s := r.FloatString(casas)
		if v, ok := new(big.Rat).SetString(s); ok && v.Cmp(r) == 0 {
			return s
		}
	}
	return r.FloatString(8)
}

package liquidacao

import (
	"context"
	"fmt"
	"maps"
	"math/big"
	"slices"
	"time"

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
	motor.SerieIPCA15:    {"IPCA-15 (IBGE), variação mensal %", "7478"},
}

// series guarda os valores lidos e anota o que a conta usou e o que faltou: falta nunca vale 0% (regra geral 4).
type series struct {
	valores map[string]map[mes]*big.Rat
	hoje    time.Time
	usados  map[string]map[mes]bool
	falta   map[string]map[mes]bool
}

// carregar lê cada série de de até ate; o que faltar só pesa se a conta usar o mês.
func carregar(ctx context.Context, l motor.Leitor, nomes []string, de, ate mes, hoje time.Time) (*series, error) {
	s := &series{valores: map[string]map[mes]*big.Rat{}, hoje: hoje, usados: map[string]map[mes]bool{}, falta: map[string]map[mes]bool{}}
	for _, n := range nomes {
		lidos, err := l.Serie(ctx, n, de.String(), ate.String())
		if err != nil {
			return nil, fmt.Errorf("ler série %s: %w", n, err)
		}
		s.valores[n] = map[mes]*big.Rat{}
		for m := de; m <= ate; m++ {
			if v, ok := lidos[m.String()]; ok {
				s.valores[n][m] = v
			}
		}
	}
	return s, nil
}

// valor devolve o % da série no mês; a SELIC do mês corrente ainda é parcial no SGS 4390 e conta como não publicada.
func (s *series) valor(serie string, m mes) *big.Rat {
	v, ok := s.valores[serie][m]
	if !ok && serie == motor.SerieTaxaLegal && s.publicado(motor.SerieSELIC, m-1) && s.publicado(motor.SerieIPCA15, m-1) {
		return s.taxaLegalSubstituta(m)
	}
	if !ok || !s.publicado(serie, m) {
		anotar(s.falta, serie, m)
		return ratZero
	}
	anotar(s.usados, serie, m)
	if serie == motor.SerieTaxaLegal && v.Sign() < 0 {
		return ratZero // CC art. 406 §3º: taxa negativa vale zero
	}
	return v
}

func (s *series) publicado(serie string, m mes) bool {
	_, ok := s.valores[serie][m]
	return ok && (serie != motor.SerieSELIC || s.hoje.IsZero() || m < mesDe(s.hoje))
}

// taxaLegalSubstituta é a metodologia do BCB quando o SGS 29543 falta: SELIC − IPCA-15, ambos do mês anterior,
// piso 0, em 6 casas (Res. CMN 5.171/2024; calculadora do cidadão).
func (s *series) taxaLegalSubstituta(m mes) *big.Rat {
	t := menos(s.valor(motor.SerieSELIC, m-1), s.valor(motor.SerieIPCA15, m-1))
	if t.Sign() < 0 {
		return ratZero
	}
	t.SetString(t.FloatString(6))
	return t
}

func anotar(mapa map[string]map[mes]bool, serie string, m mes) {
	if mapa[serie] == nil {
		mapa[serie] = map[mes]bool{}
	}
	mapa[serie][m] = true
}

// erro junta os meses sem valor por série num só ErroDeIndices.
func (s *series) erro() error {
	if len(s.falta) == 0 {
		return nil
	}
	e := &motor.ErroDeIndices{}
	for _, n := range slices.Sorted(maps.Keys(s.falta)) {
		f := motor.Faltando{Serie: n}
		for _, m := range slices.Sorted(maps.Keys(s.falta[n])) {
			f.Meses = append(f.Meses, m.String())
		}
		e.Faltando = append(e.Faltando, f)
	}
	return e
}

// indices devolve só os meses usados de cada série, para a aba Índices.
func (s *series) indices() []motor.Indice {
	out := []motor.Indice{}
	for _, n := range slices.Sorted(maps.Keys(s.usados)) {
		d := descricoes[n]
		ind := motor.Indice{Serie: n, Nome: d.nome, Codigo: d.codigo, Fonte: "Banco Central do Brasil, SGS " + d.codigo}
		for _, m := range slices.Sorted(maps.Keys(s.usados[n])) {
			ind.Valores = append(ind.Valores, motor.ValorDoMes{Mes: m.String(), Valor: textoExato(s.valores[n][m])})
		}
		out = append(out, ind)
	}
	return out
}

// textoExato escreve o racional em decimal exato quando cabe em até 8 casas.
func textoExato(r *big.Rat) string {
	for casas := 2; casas < 8; casas++ {
		t := r.FloatString(casas)
		if v, ok := new(big.Rat).SetString(t); ok && v.Cmp(r) == 0 {
			return t
		}
	}
	return r.FloatString(8)
}

package previdenciario

import (
	"context"
	"fmt"
	"maps"
	"math/big"
	"slices"

	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
)

// series guarda as séries lidas para a renda e a RPV e anota cada mês que faltou (regra geral 4).
type series struct {
	valores  map[string]map[string]*big.Rat
	faltando map[string]map[string]bool
}

// lerSeries lê o INPC do mês da DIB ao último dezembro antes de um reajuste e o salário mínimo da DIB ao mês
// da conta (piso e teto da RPV).
func lerSeries(ctx context.Context, l motor.Leitor, p pedido) (*series, error) {
	s := &series{valores: map[string]map[string]*big.Rat{}, faltando: map[string]map[string]bool{}}
	ini, fim := mesDe(p.dib), mesDe(p.fim)
	pedidos := []struct {
		nome     string
		de, ate  mes
		precisar bool
	}{
		{motor.SerieSalarioMinimo, ini, p.conta, true},
		{motor.SerieINPC, ini, mes(fim.ano()*12) - 1, !p.assistencial && fim.ano() > ini.ano()},
	}
	for _, q := range pedidos {
		if !q.precisar {
			continue
		}
		v, err := l.Serie(ctx, q.nome, q.de.String(), q.ate.String())
		if err != nil {
			return nil, fmt.Errorf("ler série %s: %w", q.nome, err)
		}
		s.valores[q.nome] = v
	}
	return s, nil
}

// valor devolve o mês da série; o que falta é anotado e vira ErroDeIndices, nunca 0% calado.
func (s *series) valor(nome string, m mes) *big.Rat {
	if v, ok := s.valores[nome][m.String()]; ok {
		return v
	}
	if s.faltando[nome] == nil {
		s.faltando[nome] = map[string]bool{}
	}
	s.faltando[nome][m.String()] = true
	return new(big.Rat)
}

// erro devolve o ErroDeIndices dos meses que faltaram, ou nil.
func (s *series) erro() error {
	if len(s.faltando) == 0 {
		return nil
	}
	e := &motor.ErroDeIndices{}
	for _, nome := range slices.Sorted(maps.Keys(s.faltando)) {
		e.Faltando = append(e.Faltando, motor.Faltando{Serie: nome, Meses: slices.Sorted(maps.Keys(s.faltando[nome]))})
	}
	return e
}

// usados devolve os valores lidos de uma série entre de e ate, para o quadro de índices.
func (s *series) usados(nome, rotulo, codigo string, de, ate mes) (motor.Indice, bool) {
	ind := motor.Indice{Serie: nome, Nome: rotulo, Codigo: codigo, Fonte: "Banco Central, SGS " + codigo}
	for m := de; m <= ate; m++ {
		if v, ok := s.valores[nome][m.String()]; ok {
			ind.Valores = append(ind.Valores, motor.ValorDoMes{Mes: m.String(), Valor: v.FloatString(2)})
		}
	}
	return ind, len(ind.Valores) > 0
}

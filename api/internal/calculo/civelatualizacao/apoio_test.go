package civelatualizacao

import (
	"context"
	"encoding/json"
	"math/big"
	"testing"
	"time"

	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
)

// leitorFalso devolve, de cada série, os meses pedidos que estiverem no mapa.
type leitorFalso map[string]map[string]string

func (l leitorFalso) Serie(_ context.Context, nome, de, ate string) (map[string]*big.Rat, error) {
	out := map[string]*big.Rat{}
	for m, v := range l[nome] {
		if m >= de && m <= ate {
			out[m], _ = new(big.Rat).SetString(v)
		}
	}
	return out, nil
}

// seriesA7 são as do exemplo ilustrativo de civel-e-alimentos.md §A.7.
var seriesA7 = leitorFalso{
	motor.SerieIPCA:      {"2024-10": "0.50", "2024-11": "0.40", "2024-12": "0.50"},
	motor.SerieTaxaLegal: {"2024-10": "0.40", "2024-11": "0.45", "2024-12": "0.40"},
}

// tituloSimples: sem correção e 1% ao mês, para contas de cabeça.
var tituloSimples = map[string]any{"regime": "titulo", "correcaoTitulo": "nenhuma", "jurosTitulo": "um_por_cento"}

func formularioCom(base map[string]any, extras ...map[string]any) json.RawMessage {
	f := map[string]any{}
	for _, m := range append([]map[string]any{base}, extras...) {
		for k, v := range m {
			f[k] = v
		}
	}
	b, _ := json.Marshal(f)
	return b
}

func entrada(form json.RawMessage) motor.Entrada {
	return motor.Entrada{Formulario: form, Hoje: time.Date(2026, 12, 20, 0, 0, 0, 0, time.UTC)}
}

func calcular(t *testing.T, l motor.Leitor, form json.RawMessage) motor.Resultado {
	t.Helper()
	r, err := Novo().Calcular(context.Background(), entrada(form), l)
	if err != nil {
		t.Fatalf("Calcular: %v", err)
	}
	return r
}

func resumo(t *testing.T, r motor.Resultado, chave string) string {
	t.Helper()
	for _, i := range r.Resumo {
		if i.Chave == chave {
			return i.Valor
		}
	}
	t.Fatalf("resumo sem %s", chave)
	return ""
}

func criterio(r motor.Resultado, chave string) (motor.Criterio, bool) {
	for _, c := range r.Criterios {
		if c.Chave == chave {
			return c, true
		}
	}
	return motor.Criterio{}, false
}

func celula(l motor.Linha, chave string) string {
	if v := l.Valores[chave]; v != nil {
		return *v
	}
	return ""
}

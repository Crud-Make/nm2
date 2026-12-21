package execucao

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
)

var hojeTeste = time.Date(2026, 12, 20, 0, 0, 0, 0, time.UTC)

// roubo8 é a condenação do exemplo de criminal.md §8.
var roubo8 = map[string]any{"crime": "CP 157 §2º", "dataFato": "2026-06-10", "penaAnos": 9, "penaMeses": 4,
	"violencia": true, "reincidencia": "primario"}

// exemplo8 é o formulário de criminal.md §8: preso em 15/06/2026, 30 dias remidos.
func exemplo8(extras map[string]any) map[string]any {
	f := map[string]any{"numeroProcesso": "0001234-56.2026.8.26.0050", "dataInicio": "2026-06-15",
		"condenacoes": []any{roubo8},
		"remicoes":    []any{map[string]any{"tipo": "trabalho", "quantidade": 90}}}
	for k, v := range extras {
		f[k] = v
	}
	return f
}

func calcular(t *testing.T, f map[string]any) motor.Resultado {
	t.Helper()
	b, _ := json.Marshal(f)
	r, err := Novo().Calcular(context.Background(), motor.Entrada{Formulario: b, Hoje: hojeTeste}, nil)
	if err != nil {
		t.Fatalf("Calcular: %v", err)
	}
	return r
}

func erroDe(t *testing.T, f map[string]any) *motor.ErroDeCampo {
	t.Helper()
	b, _ := json.Marshal(f)
	_, err := Novo().Calcular(context.Background(), motor.Entrada{Formulario: b, Hoje: hojeTeste}, nil)
	var ec *motor.ErroDeCampo
	if !errors.As(err, &ec) {
		t.Fatalf("esperava ErroDeCampo, veio %v", err)
	}
	return ec
}

func tabela(t *testing.T, r motor.Resultado, chave string) motor.Tabela {
	t.Helper()
	for _, x := range r.Tabelas {
		if x.Chave == chave {
			return x
		}
	}
	t.Fatalf("sem tabela %s", chave)
	return motor.Tabela{}
}

// linha devolve a linha da tabela cujo evento começa por prefixo.
func linha(t *testing.T, tb motor.Tabela, prefixo string) map[string]string {
	t.Helper()
	for _, l := range tb.Linhas {
		if ev := l.Valores["evento"]; ev != nil && len(*ev) >= len(prefixo) && (*ev)[:len(prefixo)] == prefixo {
			out := map[string]string{}
			for k, v := range l.Valores {
				if v != nil {
					out[k] = *v
				}
			}
			return out
		}
	}
	t.Fatalf("tabela %s sem evento %q", tb.Chave, prefixo)
	return nil
}

// datas devolve a data de cada evento pedido, na ordem.
func datas(t *testing.T, tb motor.Tabela, prefixos ...string) []string {
	t.Helper()
	out := make([]string, len(prefixos))
	for i, p := range prefixos {
		out[i] = linha(t, tb, p)["data"]
	}
	return out
}

func conferir(t *testing.T, nome string, veio, quer []string) {
	t.Helper()
	for i := range quer {
		if veio[i] != quer[i] {
			t.Errorf("%s: posição %d = %q, quer %q (todas: %v)", nome, i, veio[i], quer[i], veio)
		}
	}
}

func criterio(r motor.Resultado, chave string) (motor.Criterio, bool) {
	for _, c := range r.Criterios {
		if c.Chave == chave {
			return c, true
		}
	}
	return motor.Criterio{}, false
}

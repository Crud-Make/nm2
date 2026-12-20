package prescricaopenal

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
)

var hojeDeTeste = time.Date(2026, 12, 20, 0, 0, 0, 0, time.UTC)

// furto é o exemplo de criminal.md §8: furto simples, réu com 20 anos no fato.
var furto = map[string]any{
	"crime": "furto simples, CP art. 155", "penaMaximaAnos": 4, "penaAplicadaAnos": "1", "penaAplicadaMeses": 2,
	"tipoFato": "consumado", "dataFato": "2021-02-01", "dataNascimentoReu": "2000-06-01",
	"dataRecebimentoDenuncia": "2022-03-10", "dataSentenca": "2025-05-05", "dataTransitoAcusacao": "2025-05-20",
}

func form(base map[string]any, extras ...map[string]any) json.RawMessage {
	f := map[string]any{}
	for _, m := range append([]map[string]any{base}, extras...) {
		for k, v := range m {
			if v == nil {
				delete(f, k)
				continue
			}
			f[k] = v
		}
	}
	b, _ := json.Marshal(f)
	return b
}

func calcular(t *testing.T, form json.RawMessage) motor.Resultado {
	t.Helper()
	r, err := Novo().Calcular(context.Background(), motor.Entrada{Formulario: form, Hoje: hojeDeTeste}, nil)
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
	t.Fatalf("resumo sem %s: %+v", chave, r.Resumo)
	return ""
}

// prazoDe devolve o prazo da espécie na tabela "Prazos".
func prazoDe(t *testing.T, r motor.Resultado, nome string) string {
	t.Helper()
	for _, l := range r.Tabelas[0].Linhas {
		if *l.Valores["especie"] == nome && l.Valores["prazo"] != nil {
			return *l.Valores["prazo"]
		}
	}
	t.Fatalf("Prazos sem o prazo de %s", nome)
	return ""
}

func intervalosDe(r motor.Resultado, nome string) []motor.Linha {
	var out []motor.Linha
	for _, l := range r.Tabelas[1].Linhas {
		if *l.Valores["especie"] == nome {
			out = append(out, l)
		}
	}
	return out
}

func criterio(t *testing.T, r motor.Resultado, chave string) motor.Criterio {
	t.Helper()
	for _, c := range r.Criterios {
		if c.Chave == chave {
			return c
		}
	}
	t.Fatalf("critérios sem %s", chave)
	return motor.Criterio{}
}

// Nomes das espécies como saem nas tabelas.
const (
	nomeAbstrata      = "Abstrata (pretensão punitiva pela pena máxima)"
	nomeRetroativa    = "Retroativa (pena aplicada, para trás)"
	nomeIntercorrente = "Intercorrente (pena aplicada, depois da sentença)"
	nomeExecutoria    = "Executória (pretensão executória)"
)

func dia(s string) time.Time {
	d, _ := time.Parse(time.DateOnly, s)
	return d
}

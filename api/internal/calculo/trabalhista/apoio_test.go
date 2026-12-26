package trabalhista

import (
	"context"
	"encoding/json"
	"errors"
	"math/big"
	"testing"
	"time"

	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
)

// leitorFalso devolve, para toda série, o mesmo valor em todo mês pedido; o salário mínimo é R$ 1.518,00.
type leitorFalso struct{ faltando string }

func (l leitorFalso) Serie(_ context.Context, nome, de, ate string) (map[string]*big.Rat, error) {
	v := big.NewRat(1, 10) // 0,1% ao mês
	if nome == motor.SerieSalarioMinimo {
		v = big.NewRat(1518, 1)
	}
	out := map[string]*big.Rat{}
	inicio, err := time.Parse("2006-01", de)
	if err != nil {
		return nil, err
	}
	for m := inicio; m.Format("2006-01") <= ate; m = m.AddDate(0, 1, 0) {
		if nome+" "+m.Format("2006-01") != l.faltando {
			out[m.Format("2006-01")] = v
		}
	}
	return out, nil
}

var hojeDeTeste = time.Date(2026, time.December, 20, 15, 0, 0, 0, time.UTC)

// formularioDoExemplo é o §10 de trabalhista.md (cenário 25); mudar troca chaves (nil apaga).
func formularioDoExemplo(mudar map[string]any) json.RawMessage {
	f := map[string]any{"numeroProcesso": "0000123-45.2025.5.04.0001", "autor": "Fulano", "reu": "Empresa Ltda",
		"dataAdmissao": "2022-05-02", "dataDispensa": "2025-03-15", "modalidadeRescisao": "sem_justa_causa",
		"avisoPrevio": "indenizado", "dataAjuizamento": "2025-06-10", "dataCalculo": "2026-11-30",
		"salarioBase": "3000", "jornadaSemanal": "44", "categoria": "comum",
		"ferias": []map[string]any{{"inicio": "2022-05-02", "gozadas": true, "pagas": true},
			{"inicio": "2023-05-02", "gozadas": false, "pagas": false}},
	}
	for k, v := range mudar {
		if v == nil {
			delete(f, k)
		} else {
			f[k] = v
		}
	}
	b, err := json.Marshal(f)
	if err != nil {
		panic(err)
	}
	return b
}

func calcular(t *testing.T, mudar map[string]any) motor.Resultado {
	t.Helper()
	res, err := Novo().Calcular(context.Background(), motor.Entrada{Formulario: formularioDoExemplo(mudar),
		Hoje: hojeDeTeste}, leitorFalso{})
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func campoDoErro(err error) string {
	if ec, ok := errors.AsType[*motor.ErroDeCampo](err); ok {
		return ec.Campo
	}
	return ""
}

func tabela(t *testing.T, res motor.Resultado, chave string) motor.Tabela {
	t.Helper()
	for _, tb := range res.Tabelas {
		if tb.Chave == chave {
			return tb
		}
	}
	t.Fatalf("resultado sem a tabela %s", chave)
	return motor.Tabela{}
}

// linhas indexa as linhas de uma tabela pela coluna chave.
func linhas(tb motor.Tabela, coluna string) map[string]map[string]*string {
	out := map[string]map[string]*string{}
	for _, l := range tb.Linhas {
		if v := l.Valores[coluna]; v != nil {
			out[*v] = l.Valores
		}
	}
	return out
}

func errorsAsIndices(err error) (*motor.ErroDeIndices, bool) {
	return errors.AsType[*motor.ErroDeIndices](err)
}

func dia(s string) time.Time {
	d, err := time.Parse(time.DateOnly, s)
	if err != nil {
		panic(err)
	}
	return d
}

// valores são as chaves das opções, para validar o que veio no formulário.
func valores(ops []motor.Opcao) []string {
	out := make([]string, 0, len(ops))
	for _, o := range ops {
		out = append(out, o.Valor)
	}
	return out
}

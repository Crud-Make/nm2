package painel

import (
	"fmt"
	"strings"
	"time"

	"github.com/Crud-Make/nm2/api/internal/financeiro"
)

// periodosDoFio é quantos períodos o fio dos cartões mostra, terminando no atual (como o do Entrou).
const periodosDoFio = 6

// intervalo é um período fechado de datas civis (00:00 UTC, como as datas do banco).
type intervalo struct{ inicio, fim time.Time }

// de e ate cercam o período em instantes de São Paulo: [de, ate).
func (i intervalo) de() time.Time  { return instanteSP(i.inicio) }
func (i intervalo) ate() time.Time { return instanteSP(i.fim.AddDate(0, 0, 1)) }

// serieDoFio devolve os 6 períodos que terminam no atual, do mais antigo ao atual: mês civil ou semana de segunda a
// domingo, a mesma regra do financeiro (periodo.go).
func serieDoFio(periodo string, inicio, fim time.Time) []intervalo {
	serie := make([]intervalo, periodosDoFio)
	serie[periodosDoFio-1] = intervalo{inicio, fim}
	for i := periodosDoFio - 2; i >= 0; i-- {
		atual := serie[i+1].inicio
		if periodo == financeiro.Semanal {
			serie[i] = intervalo{atual.AddDate(0, 0, -7), atual.AddDate(0, 0, -1)}
		} else {
			serie[i] = intervalo{atual.AddDate(0, -1, 0), atual.AddDate(0, 0, -1)}
		}
	}
	return serie
}

// variacao é (atual − anterior) / anterior em %, inteiro mais próximo com o meio para longe do zero; anterior ≤ 0 não
// tem variação (mesma regra do Entrou).
func variacao(atual, anterior int64) *int64 {
	if anterior <= 0 {
		return nil
	}
	num := (atual - anterior) * 100
	q, r := num/anterior, num%anterior
	if r < 0 {
		r = -r
	}
	if 2*r >= anterior {
		if num < 0 {
			q--
		} else {
			q++
		}
	}
	return &q
}

// variacaoDoFio compara o último período do fio com o penúltimo.
func variacaoDoFio(fio []int64) *int64 {
	if len(fio) < 2 {
		return nil
	}
	return variacao(fio[len(fio)-1], fio[len(fio)-2])
}

// pctDaMeta é round(recebido / alvo * 100); sem meta, nulo.
func pctDaMeta(recebido int64, alvo *int64) *int64 {
	if alvo == nil || *alvo <= 0 {
		return nil
	}
	pct := (recebido*100 + *alvo/2) / *alvo
	return &pct
}

// reais formata centavos como "R$ 1.234,56" sem passar por float.
func reais(centavos int64) string {
	sinal := ""
	if centavos < 0 {
		sinal, centavos = "-", -centavos
	}
	inteiro := fmt.Sprint(centavos / 100)
	var b strings.Builder
	for i, d := range inteiro {
		if i > 0 && (len(inteiro)-i)%3 == 0 {
			b.WriteByte('.')
		}
		b.WriteRune(d)
	}
	return fmt.Sprintf("%sR$ %s,%02d", sinal, b.String(), centavos%100)
}

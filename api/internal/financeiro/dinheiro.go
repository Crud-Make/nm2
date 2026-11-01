package financeiro

import (
	"time"
	_ "time/tzdata" // o "hoje" do escritório não pode depender do fuso do contêiner
)

// fusoSP é o "hoje" da spec 038 (decisão 3); sem a base de fusos, -03 (sem horário de verão desde 2019).
var fusoSP = func() *time.Location {
	if fuso, err := time.LoadLocation("America/Sao_Paulo"); err == nil {
		return fuso
	}
	return time.FixedZone("-03", -3*60*60)
}()

// hojeSP é a data civil de São Paulo em agora, em 00:00 UTC para comparar com as datas do banco.
func hojeSP(agora time.Time) time.Time {
	t := agora.In(fusoSP)
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

// dividirParcelas reparte o total em n parcelas iguais em centavos, com a sobra inteira na última (item 2).
// Quem chama garante n >= 1 e total >= n, então toda parcela é > 0.
func dividirParcelas(total int64, n int) []int64 {
	base := total / int64(n)
	valores := make([]int64, n)
	for i := range valores {
		valores[i] = base
	}
	valores[n-1] = total - base*int64(n-1)
	return valores
}

// vencimentos dá n datas mensais a partir da primeira; dia que não existe no mês cai no último dia (item 4).
func vencimentos(primeiro time.Time, n int) []time.Time {
	datas := make([]time.Time, n)
	for i := range datas {
		inicio := time.Date(primeiro.Year(), primeiro.Month()+time.Month(i), 1, 0, 0, 0, 0, time.UTC)
		ultimo := inicio.AddDate(0, 1, -1).Day()
		datas[i] = inicio.AddDate(0, 0, min(primeiro.Day(), ultimo)-1)
	}
	return datas
}

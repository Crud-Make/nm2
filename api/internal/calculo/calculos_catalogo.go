package calculo

import (
	"context"
	"fmt"
	"slices"
	"time"
)

// prazoDosIndices é o tempo sem importação que marca o catálogo (cenário 39).
const prazoDosIndices = 40 * 24 * time.Hour

// estadoDosIndices diz se o job de índices está parado há mais de 40 dias (nenhuma série importada nesse prazo, ou
// tabela vazia) e o mês mais antigo entre os últimos meses das séries importadas (nil sem nenhuma).
// O prazo conta da importação, não do mês: o SGS publica o mês com atraso de semanas e o catálogo viveria marcado.
func (s *Servico) estadoDosIndices(ctx context.Context) (bool, *string, error) {
	linhas, err := s.q().ListarUltimosMeses(ctx)
	if err != nil {
		return false, nil, fmt.Errorf("últimos meses dos índices: %w", err)
	}
	var ultimaImportacao, maisAntigo time.Time
	for _, l := range linhas {
		if !slices.Contains(seriesImportadas, l.Indice) {
			continue
		}
		if l.ImportadoEm.Time.After(ultimaImportacao) {
			ultimaImportacao = l.ImportadoEm.Time
		}
		if maisAntigo.IsZero() || l.UltimoMes.Time.Before(maisAntigo) {
			maisAntigo = l.UltimoMes.Time
		}
	}
	if maisAntigo.IsZero() {
		return true, nil, nil
	}
	mes := maisAntigo.Format("2006-01")
	return s.agora().Sub(ultimaImportacao) > prazoDosIndices, &mes, nil
}

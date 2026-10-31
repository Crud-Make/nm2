package audiencia

import (
	"math"
	"time"
)

// Semaforo é a cor de relance da preparação, calculada e nunca guardada (spec 033, cenário 9).
type Semaforo struct {
	Cor    string `json:"cor"`
	Rotulo string `json:"rotulo"`
}

// preparo é concluídos ÷ total, arredondado; barema vazio = 0 (cenário 8).
func preparo(total, feitos int64) int {
	if total == 0 {
		return 0
	}
	return int(math.Round(float64(feitos) * 100 / float64(total)))
}

// semaforo segue a ordem do NM ONE: status, pronto, urgência, atenção, pendência e, por fim, em preparação.
func semaforo(status string, dataHora, agora time.Time, pct int, testemunhasPendentes int64) Semaforo {
	switch status {
	case "realizada":
		return Semaforo{"verde", "Realizada"}
	case "cancelada":
		return Semaforo{"cinza", "Cancelada"}
	case "redesignada":
		return Semaforo{"cinza", "Redesignada"}
	}
	dias := math.Ceil(dataHora.Sub(agora).Hours() / 24)
	switch {
	case pct == 100 && testemunhasPendentes == 0:
		return Semaforo{"verde", "Preparação concluída"}
	case dias <= 2:
		return Semaforo{"vermelho", "Urgente"}
	case dias <= 5 && pct < 60:
		return Semaforo{"laranja", "Atenção"}
	case testemunhasPendentes > 0 || pct < 40:
		return Semaforo{"amarelo", "Aguardando informações"}
	}
	return Semaforo{"azul", "Em preparação"}
}

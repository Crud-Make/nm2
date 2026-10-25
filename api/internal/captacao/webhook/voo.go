package webhook

import (
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

// maxEmVoo é quantas entregas um destino recebe ao mesmo tempo: destino lento não ocupa a fila inteira.
const maxEmVoo = 2

// esperaVaga é o adiamento do job que achou o destino cheio; adiar não conta tentativa.
const esperaVaga = 5 * time.Second

// emVoo conta as entregas em andamento por destino neste processo (a API roda numa instância só).
type emVoo struct {
	mu         sync.Mutex
	porDestino map[pgtype.UUID]int
}

// pegar reserva uma vaga do destino; false quando já há maxEmVoo em andamento.
func (v *emVoo) pegar(destino pgtype.UUID) bool {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.porDestino[destino] >= maxEmVoo {
		return false
	}
	v.porDestino[destino]++
	return true
}

func (v *emVoo) soltar(destino pgtype.UUID) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.porDestino[destino]--; v.porDestino[destino] <= 0 {
		delete(v.porDestino, destino)
	}
}

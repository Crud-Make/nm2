package minutas

import (
	"errors"
	"fmt"
	"time"
	_ "time/tzdata" // o mês do painel não pode depender do fuso do contêiner
)

// ErrMesInvalido é o ?mes fora de AAAA-MM: vira 400.
var ErrMesInvalido = errors.New("minutas: mês inválido")

var fusoDoPainel = carregarFuso()

func carregarFuso() *time.Location {
	l, err := time.LoadLocation("America/Sao_Paulo")
	if err != nil {
		panic(fmt.Sprintf("minutas: fuso do painel: %v", err)) // o tzdata embutido garante o fuso
	}
	return l
}

// intervaloDoMes devolve o rótulo e o [início, fim) do mês em São Paulo, em UTC; vazio é o mês de agora.
func intervaloDoMes(mes string, agora time.Time) (string, time.Time, time.Time, error) {
	var inicio time.Time
	if mes == "" {
		a := agora.In(fusoDoPainel)
		inicio = time.Date(a.Year(), a.Month(), 1, 0, 0, 0, 0, fusoDoPainel)
	} else {
		t, err := time.ParseInLocation("2006-01", mes, fusoDoPainel)
		if err != nil || len(mes) != len("2006-01") {
			return "", time.Time{}, time.Time{}, ErrMesInvalido
		}
		inicio = t
	}
	fim := inicio.AddDate(0, 1, 0)
	return inicio.Format("2006-01"), inicio.UTC(), fim.UTC(), nil
}

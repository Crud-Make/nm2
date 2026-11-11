package google

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"
)

// Bloco é um intervalo ocupado no calendário.
type Bloco struct {
	Inicio time.Time
	Fim    time.Time
}

type pedidoFreeBusy struct {
	TimeMin time.Time `json:"timeMin"`
	TimeMax time.Time `json:"timeMax"`
	Items   []struct {
		ID string `json:"id"`
	} `json:"items"`
}

type respostaFreeBusy struct {
	Calendars map[string]struct {
		Busy []struct {
			Start time.Time `json:"start"`
			End   time.Time `json:"end"`
		} `json:"busy"`
		Errors []struct {
			Reason string `json:"reason"`
		} `json:"errors"`
	} `json:"calendars"`
}

// Livres consulta o freeBusy e devolve os blocos ocupados entre de e ate; o livre é o complemento, calculado por quem chama.
func (a *Agenda) Livres(ctx context.Context, calendario string, de, ate time.Time) ([]Bloco, error) {
	pedido := pedidoFreeBusy{TimeMin: de.UTC(), TimeMax: ate.UTC()}
	pedido.Items = append(pedido.Items, struct {
		ID string `json:"id"`
	}{ID: calendario})
	r, err := a.chamar(ctx, http.MethodPost, "/freeBusy", pedido)
	if err != nil {
		return nil, err
	}
	var saida respostaFreeBusy
	if err := decodificar(r, http.StatusOK, &saida, "freeBusy"); err != nil {
		return nil, err
	}
	cal, ok := saida.Calendars[calendario]
	if !ok {
		return nil, errors.New("freeBusy sem o calendário pedido")
	}
	// Erro por calendário (notFound, backendError) vem com 200: sem a lista, nada é livre de verdade.
	if len(cal.Errors) > 0 {
		return nil, fmt.Errorf("freeBusy do calendário: %s: %w", cal.Errors[0].Reason, ErrIndisponivel)
	}
	blocos := make([]Bloco, 0, len(cal.Busy))
	for _, b := range cal.Busy {
		blocos = append(blocos, Bloco{Inicio: b.Start, Fim: b.End})
	}
	return blocos, nil
}

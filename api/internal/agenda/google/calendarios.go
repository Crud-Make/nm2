package google

import (
	"context"
	"net/http"
	"net/url"
)

// Calendario é um calendário da conta que o admin pode escolher.
type Calendario struct {
	ID        string
	Nome      string
	Principal bool
}

type paginaCalendarios struct {
	Items []struct {
		ID      string `json:"id"`
		Summary string `json:"summary"`
		Primary bool   `json:"primary"`
	} `json:"items"`
	NextPageToken string `json:"nextPageToken"`
}

// Calendarios lista os calendários em que a conta pode criar evento, seguindo as páginas.
func (a *Agenda) Calendarios(ctx context.Context) ([]Calendario, error) {
	var lista []Calendario
	pagina := ""
	for {
		q := url.Values{"minAccessRole": {"writer"}}
		if pagina != "" {
			q.Set("pageToken", pagina)
		}
		r, err := a.chamar(ctx, http.MethodGet, "/users/me/calendarList?"+q.Encode(), nil)
		if err != nil {
			return nil, err
		}
		var saida paginaCalendarios
		if err := decodificar(r, http.StatusOK, &saida, "listar calendários"); err != nil {
			return nil, err
		}
		for _, c := range saida.Items {
			lista = append(lista, Calendario{ID: c.ID, Nome: c.Summary, Principal: c.Primary})
		}
		if saida.NextPageToken == "" {
			return lista, nil
		}
		pagina = saida.NextPageToken
	}
}

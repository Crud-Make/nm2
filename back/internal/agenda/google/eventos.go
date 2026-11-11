package google

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// NovoEvento é o que a marcação manda ao Google.
type NovoEvento struct {
	Titulo    string
	Descricao string
	Inicio    time.Time
	Fim       time.Time
}

// Evento é o evento como está no Google agora.
type Evento struct {
	ID        string
	Link      string
	Inicio    time.Time
	Fim       time.Time
	Cancelado bool
}

type horario struct {
	DateTime time.Time `json:"dateTime"`
}

type eventoGoogle struct {
	ID          string  `json:"id,omitempty"`
	Summary     string  `json:"summary,omitempty"`
	Description string  `json:"description,omitempty"`
	Start       horario `json:"start"`
	End         horario `json:"end"`
	Status      string  `json:"status,omitempty"`
	HTMLLink    string  `json:"htmlLink,omitempty"`
}

// IDEvento tira a chave de idempotência (uuid) para o id do Google: hex minúsculo, sem hífen (base32hex).
func IDEvento(chave string) string {
	return strings.ToLower(strings.ReplaceAll(chave, "-", ""))
}

func caminhoEventos(calendario string) string {
	return "/calendars/" + url.PathEscape(calendario) + "/events"
}

// CriarEvento cria o evento com id fixo na chave; repetir a chave devolve o evento já criado.
func (a *Agenda) CriarEvento(ctx context.Context, calendario, chave string, e NovoEvento) (Evento, error) {
	id := IDEvento(chave)
	corpo := eventoGoogle{ID: id, Summary: e.Titulo, Description: e.Descricao, Start: horario{e.Inicio}, End: horario{e.Fim}}
	r, err := a.chamar(ctx, http.MethodPost, caminhoEventos(calendario), corpo)
	if err != nil {
		return Evento{}, err
	}
	if r.status == http.StatusConflict && motivo(r) == "duplicate" {
		return a.Evento(ctx, calendario, id)
	}
	var saida eventoGoogle
	if err := decodificar(r, http.StatusOK, &saida, "criar evento"); err != nil {
		return Evento{}, err
	}
	return saida.evento(), nil
}

// Evento lê o evento; 404 ou 410 viram ErrNaoEncontrado.
func (a *Agenda) Evento(ctx context.Context, calendario, id string) (Evento, error) {
	r, err := a.chamar(ctx, http.MethodGet, caminhoEventos(calendario)+"/"+url.PathEscape(id), nil)
	if err != nil {
		return Evento{}, err
	}
	if sumiu(r.status) {
		return Evento{}, ErrNaoEncontrado
	}
	var saida eventoGoogle
	if err := decodificar(r, http.StatusOK, &saida, "ler evento"); err != nil {
		return Evento{}, err
	}
	return saida.evento(), nil
}

// ApagarEvento apaga o evento; já apagado no Google (404 ou 410) não é erro.
func (a *Agenda) ApagarEvento(ctx context.Context, calendario, id string) error {
	r, err := a.chamar(ctx, http.MethodDelete, caminhoEventos(calendario)+"/"+url.PathEscape(id), nil)
	if err != nil {
		return err
	}
	if sumiu(r.status) {
		return nil
	}
	if r.status != http.StatusNoContent && r.status != http.StatusOK {
		return fmt.Errorf("apagar evento: status %d", r.status)
	}
	return nil
}

func sumiu(status int) bool {
	return status == http.StatusNotFound || status == http.StatusGone
}

func (e eventoGoogle) evento() Evento {
	return Evento{ID: e.ID, Link: e.HTMLLink, Inicio: e.Start.DateTime, Fim: e.End.DateTime, Cancelado: e.Status == "cancelled"}
}

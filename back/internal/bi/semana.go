package bi

import (
	"errors"
	"time"
	_ "time/tzdata" // a semana do escritório não pode depender do fuso do contêiner
)

// ErrSemanaInvalida é o início que não é data ou não é segunda-feira: vira 422.
var ErrSemanaInvalida = errors.New("bi: a semana começa numa segunda-feira (AAAA-MM-DD)")

// fuso é o do escritório: a semana vai de segunda a domingo em São Paulo (spec 039, item 2; defeito 3).
var fuso = carregarFuso()

func carregarFuso() *time.Location {
	if l, err := time.LoadLocation("America/Sao_Paulo"); err == nil {
		return l
	}
	return time.FixedZone("BRT", -3*60*60)
}

// Semana é a segunda-feira 00:00 em São Paulo.
type Semana struct{ Inicio time.Time }

// SemanaDe lê AAAA-MM-DD e exige segunda-feira.
func SemanaDe(s string) (Semana, error) {
	d, err := time.ParseInLocation(time.DateOnly, s, fuso)
	if err != nil || d.Weekday() != time.Monday {
		return Semana{}, ErrSemanaInvalida
	}
	return Semana{Inicio: d}, nil
}

// semanaDoInstante é a semana em que o instante cai, no relógio de São Paulo: domingo 21 h ainda é domingo.
func semanaDoInstante(t time.Time) Semana {
	l := t.In(fuso)
	dia := time.Date(l.Year(), l.Month(), l.Day(), 0, 0, 0, 0, fuso)
	recuo := (int(dia.Weekday()) + 6) % 7 // segunda = 0, domingo = 6
	return Semana{Inicio: dia.AddDate(0, 0, -recuo)}
}

// Fim é a segunda seguinte, exclusiva.
func (s Semana) Fim() time.Time { return s.Inicio.AddDate(0, 0, 7) }

// Anterior é a semana de antes, para a comparação.
func (s Semana) Anterior() Semana { return Semana{Inicio: s.Inicio.AddDate(0, 0, -7)} }

// Data é a segunda no formato AAAA-MM-DD.
func (s Semana) Data() string { return s.Inicio.Format(time.DateOnly) }

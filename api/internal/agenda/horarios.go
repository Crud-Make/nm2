package agenda

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agenda/google"
	"github.com/Crud-Make/nm2/api/internal/agenda/internal/db"
)

// Horário de atendimento (spec 006, cenário 6): segunda a sexta, 9h às 18h, blocos de 60 min, no fuso do escritório.
const (
	horaAbre     = 9
	horaFecha    = 18
	duracao      = time.Hour
	antecedencia = 2 * time.Hour
	horizonte    = 14 * 24 * time.Hour
)

// MaxHorarios é o corte de HorariosLivres: a lista desse tamanho pode estar incompleta.
const MaxHorarios = 3

// Horario é um bloco livre oferecido ao cliente.
type Horario struct {
	Inicio time.Time
	Fim    time.Time
}

// HorariosLivres devolve até 3 blocos livres, de preferência em dias diferentes. de e ate são opcionais:
// o padrão é agora+2 h até agora+14 dias, e nenhum dos dois passa desses limites.
func (m *Modulo) HorariosLivres(ctx context.Context, tenant pgtype.UUID, de, ate *time.Time) ([]Horario, error) {
	return m.HorariosLivresDaPessoa(ctx, tenant, pgtype.UUID{}, de, ate)
}

// HorariosLivresDaPessoa usa o horário de trabalho da pessoa, quando ela tem um; sem pessoa ou sem faixa, o padrão.
func (m *Modulo) HorariosLivresDaPessoa(ctx context.Context, tenant, usuario pgtype.UUID, de, ate *time.Time) ([]Horario, error) {
	d, a, err := Intervalo(m.agora(), de, ate)
	if err != nil {
		return nil, err
	}
	if usuario.Valid {
		if err := usuarioExiste(ctx, db.New(m.pool), tenant, usuario); err != nil {
			return nil, err
		}
	}
	s, err := semanaGravada(ctx, db.New(m.pool), tenant, usuario)
	if err != nil {
		return nil, err
	}
	ctx, cancelar := context.WithTimeout(ctx, prazoGoogle)
	defer cancelar()
	con, err := m.abrir(ctx, tenant)
	if err != nil {
		return nil, err
	}
	ocupados, err := con.cal.Livres(ctx, con.calendarioID, d, a)
	if err != nil {
		return nil, m.tratar(ctx, tenant, fmt.Errorf("ler freebusy: %w", err))
	}
	var livres []Horario
	for _, h := range m.candidatos(d, a, s) {
		if !sobrepoe(h, ocupados) {
			livres = append(livres, h)
		}
	}
	return escolher(livres, m.fuso), nil
}

// Intervalo é o período que HorariosLivres olha de verdade: de e ate não passam dos limites dela.
func Intervalo(agora time.Time, de, ate *time.Time) (time.Time, time.Time, error) {
	d, a := agora.Add(antecedencia), agora.Add(horizonte)
	if de != nil && de.After(d) {
		d = *de
	}
	if ate != nil && ate.Before(a) {
		a = *ate
	}
	if !a.After(d) {
		return time.Time{}, time.Time{}, ErrIntervalo
	}
	return d, a, nil
}

// candidatos lista os blocos do atendimento que cabem inteiros em [de, ate].
func (m *Modulo) candidatos(de, ate time.Time, s semanaDaPessoa) []Horario {
	de = de.In(m.fuso)
	var itens []Horario
	for dia := 0; ; dia++ {
		d := time.Date(de.Year(), de.Month(), de.Day()+dia, 0, 0, 0, 0, m.fuso)
		if !d.Before(ate) {
			return itens
		}
		janelas := [][2]int{{horaAbre * 60, horaFecha * 60}}
		if s != nil {
			janelas = s[d.Weekday()]
		} else if !diaUtil(d) {
			janelas = nil
		}
		for _, j := range janelas {
			for t := j[0]; t+60 <= j[1]; t += 60 {
				ini := time.Date(d.Year(), d.Month(), d.Day(), t/60, t%60, 0, 0, m.fuso)
				if !ini.Before(de) && !ini.Add(duracao).After(ate) {
					itens = append(itens, Horario{Inicio: ini, Fim: ini.Add(duracao)})
				}
			}
		}
	}
}

func diaUtil(t time.Time) bool {
	return t.Weekday() != time.Saturday && t.Weekday() != time.Sunday
}

// noAtendimento diz se o início é uma hora cheia de dia útil dentro do expediente.
func noAtendimento(t time.Time) bool {
	return diaUtil(t) && t.Minute() == 0 && t.Second() == 0 && t.Nanosecond() == 0 && t.Hour() >= horaAbre && t.Hour() < horaFecha
}

func sobrepoe(h Horario, ocupados []google.Bloco) bool {
	for _, b := range ocupados {
		if b.Inicio.Before(h.Fim) && b.Fim.After(h.Inicio) {
			return true
		}
	}
	return false
}

// escolher pega o primeiro bloco de cada dia, até 3 dias; se faltar dia, completa com os próximos blocos.
func escolher(livres []Horario, fuso *time.Location) []Horario {
	var saida []Horario
	vistos := map[string]bool{}
	usado := map[time.Time]bool{}
	for _, h := range livres {
		dia := h.Inicio.In(fuso).Format(time.DateOnly)
		if len(saida) < MaxHorarios && !vistos[dia] {
			vistos[dia] = true
			usado[h.Inicio] = true
			saida = append(saida, h)
		}
	}
	for _, h := range livres {
		if len(saida) < MaxHorarios && !usado[h.Inicio] {
			saida = append(saida, h)
		}
	}
	slices.SortFunc(saida, func(a, b Horario) int { return a.Inicio.Compare(b.Inicio) })
	return saida
}

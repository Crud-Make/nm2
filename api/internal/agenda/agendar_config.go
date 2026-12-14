package agenda

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agenda/internal/db"
)

// ErrConfigInvalida vira 422: expediente sem sentido (fecha antes de abrir, pausa fora, campo fora da faixa).
var ErrConfigInvalida = errors.New("configuração do agendamento inválida")

// Faixa é um intervalo do dia em "HH:MM".
type Faixa struct {
	De  string `json:"de"`
	Ate string `json:"ate"`
}

// ConfigAgendamento é o expediente do link de agendamento (spec 047, 0100), no formato do contrato.
type ConfigAgendamento struct {
	Endereco            string  `json:"endereco"`
	NomeEscritorio      string  `json:"nomeEscritorio"`
	DiasSemana          []int32 `json:"diasSemana"`
	Abre                string  `json:"abre"`
	Fecha               string  `json:"fecha"`
	PausaInicio         string  `json:"pausaInicio"`
	PausaFim            string  `json:"pausaFim"`
	Preferido           []Faixa `json:"preferido"`
	DuracaoMin          int32   `json:"duracaoMin"`
	AntecedenciaMin     int32   `json:"antecedenciaMin"`
	HorizonteDias       int32   `json:"horizonteDias"`
	TemplateConfirmacao *string `json:"templateConfirmacao"`
}

// configPadrao é o expediente fixo do NM ONE (agenda_publica.sql:10-15,52-76), usado até o escritório salvar o seu.
func configPadrao() ConfigAgendamento {
	return ConfigAgendamento{
		DiasSemana: []int32{1, 2, 3, 4, 5}, Abre: "08:00", Fecha: "17:00", PausaInicio: "12:00", PausaFim: "13:00",
		Preferido:  []Faixa{{De: "09:00", Ate: "11:30"}, {De: "13:30", Ate: "16:30"}},
		DuracaoMin: 30, AntecedenciaMin: 60, HorizonteDias: 10,
	}
}

// VerConfigAgendamento devolve a configuração salva ou o padrão do NM ONE.
func (m *Modulo) VerConfigAgendamento(ctx context.Context, tenant pgtype.UUID) (ConfigAgendamento, error) {
	return lerConfig(ctx, db.New(m.pool), tenant)
}

func lerConfig(ctx context.Context, q *db.Queries, tenant pgtype.UUID) (ConfigAgendamento, error) {
	c, err := q.BuscarConfigAgendamento(ctx, tenant)
	if errors.Is(err, pgx.ErrNoRows) {
		return configPadrao(), nil
	}
	if err != nil {
		return ConfigAgendamento{}, fmt.Errorf("buscar config do agendamento: %w", err)
	}
	var pref []Faixa
	if err := json.Unmarshal(c.Preferido, &pref); err != nil {
		return ConfigAgendamento{}, fmt.Errorf("ler faixas preferidas: %w", err)
	}
	out := ConfigAgendamento{
		Endereco: c.Endereco, NomeEscritorio: c.NomeEscritorio, DiasSemana: c.DiasSemana, Abre: hhmm(c.Abre),
		Fecha: hhmm(c.Fecha), PausaInicio: hhmm(c.PausaInicio), PausaFim: hhmm(c.PausaFim), Preferido: pref,
		DuracaoMin: c.DuracaoMin, AntecedenciaMin: c.AntecedenciaMin, HorizonteDias: c.HorizonteDias,
	}
	if c.TemplateConfirmacao.Valid {
		out.TemplateConfirmacao = &c.TemplateConfirmacao.String
	}
	return out, nil
}

// SalvarConfigAgendamento valida e grava a configuração do escritório (PUT só de admin).
func (m *Modulo) SalvarConfigAgendamento(ctx context.Context, tenant, quem pgtype.UUID, c ConfigAgendamento) (ConfigAgendamento, error) {
	c.Endereco, c.NomeEscritorio = strings.TrimSpace(c.Endereco), strings.TrimSpace(c.NomeEscritorio)
	r, err := regraDe(c)
	if err != nil {
		return ConfigAgendamento{}, err
	}
	if c.Preferido == nil {
		c.Preferido = []Faixa{}
	}
	pref, err := json.Marshal(c.Preferido)
	if err != nil {
		return ConfigAgendamento{}, fmt.Errorf("gravar faixas preferidas: %w", err)
	}
	p := db.SalvarConfigAgendamentoParams{
		TenantID: tenant, Endereco: c.Endereco, NomeEscritorio: c.NomeEscritorio, DiasSemana: c.DiasSemana,
		Abre: horaPG(r.abre), Fecha: horaPG(r.fecha), PausaInicio: pausaPG(r, r.pausaIni), PausaFim: pausaPG(r, r.pausaFim),
		Preferido: pref, DuracaoMin: c.DuracaoMin, AntecedenciaMin: c.AntecedenciaMin, HorizonteDias: c.HorizonteDias,
		AtualizadoPor: quem,
	}
	if c.TemplateConfirmacao != nil && strings.TrimSpace(*c.TemplateConfirmacao) != "" {
		p.TemplateConfirmacao = pgtype.Text{String: strings.TrimSpace(*c.TemplateConfirmacao), Valid: true}
	}
	if _, err := db.New(m.pool).SalvarConfigAgendamento(ctx, p); err != nil {
		return ConfigAgendamento{}, fmt.Errorf("salvar config do agendamento: %w", err)
	}
	return lerConfig(ctx, db.New(m.pool), tenant)
}

// regra é a configuração em minutos do dia, pronta para montar a grade.
type regra struct {
	dias                             []int32
	abre, fecha, pausaIni, pausaFim  int
	temPausa                         bool
	duracao, antecedencia, horizonte int
	preferido                        [][2]int
	pessoa                           semanaDaPessoa // faixas da pessoa do link; nil = expediente acima
}

// regraDe confere a configuração e converte as horas; qualquer campo fora vira ErrConfigInvalida.
func regraDe(c ConfigAgendamento) (regra, error) {
	r := regra{dias: c.DiasSemana, duracao: int(c.DuracaoMin), antecedencia: int(c.AntecedenciaMin), horizonte: int(c.HorizonteDias)}
	var ok [4]bool
	r.abre, ok[0] = minutos(c.Abre)
	r.fecha, ok[1] = minutos(c.Fecha)
	r.pausaIni, ok[2] = minutos(c.PausaInicio)
	r.pausaFim, ok[3] = minutos(c.PausaFim)
	r.temPausa = c.PausaInicio != "" || c.PausaFim != ""
	if !r.temPausa {
		ok[2], ok[3], r.pausaFim = true, true, 1
	}
	if slices.Contains(ok[:], false) || r.abre >= r.fecha || r.pausaIni >= r.pausaFim || foraDasFaixas(c) {
		return regra{}, ErrConfigInvalida
	}
	for _, f := range c.Preferido {
		de, ok1 := minutos(f.De)
		ate, ok2 := minutos(f.Ate)
		if !ok1 || !ok2 || de > ate {
			return regra{}, ErrConfigInvalida
		}
		r.preferido = append(r.preferido, [2]int{de, ate})
	}
	return r, nil
}

// foraDasFaixas confere os limites do contrato que não são horas.
func foraDasFaixas(c ConfigAgendamento) bool {
	return len(c.DiasSemana) == 0 || slices.ContainsFunc(c.DiasSemana, func(d int32) bool { return d < 0 || d > 6 }) ||
		c.DuracaoMin < 15 || c.DuracaoMin > 240 || c.AntecedenciaMin < 0 || c.AntecedenciaMin > 2880 ||
		c.HorizonteDias < 1 || c.HorizonteDias > 60 || len(c.Preferido) > 6 || len(c.Endereco) > 300 || len(c.NomeEscritorio) > 120
}

// minutos lê "HH:MM" estrito.
func minutos(s string) (int, bool) {
	t, err := time.Parse("15:04", s)
	if err != nil || len(s) != 5 {
		return 0, false
	}
	return t.Hour()*60 + t.Minute(), true
}

func hhmm(t pgtype.Time) string {
	if !t.Valid {
		return ""
	}
	m := t.Microseconds / int64(time.Minute/time.Microsecond)
	return fmt.Sprintf("%02d:%02d", m/60, m%60)
}

func pausaPG(r regra, minuto int) pgtype.Time {
	if !r.temPausa {
		return pgtype.Time{}
	}
	return horaPG(minuto)
}

func horaPG(minuto int) pgtype.Time {
	return pgtype.Time{Microseconds: int64(minuto) * int64(time.Minute/time.Microsecond), Valid: true}
}

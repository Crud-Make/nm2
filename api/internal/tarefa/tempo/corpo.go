package tempo

import (
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/tarefa"
)

// Limites do lançamento no contrato.
const (
	corpoMaxTempo = 4096
	notasTempoMax = 1000
	tagsTempoMax  = 10
	tagTempoMax   = 40
)

// intervalo decide o início, o fim e a duração a partir do que veio: duracao (com inicio, ou terminando no fim, ou
// agora) ou inicio e fim. A recusa é o 422 com o campo.
func intervalo(duracao *string, inicio, fim *time.Time, agora time.Time) (time.Time, time.Time, int32, error) {
	if duracao != nil {
		seg, ok := lerDuracao(*duracao)
		if !ok {
			return time.Time{}, time.Time{}, 0, tarefa.RecusaDoCampo("Duração inválida: use 1h 15m, 90m ou 1,5h (de 1 min a 24 h)", "duracao")
		}
		d := time.Duration(seg) * time.Second
		switch {
		case inicio != nil:
			return *inicio, inicio.Add(d), seg, nil
		case fim != nil:
			return fim.Add(-d), *fim, seg, nil
		}
		return agora.Add(-d), agora, seg, nil
	}
	if inicio == nil || fim == nil {
		return time.Time{}, time.Time{}, 0, tarefa.RecusaDoCampo("Informe a duração ou o início e o fim", "duracao")
	}
	seg := int64(fim.Sub(*inicio) / time.Second)
	if !fim.After(*inicio) || seg < duracaoMinSeg || seg > duracaoMaxSeg {
		return time.Time{}, time.Time{}, 0, tarefa.RecusaDoCampo("O fim tem que vir depois do início, de 1 min a 24 h", "fim")
	}
	return *inicio, *fim, int32(seg), nil
}

// notasDoTempo confere as notas (até 1000 caracteres); vazio é sem notas.
func notasDoTempo(s *string) (pgtype.Text, error) {
	if s == nil {
		return pgtype.Text{}, nil
	}
	if utf8.RuneCountInString(*s) > notasTempoMax || tarefa.TemNUL(*s) {
		return pgtype.Text{}, tarefa.RecusaDoCampo("Notas com até 1000 caracteres", "notas")
	}
	return pgtype.Text{String: *s, Valid: true}, nil
}

// tagsDoTempo confere as tags (até 10, cada uma de 1 a 40 caracteres, sem repetir); nil continua nil.
func tagsDoTempo(ts []string) ([]string, error) {
	if ts == nil {
		return nil, nil
	}
	if len(ts) > tagsTempoMax {
		return nil, tarefa.RecusaDoCampo("Até 10 tags", "tags")
	}
	out, vistas := make([]string, 0, len(ts)), map[string]bool{}
	for _, t := range ts {
		t = strings.TrimSpace(t)
		if n := utf8.RuneCountInString(t); n < 1 || n > tagTempoMax || tarefa.TemNUL(t) {
			return nil, tarefa.RecusaDoCampo("Cada tag com 1 a 40 caracteres", "tags")
		}
		if !vistas[t] {
			vistas[t] = true
			out = append(out, t)
		}
	}
	return out, nil
}

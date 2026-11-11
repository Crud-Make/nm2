package agenda

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/agenda/internal/db"
)

// NoExpediente diz se o evento de duracaoMin a partir de inicio cabe no horário de atendimento do escritório
// (dias, abre e fecha, fora da pausa; spec 047): o agente não marca fora dele (spec 051, Agente integrado).
// Lê a configuração na transação de quem chama.
func (m *Modulo) NoExpediente(ctx context.Context, tx pgx.Tx, tenant pgtype.UUID, inicio time.Time, duracaoMin int) (bool, error) {
	c, err := lerConfig(ctx, db.New(tx), tenant)
	if err != nil {
		return false, err
	}
	r, err := regraDe(c)
	if err != nil {
		return false, fmt.Errorf("expediente do escritório: %w", err)
	}
	return r.cabe(inicio.In(m.fuso), duracaoMin), nil
}

// cabe confere dia, expediente e pausa no fuso de t; o evento termina no mesmo dia.
func (r regra) cabe(t time.Time, duracaoMin int) bool {
	ini := t.Hour()*60 + t.Minute()
	fim := ini + duracaoMin
	if !slices.ContainsFunc(r.dias, func(d int32) bool { return time.Weekday(d) == t.Weekday() }) {
		return false
	}
	return ini >= r.abre && fim <= r.fecha && (!r.temPausa || ini >= r.pausaFim || fim <= r.pausaIni)
}

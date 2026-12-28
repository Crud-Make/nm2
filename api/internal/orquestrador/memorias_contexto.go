package orquestrador

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/orquestrador/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Memoria é o que o Caco lembra: tipo (pendencia, combinado...) e o texto.
type Memoria struct {
	Tipo, Texto string
}

// MemoriasContexto devolve as memórias do leitor e do escritório que ele vê, mais recentes primeiro (spec 078). Na
// rodada o leitor é ninguém e só vêm as do escritório: o que ela faz a equipe toda lê.
func MemoriasContexto(ctx context.Context, b db.DBTX, leitor sessao.Identidade, limite int) ([]Memoria, error) {
	ms, err := memoriasDoContexto(ctx, b, leitor, pgtype.UUID{}, limite)
	if err != nil {
		return nil, fmt.Errorf("listar memórias do caco: %w", err)
	}
	r := make([]Memoria, len(ms))
	for i, m := range ms {
		r[i] = Memoria{Tipo: m.Tipo, Texto: m.Texto}
	}
	return r, nil
}

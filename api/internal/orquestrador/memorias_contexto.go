package orquestrador

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/controladoria"
	"github.com/Crud-Make/nm2/api/internal/orquestrador/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Memoria é o que o Caco lembra: tipo (pendencia, combinado...), o texto e a linha pronta para ele, com o dono e a data.
type Memoria struct {
	Tipo, Texto, Linha string
}

// MemoriasContexto devolve as memórias do leitor e do escritório que ele vê: as que têm a ver com o assunto e depois as
// mais recentes (spec 078). As de cliente só vêm com o nome dele no assunto (spec 108); equipe nil = só o nome inteiro. Na rodada o
// leitor é ninguém e só vêm as do escritório: o que ela faz a equipe toda lê.
func MemoriasContexto(ctx context.Context, b db.DBTX, leitor sessao.Identidade, assunto string, limite int, equipe controladoria.NomesDaEquipe) ([]Memoria, error) {
	cliente, _, err := clienteDe(ctx, b, leitor.TenantID, pgtype.UUID{}, assunto, equipe)
	if err != nil {
		return nil, err
	}
	ms, err := memoriasDoContexto(ctx, b, leitor, cliente, assunto, limite)
	if err != nil {
		return nil, fmt.Errorf("listar memórias do caco: %w", err)
	}
	r := make([]Memoria, len(ms))
	for i, m := range ms {
		r[i] = Memoria{Tipo: m.Tipo, Texto: m.Texto, Linha: m.etiqueta() + " " + m.Texto}
	}
	return r, nil
}

package main

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente"
	agctl "github.com/Crud-Make/nm2/api/internal/agente/controladoria"
	"github.com/Crud-Make/nm2/api/internal/controladoria"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// BuscarAcervo liga buscar_acervo_para_pasta à busca do acervo da controladoria (PR #635).
func (p portaControladoria) BuscarAcervo(ctx context.Context, quem sessao.Identidade, cliente pgtype.UUID, q string) ([]agctl.FonteAcervo, bool, error) {
	fs, temMais, err := controladoria.BuscarAcervo(ctx, p.pool, quem, cliente, q)
	r := make([]agctl.FonteAcervo, 0, len(fs))
	for _, f := range fs {
		r = append(r, agctl.FonteAcervo{ID: f.ID, Nome: f.Nome, Origem: f.Origem, Cliente: f.ClienteID, Processo: f.ProcessoID, Trecho: f.Trecho})
	}
	return r, temMais, err
}

// VincularAcervo liga vincular_acervo_a_pasta, numa transação com o registro em caco_acoes.
func (p portaControladoria) VincularAcervo(ctx context.Context, quem sessao.Identidade, cliente, fonte, processo pgtype.UUID, desvincular bool) error {
	err := pgx.BeginFunc(ctx, p.pool, func(tx pgx.Tx) error {
		return agente.CacoVincularAcervo(ctx, tx, quem, cliente, fonte, processo, desvincular)
	})
	if errors.Is(err, controladoria.ErrProcessamentoTravado) {
		return agctl.ErrProcessamentoTravado
	}
	return err
}

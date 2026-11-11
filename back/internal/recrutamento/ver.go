package recrutamento

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/recrutamento/internal/db"
)

// Ver devolve o candidato com a sugestão da IA; outro tenant dá ErrNaoEncontrado.
func (s *Servico) Ver(ctx context.Context, tenant, id pgtype.UUID) (Detalhe, error) {
	c, err := s.q.AcharCandidato(ctx, db.AcharCandidatoParams{TenantID: tenant, ID: id})
	if errors.Is(err, pgx.ErrNoRows) {
		return Detalhe{}, ErrNaoEncontrado
	}
	if err != nil {
		return Detalhe{}, fmt.Errorf("achar candidato: %w", err)
	}
	var d Detalhe
	a, err := s.q.AcharAssinatura(ctx, db.AcharAssinaturaParams{TenantID: tenant, CandidatoID: id})
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		d = paraDetalhe(c, nil)
	case err != nil:
		return Detalhe{}, fmt.Errorf("achar assinatura: %w", err)
	default:
		d = paraDetalhe(c, &a)
	}
	if d.Entrevistas, d.NotaGeral, err = s.entrevistas(ctx, tenant, id); err != nil {
		return Detalhe{}, err
	}
	return d, nil
}

// entrevistas monta as do candidato com o convite de cada uma, em duas consultas, e a nota da última avaliação pronta.
func (s *Servico) entrevistas(ctx context.Context, tenant, candidato pgtype.UUID) ([]Entrevista, *float64, error) {
	es, err := s.q.ListarEntrevistasCandidato(ctx, db.ListarEntrevistasCandidatoParams{TenantID: tenant, CandidatoID: candidato})
	if err != nil {
		return nil, nil, fmt.Errorf("listar entrevistas: %w", err)
	}
	cs, err := s.q.ListarConvitesCandidato(ctx, db.ListarConvitesCandidatoParams{TenantID: tenant, CandidatoID: candidato})
	if err != nil {
		return nil, nil, fmt.Errorf("listar convites: %w", err)
	}
	convites := make(map[pgtype.UUID]db.ConvitesEntrevistum, len(cs))
	for _, c := range cs {
		convites[c.EntrevistaID] = c
	}
	var nota *float64
	out := make([]Entrevista, len(es))
	for i, e := range es {
		if nota == nil && e.SituacaoAvaliacao == "pronta" {
			nota = numeroOuNada(e.NotaGeral)
		}
		out[i] = paraEntrevista(e)
		if c, ok := convites[e.ID]; ok {
			cv := paraConvite(c)
			out[i].Convite = &cv
		}
	}
	return out, nota, nil
}

func numeroOuNada(n pgtype.Numeric) *float64 {
	f, err := n.Float64Value()
	if err != nil || !f.Valid {
		return nil
	}
	return &f.Float64
}

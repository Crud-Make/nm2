package minutas

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/minutas/internal/db"
)

// Roteiro é o plano da Planejada como sai na API (spec 056, item 9).
type Roteiro struct {
	MinutaID   string        `json:"minutaId"`
	Versao     int32         `json:"versao"`
	Itens      []ItemRoteiro `json:"itens"`
	AprovadoEm *time.Time    `json:"aprovadoEm,omitempty"`
}

// roteiroDe lê o roteiro da minuta; Instantânea ou roteiro ainda não gerado dá ErrNaoEncontrada.
func roteiroDe(l db.Minuta) (Roteiro, error) {
	if l.Planejamento != PlanejamentoPlanejada || l.RoteiroVersao < 1 {
		return Roteiro{}, ErrNaoEncontrada
	}
	r := Roteiro{MinutaID: l.ID.String(), Versao: l.RoteiroVersao}
	if err := json.Unmarshal(l.Roteiro, &r.Itens); err != nil {
		return Roteiro{}, fmt.Errorf("ler roteiro: %w", err)
	}
	if l.RoteiroAprovadoEm.Valid {
		r.AprovadoEm = &l.RoteiroAprovadoEm.Time
	}
	return r, nil
}

// VerRoteiro devolve o roteiro; de outro tenant ou sigilosa alheia dá ErrNaoEncontrada.
func (m *Modulo) VerRoteiro(ctx context.Context, q Quem, id pgtype.UUID) (Roteiro, error) {
	l, err := m.acharDocumento(ctx, q, id)
	if err != nil {
		return Roteiro{}, err
	}
	return roteiroDe(l)
}

// EditarRoteiro grava os itens do advogado e sobe a versão; só em aguardando_roteiro e na versão atual (409).
func (m *Modulo) EditarRoteiro(ctx context.Context, q Quem, id pgtype.UUID, versao int32, itens []ItemRoteiro) (Roteiro, error) {
	if err := validarRoteiro(itens); err != nil {
		return Roteiro{}, err
	}
	if _, err := m.acharDocumento(ctx, q, id); err != nil {
		return Roteiro{}, err
	}
	bruto, err := json.Marshal(itens)
	if err != nil {
		return Roteiro{}, fmt.Errorf("codificar roteiro: %w", err)
	}
	l, err := db.New(m.pool).EditarRoteiro(ctx, db.EditarRoteiroParams{Roteiro: bruto, TenantID: q.TenantID, ID: id, RoteiroVersao: versao})
	if errors.Is(err, pgx.ErrNoRows) {
		return Roteiro{}, m.porQueNaoMudou(ctx, q, id)
	}
	if err != nil {
		return Roteiro{}, fmt.Errorf("editar roteiro: %w", err)
	}
	return roteiroDe(l)
}

// AprovarRoteiro aprova na versão vista, volta a minuta a gerando e enfileira só a redação, com o evento na mesma
// transação; repetir na mesma versão depois de aprovado devolve a minuta sem enfileirar de novo.
func (m *Modulo) AprovarRoteiro(ctx context.Context, q Quem, id pgtype.UUID, versao int32) (Minuta, error) {
	if _, err := m.acharDocumento(ctx, q, id); err != nil {
		return Minuta{}, err
	}
	agora := false
	err := pgx.BeginFunc(ctx, m.pool, func(tx pgx.Tx) error {
		l, err := db.New(tx).AprovarRoteiro(ctx, db.AprovarRoteiroParams{TenantID: q.TenantID, ID: id, RoteiroVersao: versao})
		if err != nil {
			return err
		}
		if agora = l.AprovadaAgora; !agora {
			return nil
		}
		if err := m.agendar(ctx, tx, q.TenantID, id); err != nil {
			return err
		}
		return publicar(ctx, tx, q.TenantID, EventoRoteiroAprovado, id.String(), daMinuta(id, l.ContatoID))
	})
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && !agora) {
		return m.jaAprovada(ctx, q, id, versao)
	}
	if err != nil {
		return Minuta{}, fmt.Errorf("aprovar roteiro: %w", err)
	}
	slog.InfoContext(ctx, string(EventoRoteiroAprovado), "tenant_id", q.TenantID.String(), "minuta_id", id.String(), "versao", versao)
	return m.Ver(ctx, q, id)
}

// jaAprovada relê a minuta depois do lock: aprovada na mesma versão (inclusive por um pedido simultâneo) devolve a
// minuta, como a primeira aprovação; descartada ou outra versão é 409.
func (m *Modulo) jaAprovada(ctx context.Context, q Quem, id pgtype.UUID, versao int32) (Minuta, error) {
	l, err := m.acharPara(ctx, q, id)
	if err != nil {
		return Minuta{}, err
	}
	if l.RoteiroAprovadoEm.Valid && l.RoteiroVersao == versao && l.Estado != EstadoDescartada {
		return m.Ver(ctx, q, id)
	}
	return Minuta{}, m.porQueNaoMudou(ctx, q, id)
}

// porQueNaoMudou distingue o 409 da edição ou aprovação recusada: fora de aguardando_roteiro é estado, senão versão.
func (m *Modulo) porQueNaoMudou(ctx context.Context, q Quem, id pgtype.UUID) error {
	l, err := m.acharPara(ctx, q, id)
	if err != nil {
		return err
	}
	if l.Planejamento != PlanejamentoPlanejada || l.RoteiroVersao < 1 {
		return ErrNaoEncontrada
	}
	if l.Estado != EstadoAguardandoRoteiro {
		return ErrEstado
	}
	return ErrVersaoVelha
}

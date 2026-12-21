package conhecimento

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/conhecimento/internal/db"
)

// BaseCanal é o schema BaseCanal do contrato; alterada só sai na resposta do envio.
type BaseCanal struct {
	Chave        string    `json:"chave"`
	Nome         string    `json:"nome"`
	FonteID      string    `json:"fonteId"`
	Sha256       string    `json:"sha256"`
	Estado       string    `json:"estado"`
	Trechos      int32     `json:"trechos"`
	Alterada     *bool     `json:"alterada,omitempty"`
	AtualizadaEm time.Time `json:"atualizadaEm"`
}

// ListarBasesCanal devolve as bases do canal com o estado da indexação e os trechos da versão ativa.
func (s *Servico) ListarBasesCanal(ctx context.Context, tenant pgtype.UUID) ([]BaseCanal, error) {
	ls, err := db.New(s.pool).ListarBasesCanal(ctx, tenant)
	if err != nil {
		return nil, fmt.Errorf("listar bases do canal: %w", err)
	}
	itens := make([]BaseCanal, 0, len(ls))
	for _, l := range ls {
		itens = append(itens, BaseCanal{Chave: l.Chave, Nome: l.Nome, FonteID: l.FonteID.String(), Sha256: l.HashConteudo,
			Estado: estadoCanal(l.Estado), Trechos: l.Trechos, AtualizadaEm: l.AtualizadoEm.Time})
	}
	return itens, nil
}

// lerBaseCanal acha a base na lista do tenant (poucas bases por escritório).
func (s *Servico) lerBaseCanal(ctx context.Context, tenant pgtype.UUID, chave string) (BaseCanal, error) {
	itens, err := s.ListarBasesCanal(ctx, tenant)
	if err != nil {
		return BaseCanal{}, err
	}
	for _, b := range itens {
		if b.Chave == chave {
			return b, nil
		}
	}
	return BaseCanal{}, ErrNaoEncontrada
}

// ArquivarBaseCanal arquiva a fonte da base: sai da busca na hora (spec 095, item 8); repetir passa.
func (s *Servico) ArquivarBaseCanal(ctx context.Context, tenant pgtype.UUID, chave string) (string, error) {
	b, err := db.New(s.pool).LerBaseCanal(ctx, db.LerBaseCanalParams{TenantID: tenant, Chave: chave})
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrNaoEncontrada
	}
	if err != nil {
		return "", fmt.Errorf("ler base do canal: %w", err)
	}
	return b.HashConteudo, s.Arquivar(ctx, tenant, b.FonteID)
}

// estadoCanal resume o estado da fonte nos quatro do contrato: sem texto, sem chave e falhou viram falha.
func estadoCanal(estado string) string {
	switch estado {
	case estadoIndexando, estadoPronta, estadoArquivada:
		return estado
	}
	return "falha"
}

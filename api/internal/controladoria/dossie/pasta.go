package dossie

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/agente/acervo"
	"github.com/Crud-Make/nm2/api/internal/controladoria"
	"github.com/Crud-Make/nm2/api/internal/controladoria/internal/db"
)

const linkDaPasta = "/controladoria/"

// Candidato é uma das pastas que o termo achou; o link volta como termo para abrir a escolhida.
type Candidato struct {
	Nome string `json:"nome"`
	Link string `json:"link"`
}

// Pasta é a ficha curta do cliente.
type Pasta struct {
	Nome         string `json:"nome"`
	Situacao     string `json:"situacao"`
	Arquivada    bool   `json:"arquivada,omitempty"`
	Advogado     string `json:"advogado,omitempty"`
	Estagiario   string `json:"estagiario,omitempty"`
	ClienteDesde string `json:"clienteDesde"`
	Link         string `json:"link"`
}

// achar procura entre as ativas e, sem nenhuma, entre as arquivadas. O link de um candidato já é a escolha.
func achar(ctx context.Context, pool *pgxpool.Pool, tenant pgtype.UUID, termo string) ([]controladoria.PastaAchada, error) {
	var id pgtype.UUID
	if id.Scan(strings.TrimPrefix(strings.TrimSpace(termo), linkDaPasta)) == nil {
		return []controladoria.PastaAchada{{ID: id}}, nil
	}
	ps, err := controladoria.BuscarPasta(ctx, pool, tenant, termo)
	if err == nil && len(ps) == 0 {
		ps, err = controladoria.BuscarPastaArquivada(ctx, pool, tenant, termo)
	}
	if err == nil && len(ps) == 0 {
		err = acervo.ErrClienteNaoEncontrado
	}
	return ps, err
}

func soCandidatos(ps []controladoria.PastaAchada) Historico {
	h := Historico{MaisCandidatos: len(ps) > controladoria.MaxPastas}
	for _, p := range ps[:min(len(ps), controladoria.MaxPastas)] {
		h.Candidatos = append(h.Candidatos, Candidato{Nome: p.Nome, Link: linkDaPasta + p.ID.String()})
	}
	return h
}

func (l *leitor) pasta(ctx context.Context) error {
	p, err := db.New(l.pool).PastaDoDossie(ctx, db.PastaDoDossieParams{TenantID: l.quem.TenantID, ClienteID: l.cliente})
	if errors.Is(err, pgx.ErrNoRows) {
		return acervo.ErrClienteNaoEncontrado
	}
	if err != nil {
		return fmt.Errorf("pasta do cliente: %w", err)
	}
	l.h.Pasta = &Pasta{Nome: p.Nome, Situacao: legivel(p.Status), Arquivada: p.ArquivadoEm.Valid, Advogado: p.AdvogadoNome,
		Estagiario: p.EstagiarioNome, ClienteDesde: dia(p.CriadoEm.Time), Link: linkDaPasta + l.cliente.String()}
	return nil
}

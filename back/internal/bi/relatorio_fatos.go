package bi

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/bi/internal/db"
)

// FatoContado é um tipo de fato e quantos aconteceram na semana (item 6).
type FatoContado struct {
	Tipo  string `json:"tipo"`
	Total int64  `json:"total"`
}

// preencherFatos conta os fatos da semana e monta as três listas do "Precisa de alguém" que vêm deles (item 7).
func (m *Modulo) preencherFatos(ctx context.Context, tenant pgtype.UUID, s Semana, rel *Relatorio) error {
	q := db.New(m.pool)
	linhas, err := q.FatosDaSemana(ctx, db.FatosDaSemanaParams{TenantID: tenant, Inicio: instante(s.Inicio), Fim: instante(s.Fim())})
	if err != nil {
		return fmt.Errorf("fatos da semana: %w", err)
	}
	rel.Fatos = make([]FatoContado, 0, len(linhas))
	for _, l := range linhas {
		rel.Fatos = append(rel.Fatos, FatoContado{Tipo: l.Tipo, Total: l.Total})
		rel.FatosTotal += l.Total
	}
	// Prometeu pagar há mais de 7 dias (contados de hoje, ou do fim da semana se ela já passou) e até 60 antes da semana.
	limitePagamento := s.Fim()
	if agora := m.agora(); agora.Before(limitePagamento) {
		limitePagamento = agora
	}
	limitePagamento = limitePagamento.AddDate(0, 0, -7)
	listas := []struct {
		destino  *[]Contato
		tipo     string
		ini, fim time.Time
		soNovo   bool
	}{
		{&rel.Atencao.DuvidaAberta, "duvida_andamento", s.Inicio, s.Fim(), false},
		{&rel.Atencao.Reclamaram, "reclamacao", s.Inicio.AddDate(0, 0, -30), s.Fim(), true},
		{&rel.Atencao.PagamentoAtrasado, "pagamento_prometido", s.Inicio.AddDate(0, 0, -60), limitePagamento, true},
	}
	for _, l := range listas {
		if *l.destino, err = m.contatosComFato(ctx, q, db.ContatosComFatoParams{
			TenantID: tenant, Tipo: l.tipo, Inicio: instante(l.ini), Fim: instante(l.fim), SoNovo: l.soNovo,
		}); err != nil {
			return err
		}
	}
	return nil
}

func (m *Modulo) contatosComFato(ctx context.Context, q *db.Queries, p db.ContatosComFatoParams) ([]Contato, error) {
	linhas, err := q.ContatosComFato(ctx, p)
	if err != nil {
		return nil, fmt.Errorf("contatos com fato %s: %w", p.Tipo, err)
	}
	out := make([]Contato, 0, len(linhas))
	for _, l := range linhas {
		out = append(out, Contato{ContatoID: l.ContatoID.String(), ConversaID: l.ConversaID.String(), Nome: l.Nome, Quando: l.Quando.Time})
	}
	return out, nil
}

func instante(t time.Time) pgtype.Timestamptz { return pgtype.Timestamptz{Time: t, Valid: true} }

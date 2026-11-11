package processo

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/contato"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/processo/internal/db"
)

// VerProcesso devolve o processo sem a linha do tempo; de outro tenant, ErrNaoEncontrada.
func VerProcesso(ctx context.Context, b Banco, tenantID, id pgtype.UUID) (Processo, error) {
	l, err := db.New(b).VerProcesso(ctx, db.VerProcessoParams{Hoje: diaPG(HojeSP(time.Now())), TenantID: tenantID, ID: id})
	if errors.Is(err, pgx.ErrNoRows) {
		return Processo{}, ErrNaoEncontrada
	}
	if err != nil {
		return Processo{}, fmt.Errorf("ver processo: %w", err)
	}
	p := []Processo{processoDe(l)}
	if err := nomearProcessos(ctx, b, tenantID, p); err != nil {
		return Processo{}, err
	}
	return p[0], nil
}

// VerFicha é o processo com a linha do tempo única: e-mail e manual, a mais recente primeiro (spec 026, cenário 3).
func VerFicha(ctx context.Context, b Banco, tenantID, id pgtype.UUID) (Ficha, error) {
	p, err := VerProcesso(ctx, b, tenantID, id)
	if err != nil {
		return Ficha{}, err
	}
	linhas, err := db.New(b).LinhaDoTempo(ctx, db.LinhaDoTempoParams{TenantID: tenantID, ProcessoID: id})
	if err != nil {
		return Ficha{}, fmt.Errorf("linha do tempo: %w", err)
	}
	f := Ficha{Processo: p, LinhaDoTempo: make([]Movimentacao, len(linhas))}
	for i, l := range linhas {
		f.LinhaDoTempo[i] = Movimentacao{
			ID: l.ID, ProcessoID: id, NumeroCNJ: p.NumeroCNJ, Cliente: p.Cliente, Origem: l.Origem,
			Assunto: l.Assunto.String, Remetente: l.Remetente.String, RecebidoEm: l.RecebidoEm.Time,
			DataMovimento: l.DataMovimento.Time, Texto: l.Texto,
			Leitura: leituraDe(l.LeituraSituacao, l.LeituraTipo, l.ResumoEquipe, l.ResumoCliente, l.LeituraEditada, l.AvisadaEm),
			Prazo:   prazoDe(l.PrazoID, l.PrazoDias, l.PrazoCorrido, l.PrazoDataLimite, l.PrazoCumpridoEm),
		}
	}
	return f, nil
}

func processoDe(l db.VerProcessoRow) Processo {
	p := Processo{
		ID: l.ID, NumeroCNJ: l.NumeroCnj, LigadoPor: l.LigadoPor, Area: l.Area.String,
		ParteContraria: l.ParteContraria.String, Situacao: l.Situacao, SegredoJustica: l.SegredoJustica,
		UltimaMovimentacao: l.UltimaMovimentacao.Time, DiasParado: int(max(l.DiasParado, 0)),
		ProximoPrazo: l.ProximoPrazo.Time,
	}
	if l.ContatoID.Valid {
		p.Cliente = &Cliente{ID: l.ContatoID}
	}
	return p
}

// nomearProcessos completa o nome dos clientes numa consulta só do módulo contato.
func nomearProcessos(ctx context.Context, b Banco, tenantID pgtype.UUID, ps []Processo) error {
	var ids []pgtype.UUID
	for _, p := range ps {
		if p.Cliente != nil {
			ids = append(ids, p.Cliente.ID)
		}
	}
	if len(ids) == 0 {
		return nil
	}
	nomes, err := contato.Nomes(ctx, b, tenantID, ids)
	if err != nil {
		return fmt.Errorf("nomes dos clientes: %w", err)
	}
	for i := range ps {
		if c := ps[i].Cliente; c != nil {
			c.Nome = nomes[c.ID]
		}
	}
	return nil
}

func diaPG(t time.Time) pgtype.Date { return pgtype.Date{Time: t, Valid: true} }

func verProcessoHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := idDaRota(w, r)
		if !ok {
			return
		}
		tenant, _ := sessao.TenantID(r.Context())
		f, err := VerFicha(r.Context(), b, tenant, id)
		if errors.Is(err, ErrNaoEncontrada) {
			sessao.Problema(w, http.StatusNotFound, "Processo não encontrado")
			return
		}
		if err != nil {
			falhar(w, r, "ver processo", err)
			return
		}
		responder(w, f.paraJSON())
	}
}

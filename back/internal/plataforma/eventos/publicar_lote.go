package eventos

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/riverqueue/river"

	"github.com/Crud-Make/nm2/back/internal/plataforma/eventos/internal/db"
)

// Lancamento é um evento do lote com o tenant dele; o lote pode cruzar tenants (troca de avisos em lote).
type Lancamento struct {
	TenantID pgtype.UUID
	Evento   Evento
}

// PublicarLote é o Publicar de muitos eventos numa ida ao banco para gravar e outra para os jobs, na transação do
// caso de uso. Os repetidos não fazem nada; um inválido recusa o lote inteiro.
func PublicarLote(ctx context.Context, tx pgx.Tx, ls []Lancamento) error {
	if len(ls) == 0 {
		return nil
	}
	p, evs, err := paramsDoLote(ls)
	if err != nil {
		return err
	}
	novos, err := db.New(tx).PublicarEventos(ctx, p)
	if err != nil {
		return fmt.Errorf("gravar lote de eventos: %w", err)
	}
	jobs := make([]river.JobArgs, 0, len(novos))
	for _, n := range novos {
		e := evs[n.TenantID.String()+"|"+n.Nome+"|"+n.Chave]
		r := Recebido{TenantID: n.TenantID, ID: n.ID, Nome: Nome(n.Nome), Chave: n.Chave, Dados: e.Dados, CriadoEm: n.CriadoEm.Time, Extra: e.Extra}
		if err := rodarNaTransacao(ctx, tx, r); err != nil {
			return err
		}
		jobs = append(jobs, DistribuirArgs{TenantID: n.TenantID, EventoID: n.ID, PorRegra: CausadoPorRegra(ctx)})
	}
	if len(jobs) == 0 {
		return nil
	}
	return enfileirar(ctx, tx, jobs...)
}

func paramsDoLote(ls []Lancamento) (db.PublicarEventosParams, map[string]Evento, error) {
	var p db.PublicarEventosParams
	evs := make(map[string]Evento, len(ls))
	for _, l := range ls {
		if err := validar(l.Evento); err != nil {
			return p, nil, err
		}
		b, err := json.Marshal(l.Evento.Dados)
		if err != nil {
			return p, nil, fmt.Errorf("dados do evento %s: %w", l.Evento.Nome, err)
		}
		p.TenantIds = append(p.TenantIds, l.TenantID)
		p.Nomes = append(p.Nomes, string(l.Evento.Nome))
		p.Chaves = append(p.Chaves, l.Evento.Chave)
		p.Dados = append(p.Dados, b)
		evs[l.TenantID.String()+"|"+string(l.Evento.Nome)+"|"+l.Evento.Chave] = l.Evento
	}
	return p, evs, nil
}

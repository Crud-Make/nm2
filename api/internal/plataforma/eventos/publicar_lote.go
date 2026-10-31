package eventos

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/riverqueue/river"

	"github.com/Crud-Make/nm2/api/internal/plataforma/eventos/internal/db"
)

// Lancamento é um evento do lote com o tenant dele; o lote pode cruzar tenants (troca de avisos em lote).
type Lancamento struct {
	TenantID pgtype.UUID
	Evento   Evento
}

// PublicarLote é o Publicar de muitos eventos numa ida ao banco para gravar e outra para os jobs, na transação do
// caso de uso. Os repetidos não fazem nada; um inválido recusa o lote inteiro. Sem Extra: é para fato só com ids.
func PublicarLote(ctx context.Context, tx pgx.Tx, ls []Lancamento) error {
	if len(ls) == 0 {
		return nil
	}
	p, dados, err := paramsDoLote(ls)
	if err != nil {
		return err
	}
	novos, err := db.New(tx).PublicarEventos(ctx, p)
	if err != nil {
		return fmt.Errorf("gravar lote de eventos: %w", err)
	}
	jobs := make([]river.JobArgs, 0, len(novos))
	for _, n := range novos {
		r := Recebido{TenantID: n.TenantID, ID: n.ID, Nome: Nome(n.Nome), Chave: n.Chave, Dados: dados[n.TenantID.String()+"|"+n.Nome+"|"+n.Chave], CriadoEm: n.CriadoEm.Time}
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

func paramsDoLote(ls []Lancamento) (db.PublicarEventosParams, map[string]Dados, error) {
	var p db.PublicarEventosParams
	dados := make(map[string]Dados, len(ls))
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
		dados[l.TenantID.String()+"|"+string(l.Evento.Nome)+"|"+l.Evento.Chave] = l.Evento.Dados
	}
	return p, dados, nil
}

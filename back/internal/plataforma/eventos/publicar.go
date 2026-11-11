package eventos

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sync"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"

	"github.com/Crud-Make/nm2/back/internal/plataforma/eventos/internal/db"
)

// fila só insere jobs (sem pool): o job nasce na transação de quem publicou e some no rollback (cenário 1).
var fila = sync.OnceValues(func() (*river.Client[pgx.Tx], error) {
	return river.NewClient(riverpgxv5.New(nil), &river.Config{})
})

// Publicar grava o evento e o job de distribuição na transação do caso de uso e roda os assinantes na transação.
// Repetir (tenant, nome, chave) não faz nada (cenário 11); evento inválido é erro (cenário 12).
func Publicar(ctx context.Context, tx pgx.Tx, tenantID pgtype.UUID, e Evento) error {
	if err := validar(e); err != nil {
		return err
	}
	dados, err := json.Marshal(e.Dados)
	if err != nil {
		return fmt.Errorf("dados do evento %s: %w", e.Nome, err)
	}
	novo, err := db.New(tx).PublicarEvento(ctx, db.PublicarEventoParams{TenantID: tenantID, Nome: string(e.Nome), Chave: e.Chave, Dados: dados})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("gravar evento %s: %w", e.Nome, err)
	}
	r := Recebido{TenantID: tenantID, ID: novo.ID, Nome: e.Nome, Chave: e.Chave, Dados: e.Dados, CriadoEm: novo.CriadoEm.Time, Extra: e.Extra}
	if err := rodarNaTransacao(ctx, tx, r); err != nil {
		return err
	}
	return enfileirar(ctx, tx, DistribuirArgs{TenantID: tenantID, EventoID: novo.ID, PorRegra: CausadoPorRegra(ctx)})
}

// rodarNaTransacao roda os assinantes NaTransacao do evento recém-gravado.
func rodarNaTransacao(ctx context.Context, tx pgx.Tx, r Recebido) error {
	for _, a := range assinantesDe(r.Nome) {
		if a.naTx == nil {
			continue
		}
		if err := a.naTx(ctx, tx, r); err != nil {
			return fmt.Errorf("assinante %s do evento %s: %w", a.nome, r.Nome, err)
		}
	}
	return nil
}

func enfileirar(ctx context.Context, tx pgx.Tx, args ...river.JobArgs) error {
	cliente, err := fila()
	if err != nil {
		return fmt.Errorf("cliente da fila: %w", err)
	}
	params := make([]river.InsertManyParams, len(args))
	for i, a := range args {
		params[i] = river.InsertManyParams{Args: a}
	}
	if _, err := cliente.InsertManyTx(ctx, tx, params); err != nil {
		return fmt.Errorf("enfileirar: %w", err)
	}
	return nil
}

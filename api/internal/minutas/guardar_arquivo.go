package minutas

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"

	"github.com/Crud-Make/nm2/api/internal/minutas/internal/db"
)

// errContatoAlheio: o contato não é do tenant (a FK composta recusou); a rota responde 404.
var errContatoAlheio = errors.New("contato de outro tenant")

// guardarArquivo grava a linha, dá o nome final ao arquivo e enfileira a extração na mesma transação; junto roda o
// que o chamador precisa gravar com o arquivo (o modelo de peça), ou nada se junto é nil.
// Mesmo sha256 no mesmo contato e tipo devolve a linha que já existe e descarta o temporário (idempotência); se ela
// tinha ficado ilegível, voltou a extraindo e a extração roda de novo.
func (a *Arquivos) guardarArquivo(ctx context.Context, fila *river.Client[pgx.Tx], p db.CriarArquivoParams, t temporario,
	junto func(q *db.Queries, arq db.ArquivoMinuta) error) (db.ArquivoMinuta, error) {
	var arq db.ArquivoMinuta
	err := pgx.BeginFunc(ctx, a.pool, func(tx pgx.Tx) error {
		q := db.New(tx)
		var err error
		if arq, err = q.CriarArquivo(ctx, p); err != nil {
			return fmt.Errorf("gravar arquivo: %w", err)
		}
		if err := a.fixarEEnfileirar(ctx, tx, fila, arq, t); err != nil {
			return err
		}
		if junto == nil {
			return nil
		}
		return junto(q, arq)
	})
	a.disco.descartar(t) // depois do fixar já não existe; no repetido ou na falha, sobra e sai aqui
	if violouFK(err) {
		return db.ArquivoMinuta{}, errContatoAlheio
	}
	return arq, err
}

func (a *Arquivos) fixarEEnfileirar(ctx context.Context, tx pgx.Tx, fila *river.Client[pgx.Tx], arq db.ArquivoMinuta, t temporario) error {
	if !a.disco.existe(arq.TenantID.String(), arq.ID.String()) {
		if err := a.disco.fixar(t, arq.ID.String()); err != nil {
			return err
		}
	}
	if arq.Estado != arqExtraindo {
		return nil
	}
	return enfileirarExtracao(ctx, tx, fila, arq)
}

// guardarTimbrado troca a imagem: um por tenant, sem texto para extrair, pronto na hora.
func (a *Arquivos) guardarTimbrado(ctx context.Context, p db.TrocarTimbradoParams, t temporario) (db.ArquivoMinuta, error) {
	var arq db.ArquivoMinuta
	err := pgx.BeginFunc(ctx, a.pool, func(tx pgx.Tx) error {
		q := db.New(tx)
		novo, err := q.TrocarTimbrado(ctx, p)
		if err != nil {
			return fmt.Errorf("trocar timbrado: %w", err)
		}
		arq, err = q.MarcarExtracao(ctx, db.MarcarExtracaoParams{Estado: arqPronto, TenantID: p.TenantID, ID: novo.ID})
		if err != nil {
			return fmt.Errorf("marcar timbrado pronto: %w", err)
		}
		return nil
	})
	// A imagem só troca depois do commit: se a transação falhar, o timbrado antigo continua inteiro no disco.
	if err == nil {
		err = a.disco.fixar(t, arq.ID.String())
	}
	a.disco.descartar(t)
	return arq, err
}

// unicoEnquantoNaFila: o mesmo arquivo nunca tem dois jobs pendentes; o já concluído não barra o reenvio do ilegível.
var unicoEnquantoNaFila = []rivertype.JobState{rivertype.JobStateAvailable, rivertype.JobStatePending,
	rivertype.JobStateRunning, rivertype.JobStateRetryable, rivertype.JobStateScheduled}

func enfileirarExtracao(ctx context.Context, tx pgx.Tx, fila *river.Client[pgx.Tx], arq db.ArquivoMinuta) error {
	args := ExtrairArgs{TenantID: arq.TenantID.String(), ArquivoID: arq.ID.String()}
	opts := &river.InsertOpts{UniqueOpts: river.UniqueOpts{ByArgs: true, ByState: unicoEnquantoNaFila}}
	if _, err := fila.InsertTx(ctx, tx, args, opts); err != nil {
		return fmt.Errorf("enfileirar extração: %w", err)
	}
	return nil
}

// violouFK reconhece a FK composta (tenant_id, contato_id) recusando contato de outro tenant.
func violouFK(err error) bool {
	pg, ok := errors.AsType[*pgconn.PgError](err)
	return ok && pg.Code == "23503"
}

package tarefa

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// retomarHTTP põe de novo na fila a importação que falhou (do cursor) ou que concluiu (do início), com token novo
// opcional; já na fila ou rodando devolve a mesma.
func (im Importacoes) retomarHTTP(w http.ResponseWriter, r *http.Request) {
	id, ok := importacaoDoCaminho(w, r)
	if !ok {
		return
	}
	var c struct {
		Token         *string `json:"token"`
		IndexarNoCaco *bool   `json:"indexarNoCaco"`
	}
	if err := lerCorpo(r, &c); (err != nil && !errors.Is(err, io.EOF)) || (c.Token != nil && !tokenValido(*c.Token)) {
		recusarCorpo(w, err)
		return
	}
	quem, _ := sessao.Ler(r.Context())
	imp, err := im.retomar(r.Context(), quem.TenantID, id, c.Token, c.IndexarNoCaco)
	if err != nil {
		falharImportacao(w, r, "retomar importação", err)
		return
	}
	responder(w, http.StatusAccepted, imp)
}

func (im Importacoes) retomar(ctx context.Context, tenant, id pgtype.UUID, token *string, indexar *bool) (Importacao, error) {
	atual, err := buscarImportacao(ctx, im.Banco, tenant, id)
	if err != nil || atual.Estado == "na_fila" || atual.Estado == "rodando" {
		return atual, err
	}
	var cifrado []byte
	if token != nil {
		t := strings.TrimSpace(*token)
		if _, err := im.workspaceDoToken(ctx, t, atual.WorkspaceID); err != nil {
			return Importacao{}, err
		}
		if cifrado, err = im.Cifra.Cifrar([]byte(t), tenant.Bytes[:]); err != nil {
			return Importacao{}, fmt.Errorf("cifrar token: %w", err)
		}
	}
	err = pgx.BeginFunc(ctx, im.Banco, func(tx pgx.Tx) error {
		n, err := db.New(tx).RetomarImportacao(ctx, db.RetomarImportacaoParams{
			TokenCifrado: cifrado, IndexarNoCaco: boolOpcional(indexar), TenantID: tenant, ID: id,
		})
		if err != nil {
			return err
		}
		if n == 0 {
			return errSemToken
		}
		return im.enfileirar(ctx, tx, tenant.String(), id.String())
	})
	if err != nil {
		return Importacao{}, err
	}
	return buscarImportacao(ctx, im.Banco, tenant, id)
}

// apagarTokenHTTP apaga o token guardado (204, repetir também); a importação rodando para no próximo passo.
func (im Importacoes) apagarTokenHTTP(w http.ResponseWriter, r *http.Request) {
	id, ok := importacaoDoCaminho(w, r)
	if !ok {
		return
	}
	quem, _ := sessao.Ler(r.Context())
	n, err := db.New(im.Banco).ApagarTokenImportacao(r.Context(), db.ApagarTokenImportacaoParams{TenantID: quem.TenantID, ID: id})
	if err == nil && n == 0 {
		err = ErrNaoEncontrada
	}
	if err != nil {
		falharImportacao(w, r, "apagar token da importação", err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// boolOpcional passa o *bool ausente como NULL (o coalesce da query mantém o valor gravado).
func boolOpcional(b *bool) pgtype.Bool {
	if b == nil {
		return pgtype.Bool{}
	}
	return pgtype.Bool{Bool: *b, Valid: true}
}

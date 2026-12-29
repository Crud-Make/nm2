package tarefa

import (
	"context"
	"errors"
	"io"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// retomarHTTP põe de novo na fila a importação que falhou (do cursor), a que concluiu ou a que aguarda confirmação (as duas
// com uma prévia nova: só o que mudou no ClickUp, ou tudo com completa), com token novo opcional (tokenParaRetomar); já na
// fila ou rodando devolve a mesma.
func (im Importacoes) retomarHTTP(w http.ResponseWriter, r *http.Request) {
	id, ok := importacaoDoCaminho(w, r)
	if !ok {
		return
	}
	var c struct {
		Token         *string `json:"token"`
		Completa      bool    `json:"completa"`
		IndexarNoCaco *bool   `json:"indexarNoCaco"`
	}
	if err := LerCorpo(r, &c); (err != nil && !errors.Is(err, io.EOF)) || !tokenOpcionalValido(c.Token) {
		RecusarCorpo(w, err)
		return
	}
	quem, _ := sessao.Ler(r.Context())
	imp, err := im.retomar(r.Context(), quem.TenantID, id, c.Token, c.Completa, c.IndexarNoCaco)
	if err != nil {
		falharImportacao(w, r, "retomar importação", err)
		return
	}
	Responder(w, http.StatusAccepted, imp)
}

func (im Importacoes) retomar(ctx context.Context, tenant, id pgtype.UUID, token *string, completa bool, indexar *bool) (Importacao, error) {
	atual, err := buscarImportacao(ctx, im.Banco, tenant, id)
	if err != nil || atual.Estado == "na_fila" || atual.Estado == "rodando" {
		return atual, err
	}
	novo, err := im.tokenParaRetomar(ctx, tenant, atual, token)
	if err != nil {
		return Importacao{}, err
	}
	if novo != nil {
		if _, err := im.workspaceDoToken(ctx, novo.texto, atual.WorkspaceID); err != nil {
			return Importacao{}, err
		}
	}
	err = pgx.BeginFunc(ctx, im.Banco, func(tx pgx.Tx) error {
		var cifrado []byte
		if novo != nil {
			if cifrado, err = im.cifradoParaGuardar(ctx, tx, tenant, *novo); err != nil {
				return err
			}
		}
		n, err := db.New(tx).RetomarImportacao(ctx, db.RetomarImportacaoParams{TokenCifrado: cifrado, Completa: completa,
			IndexarNoCaco: boolOpcional(indexar), TenantID: tenant, ID: id})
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

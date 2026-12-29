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

var errNaoAguardando = &ErrRegraClickNM{Status: http.StatusConflict, Titulo: "A importação não está aguardando confirmação"}

// confirmarHTTP aceita a prévia e põe a gravação na fila (202, spec 102, cenário 11). A escolha de levar à memória do Caco
// é a da tela na hora de confirmar; sem corpo, a que estava gravada.
func (im Importacoes) confirmarHTTP(w http.ResponseWriter, r *http.Request) {
	id, ok := importacaoDoCaminho(w, r)
	if !ok {
		return
	}
	var c struct {
		IndexarNoCaco *bool `json:"indexarNoCaco"`
	}
	if err := LerCorpo(r, &c); err != nil && !errors.Is(err, io.EOF) {
		RecusarCorpo(w, err)
		return
	}
	quem, _ := sessao.Ler(r.Context())
	imp, err := im.confirmar(r.Context(), quem.TenantID, id, c.IndexarNoCaco)
	if err != nil {
		falharImportacao(w, r, "confirmar importação", err)
		return
	}
	Responder(w, http.StatusAccepted, imp)
}

// confirmar só sai de aguardando, com o token guardado ou, sem ele, o cadastrado; a já confirmada que ainda não acabou
// volta como está (clique repetido).
func (im Importacoes) confirmar(ctx context.Context, tenant, id pgtype.UUID, indexar *bool) (Importacao, error) {
	atual, err := buscarImportacao(ctx, im.Banco, tenant, id)
	if err != nil || atual.gravando() {
		return atual, err
	}
	if atual.Estado != "aguardando" {
		return Importacao{}, errNaoAguardando
	}
	var cadastrado *tokenDoPedido
	if !atual.TemToken {
		t, err := im.escolherToken(ctx, tenant, nil)
		if err != nil {
			return Importacao{}, err
		}
		if _, err := im.workspaceDoToken(ctx, t.texto, atual.WorkspaceID); err != nil {
			return Importacao{}, err
		}
		cadastrado = &t
	}
	n, err := im.porParaGravar(ctx, tenant, id, cadastrado, indexar)
	if err != nil {
		return Importacao{}, err
	}
	atual, err = buscarImportacao(ctx, im.Banco, tenant, id)
	switch {
	case err != nil || n > 0 || atual.gravando():
		return atual, err
	case atual.Estado == "aguardando":
		return Importacao{}, errSemToken
	}
	return Importacao{}, errNaoAguardando
}

// gravando diz se a prévia já foi aceita e a rodada ainda não acabou.
func (i Importacao) gravando() bool {
	return i.confirmada && (i.Estado == "na_fila" || i.Estado == "rodando")
}

// porParaGravar confirma e enfileira o job na mesma transação; 0 = mudou de estado ou perdeu o token no meio do caminho.
func (im Importacoes) porParaGravar(ctx context.Context, tenant, id pgtype.UUID, cadastrado *tokenDoPedido, indexar *bool) (n int64, err error) {
	err = pgx.BeginFunc(ctx, im.Banco, func(tx pgx.Tx) error {
		p := db.ConfirmarImportacaoParams{TenantID: tenant, ID: id, IndexarNoCaco: boolOpcional(indexar)}
		if cadastrado != nil {
			if p.TokenCifrado, err = im.cifradoParaGuardar(ctx, tx, tenant, *cadastrado); err != nil {
				return err
			}
		}
		if n, err = db.New(tx).ConfirmarImportacao(ctx, p); err != nil || n == 0 {
			return err
		}
		return im.enfileirar(ctx, tx, tenant.String(), id.String())
	})
	return n, err
}

package tarefa

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

// ErrSemPermissaoAnexo vira 403: só quem enviou, o gestor ou o admin apaga o anexo.
var ErrSemPermissaoAnexo = errors.New("sem permissão para apagar o anexo")

// ApagarAnexo tira o anexo e a linha da mídia na transação; o arquivo sai do disco depois do commit.
func ApagarAnexo(ctx context.Context, b Transacional, arq Arquivos, quem sessao.Identidade, id pgtype.UUID) error {
	a, err := anexoVisivel(ctx, b, quem, id)
	if err != nil {
		return err
	}
	if a.EnviadoPor != quem.UsuarioID && !quem.Papel.Alcanca(sessao.Gestor) {
		return ErrSemPermissaoAnexo
	}
	err = eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		apagado, err := db.New(tx).ApagarAnexo(ctx, db.ApagarAnexoParams{TenantID: quem.TenantID, ID: id})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrAnexoNaoEncontrado
		}
		if err != nil {
			return fmt.Errorf("apagar anexo: %w", err)
		}
		if err := arq.ApagarAvulsa(ctx, tx, quem.TenantID, apagado.MidiaID); err != nil {
			return fmt.Errorf("apagar mídia do anexo: %w", err)
		}
		acesso, err := tarefaVisivel(ctx, tx, quem, apagado.TarefaID)
		if err != nil {
			return err
		}
		return avisarListaDaTarefa(ctx, tx, quem.TenantID, acesso)
	})
	if err != nil {
		return err
	}
	removerArquivos(ctx, arq, quem.TenantID, []pgtype.UUID{a.MidiaID})
	return nil
}

// anexoDoCaminho lê o {id} do anexo; inválido é 404, como o inexistente.
func anexoDoCaminho(w http.ResponseWriter, r *http.Request) (pgtype.UUID, bool) {
	var id pgtype.UUID
	if id.Scan(r.PathValue("id")) != nil {
		sessao.Problema(w, http.StatusNotFound, tituloAnexoNaoEncontrado)
		return id, false
	}
	return id, true
}

func apagarAnexoHTTP(b Transacional, arq Arquivos) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := anexoDoCaminho(w, r)
		if !ok {
			return
		}
		quem, _ := sessao.Ler(r.Context())
		if err := ApagarAnexo(r.Context(), b, arq, quem, id); err != nil {
			falharConversa(w, r, "apagar anexo", err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

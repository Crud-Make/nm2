package tarefa

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

// ApagarComentario apaga o comentário do autor com as respostas e os anexos deles; o arquivo sai do disco depois do
// commit (a linha da mídia sai na transação).
func ApagarComentario(ctx context.Context, b Transacional, arq Arquivos, quem sessao.Identidade, id pgtype.UUID) error {
	c, err := comentarioVisivel(ctx, b, quem, id)
	if err != nil {
		return err
	}
	if c.AutorID != quem.UsuarioID {
		return ErrSoAutor
	}
	midias, err := midiasDoComentario(ctx, db.New(b), quem.TenantID, c.TarefaID, id)
	if err != nil {
		return err
	}
	err = eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		n, err := db.New(tx).ApagarComentario(ctx, db.ApagarComentarioParams{TenantID: quem.TenantID, ID: id, AutorID: quem.UsuarioID})
		if err != nil {
			return fmt.Errorf("apagar comentário: %w", err)
		}
		if n == 0 {
			return ErrComentarioNaoEncontrado
		}
		for _, m := range midias {
			if err := arq.ApagarAvulsa(ctx, tx, quem.TenantID, m); err != nil {
				return fmt.Errorf("apagar mídia do comentário: %w", err)
			}
		}
		m := avisosAMexer{mencao: len(c.Mencionados) > 0, atribuicao: c.AtribuidoA.Valid && !c.ResolvidoEm.Valid}
		if err := avisarComentario(ctx, tx, quem.TenantID, c.TarefaID, m); err != nil {
			return err
		}
		acesso, err := tarefaVisivel(ctx, tx, quem, c.TarefaID)
		if err != nil {
			return err
		}
		return avisarListaDaTarefa(ctx, tx, quem.TenantID, acesso)
	})
	if err != nil {
		return err
	}
	removerArquivos(ctx, arq, quem.TenantID, midias)
	return nil
}

// midiasDoComentario são as mídias dos anexos do comentário e das respostas dele (vão juntos no cascade).
func midiasDoComentario(ctx context.Context, q *db.Queries, tenant, tarefa, id pgtype.UUID) ([]pgtype.UUID, error) {
	rs, err := q.RespostasDoComentario(ctx, db.RespostasDoComentarioParams{TenantID: tenant, PaiID: id})
	if err != nil {
		return nil, fmt.Errorf("respostas do comentário: %w", err)
	}
	dele := map[pgtype.UUID]bool{id: true}
	for _, r := range rs {
		dele[r.ID] = true
	}
	ls, err := q.AnexosDaTarefa(ctx, db.AnexosDaTarefaParams{TenantID: tenant, TarefaID: tarefa})
	if err != nil {
		return nil, fmt.Errorf("anexos da tarefa: %w", err)
	}
	var midias []pgtype.UUID
	for _, l := range ls {
		if dele[l.ComentarioID] {
			midias = append(midias, l.MidiaID)
		}
	}
	return midias, nil
}

// removerArquivos tira os arquivos do disco; o que falhar fica sem linha, que ninguém alcança, e vai para o log.
func removerArquivos(ctx context.Context, arq Arquivos, tenant pgtype.UUID, midias []pgtype.UUID) {
	for _, m := range midias {
		if err := arq.RemoverArquivo(tenant, m); err != nil {
			slog.ErrorContext(ctx, "tarefa: anexo_arquivo_orfao", "tenant_id", tenant.String(), "midia_id", m.String(), "erro", err)
		}
	}
}

func apagarComentarioHTTP(b Transacional, arq Arquivos) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := comentarioDoCaminho(w, r)
		if !ok {
			return
		}
		quem, _ := sessao.Ler(r.Context())
		if err := ApagarComentario(r.Context(), b, arq, quem, id); err != nil {
			falharConversa(w, r, "apagar comentário", err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

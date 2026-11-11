package minutas

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/minutas/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// envioRevisao: a peça a revisar, .docx ou PDF até 20 MB (x-limites do contrato).
var envioRevisao = envioArquivo{maximo: 20 << 20, aceitos: []string{mimeDOCX, mimePDF}, rotulo: ".docx ou PDF"}

// PedirRevisao grava a peça, a revisão e os jobs (extração e revisão) numa transação; a mesma chave devolve a que existe.
func (m *Modulo) PedirRevisao(ctx context.Context, quem Quem, rec recebido, chave pgtype.UUID) (Revisao, error) {
	var rev db.CriarRevisaoRow
	var arq db.ArquivoMinuta
	var fixado bool
	err := pgx.BeginFunc(ctx, m.pool, func(tx pgx.Tx) error {
		q := db.New(tx)
		var err error
		arq, err = q.CriarPecaRevisao(ctx, db.CriarPecaRevisaoParams{
			TenantID: quem.TenantID, NomeArquivo: rec.nome, Mime: rec.mime, Tamanho: rec.temp.tamanho,
			Sha256: rec.temp.soma, CriadoPor: quem.UsuarioID,
		})
		if err != nil {
			return fmt.Errorf("gravar peça: %w", err)
		}
		if fixado, err = m.arquivos.fixarEEnfileirar(ctx, tx, m.fila, arq, rec.temp); err != nil {
			return err
		}
		rev, err = q.CriarRevisao(ctx, db.CriarRevisaoParams{
			TenantID: quem.TenantID, ArquivoID: arq.ID, ChaveIdempotencia: chave, CriadoPor: quem.UsuarioID,
		})
		if err != nil {
			return fmt.Errorf("criar revisão: %w", err)
		}
		if !rev.Criada {
			return nil
		}
		return m.agendarRevisao(ctx, tx, quem, rev.ID)
	})
	m.arquivos.desfazerFixado(ctx, fixado, arq, err)
	m.arquivos.disco.descartar(rec.temp) // depois do fixar já não existe; no repetido ou na falha, sobra e sai aqui
	if err != nil {
		return Revisao{}, err
	}
	if rev.Criada {
		slog.InfoContext(ctx, "revisao pedida", "tenant_id", quem.TenantID.String(), "revisao_id", rev.ID.String())
	}
	return m.VerRevisao(ctx, quem, rev.ID)
}

func (m *Modulo) pedirRevisaoHTTP(w http.ResponseWriter, r *http.Request) {
	quem := quemDe(r)
	rec, ok := m.arquivos.receberArquivo(w, r, quem.TenantID.String(), envioRevisao)
	if !ok {
		return
	}
	var chave pgtype.UUID
	if chave.Scan(rec.campos["chaveIdempotencia"]) != nil {
		m.arquivos.disco.descartar(rec.temp)
		sessao.Problema(w, http.StatusBadRequest, "chaveIdempotencia invalida")
		return
	}
	rev, err := m.PedirRevisao(r.Context(), quem, rec, chave)
	if err != nil {
		responderErro(w, r, "pedir revisão", err)
		return
	}
	responder(w, http.StatusAccepted, rev)
}

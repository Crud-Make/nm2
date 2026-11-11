package minutas

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/minutas/internal/db"
)

// ErrMolde é apagar a minuta molde de um lote: vira 409.
var ErrMolde = errors.New("minutas: molde de lote")

// ErrGerando é apagar a minuta enquanto o job escreve: vira 409.
var ErrGerando = errors.New("minutas: ainda gerando")

// Apagar tira a minuta, as versões e os PDFs que só ela usava (banco e disco); só quem criou ou o admin.
// Repetir, outro tenant ou minuta alheia dá ErrNaoEncontrada (item 16).
func (m *Modulo) Apagar(ctx context.Context, quem Quem, id pgtype.UUID) error {
	l, err := m.acharPara(ctx, quem, id)
	if err != nil {
		return err
	}
	if !quem.Admin && l.CriadaPor != quem.UsuarioID {
		return ErrNaoEncontrada
	}
	orfaos, err := m.apagarNoBanco(ctx, quem.TenantID, l)
	if err != nil {
		return err
	}
	// O disco só depois do commit: se a transação falhasse, o PDF ainda estaria em uso.
	for _, o := range orfaos {
		if err := m.arquivos.disco.apagar(quem.TenantID.String(), o.ID.String()); err != nil {
			slog.WarnContext(ctx, "minutas: apagar pdf do disco", "arquivo_id", o.ID.String(), "erro", err)
		}
	}
	slog.InfoContext(ctx, string(EventoApagada), "tenant_id", quem.TenantID.String(), "minuta_id", id.String(), "documentos_apagados", len(orfaos))
	return nil
}

// apagarNoBanco apaga numa transação e devolve os PDFs que ficaram órfãos; molde ou gerando não apaga nada (409).
func (m *Modulo) apagarNoBanco(ctx context.Context, tenant pgtype.UUID, l db.Minuta) ([]db.ApagarDocumentosOrfaosRow, error) {
	id := l.ID
	var orfaos []db.ApagarDocumentosOrfaosRow
	err := pgx.BeginFunc(ctx, m.pool, func(tx pgx.Tx) error {
		q := db.New(tx)
		a, err := q.ApagarMinuta(ctx, db.ApagarMinutaParams{TenantID: tenant, ID: id})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNaoEncontrada
		}
		if err != nil {
			return fmt.Errorf("apagar minuta: %w", err)
		}
		if a.Molde {
			return ErrMolde
		}
		if a.Estado == EstadoGerando {
			return ErrGerando
		}
		// Comando separado: o NOT EXISTS do órfão só vê o que já estava confirmado quando ele começa.
		if err := q.TravarDocumentos(ctx, db.TravarDocumentosParams{TenantID: tenant, Ids: a.DocumentoIds}); err != nil {
			return fmt.Errorf("travar documentos: %w", err)
		}
		orfaos, err = q.ApagarDocumentosOrfaos(ctx, db.ApagarDocumentosOrfaosParams{TenantID: tenant, Ids: a.DocumentoIds})
		if err != nil {
			return fmt.Errorf("apagar documentos órfãos: %w", err)
		}
		return publicar(ctx, tx, tenant, EventoApagada, id.String(), daMinuta(id, l.ContatoID))
	})
	return orfaos, err
}

func (m *Modulo) apagarHTTP(w http.ResponseWriter, r *http.Request) {
	id, ok := idDaRota(w, r)
	if !ok {
		return
	}
	err := m.Apagar(r.Context(), quemDe(r), id)
	switch {
	case errors.Is(err, ErrGerando):
		problemaComDetalhe(w, http.StatusConflict, "minuta gerando", "a minuta ainda está sendo gerada")
	case errors.Is(err, ErrMolde):
		problemaComDetalhe(w, http.StatusConflict, "molde de lote", "a minuta é molde de um lote")
	case err != nil:
		responderErro(w, r, "apagar minuta", err)
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}

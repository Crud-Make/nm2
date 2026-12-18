package producao

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/producao/internal/db"
)

// VerDocumento abre o documento com o conteúdo; de outro tenant, ErrNaoEncontrado.
func VerDocumento(ctx context.Context, b Banco, tenantID, id pgtype.UUID) (Documento, error) {
	l, err := db.New(b).BuscarDocumento(ctx, db.BuscarDocumentoParams{TenantID: tenantID, ID: id})
	if errors.Is(err, pgx.ErrNoRows) {
		return Documento{}, ErrNaoEncontrado
	}
	if err != nil {
		return Documento{}, fmt.Errorf("ver documento: %w", err)
	}
	d := Documento{
		ID: l.ID.String(), ModeloID: idOuVazio(l.ModeloID), Tipo: l.Tipo, Nome: l.Nome, Conteudo: l.Conteudo,
		Status: l.Status, Versao: l.Versao, MovimentacaoID: idOuVazio(l.MovimentacaoID), AudienciaID: idOuVazio(l.AudienciaID), CriadoEm: l.CriadoEm.Time, AtualizadoEm: l.AtualizadoEm.Time,
	}
	d.Categoria, d.TipoDocumento, d.Area, d.Origem = l.Categoria, l.TipoDocumento.String, l.Area.String, l.Origem
	autoria(&d, l.AutorID, l.AutorNome)
	if l.ProtocoladaEm.Valid {
		d.ProtocoladaEm = &l.ProtocoladaEm.Time
	}
	ligacoes(&d, l.ClienteID, l.ClienteNome, l.ProcessoID, l.ProcessoNumero)
	return d, nil
}

func verDocumentoHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := idDoCaminho(w, r)
		if !ok {
			return
		}
		tenant, _ := sessao.TenantID(r.Context())
		d, err := VerDocumento(r.Context(), b, tenant, id)
		switch {
		case errors.Is(err, ErrNaoEncontrado):
			sessao.Problema(w, http.StatusNotFound, "Documento não encontrado")
		case err != nil:
			falhar(w, r, "ver documento", err)
		default:
			responder(w, http.StatusOK, d)
		}
	}
}

package controladoria

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/controladoria/internal/db"
)

// DocumentoFaltando é uma pasta não arquivada com itens do barema ainda pendentes (spec 096).
type DocumentoFaltando struct {
	ClienteID, AdvogadoID, EstagiarioID pgtype.UUID
	ClienteNome, Modelos                string
	Rotulos                             []string // na ordem do barema
	Desde                               time.Time
}

// PendenciaDaPasta é uma pendência aberta de pasta não arquivada, com quem cuida da pasta (spec 096).
type PendenciaDaPasta struct {
	ID, ClienteID, AdvogadoID, EstagiarioID pgtype.UUID
	ClienteNome, Tipo, Descricao            string
	CriadoEm                                time.Time
}

// DocumentosFaltando lista as pastas com barema pendente; usuario zero traz todas, senão só as em que a pessoa é
// advogado ou estagiário.
func DocumentosFaltando(ctx context.Context, b Banco, tenant, usuario pgtype.UUID) ([]DocumentoFaltando, error) {
	linhas, err := db.New(b).DocumentosFaltandoPorPasta(ctx, db.DocumentosFaltandoPorPastaParams{TenantID: tenant, UsuarioID: usuario})
	if err != nil {
		return nil, fmt.Errorf("documentos faltando por pasta: %w", err)
	}
	out := make([]DocumentoFaltando, len(linhas))
	for i, l := range linhas {
		out[i] = DocumentoFaltando{ClienteID: l.ClienteID, AdvogadoID: l.AdvogadoID, EstagiarioID: l.EstagiarioID,
			ClienteNome: l.ClienteNome, Modelos: l.Modelos, Rotulos: l.Rotulos, Desde: l.Desde.Time}
	}
	return out, nil
}

// PendenciasDasPastas lista as pendências abertas das pastas não arquivadas, com o mesmo filtro por pessoa.
func PendenciasDasPastas(ctx context.Context, b Banco, tenant, usuario pgtype.UUID) ([]PendenciaDaPasta, error) {
	linhas, err := db.New(b).PendenciasAbertasPorPasta(ctx, db.PendenciasAbertasPorPastaParams{TenantID: tenant, UsuarioID: usuario})
	if err != nil {
		return nil, fmt.Errorf("pendências abertas por pasta: %w", err)
	}
	out := make([]PendenciaDaPasta, len(linhas))
	for i, l := range linhas {
		out[i] = PendenciaDaPasta{ID: l.ID, ClienteID: l.ClienteID, AdvogadoID: l.AdvogadoID, EstagiarioID: l.EstagiarioID,
			ClienteNome: l.ClienteNome, Tipo: l.Tipo, Descricao: l.Descricao, CriadoEm: l.CriadoEm.Time}
	}
	return out, nil
}

package drive

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	gdrive "github.com/Crud-Make/nm2/api/internal/plataforma/drive"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// rodadaPermitidas deixa folga no timeout de 15 min do job (jobs.go); o que não coube entra na rodada seguinte.
const rodadaPermitidas = 10 * time.Minute

// importarPermitidas percorre só as pastas permitidas, com subpastas (spec 089, item 4).
// A chave arquivo_id + modifiedTime pula o já tratado, então cada rodada só baixa o novo ou alterado.
// Pasta que sumiu ou deixou de ser compartilhada é logada e pulada, sem parar as outras.
// Só a rodada que percorreu todas até o fim confere o que foi apagado do Drive (tirarApagados).
func (m *Modulo) importarPermitidas(ctx context.Context, quem sessao.Identidade, p *gdrive.Pasta, pastas []PastaPermitida) error {
	ctx, cancel := context.WithTimeout(ctx, rodadaPermitidas)
	defer cancel()
	completa, vistos := true, []string{}
	for _, pt := range pastas {
		r := ResultadoPasta{PorTipo: map[string]int{}}
		err := m.percorrer(ctx, quem, p, pt.ID, &r)
		switch {
		case ctx.Err() != nil:
			slog.InfoContext(ctx, "drive: rodada das pastas permitidas no limite; segue na próxima", "tenant_id", quem.TenantID.String())
			return nil
		case errors.Is(err, gdrive.ErrNaoEncontrado):
			slog.WarnContext(ctx, "drive: pasta permitida sem acesso; pulada", "tenant_id", quem.TenantID.String())
			completa = false
		case err != nil:
			return fmt.Errorf("sincronizar pasta permitida: %w", err)
		case r.Encontrados >= pastaMaximo:
			completa = false // parou no limite: o que faltou listar não sumiu
		}
		vistos = append(vistos, r.Vistos...)
	}
	if !completa {
		return nil
	}
	return m.tirarApagados(ctx, quem.TenantID, p, pastas, vistos)
}

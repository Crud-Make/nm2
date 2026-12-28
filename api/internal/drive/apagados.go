package drive

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/drive/internal/db"
	gdrive "github.com/Crud-Make/nm2/api/internal/plataforma/drive"
)

// apagadosMaximo limita as conferências no Google por rodada (a cada 5 min); o que não coube entra nas seguintes.
const apagadosMaximo = 50

// tirarApagados arquiva a fonte do arquivo que a rodada completa não viu e que o Google diz estar na lixeira ou não
// existir; o que só mudou de pasta fica (spec 076). Primeiro confere tudo e só depois arquiva: qualquer outro erro do
// Google deixa a base como está. 404 também é a resposta de quem perdeu o acesso ou de outra conta, daí a conferência das
// permitidas e do que a conta ligada agora já enxergou (DaConta).
func (m *Modulo) tirarApagados(ctx context.Context, tenant pgtype.UUID, p *gdrive.Pasta, pastas []PastaPermitida, vistos []string) error {
	q := db.New(m.pool)
	fora, err := q.ArquivosForaDaRodada(ctx, db.ArquivosForaDaRodadaParams{TenantID: tenant, Vistos: vistos, Maximo: apagadosMaximo})
	if err != nil {
		return fmt.Errorf("listar arquivos fora da rodada: %w", err)
	}
	var apagados []string
	for _, x := range fora {
		a, err := p.Arquivo(ctx, x.ArquivoID)
		switch {
		case errors.Is(err, gdrive.ErrNaoEncontrado):
			if x.DaConta {
				apagados = append(apagados, x.ArquivoID)
			}
		case err != nil:
			return fmt.Errorf("conferir arquivo fora da rodada: %w", err)
		case a.Lixeira:
			apagados = append(apagados, x.ArquivoID)
		default:
			vistos = append(vistos, x.ArquivoID)
		}
	}
	if err := q.MarcarVistos(ctx, db.MarcarVistosParams{TenantID: tenant, Vistos: vistos}); err != nil {
		return fmt.Errorf("marcar arquivos vistos no drive: %w", err)
	}
	if len(apagados) == 0 {
		return nil
	}
	for _, pt := range pastas {
		if _, err := p.NomeDaPasta(ctx, pt.ID); err != nil {
			return fmt.Errorf("conferir pasta permitida antes de tirar os apagados: %w", err)
		}
	}
	// A marca vem antes: se parar aqui, a fonte ainda ativa volta à conferência na rodada seguinte.
	fontes, err := q.MarcarApagados(ctx, db.MarcarApagadosParams{TenantID: tenant, Apagados: apagados})
	if err != nil {
		return fmt.Errorf("marcar arquivos apagados do drive: %w", err)
	}
	for _, f := range fontes {
		if err := m.base.Arquivar(ctx, tenant, f); err != nil {
			return fmt.Errorf("arquivar fonte apagada do drive: %w", err)
		}
	}
	slog.InfoContext(ctx, "drive: apagados do drive saíram da base", "tenant_id", tenant.String(), "conferidos", len(fora), "arquivados", len(fontes))
	return nil
}

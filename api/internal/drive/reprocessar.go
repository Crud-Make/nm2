package drive

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/drive/internal/db"
	gdrive "github.com/Crud-Make/nm2/api/internal/plataforma/drive"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Contagem resume o reprocessamento: entraram na base, seguem pulados (motivo gravado) e sumiram do Drive.
type Contagem struct {
	Entraram, Pulados, Sumiram int
}

// Reprocessar tenta de novo, em cada Drive conectado, os arquivos já vistos e sem fonte (pulados pelo importador).
func (m *Modulo) Reprocessar(ctx context.Context) (Contagem, error) {
	var total Contagem
	if m.google == nil {
		return total, errDesligado
	}
	rodando.Lock() // não corre junto com a importação periódica
	defer rodando.Unlock()
	tenants, err := db.New(m.pool).ListarContas(ctx)
	if err != nil {
		return total, fmt.Errorf("listar contas do drive: %w", err)
	}
	for _, t := range tenants {
		if err := m.reprocessar(ctx, t, &total); err != nil {
			slog.ErrorContext(ctx, "drive: reprocessamento do escritório falhou", "tenant_id", t.String(), "erro", err)
		}
	}
	return total, nil
}

func (m *Modulo) reprocessar(ctx context.Context, tenantID pgtype.UUID, total *Contagem) error {
	q := db.New(m.pool)
	conta, err := q.LerConta(ctx, tenantID)
	if err != nil {
		return fmt.Errorf("ler conta do drive: %w", err)
	}
	admin, err := q.AdminMaisAntigo(ctx, tenantID)
	if err != nil {
		return fmt.Errorf("drive: sem admin para assinar a fonte: %w", err)
	}
	token, err := m.cifra.Decifrar(conta.TokenCifrado, tenantID.Bytes[:])
	if err != nil {
		return fmt.Errorf("decifrar token do drive: %w", err)
	}
	p, err := m.google.Pasta(ctx, token)
	if err != nil {
		return err
	}
	ids, err := q.ArquivosSemFonte(ctx, tenantID)
	if err != nil {
		return fmt.Errorf("listar arquivos sem fonte: %w", err)
	}
	quem := sessao.Identidade{TenantID: tenantID, UsuarioID: admin}
	c := caminhos{pasta: p, nomes: map[string]pasta{}}
	for _, id := range ids {
		a, err := p.Arquivo(ctx, id)
		if errors.Is(err, gdrive.ErrNaoEncontrado) || a.Lixeira {
			total.Sumiram++
			continue
		}
		if err != nil {
			return err
		}
		if err := m.importarUm(ctx, quem, a, pgtype.UUID{}, &c); err != nil && !errors.Is(err, errNaoVeio) {
			return err
		}
		reg, err := q.LerArquivo(ctx, db.LerArquivoParams{TenantID: tenantID, ArquivoID: id})
		switch {
		case err != nil:
			total.Sumiram++ // baixar deu não encontrado: nada gravado
		case reg.FonteID.Valid:
			total.Entraram++
		default:
			total.Pulados++
		}
	}
	return nil
}

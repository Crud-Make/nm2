package midia

import (
	"errors"
	"fmt"
	"io"

	"github.com/jackc/pgx/v5/pgtype"
)

// ErrArquivoGrande é o arquivo acima do máximo pedido por quem lê.
var ErrArquivoGrande = errors.New("arquivo acima do maximo")

// Ler devolve o arquivo de uma mídia a outro módulo que já conferiu o tenant (o job de comprovantes, spec 038-D).
// Arquivo acima de maximo volta erro: quem chama não lê o que não vai poder usar.
func (m *Modulo) Ler(tenant, id pgtype.UUID, maximo int64) ([]byte, error) {
	f, err := m.arquivos.Abrir(tenant.String(), id.String())
	if err != nil {
		return nil, err
	}
	defer f.Close() //nolint:errcheck // só leitura
	dados, err := io.ReadAll(io.LimitReader(f, maximo+1))
	if err != nil {
		return nil, fmt.Errorf("ler midia: %w", err)
	}
	if int64(len(dados)) > maximo {
		return nil, fmt.Errorf("ler midia: %w (%d bytes)", ErrArquivoGrande, maximo)
	}
	return dados, nil
}

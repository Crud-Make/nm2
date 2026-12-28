package conversa

import (
	"context"
	"fmt"

	"github.com/Crud-Make/nm2/api/internal/conversa/internal/db"
)

// Eco é o aviso de mensagem enviada que o canal devolve, venha ela do sistema ou do celular.
type Eco struct {
	Ref
	Telefone, Tipo, Texto string
}

// SaidaNossa diz se o eco é de um envio do sistema, mesmo que ele chegue antes de o id do envio ser gravado (spec 068).
func SaidaNossa(ctx context.Context, b Banco, e Eco) (bool, error) {
	nossa, err := db.New(b).SaidaNossa(ctx, db.SaidaNossaParams{
		TenantID: e.TenantID, Canal: e.Canal, IDExterno: e.IDExterno, Telefone: e.Telefone, Tipo: e.Tipo, Texto: e.Texto,
	})
	if err != nil {
		return false, fmt.Errorf("conferir se a saída é nossa: %w", err)
	}
	return nossa, nil
}

package processo

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/processo/internal/db"
)

// Como o agente achou o cliente (contrato, Processo.ligadoPor; spec 026, cenário 29a).
const (
	LigadoPorCPF  = "agente_cpf"
	LigadoPorNome = "agente_nome"
)

// LigarPeloAgente liga o processo ainda sem cliente; o já ligado nunca é trocado pelo agente (false). As outras telas
// sabem da ligação pelo mesmo aviso em tempo real da equipe, na transação de quem chama.
func LigarPeloAgente(ctx context.Context, tx pgx.Tx, tenant, processo, contato pgtype.UUID, por string) (bool, error) {
	q := db.New(tx)
	n, err := q.LigarPeloAgente(ctx, db.LigarPeloAgenteParams{TenantID: tenant, ID: processo, ContatoID: contato, LigadoPor: por})
	if err != nil {
		return false, fmt.Errorf("ligar processo pelo agente: %w", err)
	}
	if n == 0 {
		return false, nil
	}
	if err := q.AvisarProcessoLigado(ctx, db.AvisarProcessoLigadoParams{TenantID: tenant, ProcessoID: processo}); err != nil {
		return false, fmt.Errorf("avisar %s: %w", AvisoProcessoLigado, err)
	}
	return true, nil
}

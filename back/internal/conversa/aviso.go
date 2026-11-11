package conversa

import (
	"context"
	"fmt"

	"github.com/Crud-Make/nm2/back/internal/conversa/internal/db"
)

// Tipos do aviso de tempo real: dizem só o que mudou, a tela relê o resto.
const (
	AvisoMensagemNova       = "mensagem.criada.v1"
	AvisoMensagemAtualizada = "mensagem.atualizada.v1"
)

// avisar publica o NOTIFY na transação do dado: só sai no commit e some no rollback.
func avisar(ctx context.Context, q *db.Queries, r Ref, tipo string) error {
	err := q.Avisar(ctx, db.AvisarParams{Tipo: tipo, TenantID: r.TenantID, Canal: r.Canal, IDExterno: r.IDExterno})
	if err != nil {
		return fmt.Errorf("avisar %s: %w", tipo, err)
	}
	return nil
}

// avisarSeMudou evita aviso quando a reentrega da Meta não mudou nada.
func avisarSeMudou(ctx context.Context, q *db.Queries, r Ref, mudadas int64) error {
	if mudadas == 0 {
		return nil
	}
	return avisar(ctx, q, r, AvisoMensagemAtualizada)
}

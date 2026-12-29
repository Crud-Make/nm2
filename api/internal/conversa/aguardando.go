package conversa

import (
	"context"
	"math"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/conversa/internal/db"
)

// Espera é uma conversa com alguém esperando (spec 110): o texto da mensagem nunca vem junto.
type Espera struct {
	ConversaID  pgtype.UUID
	Contato     string
	Responsavel pgtype.UUID // quem assumiu a conversa; zero = ninguém
	Quando      time.Time   // desde quando espera, ou para quando é o retorno
	Bloqueado   bool        // o cliente pediu para não receber mensagens
}

// FilaInteira devolve a aba Fila da caixa sem paginar, pela mesma consulta da tela.
func FilaInteira(ctx context.Context, b Banco, tenant pgtype.UUID) ([]Espera, error) {
	return esperas(ctx, b, tenant, Filtro{Aba: AbaFila}, func(l db.ListarConversasRow) time.Time { return l.AguardandoDesde.Time })
}

// SemRespostaInteira devolve o filtro "esperando" da caixa (a última mensagem real é do cliente) sem paginar, pela mesma
// consulta da tela; Quando é a hora dessa mensagem.
func SemRespostaInteira(ctx context.Context, b Banco, tenant pgtype.UUID) ([]Espera, error) {
	return esperas(ctx, b, tenant, Filtro{SoEsperando: true}, func(l db.ListarConversasRow) time.Time { return l.UltimaRealEm.Time })
}

func esperas(ctx context.Context, b Banco, tenant pgtype.UUID, f Filtro, quando func(db.ListarConversasRow) time.Time) ([]Espera, error) {
	linhas, err := buscarConversas(ctx, db.New(b), tenant, f, termos{}, math.MaxInt32)
	if err != nil {
		return nil, err
	}
	out := make([]Espera, len(linhas))
	for i, l := range linhas {
		out[i] = Espera{ConversaID: l.ID, Contato: l.ContatoNome, Responsavel: l.AssumidaPor, Quando: quando(l), Bloqueado: l.ClienteBloqueado}
	}
	return out, nil
}

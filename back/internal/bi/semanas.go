package bi

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/conversa"
)

// SemanaNoSeletor é uma opção do seletor: a segunda-feira e quantas mensagens a semana teve.
type SemanaNoSeletor struct {
	Semana    string `json:"semana"`
	Mensagens int64  `json:"mensagens"`
}

// Semanas devolve as 26 últimas semanas com mensagem, da mais nova, e a atual zerada se ela faltar (spec 039, item 2;
// primeira execução: sem mensagem nenhuma, só a atual).
func (m *Modulo) Semanas(ctx context.Context, tenant pgtype.UUID) ([]SemanaNoSeletor, error) {
	comMensagem, err := conversa.SemanasComMensagem(ctx, m.pool, tenant)
	if err != nil {
		return nil, err
	}
	atual := semanaDoInstante(m.agora()).Data()
	out := make([]SemanaNoSeletor, 0, len(comMensagem)+1)
	if len(comMensagem) == 0 || comMensagem[0].Semana.Format(time.DateOnly) != atual {
		out = append(out, SemanaNoSeletor{Semana: atual})
	}
	for _, s := range comMensagem {
		out = append(out, SemanaNoSeletor{Semana: s.Semana.Format(time.DateOnly), Mensagens: s.Mensagens})
	}
	return out, nil
}

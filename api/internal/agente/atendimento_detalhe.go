package agente

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/internal/db"
	"github.com/Crud-Make/nm2/api/internal/conversa"
)

// ErrAtendimentoNaoExiste vira 404: o turno não existe ou é de outro escritório (spec 024, cenário 11).
var ErrAtendimentoNaoExiste = errors.New("atendimento não existe")

// AtendimentoDetalhe é o atendimento com o que o cliente escreveu e o que o agente enviou no turno.
type AtendimentoDetalhe struct {
	Atendimento
	DoCliente, DoAgente []conversa.MensagemDoTurno
}

// VerAtendimento abre um atendimento com as mensagens do turno, lidas do módulo conversa (spec 024, cenário 5).
func (m *Modulo) VerAtendimento(ctx context.Context, tenant, id pgtype.UUID) (AtendimentoDetalhe, error) {
	l, err := db.New(m.pool).LerAtendimento(ctx, db.LerAtendimentoParams{TenantID: tenant, ID: id})
	if errors.Is(err, pgx.ErrNoRows) {
		return AtendimentoDetalhe{}, ErrAtendimentoNaoExiste
	}
	if err != nil {
		return AtendimentoDetalhe{}, fmt.Errorf("ler atendimento: %w", err)
	}
	a, err := atendimentoDe(db.ListarAtendimentosRow{
		ID: l.ID, ConversaID: l.ConversaID, Resultado: l.Resultado, Motivo: l.Motivo, Vetos: l.Vetos,
		Ferramentas: l.Ferramentas, Versao: l.Versao, IniciadoEm: l.IniciadoEm, TerminadoEm: l.TerminadoEm,
	})
	if err != nil {
		return AtendimentoDetalhe{}, err
	}
	itens := []Atendimento{a}
	if err := m.nomearContatos(ctx, tenant, itens); err != nil {
		return AtendimentoDetalhe{}, err
	}
	d := AtendimentoDetalhe{Atendimento: itens[0]}
	d.DoCliente, d.DoAgente, err = conversa.MensagensDoTurno(ctx, m.pool, tenant, conversa.Turno{
		Conversa: a.Conversa, Gatilho: l.MensagemGatilhoID, Inicio: a.Inicio, Fim: a.Fim,
	})
	return d, err
}

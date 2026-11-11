package automacao

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/automacao/gatilho"
	"github.com/Crud-Make/nm2/back/internal/automacao/internal/db"
)

// tamanhoPagina é a página da Atividade; a query traz uma a mais para saber se há próxima.
const tamanhoPagina = 50

// AcaoExecutada é o desfecho de uma ação, como fica gravado na execução.
type AcaoExecutada struct {
	Tipo   string `json:"tipo"`
	Status string `json:"status"`
	Motivo string `json:"motivo,omitempty"`
	// EscolhidoID é quem o triar escolheu (spec 055-L1): o rodízio da próxima execução da regra lê daqui.
	EscolhidoID pgtype.UUID `json:"escolhidoId,omitzero"`
}

// Execucao é uma linha da Atividade.
type Execucao struct {
	ID, RegraID, ConversaID pgtype.UUID
	AlvoTipo                gatilho.Alvo
	TarefaID                pgtype.UUID
	RegraNome, Resultado    string
	Acoes                   []AcaoExecutada
	AguardarAte, CriadaEm   time.Time
}

// FiltroExecucoes recorta a Atividade; campos vazios não filtram. Cursor é a última linha da página anterior.
type FiltroExecucoes struct {
	RegraID   pgtype.UUID
	Resultado string
	CursorEm  time.Time
	CursorID  pgtype.UUID
}

// ListarExecucoes devolve 50 execuções do escritório, a mais recente primeiro, e se há mais.
func (m *Modulo) ListarExecucoes(ctx context.Context, tenantID pgtype.UUID, f FiltroExecucoes) ([]Execucao, bool, error) {
	linhas, err := db.New(m.pool).ListarExecucoes(ctx, db.ListarExecucoesParams{
		TenantID: tenantID, RegraID: f.RegraID, Resultado: pgtype.Text{String: f.Resultado, Valid: f.Resultado != ""},
		CursorEm: pgtype.Timestamptz{Time: f.CursorEm, Valid: f.CursorID.Valid}, CursorID: f.CursorID,
	})
	if err != nil {
		return nil, false, fmt.Errorf("listar execuções: %w", err)
	}
	mais := len(linhas) > tamanhoPagina
	linhas = linhas[:min(len(linhas), tamanhoPagina)]
	itens := make([]Execucao, len(linhas))
	for i, l := range linhas {
		itens[i] = Execucao{
			ID: l.ID, RegraID: l.RegraID, ConversaID: l.ConversaID, AlvoTipo: gatilho.Alvo(l.AlvoTipo), TarefaID: l.TarefaID,
			RegraNome: l.RegraNome, Resultado: l.Resultado,
			AguardarAte: l.AguardarAte.Time, CriadaEm: l.CriadaEm.Time,
		}
		if err := json.Unmarshal(l.Acoes, &itens[i].Acoes); err != nil {
			return nil, false, fmt.Errorf("ler ações da execução %s: %w", l.ID, err)
		}
	}
	return itens, mais, nil
}

package agente

import (
	"context"
	"log/slog"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/ia"
)

// EscolhaDoTeste é o campo escolha do TesteAgente: para qual agente o roteador mandaria a mensagem (spec 029, cenário 2).
type EscolhaDoTeste struct {
	AgenteID  string  `json:"agenteId,omitempty"` // vazio: o Atendimento geral responderia
	Nome      string  `json:"nome,omitempty"`
	Confianca float64 `json:"confianca"`
}

// escolhaDoTeste roda o classificador como o turno, entre todos os criados ligados, sem gravar escolha nem grudar.
// Sem criados ligados ou com o classificador fora, a tela não mostra a escolha.
func (t *Turno) escolhaDoTeste(ctx context.Context, tenant pgtype.UUID, rajada []string) (*EscolhaDoTeste, ia.Uso) {
	es, err := t.elegiveis(ctx, tenant, pgtype.Text{}, pgtype.UUID{})
	if err != nil {
		slog.WarnContext(ctx, "agente: ler agentes do teste", "erro", err)
		return nil, ia.Uso{}
	}
	if len(es) == 0 {
		return nil, ia.Uso{}
	}
	esc, uso, err := classificarAgente(ctx, t.Modelo, rajada, es)
	if err != nil {
		slog.WarnContext(ctx, "agente: roteador do teste falhou", "erro", err)
		return nil, uso
	}
	r := &EscolhaDoTeste{Confianca: esc.Confianca}
	if esc.gruda() {
		r.AgenteID, r.Nome = esc.Agente.ID.String(), esc.Agente.Nome
	}
	return r, uso
}

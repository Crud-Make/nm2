package agente

import (
	"context"
	"encoding/json"
	"log/slog"

	"github.com/Crud-Make/nm2/api/internal/financeiro"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

// Spec 038-E: consultar_recebimentos lê os recebimentos do escritório da conversa, como GET /v1/recebimentos.
const ferramentaRecebimentos = "consultar_recebimentos"

var consultarRecebimentos = ia.Ferramenta{
	Nome: ferramentaRecebimentos, Descricao: "Lê os benefícios do INSS e RPV/precatórios aguardando, com valor e prazo, para responder à equipe",
	Esquema: json.RawMessage(`{"type":"object","additionalProperties":false,"properties":{` +
		`"tipo":{"type":"string","enum":["administrativo","judicial"]},` +
		`"status":{"type":"string","enum":["aguardando","pago","cancelado"]}}}`),
}

// chamarRecebimentos é o elo dos recebimentos na cadeia de ferramentas; o resto segue para a audiência.
func (t *Turno) chamarRecebimentos(ctx context.Context, e *execucao, c ia.Chamada) (ia.Resultado, error) {
	if c.Nome == ferramentaRecebimentos {
		return t.lerRecebimentos(ctx, e, c.Entrada)
	}
	return t.chamarAudiencia(ctx, e, c)
}

// lerRecebimentos usa o tenant da conversa e a mesma lógica da rota: outro escritório nunca volta.
func (t *Turno) lerRecebimentos(ctx context.Context, e *execucao, entrada json.RawMessage) (ia.Resultado, error) {
	var in struct{ Tipo, Status string }
	if err := json.Unmarshal(entrada, &in); err != nil || !financeiro.FiltroRecebimentoValido(in.Tipo, in.Status) {
		return recusa("Filtros dos recebimentos inválidos."), nil
	}
	lista, err := financeiro.ListarRecebimentos(ctx, t.Pool, e.tenant, in.Tipo, in.Status, t.agora())
	if err != nil {
		slog.WarnContext(ctx, "agente: consultar recebimentos", "erro", err)
		return recusa("Não deu para ler os recebimentos agora."), nil
	}
	return emJSON(lista)
}

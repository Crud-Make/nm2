package agente

import (
	"context"
	"encoding/json"
	"log/slog"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/conversa"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

// Spec 059 (Agente integrado): o agente lê só as respostas compartilhadas, texto aprovado pelo escritório, como base
// da resposta; a redação final passa pelos vetos como qualquer outra. Pessoais, criar, editar e apagar não são dele.
const (
	ferramentaRespostasRapidas = "listar_respostas_rapidas"
	respostasNenhuma           = "O escritório não tem resposta rápida compartilhada para isso; escreva a resposta normalmente."
	respostasFalhou            = "As respostas rápidas não carregaram; escreva a resposta normalmente."
)

var listarRespostasRapidas = ia.Ferramenta{
	Nome: ferramentaRespostasRapidas,
	Descricao: "Lista as respostas rápidas compartilhadas do escritório (texto aprovado) para usar de base na resposta; " +
		"nunca as pessoais",
	Esquema: json.RawMessage(`{"type":"object","additionalProperties":false,` +
		`"properties":{"busca":{"type":"string","maxLength":80}}}`),
}

// lerRespostasRapidas chama o mesmo caso de uso da tela, sem usuário: só as compartilhadas.
func (t *Turno) lerRespostasRapidas(ctx context.Context, e *execucao, entrada json.RawMessage) (ia.Resultado, error) {
	var in struct{ Busca string }
	if err := json.Unmarshal(entrada, &in); err != nil || len([]rune(in.Busca)) > 80 {
		return recusa("Informe a busca com até 80 caracteres, ou nenhuma."), nil
	}
	lista, err := conversa.ListarRespostasRapidas(ctx, t.Pool, e.tenant, pgtype.UUID{}, in.Busca)
	if err != nil {
		slog.WarnContext(ctx, "agente: listar respostas rápidas", "erro", err)
		return recusa(respostasFalhou), nil
	}
	if len(lista) == 0 {
		return ok(respostasNenhuma), nil
	}
	itens := make([]conversa.RespostaRapidaJSON, len(lista))
	for i, r := range lista {
		itens[i] = r.JSON()
	}
	return emJSON(itens)
}

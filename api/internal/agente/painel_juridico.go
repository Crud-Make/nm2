package agente

import (
	"context"
	"encoding/json"
	"log/slog"
	"time"

	"github.com/Crud-Make/nm2/api/internal/painel"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// ferramentaPainelJuridico é o x-agente do GET /v1/painel/juridico (spec 049-B): só leitura.
const ferramentaPainelJuridico = "ler_painel_juridico"

var lerPainelJuridico = ia.Ferramenta{
	Nome:      ferramentaPainelJuridico,
	Descricao: "Responde à pessoa se tem prazo fatal, qual a próxima audiência e, para admin, os processos parados, com os mesmos números do painel Jurídico",
	Esquema:   json.RawMessage(`{"type":"object","additionalProperties":false,"properties":{}}`),
}

// lerJuridico monta o mesmo painel do endpoint no tenant da conversa. O agente não é uma pessoa: lê a visão do
// escritório inteiro (a do admin), como a ler_painel_empresarial lê os números do escritório.
func (t *Turno) lerJuridico(ctx context.Context, e *execucao) (ia.Resultado, error) {
	quem := sessao.Identidade{TenantID: e.tenant, Papel: sessao.Admin}
	p, err := painel.VerJuridico(ctx, t.Pool, semNomes, quem, time.Now())
	if err != nil {
		slog.WarnContext(ctx, "agente: ler painel jurídico", "erro", err)
		return recusa("Não deu para ler o painel agora."), nil
	}
	return emJSON(p)
}

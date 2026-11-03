package agente

import (
	"context"
	"encoding/json"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/painel"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// ferramentaPainelEmpresarial é o x-agente do GET /v1/painel/empresarial (spec 049-A): só leitura.
const ferramentaPainelEmpresarial = "ler_painel_empresarial"

var lerPainelEmpresarial = ia.Ferramenta{
	Nome:      ferramentaPainelEmpresarial,
	Descricao: "Responde à equipe quanto entrou no período, o atraso, os contatos novos e o funil com os mesmos números do painel",
	Esquema:   json.RawMessage(`{"type":"object","additionalProperties":false,"properties":{"periodo":{"type":"string","enum":["mensal","semanal"]}}}`),
}

// semNomes: o agente não é um usuário, a saudação vem sem nome.
func semNomes(context.Context, pgtype.UUID, []pgtype.UUID) (map[pgtype.UUID]string, error) {
	return map[pgtype.UUID]string{}, nil
}

// lerPainel monta o mesmo painel do endpoint, sempre no tenant da conversa.
func (t *Turno) lerPainel(ctx context.Context, e *execucao, entrada json.RawMessage) (ia.Resultado, error) {
	var in struct {
		Periodo string `json:"periodo"`
	}
	if len(entrada) > 0 && json.Unmarshal(entrada, &in) != nil {
		return recusa("Período inválido: use mensal ou semanal."), nil
	}
	if in.Periodo == "" {
		in.Periodo = "mensal"
	}
	if in.Periodo != "mensal" && in.Periodo != "semanal" {
		return recusa("Período inválido: use mensal ou semanal."), nil
	}
	p, err := painel.VerEmpresarial(ctx, t.Pool, semNomes, sessao.Identidade{TenantID: e.tenant}, in.Periodo, time.Now())
	if err != nil {
		slog.WarnContext(ctx, "agente: ler painel empresarial", "erro", err)
		return recusa("Não deu para ler o painel agora."), nil
	}
	return emJSON(p)
}

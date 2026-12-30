package comercial

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

// analisarReuniao roda a análise como o POST /v1/reunioes-venda/{id}/analise; a transcrição não volta ao modelo.
func (v *vez) analisarReuniao(ctx context.Context, id string) ia.Resultado {
	t := v.p.Quem.TenantID
	var u pgtype.UUID
	if u.Scan(id) != nil {
		return equipe.Recusar(ctx, AnalisarReuniaoVenda.Nome, t, "Entrada inválida: id da reunião de venda.")
	}
	r, err := v.a.reunioes.Analisar(ctx, v.p.Quem, u)
	return equipe.DevolverConteudo(ctx, AnalisarReuniaoVenda.Nome, t, "reunião de venda", map[string]any{"titulo": r.Titulo, "analise": r.Analise}, err,
		"Não consegui analisar essa reunião: ela não existe, não tem transcrição ou a IA está fora agora.")
}

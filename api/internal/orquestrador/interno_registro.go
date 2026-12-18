package orquestrador

import (
	"context"
	"log/slog"
	"math"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/orquestrador/internal/db"
)

// prazoDoRegistro limita a gravação de cada ferramenta: o registro não pode segurar a resposta.
const prazoDoRegistro = 2 * time.Second

// registro é o equipe.Registrador do pedido (spec 089, item 7): grava em consultas_agente_interno quem perguntou, a
// ferramenta, o resultado, os itens e as fontes, nunca a pergunta.
type registro struct {
	q               *db.Queries
	tenant, usuario pgtype.UUID
}

// gravar não derruba a resposta: falhou, só loga (sem dado pessoal).
func (g registro) gravar(ctx context.Context, r equipe.Registro) {
	ctx, cancelar := context.WithTimeout(context.WithoutCancel(ctx), prazoDoRegistro)
	defer cancelar()
	fontes := r.Fontes
	if fontes == nil {
		fontes = []string{}
	}
	var itens int32
	if r.Itens > 0 && r.Itens <= math.MaxInt32 {
		itens = int32(r.Itens)
	}
	err := g.q.GravarConsultaAgenteInterno(ctx, db.GravarConsultaAgenteInternoParams{TenantID: g.tenant,
		UsuarioID: g.usuario, Ferramenta: r.Ferramenta, Resultado: r.Resultado, Itens: itens, Fontes: fontes})
	if err != nil {
		slog.WarnContext(ctx, "agente_interno.registro", "tenant_id", g.tenant.String(), "ferramenta", r.Ferramenta, "erro", err)
	}
}

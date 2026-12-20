package orquestrador

import (
	"context"
	"log/slog"
	"math"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/orquestrador/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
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
		UsuarioID: g.usuario, Ferramenta: r.Ferramenta, Resultado: r.Resultado, Itens: itens, Fontes: fontes,
		Motivo: pgtype.Text{String: r.Motivo, Valid: r.Motivo != ""}})
	if err != nil {
		slog.WarnContext(ctx, "agente_interno.registro", "tenant_id", g.tenant.String(), "ferramenta", r.Ferramenta, "erro", err)
	}
}

// GravarNegada grava o negada de quem roda fora de um pedido (o job do Caco que lê documentos): usuário é o
// responsável do alvo, ou zero.
func GravarNegada(pool *pgxpool.Pool) func(ctx context.Context, tenant, usuario pgtype.UUID, ferramenta, motivo string, fontes []string) {
	return func(ctx context.Context, tenant, usuario pgtype.UUID, ferramenta, motivo string, fontes []string) {
		registro{q: db.New(pool), tenant: tenant, usuario: usuario}.gravar(ctx, equipe.Registro{Ferramenta: ferramenta,
			Resultado: equipe.ResultadoNegada, Motivo: motivo, Fontes: fontes})
	}
}

// RegistrarNegada grava a ferramenta barrada (resultado negada) com o motivo e as fontes, pelo registrador do pedido
// (equipe.ComRegistro, ligado em interno_responder.go); sem ele, só loga (spec 092, regra 4).
func RegistrarNegada(ctx context.Context, quem sessao.Identidade, ferramenta, motivo string, fontes []string) {
	slog.InfoContext(ctx, "agente_interno.ferramenta", "ferramenta", ferramenta, "tenant_id", quem.TenantID.String(),
		"resultado", equipe.ResultadoNegada, "motivo", motivo)
	equipe.Negar(ctx, ferramenta, motivo, fontes)
}

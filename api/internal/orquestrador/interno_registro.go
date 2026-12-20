package orquestrador

import (
	"context"
	"log/slog"
	"math"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/historico"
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
	if err := g.q.GravarConsultaRastreada(ctx, rastreada(g.tenant, g.usuario, r)); err != nil {
		slog.WarnContext(ctx, "agente_interno.registro", "tenant_id", g.tenant.String(), "ferramenta", r.Ferramenta, "erro", err)
	}
}

// rastreada monta a linha com as colunas da spec 094 (origem, fotografia, parâmetros, base, total, assinatura);
// quem não as preenche grava origem caco e o resto nulo.
func rastreada(tenant, usuario pgtype.UUID, r equipe.Registro) db.GravarConsultaRastreadaParams {
	fontes := r.Fontes
	if fontes == nil {
		fontes = []string{}
	}
	var itens int32
	if r.Itens > 0 && r.Itens <= math.MaxInt32 {
		itens = int32(r.Itens)
	}
	origem := r.Origem
	if origem == "" {
		origem = "caco"
	}
	p := db.GravarConsultaRastreadaParams{TenantID: tenant, UsuarioID: usuario, Ferramenta: r.Ferramenta,
		Resultado: r.Resultado, Itens: itens, Fontes: fontes, Motivo: texto(r.Motivo), Origem: texto(origem),
		FotografiaID: r.FotografiaID, Base: texto(r.Base), Assinatura: texto(r.Assinatura)}
	if len(r.Parametros) > 0 {
		p.Parametros = r.Parametros
	}
	if r.Total != nil && *r.Total >= 0 && *r.Total <= math.MaxInt32 {
		p.Total = pgtype.Int4{Int32: int32(*r.Total), Valid: true}
	}
	return p
}

func texto(s string) pgtype.Text { return pgtype.Text{String: s, Valid: s != ""} }

// GravarRegistro grava um registro fora de um pedido do Caco (a rota HTTP da spec 094: origem http).
func GravarRegistro(pool *pgxpool.Pool) func(ctx context.Context, quem sessao.Identidade, r equipe.Registro) {
	return func(ctx context.Context, quem sessao.Identidade, r equipe.Registro) {
		registro{q: db.New(pool), tenant: quem.TenantID, usuario: quem.UsuarioID}.gravar(ctx, r)
	}
}

// AuditorHistorico é o historico.Auditor das rotas HTTP da consulta estruturada (spec 094, cenário 29).
func AuditorHistorico(pool *pgxpool.Pool) historico.Auditor {
	gravar := GravarRegistro(pool)
	return func(ctx context.Context, quem sessao.Identidade, a historico.Auditoria) {
		origem := a.Origem
		if origem == "" {
			origem = "http"
		}
		gravar(ctx, quem, equipe.Registro{Ferramenta: a.Ferramenta, Resultado: a.Resultado, Motivo: a.Motivo, Itens: a.Itens,
			Fontes: a.Fontes, Origem: origem, FotografiaID: a.FotografiaID, Parametros: a.Parametros, Base: a.Base,
			Total: a.Total, Assinatura: a.Assinatura})
	}
}

// logFalha registra a falha sem o texto da conversa.
func logFalha(ctx context.Context, p db.PedidosAgenteInterno, onde string, err error) {
	slog.WarnContext(ctx, "agente_interno.falhou", "tenant_id", p.TenantID.String(), "pedido_id", p.ID.String(),
		"etapa", onde, "erro", err)
}

// logDuracao mede cada etapa do Caco para achar o gargalo (sem texto da conversa).
func logDuracao(ctx context.Context, p db.PedidosAgenteInterno, etapa string, inicio time.Time) {
	slog.InfoContext(ctx, "agente_interno.etapa", "tenant_id", p.TenantID.String(), "pedido_id", p.ID.String(),
		"etapa", etapa, "dur_ms", time.Since(inicio).Milliseconds())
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

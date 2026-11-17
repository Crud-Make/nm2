// Package financas é o agente Financeiro da equipe (spec 057): responde sobre recebimentos pela ferramenta
// consultar_recebimentos, só leitura, com o tenant de quem pergunta.
package financas

import (
	"context"
	"encoding/json"
	"slices"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/financeiro"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

const prompt = `Você é o agente Financeiro da equipe. Responde sobre os recebimentos do escritório: quanto um cliente
deve, o que está aguardando, pago ou cancelado, RPV pendente. Use consultar_recebimentos e some só o que ela trouxe.
` + equipe.Regras

// ConsultarRecebimentos é a ferramenta do GET /v1/recebimentos (decisão 007: nome e descrição do contrato).
var ConsultarRecebimentos = ia.Ferramenta{
	Nome:      "consultar_recebimentos",
	Descricao: "Lista os recebimentos do escritório de quem pergunta, por tipo e status (quanto o cliente deve, RPV pendente); só leitura, nunca lança nem dá baixa (spec 057, origem 038)",
	Esquema: json.RawMessage(`{"type":"object","additionalProperties":false,"properties":{
		"tipo":{"type":"string","enum":["administrativo","judicial"]},
		"status":{"type":"string","enum":["aguardando","pago","cancelado"]}}}`),
}

// Ferramentas são só as do Financeiro.
var Ferramentas = []ia.Ferramenta{ConsultarRecebimentos}

// Agente lê os recebimentos pelo pool e conversa pelo modelo.
type Agente struct {
	pool   *pgxpool.Pool
	modelo ia.Modelo
}

// New recebe o pool e o modelo da plataforma.
func New(pool *pgxpool.Pool, m ia.Modelo) *Agente { return &Agente{pool: pool, modelo: m} }

// ResponderEquipe responde à pergunta com os recebimentos do tenant de quem perguntou.
func (a *Agente) ResponderEquipe(ctx context.Context, p equipe.Pedido) (equipe.Resposta, error) {
	return equipe.Rodar(ctx, a.modelo, equipe.Pedir(prompt, Ferramentas, p), func(ctx context.Context, c ia.Chamada) ia.Resultado {
		if c.Nome != ConsultarRecebimentos.Nome {
			return equipe.Recusar(ctx, equipe.Desconhecida, p.Quem.TenantID, "Ferramenta desconhecida.")
		}
		var e struct{ Tipo, Status string }
		if json.Unmarshal(c.Entrada, &e) != nil || !valido(e.Tipo, "administrativo", "judicial") ||
			!valido(e.Status, "aguardando", "pago", "cancelado") {
			return equipe.Recusar(ctx, c.Nome, p.Quem.TenantID, "Filtro inválido: tipo administrativo ou judicial; status aguardando, pago ou cancelado.")
		}
		l, err := financeiro.ListarRecebimentos(ctx, a.pool, p.Quem.TenantID, e.Tipo, e.Status, p.Agora)
		return equipe.Devolver(ctx, c.Nome, p.Quem.TenantID, l, err, "Não consegui ler os recebimentos agora.")
	})
}

func valido(v string, aceitos ...string) bool {
	return v == "" || slices.Contains(aceitos, v)
}

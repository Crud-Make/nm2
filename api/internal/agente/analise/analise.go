// Package analise é o agente de Análise da equipe (spec 057): lê os painéis Empresarial e Jurídico (049) com a visão de
// quem pergunta, só leitura.
package analise

import (
	"context"
	"encoding/json"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/painel"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

const prompt = `Você é o agente de Análise da equipe. Responde sobre os números do escritório: quanto entrou, a receber e
vendas (ver_painel_empresarial, mensal ou semanal) e prazos fatais, audiências e produção (ver_painel_juridico).
Cite os números como a ferramenta trouxe, sem projeção.
` + equipe.Regras

// Ferramentas do GET /v1/painel/empresarial e /v1/painel/juridico (decisão 007: nome e descrição do contrato).
var (
	VerPainelEmpresarial = ia.Ferramenta{
		Nome:      "ver_painel_empresarial",
		Descricao: "Lê os números do painel empresarial (quanto entrou, a receber, vendas) no período, com a visão de quem pergunta; só leitura (spec 057, origem 049)",
		Esquema: json.RawMessage(`{"type":"object","additionalProperties":false,"properties":{
			"periodo":{"type":"string","enum":["mensal","semanal"]}}}`),
	}
	VerPainelJuridico = ia.Ferramenta{
		Nome:      "ver_painel_juridico",
		Descricao: "Lê o painel jurídico (prazos fatais, audiências, produção) com a visão de quem pergunta; só leitura (spec 057, origem 049)",
		Esquema:   json.RawMessage(`{"type":"object","additionalProperties":false,"properties":{}}`),
	}
)

// Ferramentas são só as da Análise.
var Ferramentas = []ia.Ferramenta{VerPainelEmpresarial, VerPainelJuridico}

// Agente lê os painéis pelo pool, com os nomes da equipe, e conversa pelo modelo.
type Agente struct {
	pool   *pgxpool.Pool
	nomes  painel.Nomes
	modelo ia.Modelo
}

// New recebe o pool, os nomes dos usuários (usuario.Modulo.Nomes) e o modelo da plataforma.
func New(pool *pgxpool.Pool, nomes painel.Nomes, m ia.Modelo) *Agente {
	return &Agente{pool: pool, nomes: nomes, modelo: m}
}

// ResponderEquipe responde à pergunta com os painéis como quem perguntou os vê.
func (a *Agente) ResponderEquipe(ctx context.Context, p equipe.Pedido) (equipe.Resposta, error) {
	return equipe.Rodar(ctx, a.modelo, equipe.Pedir(prompt, Ferramentas, p), func(ctx context.Context, c ia.Chamada) ia.Resultado {
		t := p.Quem.TenantID
		switch c.Nome {
		case VerPainelEmpresarial.Nome:
			var e struct{ Periodo string }
			if json.Unmarshal(c.Entrada, &e) != nil || (e.Periodo != "" && e.Periodo != "mensal" && e.Periodo != "semanal") {
				return equipe.Recusar(ctx, c.Nome, t, "Período inválido: mensal ou semanal.")
			}
			if e.Periodo == "" {
				e.Periodo = "mensal"
			}
			v, err := painel.VerEmpresarial(ctx, a.pool, a.nomes, p.Quem, e.Periodo, p.Agora)
			return equipe.Devolver(ctx, c.Nome, t, v, err, "Não consegui ler o painel empresarial agora.")
		case VerPainelJuridico.Nome:
			v, err := painel.VerJuridico(ctx, a.pool, a.nomes, p.Quem, p.Agora)
			return equipe.Devolver(ctx, c.Nome, t, v, err, "Não consegui ler o painel jurídico agora.")
		}
		return equipe.Recusar(ctx, equipe.Desconhecida, t, "Ferramenta desconhecida.")
	})
}

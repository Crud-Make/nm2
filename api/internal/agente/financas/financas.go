// Package financas é o agente Financeiro da equipe (spec 057): responde sobre honorários e recebimentos, só leitura, com o
// tenant de quem pergunta.
package financas

import (
	"context"
	"encoding/json"
	"slices"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/financeiro"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

const prompt = `Você é o agente Financeiro da equipe. Duas coisas não se misturam. O que o cliente deve ao escritório
é honorário (dívida, parcela, atraso): use consultar_honorarios e diga o que venceu e o que falta pagar com as somas que
ela trouxe (faltaPagar e somaDeTodos), sem fazer conta. O que o cliente vai receber do INSS ou da Justiça (benefício, RPV, precatório) é recebimento: use
consultar_recebimentos e some só o que ela trouxe. O gasto da IA do escritório no mês vem de ler_consumo_da_ia (só admin). Quem precisa de nota fiscal no mês (todo cliente que pagou) vem de listar_notas_do_mes.
` + equipe.Regras

// ConsultarRecebimentos é a ferramenta do GET /v1/recebimentos (decisão 007: nome e descrição do contrato).
var ConsultarRecebimentos = ia.Ferramenta{
	Nivel:     1,
	Nome:      "consultar_recebimentos",
	Descricao: "Lista os recebimentos do escritório de quem pergunta (benefício do INSS, RPV e precatório), por tipo e status; o que o cliente deve de honorário não está aqui; só leitura, nunca lança nem dá baixa (spec 057, origem 038)",
	Esquema: json.RawMessage(`{"type":"object","additionalProperties":false,"properties":{
		"tipo":{"type":"string","enum":["administrativo","judicial"]},
		"status":{"type":"string","enum":["aguardando","pago","cancelado"]}}}`),
}

// LerConsumoDaIA é a ferramenta do GET /v1/custos/consumo-ia (x-papel admin).
var LerConsumoDaIA = ia.Ferramenta{
	Nivel:     1,
	Nome:      "ler_consumo_da_ia",
	Descricao: "Lê o gasto da IA do escritório no mês, o total, por função (atendimento, IA jurídica, BI, reunião de venda...) e por dia",
	Esquema: json.RawMessage(`{"type":"object","additionalProperties":false,"properties":{
		"mes":{"type":"string","pattern":"^[0-9]{4}-[0-9]{2}$","description":"AAAA-MM; sem ele, o mês corrente"}}}`),
}

// ListarNotasDoMes é a ferramenta do GET /v1/financeiro/notas-fiscais.
var ListarNotasDoMes = ia.Ferramenta{
	Nivel:     1,
	Nome:      "listar_notas_do_mes",
	Descricao: "Diz à equipe quais clientes pagaram no mês e precisam de nota fiscal, com o total de cada um",
	Esquema: json.RawMessage(`{"type":"object","additionalProperties":false,"properties":{
		"mes":{"type":"string","pattern":"^[0-9]{4}-[0-9]{2}$","description":"AAAA-MM; sem ele, o mês corrente"}}}`),
}

// Ferramentas são só as do Financeiro.
var Ferramentas = []ia.Ferramenta{ConsultarHonorarios, ConsultarRecebimentos, LerConsumoDaIA, ListarNotasDoMes}

var fusoSP = func() *time.Location {
	if f, err := time.LoadLocation("America/Sao_Paulo"); err == nil {
		return f
	}
	return time.FixedZone("-03", -3*60*60)
}()

// Consumo lê o gasto da IA do tenant no mês (agente.LerConsumoDaIA); por função para o pacote agente, que testa este,
// não virar ciclo.
type Consumo func(ctx context.Context, tenant pgtype.UUID, mes time.Time) (any, error)

// Agente lê os honorários e os recebimentos pelo pool e conversa pelo modelo.
type Agente struct {
	pool    *pgxpool.Pool
	consumo Consumo
	modelo  ia.Modelo
}

// New recebe o pool, o leitor do gasto da IA e o modelo da plataforma.
func New(pool *pgxpool.Pool, c Consumo, m ia.Modelo) *Agente {
	return &Agente{pool: pool, consumo: c, modelo: m}
}

// ResponderEquipe responde à pergunta com os honorários e os recebimentos do tenant de quem perguntou.
func (a *Agente) ResponderEquipe(ctx context.Context, p equipe.Pedido) (equipe.Resposta, error) {
	return equipe.Rodar(ctx, a.modelo, equipe.Pedir(prompt, Ferramentas, p), func(ctx context.Context, c ia.Chamada) ia.Resultado {
		if c.Nome == LerConsumoDaIA.Nome {
			return a.lerConsumo(ctx, c, p)
		}
		if c.Nome == ListarNotasDoMes.Nome {
			return a.listarNotas(ctx, c, p)
		}
		if c.Nome == ConsultarHonorarios.Nome {
			return a.consultarHonorarios(ctx, c, p)
		}
		if c.Nome != ConsultarRecebimentos.Nome {
			return equipe.Recusar(ctx, equipe.Desconhecida, p.Quem.TenantID, "Ferramenta desconhecida.")
		}
		var e struct{ Tipo, Status string }
		if json.Unmarshal(c.Entrada, &e) != nil || !valido(e.Tipo, "administrativo", "judicial") ||
			!valido(e.Status, "aguardando", "pago", "cancelado") {
			return equipe.Recusar(ctx, c.Nome, p.Quem.TenantID, "Filtro inválido: tipo administrativo ou judicial; status aguardando, pago ou cancelado.")
		}
		l, err := financeiro.ListarRecebimentos(ctx, a.pool, p.Quem.TenantID, e.Tipo, e.Status, p.Agora)
		return equipe.DevolverConteudo(ctx, c.Nome, p.Quem.TenantID, "recebimentos do escritório", l, err, "Não consegui ler os recebimentos agora.")
	})
}

func valido(v string, aceitos ...string) bool {
	return v == "" || slices.Contains(aceitos, v)
}

// consumo lê o gasto da IA como o GET /v1/custos/consumo-ia: só admin, mês AAAA-MM ou o corrente em São Paulo.
func (a *Agente) lerConsumo(ctx context.Context, c ia.Chamada, p equipe.Pedido) ia.Resultado {
	t := p.Quem.TenantID
	if !p.Quem.Papel.Alcanca(sessao.Admin) {
		return equipe.Recusar(ctx, c.Nome, t, "Só o admin vê o gasto da IA; sugira pedir a ele.")
	}
	var e struct{ Mes string }
	agora := p.Agora.In(fusoSP)
	mes := time.Date(agora.Year(), agora.Month(), 1, 0, 0, 0, 0, time.UTC)
	if json.Unmarshal(c.Entrada, &e) != nil {
		return equipe.Recusar(ctx, c.Nome, t, "Entrada inválida.")
	}
	if e.Mes != "" {
		m, err := time.Parse("2006-01", e.Mes)
		if err != nil {
			return equipe.Recusar(ctx, c.Nome, t, "Mês inválido: AAAA-MM.")
		}
		mes = m
	}
	v, err := a.consumo(ctx, t, mes)
	return equipe.Devolver(ctx, c.Nome, t, v, err, "Não consegui ler o gasto da IA agora.")
}

// listarNotas lista quem pagou no mês e precisa de nota, como o GET /v1/financeiro/notas-fiscais.
func (a *Agente) listarNotas(ctx context.Context, c ia.Chamada, p equipe.Pedido) ia.Resultado {
	t := p.Quem.TenantID
	var e struct{ Mes string }
	if json.Unmarshal(c.Entrada, &e) != nil {
		return equipe.Recusar(ctx, c.Nome, t, "Entrada inválida.")
	}
	mes := p.Agora.In(fusoSP)
	if e.Mes != "" {
		m, err := time.Parse("2006-01", e.Mes)
		if err != nil {
			return equipe.Recusar(ctx, c.Nome, t, "Mês inválido: AAAA-MM.")
		}
		mes = m
	}
	l, err := financeiro.NotasDoMes(ctx, a.pool, t, mes)
	return equipe.DevolverConteudo(ctx, c.Nome, t, "notas do mês", l, err, "Não consegui ler quem precisa de nota agora.")
}

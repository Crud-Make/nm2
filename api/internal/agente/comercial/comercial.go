// Package comercial é o agente Comercial da equipe (spec 063): lê o funil de vendas com o tenant e o papel de quem
// pergunta e propõe mover lead de etapa; só grava em ExecutarAcao, depois do aceite no cartão.
package comercial

import (
	"context"
	"encoding/json"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/reuniaovenda"
)

const prompt = `Você é o agente Comercial da equipe. Responde sobre o funil de vendas: etapas, quantos leads em cada uma,
os leads de uma etapa, onde um lead está e há quanto tempo. Diga só os números que as ferramentas trouxeram.
Para mover um lead de etapa, chame propor_mover_etapa uma vez com o nome do lead e da etapa como a pessoa disse.
Ao citar um lead, passe o link que a ferramenta trouxe.
Com o id de uma reunião de venda já transcrita, analisar_reuniao_venda grava e devolve resumo, objeções e próximos passos.
` + equipe.Regras

// papelMinimo é o x-papel das rotas do funil que o agente usa (GET /v1/funil e POST /v1/contatos/{id}/etapa-funil).
const papelMinimo = sessao.Atendente

const semPermissao = "Isso não dá para fazer por aqui com o seu acesso; sugira pedir a alguém da equipe que possa."

// Agente lê e move o funil pelo pool e conversa pelo modelo.
type Agente struct {
	pool     *pgxpool.Pool
	reunioes *reuniaovenda.Analisador
	modelo   ia.Modelo
}

// New recebe o pool, o analisador de reunião de venda (o mesmo da rota) e o modelo da plataforma.
func New(pool *pgxpool.Pool, r *reuniaovenda.Analisador, m ia.Modelo) *Agente {
	return &Agente{pool: pool, reunioes: r, modelo: m}
}

// ResponderEquipe responde com o funil do tenant de quem perguntou; mover etapa volta como Acao, sem gravar.
func (a *Agente) ResponderEquipe(ctx context.Context, p equipe.Pedido) (equipe.Resposta, error) {
	v := &vez{a: a, p: p}
	r, err := equipe.Rodar(ctx, a.modelo, equipe.Pedir(prompt, Ferramentas, p), v.chamar)
	r.Acao = v.acao
	return r, err
}

// vez guarda a ação proposta numa resposta: uma só por resposta.
type vez struct {
	a    *Agente
	p    equipe.Pedido
	acao *equipe.Acao
}

func (v *vez) chamar(ctx context.Context, ch ia.Chamada) ia.Resultado {
	t := v.p.Quem.TenantID
	if !v.p.Quem.Papel.Alcanca(papelMinimo) {
		return equipe.Recusar(ctx, ch.Nome, t, semPermissao)
	}
	var e struct{ Etapa, Nome, Lead, ID string }
	if json.Unmarshal(ch.Entrada, &e) != nil {
		return equipe.Recusar(ctx, ch.Nome, t, "Entrada inválida.")
	}
	switch ch.Nome {
	case ListarEtapasFunil.Nome:
		return v.listarEtapas(ctx)
	case ListarLeadsDaEtapa.Nome:
		return v.listarLeads(ctx, e.Etapa)
	case VerLead.Nome:
		return v.verLead(ctx, e.Nome)
	case ProporMoverEtapa.Nome:
		return v.proporMover(ctx, e.Lead, e.Etapa)
	case AnalisarReuniaoVenda.Nome:
		return v.analisarReuniao(ctx, e.ID)
	}
	return equipe.Recusar(ctx, equipe.Desconhecida, t, "Ferramenta desconhecida.")
}

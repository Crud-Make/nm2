package processos

import (
	"context"
	"encoding/json"
	"slices"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

const promptEquipe = `Você é o agente de Processos da equipe. Responde sobre os processos do escritório: achar um processo
pelo número ou pela parte contrária, ver andamentos e prazos de um processo, prazos em aberto e processos parados.
Quando a pessoa pedir para marcar um prazo como cumprido, chame propor_concluir_prazo; se casar mais de um processo
ou prazo, pergunte qual. Ao citar um processo, mande o link dele.
Quando a pessoa pedir para redigir, minutar ou fazer um documento jurídico (petição, contestação, recurso, contrato,
procuração, declaração, ofício, notificação, parecer), chame redigir_documento com a categoria, o tipo, o pedido com os
detalhes dela e o cliente ou o processo quando citados: ele grava só um rascunho na Produção Jurídica, que a pessoa
revisa; você nunca protocola nem envia nada ao cliente.
` + equipe.Regras

// papelDaEscrita é o x-papel de POST /v1/prazos/{id}/cumprir.
const papelDaEscrita = sessao.Atendente

// Equipe é o agente de Processos respondendo à equipe (spec 063, partes B e C), separado do agente dos eventos.
type Equipe struct {
	pool    *pgxpool.Pool
	modelo  ia.Modelo
	redacao *redacao // nil: sem redigir_documento
}

// NovaEquipe recebe o pool e o modelo da plataforma.
func NovaEquipe(pool *pgxpool.Pool, m ia.Modelo) *Equipe { return &Equipe{pool: pool, modelo: m} }

// ResponderEquipe responde com os processos do tenant de quem perguntou; pedido de escrita volta como Acao, sem gravar.
func (e *Equipe) ResponderEquipe(ctx context.Context, p equipe.Pedido) (equipe.Resposta, error) {
	v := &vez{e: e, p: p}
	r, err := equipe.Rodar(ctx, e.modelo, equipe.Pedir(promptEquipe, e.ferramentas(), p), v.chamar)
	r.Acao = v.acao
	return r, err
}

// ferramentas são as do Processos mais redigir_documento quando o Caco da Produção está ligado.
func (e *Equipe) ferramentas() []ia.Ferramenta {
	if e.redacao == nil {
		return FerramentasDaEquipe
	}
	return append(slices.Clone(FerramentasDaEquipe), RedigirDocumento)
}

// vez guarda a ação proposta numa resposta: uma só.
type vez struct {
	e    *Equipe
	p    equipe.Pedido
	acao *equipe.Acao
}

func (v *vez) chamar(ctx context.Context, ch ia.Chamada) ia.Resultado {
	switch ch.Nome {
	case BuscarProcessos.Nome:
		return v.buscar(ctx, ch)
	case VerProcessoDaEquipe.Nome:
		return v.ver(ctx, ch)
	case LerPrazosEmAberto.Nome:
		return v.prazos(ctx)
	case ListarParados.Nome:
		return v.parados(ctx)
	case ProporConcluirPrazo.Nome:
		return v.proporConcluir(ctx, ch)
	case RedigirDocumento.Nome:
		if v.e.redacao != nil {
			return v.redigir(ctx, ch)
		}
	}
	return equipe.Recusar(ctx, equipe.Desconhecida, v.p.Quem.TenantID, "Ferramenta desconhecida.")
}

// ler decodifica a entrada da ferramenta; entrada fora do esquema é recusada.
func ler(entrada json.RawMessage, destino any) bool {
	return json.Unmarshal(entrada, destino) == nil
}

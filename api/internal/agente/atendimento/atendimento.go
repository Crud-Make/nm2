// Package atendimento é o agente de Atendimento da equipe (spec 063, partes B e C): lê conversas, contatos e
// automações com o tenant e o papel de quem pergunta e propõe o que grava; nada grava antes do aceite.
// É da equipe: nenhuma ferramenta daqui está no Turno, o agente que fala com o cliente.
package atendimento

import (
	"context"
	"encoding/json"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/automacao"
	"github.com/Crud-Make/nm2/api/internal/conversa"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

const prompt = `Você é o agente de Atendimento da equipe. Responde sobre as conversas com clientes, os contatos e as
automações do escritório, e propõe etiqueta, nota interna, mensagem ao cliente ou ligar e pausar automação.
Para achar uma conversa, use listar_conversas; para propor, passe o conversaId que ela trouxe ou o nome do contato.
Mensagem ao cliente: proponha o texto exato que a pessoa pediu, sem acrescentar nada. Ao citar um item, dê o link.
` + equipe.Regras

// Envio é o envio de mensagem de quem assumiu a conversa (conversa.Modulo.Enviar).
type Envio interface {
	Enviar(ctx context.Context, p conversa.Pedido) (conversa.Item, error)
}

// Automacoes são as regras de automação do escritório (automacao.Modulo).
type Automacoes interface {
	Listar(ctx context.Context, tenantID pgtype.UUID) ([]automacao.Regra, error)
	Ligar(ctx context.Context, tenantID, usuarioID, id pgtype.UUID) (automacao.Regra, error)
	Pausar(ctx context.Context, tenantID, usuarioID, id pgtype.UUID) (automacao.Regra, error)
}

// Agente lê e grava pelo pool e pelos módulos donos e conversa pelo modelo.
type Agente struct {
	pool       *pgxpool.Pool
	envio      Envio
	automacoes Automacoes
	modelo     ia.Modelo
}

// New recebe o pool, o envio (o conversa.Modulo com os enviadores), as automações (o automacao.Modulo) e o modelo.
func New(pool *pgxpool.Pool, envio Envio, automacoes Automacoes, m ia.Modelo) *Agente {
	return &Agente{pool: pool, envio: envio, automacoes: automacoes, modelo: m}
}

// ResponderEquipe responde com o que quem perguntou pode ver; a ação proposta volta em Acao, nada gravado.
func (a *Agente) ResponderEquipe(ctx context.Context, p equipe.Pedido) (equipe.Resposta, error) {
	v := &vez{a: a, p: p}
	ped, chamar := p.ComLeituras(equipe.Pedir(prompt, Ferramentas, p), v.chamar)
	r, err := equipe.Rodar(ctx, a.modelo, ped, chamar)
	r.Acao = v.acao
	return r, err
}

// vez guarda a ação proposta numa resposta: uma só.
type vez struct {
	a    *Agente
	p    equipe.Pedido
	acao *equipe.Acao
}

func (v *vez) chamar(ctx context.Context, ch ia.Chamada) ia.Resultado {
	switch ch.Nome {
	case BuscarContato.Nome:
		return v.buscarContato(ctx, ch)
	case ListarConversas.Nome:
		return v.listarConversas(ctx, ch)
	case VerConversa.Nome:
		return v.verConversa(ctx, ch)
	case ListarAutomacoes.Nome:
		return v.listarAutomacoes(ctx)
	case ProporEtiqueta.Nome, ProporNota.Nome, ProporMensagem.Nome, ProporAutomacao.Nome:
		return v.propor(ctx, ch)
	}
	return equipe.Recusar(ctx, equipe.Desconhecida, v.p.Quem.TenantID, "Ferramenta desconhecida.")
}

// ler decodifica a entrada da ferramenta; entrada fora do esquema é recusada.
func ler(entrada json.RawMessage, destino any) bool {
	return json.Unmarshal(entrada, destino) == nil
}

// linkConversa é a tela da conversa na caixa (web/src/app/router.tsx, rota /caixa com ?conversa=).
func linkConversa(id pgtype.UUID) string { return "/caixa?aba=todas&conversa=" + id.String() }

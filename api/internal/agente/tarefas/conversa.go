package tarefas

import (
	"context"
	"encoding/json"
	"slices"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/agente/ensino"
	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/ligacao"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
	"github.com/Crud-Make/nm2/api/internal/usuario"
)

const promptConversa = `Você é o agente de Tarefas da equipe. Responde sobre o ClickNM (espaços, pastas, listas, tarefas e
status) que a pessoa vê, lê o parecer de uma ligação e cria tarefa quando ela pede.
Para criar, chame criar_tarefa_pela_conversa uma vez, com o que ela disse: descrição, responsável pelo nome, prazo e,
se ela citar, prioridade e lista. Para trocar o responsável de uma tarefa use atribuir_responsavel; para lançar
prazo processual (data limite de um processo pelo CNJ) use criar_prazo. Para ligar uma tarefa à pasta de um cliente use
vincular_tarefa_a_pasta com o nome, CPF ou CNPJ do cliente que a pessoa disse; nunca escolha o cliente sozinho.
O resultado diz se a ação foi feita ou se virou cartão: no cartão nada mudou ainda, só muda quando a pessoa confirmar.
Depois de feitos, a troca de responsável, o prazo e a ligação com a pasta aparecem em Ações do Caco com Desfazer.
Não invente o que ela não disse; o que faltar ela completa no cartão.
De uma ligação, cite só o que foi prometido e, se couber, sugira a tarefa: nunca crie a partir da ligação sem ela pedir.
`

// Equipe devolve as pessoas ativas do tenant (usuario.Modulo.Equipe): o responsável dito por nome só sai dali.
type Equipe func(ctx context.Context, tenant pgtype.UUID) ([]usuario.Pessoa, error)

// Conversa é o agente de Tarefas respondendo à equipe (spec 057), separado do agente por regra deste pacote.
type Conversa struct {
	pool     *pgxpool.Pool
	donos    tarefa.Donos
	equipe   Equipe
	ligacoes *ligacao.Servico
	modelo   ia.Modelo
	pasta    tarefa.PastaDoCliente
}

// NovaConversa recebe o pool, os donos da tarefa ({Nomes: usuarios.Nomes}), a equipe (usuarios.Equipe), as ligações e
// o modelo da plataforma.
func NovaConversa(pool *pgxpool.Pool, d tarefa.Donos, e Equipe, lig *ligacao.Servico, m ia.Modelo) *Conversa {
	return &Conversa{pool: pool, donos: d, equipe: e, ligacoes: lig, modelo: m}
}

// ComPasta liga a porta da pasta do cliente (spec 100) para vincular_tarefa_a_pasta; sem ela, a ferramenta recusa.
func (c *Conversa) ComPasta(p tarefa.PastaDoCliente) *Conversa {
	c.pasta = p
	return c
}

// ResponderEquipe responde com o que quem perguntou vê; criar tarefa devolve a proposta ou a tarefa criada, também
// junto do erro quando o modelo falha depois de a tarefa já estar gravada.
func (c *Conversa) ResponderEquipe(ctx context.Context, p equipe.Pedido) (equipe.Resposta, error) {
	v := &vez{c: c, p: p}
	if pt := equipe.DoPortao(ctx); pt != nil {
		pt.Conferir = v.conferirAlvo
	}
	ped, chamar := p.ComLeituras(pedir(p), v.chamar)
	r, err := equipe.Rodar(ctx, c.modelo, ped, chamar)
	r.Proposta, r.TarefaCriada, r.Acao = v.proposta, v.criada, v.acao
	return r, err
}

// maxTokensDaConversa deixa caber a chamada com 20 ids de tarefa.
const maxTokensDaConversa = 3000

// pedir oferece também a memória quando o pedido a traz, como no ensino: o que ela pediu para lembrar e chegou aqui por engano
// não vira tarefa (spec 117, item 2).
func pedir(p equipe.Pedido) ia.Pedido {
	instrucoes, ferramentas := promptConversa+promptPropostas+equipe.Regras, slices.Concat(FerramentasDaConversa, FerramentasDeProposta)
	if p.Lembrar != nil {
		instrucoes, ferramentas = instrucoes+ensino.InstrucoesDeLembrar, append(ferramentas, ensino.Lembrar)
	}
	ped := equipe.Pedir(instrucoes, ferramentas, p)
	ped.MaxTokens = maxTokensDaConversa
	return ped
}

// vez guarda, numa resposta, a proposta, a ação ou a tarefa criada: uma só por resposta.
type vez struct {
	c        *Conversa
	p        equipe.Pedido
	proposta *equipe.PropostaNova
	criada   pgtype.UUID
	acao     *equipe.Acao
}

func (v *vez) chamar(ctx context.Context, ch ia.Chamada) ia.Resultado {
	switch ch.Nome {
	case ListarListas.Nome:
		return v.listarListas(ctx)
	case ListarTarefasDaLista.Nome:
		return v.listarTarefas(ctx, ch)
	case VerStatusDaLista.Nome:
		return v.verStatus(ctx, ch)
	case VerLigacao.Nome:
		return v.verLigacao(ctx, ch)
	case CriarTarefaPelaConversa.Nome:
		return v.criarTarefa(ctx, ch)
	case AtribuirResponsavel.Nome:
		return v.atribuirResponsavel(ctx, ch)
	case CriarPrazo.Nome:
		return v.criarPrazo(ctx, ch)
	case VincularTarefaAPasta.Nome:
		return v.vincularAPasta(ctx, ch)
	case VerTarefasADistribuir.Nome:
		return v.verADistribuir(ctx, ch)
	case ProporDistribuicao.Nome:
		return v.proporDistribuicao(ctx, ch)
	case ProporAcompanhamento.Nome:
		return v.proporAcompanhamento(ctx, ch)
	case ensino.Lembrar.Nome:
		return v.lembrar(ctx, ch)
	}
	return equipe.Recusar(ctx, equipe.Desconhecida, v.p.Quem.TenantID, "Ferramenta desconhecida.")
}

// lembrar grava a memória; gravada, ela é a ação da resposta e o cartão já montado sai.
func (v *vez) lembrar(ctx context.Context, ch ia.Chamada) ia.Resultado {
	if v.p.Lembrar == nil {
		return equipe.Recusar(ctx, equipe.Desconhecida, v.p.Quem.TenantID, "Ferramenta desconhecida.")
	}
	r := v.p.Lembrar(ctx, ch)
	if pt := equipe.DoPortao(ctx); pt != nil && pt.Lembrou {
		v.proposta, v.acao = nil, nil
	}
	return r
}

// ler decodifica a entrada da ferramenta; entrada fora do esquema é recusada.
func ler(entrada json.RawMessage, destino any) bool {
	return json.Unmarshal(entrada, destino) == nil
}

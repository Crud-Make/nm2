package processos

import (
	"context"
	"encoding/json"
	"slices"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/producao"
	"github.com/Crud-Make/nm2/api/internal/usuario"
)

const promptEquipe = `Você é o agente de Processos da equipe. Responde sobre os processos do escritório: achar um processo
pelo número, pelo nome do cliente ou pela parte contrária, ver andamentos, prazos e quem responde por um processo,
prazos em aberto e processos parados. Não achar na busca não prova que o processo não existe: diga que não achou e peça
o número ou outro nome.
Quando a pessoa pedir para marcar um prazo como cumprido, chame propor_concluir_prazo; se casar mais de um processo
ou prazo, pergunte qual. Prazo já registrado no sistema é dito com a data que veio, sem refazer a conta nem pôr a data em
dúvida. Data final de prazo novo sai só de calcular_prazo, nunca de conta sua: os dias, a data e a forma da
comunicação vêm da pessoa ou do que foi lido; faltando um deles, diga qual falta e dê a regra sem a data. Repasse os
avisos do cálculo (feriado local e suspensão do tribunal não entram sozinhos). Ao citar um processo, mande o link dele.
Quando a pessoa pedir para redigir, minutar ou fazer um documento jurídico (petição, contestação, recurso, contrato,
procuração, declaração, ofício, notificação, parecer), chame redigir_documento com a categoria, o tipo, o pedido com os
detalhes dela e o cliente ou o processo quando citados: ele grava só um rascunho na Produção Jurídica, que a pessoa
revisa; você nunca protocola nem envia nada ao cliente.
` + equipe.Regras

// papelDaEscrita é o x-papel de POST /v1/prazos/{id}/cumprir.
const papelDaEscrita = sessao.Atendente

// Equipe é o agente de Processos respondendo à equipe (spec 063, partes B e C), separado do agente dos eventos.
type Equipe struct {
	pool     *pgxpool.Pool
	modelo   ia.Modelo
	redige   bool           // false: sem redigir_documento
	calculos *calculos      // nil: sem as ferramentas de cálculo (spec 094)
	nomes    producao.Nomes // nil: sem o relatório (spec 111)
	pessoas  Pessoas        // nil: sem o responsavel de ler_prazos_em_aberto (spec 116)
}

// Pessoas devolve as pessoas ativas do tenant (módulo usuario).
type Pessoas func(ctx context.Context, tenant pgtype.UUID) ([]usuario.Pessoa, error)

// NovaEquipe recebe o pool e o modelo da plataforma.
func NovaEquipe(pool *pgxpool.Pool, m ia.Modelo) *Equipe { return &Equipe{pool: pool, modelo: m} }

// ComPessoas liga o filtro por responsável de ler_prazos_em_aberto.
func (e *Equipe) ComPessoas(p Pessoas) *Equipe { e.pessoas = p; return e }

// ResponderEquipe responde com os processos do tenant de quem perguntou; pedido de escrita volta como Acao, sem gravar.
func (e *Equipe) ResponderEquipe(ctx context.Context, p equipe.Pedido) (equipe.Resposta, error) {
	v := &vez{e: e, p: p}
	ped, chamar := p.ComLeituras(equipe.Pedir(e.prompt(), e.ferramentas(), p), v.chamar)
	r, err := equipe.Rodar(ctx, e.modelo, ped, chamar)
	r.Acao = v.acao
	if err == nil {
		r.Texto = v.conferido.guardar(ctx, v.p.Quem.TenantID, r.Texto)
	}
	return r, err
}

// prompt é o do Processos mais as regras do relatório e dos cálculos quando cada um está ligado.
func (e *Equipe) prompt() string {
	p := promptEquipe
	if e.nomes != nil {
		p += promptRelatorio
	}
	if e.calculos != nil {
		p += promptCalculos
	}
	return p
}

// ferramentas são as do Processos mais redigir_documento, o relatório e os cálculos quando cada um está ligado.
func (e *Equipe) ferramentas() []ia.Ferramenta {
	fs := slices.Clone(FerramentasDaEquipe)
	if e.redige {
		fs = append(fs, RedigirDocumento)
	}
	if e.nomes != nil {
		fs = append(fs, VerDadosDoRelatorio, ProporRelatorio)
	}
	if e.calculos != nil {
		fs = append(fs, FerramentasDeCalculo...)
	}
	return fs
}

// vez guarda a ação proposta numa resposta: uma só.
type vez struct {
	e         *Equipe
	p         equipe.Pedido
	naVoz     bool // a resposta é falada: a página tem que caber em runasNaVoz
	acao      *equipe.Acao
	conferido conferencia // os números que as ferramentas de cálculo devolveram nesta resposta
}

func (v *vez) chamar(ctx context.Context, ch ia.Chamada) ia.Resultado {
	if r, tratada := v.chamarCalculo(ctx, ch); tratada {
		return r
	}
	switch ch.Nome {
	case BuscarProcessos.Nome:
		return v.buscar(ctx, ch)
	case VerProcessoDaEquipe.Nome:
		return v.ver(ctx, ch)
	case LerPrazosEmAberto.Nome:
		return v.prazos(ctx, ch)
	case ListarParados.Nome:
		return v.parados(ctx)
	case CalcularPrazo.Nome:
		return v.calcularPrazo(ctx, ch)
	case ProporConcluirPrazo.Nome:
		return v.proporConcluir(ctx, ch)
	case RedigirDocumento.Nome:
		if v.e.redige {
			return v.redigir(ctx, ch)
		}
	case VerDadosDoRelatorio.Nome, ProporRelatorio.Nome:
		if v.e.nomes != nil {
			return v.chamarRelatorio(ctx, ch)
		}
	}
	return equipe.Recusar(ctx, equipe.Desconhecida, v.p.Quem.TenantID, "Ferramenta desconhecida.")
}

// ler decodifica a entrada da ferramenta; entrada fora do esquema é recusada.
func ler(entrada json.RawMessage, destino any) bool {
	return json.Unmarshal(entrada, destino) == nil
}

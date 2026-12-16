package main

import (
	"context"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/agente"
	"github.com/Crud-Make/nm2/api/internal/agente/acervo"
	"github.com/Crud-Make/nm2/api/internal/agente/analise"
	"github.com/Crud-Make/nm2/api/internal/agente/atendimento"
	"github.com/Crud-Make/nm2/api/internal/agente/comercial"
	"github.com/Crud-Make/nm2/api/internal/agente/ensino"
	"github.com/Crud-Make/nm2/api/internal/agente/financas"
	"github.com/Crud-Make/nm2/api/internal/agente/processos"
	"github.com/Crud-Make/nm2/api/internal/agente/reunioes"
	"github.com/Crud-Make/nm2/api/internal/agente/tarefas"
	"github.com/Crud-Make/nm2/api/internal/orquestrador"
	"github.com/Crud-Make/nm2/api/internal/plataforma/chaves"
	"github.com/Crud-Make/nm2/api/internal/plataforma/config"
	"github.com/Crud-Make/nm2/api/internal/plataforma/transcricao"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
	"github.com/Crud-Make/nm2/api/internal/usuario"
)

// montarInterno liga o agente da equipe (spec 057): os agentes de domínio (três da 057 e quatro da 063) com o modelo da plataforma (025) e o
// teto do mês (023).
func montarInterno(cfg config.Config, pool *pgxpool.Pool, m modulos) *orquestrador.Interno {
	usuarios := usuario.New(pool)
	donos := tarefa.Donos{Nomes: usuarios.Nomes}
	agentes := orquestrador.Agentes{
		Financeiro: financas.New(pool, func(ctx context.Context, t pgtype.UUID, mes time.Time) (any, error) {
			return agente.LerConsumoDaIA(ctx, pool, t, mes)
		}, m.modelo),
		Analise:     analise.New(pool, usuarios.Nomes, novoResumidor(cfg, pool, m, usuarios.Nomes), m.modelo),
		Tarefas:     tarefas.NovaConversa(pool, donos, usuarios.Equipe, m.ligacoes, m.modelo),
		Agenda:      reunioes.New(m.agenda, m.modelo),
		Processos:   processos.NovaEquipe(pool, m.modelo),
		Comercial:   comercial.New(pool, novoAnalisadorVenda(cfg, pool, m), m.modelo),
		Atendimento: atendimento.New(pool, m.conversas, m.automacao, m.modelo),
		Ensino:      ensino.New(m.agentes, m.modelo),
		Acervo: acervo.New(func(ctx context.Context, t pgtype.UUID, pergunta string) ([]acervo.Trecho, error) {
			r, err := m.base.Buscar(ctx, t, "", pergunta, 8, false)
			ts := make([]acervo.Trecho, 0, len(r.Itens))
			for _, i := range r.Itens {
				ts = append(ts, acervo.Trecho{Conteudo: i.Conteudo, Nota: i.Nota, Fonte: i.Fonte})
			}
			return ts, err
		}, m.modelo),
	}
	return orquestrador.NovoInterno(pool, m.modelo, tetoInterno(cfg, pool), agentes,
		orquestrador.Pessoas{Identidade: usuarios.Identidade, Donos: donos})
}

// montarOuvido liga a transcrição do áudio da conversa com o agente (spec 063) à chave da OpenAI da Central (decisão
// 018) e ao teto do mês. Sem Client.Timeout: o prazo é por chamada, pelo contexto.
func montarOuvido(cfg config.Config, pool *pgxpool.Pool, m modulos) *orquestrador.Ouvido {
	return orquestrador.NovoOuvido(tetoInterno(cfg, pool), transcricao.NovoOpenAI(m.chaves.Fonte().De(chaves.OpenAI), &http.Client{}))
}

// tetoInterno é o gasto de IA do mês (spec 023) visto pelo agente da equipe.
func tetoInterno(cfg config.Config, pool *pgxpool.Pool) orquestrador.Teto {
	return orquestrador.Teto{
		Estourado: func(ctx context.Context, tenant pgtype.UUID) bool {
			return agente.TetoEstourado(ctx, pool, tenant, cfg.IATetoMensalDolares)
		},
		Somar: func(ctx context.Context, tenant pgtype.UUID, centavos float64) {
			agente.SomarGastoIA(ctx, pool, tenant, cfg.IATetoMensalDolares, "agente_interno", centavos)
		},
	}
}

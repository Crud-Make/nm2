package main

import (
	"context"
	"net/http"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"

	"github.com/Crud-Make/nm2/api/internal/agente"
	"github.com/Crud-Make/nm2/api/internal/plataforma/chaves"
	"github.com/Crud-Make/nm2/api/internal/plataforma/config"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/meta"
	"github.com/Crud-Make/nm2/api/internal/usuario"
	"github.com/Crud-Make/nm2/api/nicho/advocacia"
)

// nichoAdvocacia são as instruções prontas que todo escritório recebe hoje (spec 018, cenário 26).
func nichoAdvocacia() agente.Nicho {
	return agente.Nicho{Atendimento: advocacia.Atendimento, Operador: advocacia.Operador, Palavras: advocacia.Palavras()}
}

// montarModelo liga o provedor de IA (decisão 010) com a chave da Central (spec 025). Sem chave o servidor sobe e cada
// turno cai em "A chave da IA foi recusada": aviso na Central e a conversa passa à equipe (spec 018, cenário 12).
func montarModelo(f *chaves.Fonte) ia.Modelo {
	// Sem Client.Timeout: o prazo de 120 s é por chamada, pelo contexto (ia.PrazoChamada).
	return ia.NovoAnthropic(f.De(chaves.Anthropic), &http.Client{})
}

// chaveFixa é a chave do MinutoNM, só do .env (spec 019, item 19); fora da Central de chaves (spec 025).
type chaveFixa string

func (c chaveFixa) Chave(context.Context) string { return string(c) }

func (chaveFixa) Resultado(int) {}

// montarAgentes monta o turno e a tela Agente com a mesma instância do turno: o teste da tela roda o motor real.
func montarAgentes(cfg config.Config, pool *pgxpool.Pool, e envio, m modulos) (*agente.Turno, *agente.Modulo) {
	turno := agente.NewTurno(agente.Dependencias{
		Pool: pool, Modelo: m.modelo, Conversas: m.conversas, Agenda: m.agenda, Nicho: nichoAdvocacia(),
		TetoPadraoDolares: cfg.IATetoMensalDolares,
		Conhecimento:      baseDoAgente{m.base},
	})
	return turno, agente.New(agente.Montagem{
		Pool: pool, Nicho: nichoAdvocacia(), TemChaveIA: m.chaves.Fonte().De(chaves.Anthropic).Tem, Turno: turno,
		CanalConectado: canalConectado(e.wa.Situacao, e.ig.Situacao), Nomes: usuario.New(pool).Nomes,
		TetoPadraoDolares: cfg.IATetoMensalDolares,
	})
}

// canalConectado é o "nenhum canal conectado" do publicar (spec 018, cenário 29): WhatsApp ou Instagram com token e
// sem queda, como o cartão "conectado" de Conexões (spec 007).
func canalConectado(situacoes ...func(context.Context, pgtype.UUID) (meta.Situacao, error)) agente.CanalConectado {
	return func(ctx context.Context, tenant pgtype.UUID) (bool, error) {
		for _, situacao := range situacoes {
			s, err := situacao(ctx, tenant)
			if err != nil {
				return false, err
			}
			if s.Existe && s.TemToken && s.CaiuEm.IsZero() {
				return true, nil
			}
		}
		return false, nil
	}
}

// ligarAgentes registra o turno do Atendimento e o fechamento do Operador (spec 018).
func ligarAgentes(cfg config.Config, workers *river.Workers, pool *pgxpool.Pool, m modulos) {
	river.AddWorker(workers, m.turno)
	river.AddWorker(workers, agente.NewFechador(pool, m.modelo, cfg.IATetoMensalDolares))
}

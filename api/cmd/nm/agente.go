package main

import (
	"context"
	"net/http"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"

	"github.com/Crud-Make/nm2/api/internal/agente"
	"github.com/Crud-Make/nm2/api/internal/conhecimento"
	"github.com/Crud-Make/nm2/api/internal/conversa"
	"github.com/Crud-Make/nm2/api/internal/minutas"
	"github.com/Crud-Make/nm2/api/internal/orquestrador/pesquisas"
	"github.com/Crud-Make/nm2/api/internal/plataforma/chaves"
	"github.com/Crud-Make/nm2/api/internal/plataforma/config"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/meta"
	"github.com/Crud-Make/nm2/api/internal/producao"
	"github.com/Crud-Make/nm2/api/internal/usuario"
	"github.com/Crud-Make/nm2/api/internal/whatsapp"
	"github.com/Crud-Make/nm2/api/nicho/advocacia"
)

// nichoAdvocacia são as instruções prontas que todo escritório recebe hoje (spec 018, cenário 26).
func nichoAdvocacia() agente.Nicho {
	return agente.Nicho{
		Atendimento: advocacia.Atendimento, Operador: advocacia.Operador, Leitor: advocacia.Leitor,
		AvisoCliente: advocacia.AvisoCliente, Criado: advocacia.AgenteCriado, Palavras: advocacia.Palavras(),
	}
}

// montarModelo liga o provedor de IA (decisão 010) com a chave da Central (spec 025). Sem chave o servidor sobe e cada
// turno cai em "A chave da IA foi recusada": aviso na Central e a conversa passa à equipe (spec 018, cenário 12).
// É o único lugar que cria o provedor: assim toda pesquisa na internet passa pelo registro da direção (spec 115, item 12b).
func montarModelo(pool *pgxpool.Pool, chave ia.Chaveiro) ia.Modelo {
	// Sem Client.Timeout: o prazo de 120 s é por chamada, pelo contexto (ia.PrazoChamada).
	return pesquisas.Registrar(ia.NovoOpenAI(chave, &http.Client{}), pool, minutas.NomesComPalavra(nomesDoEscritorio(pool)))
}

// montarAgentes monta o turno e a tela Agente com a mesma instância do turno: o teste da tela roda o motor real.
func montarAgentes(cfg config.Config, pool *pgxpool.Pool, e envio, m modulos) (*agente.Turno, *agente.Modulo) {
	turno := agente.NewTurno(agente.Dependencias{
		Pool: pool, Modelo: m.modelo, Conversas: m.conversas, Agenda: m.agenda, Nicho: nichoAdvocacia(),
		TetoPadraoDolares: cfg.IATetoMensalDolares,
		Conhecimento:      baseDoAgente{m.base},
		Legislacao:        leiDoAgente{producao.NovoAcervo(pool, embedderDaPlataforma(m.chaves.Fonte()))},
		Recrutamento:      m.recrutamento,
		ChaveCPF:          m.chaveCPF,
	})
	return turno, agente.New(agente.Montagem{
		Pool: pool, Nicho: nichoAdvocacia(), TemChaveIA: m.chaves.Fonte().De(chaves.OpenAI).Tem, Turno: turno,
		CanalConectado: canalConectado(e.wa.Situacao, e.ig.Situacao), Nomes: usuario.New(pool).Nomes,
		TetoPadraoDolares: cfg.IATetoMensalDolares, CopiarMaterial: conhecimento.CopiarFontesDoAgente,
		AcertoDoMaterial: conhecimento.AcertoDasConsultas(pool),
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

// ligarAgentes registra o turno do Atendimento, o fechamento do Operador (spec 018) e o Leitor e o Aviso ao cliente
// (spec 026). Sempre registrados, mesmo com o papel desligado: o River recusa enfileirar kind sem worker.
func ligarAgentes(cfg config.Config, workers *river.Workers, pool *pgxpool.Pool, e envio, m modulos) {
	river.AddWorker(workers, m.turno)
	river.AddWorker(workers, agente.NewFechador(pool, m.modelo, cfg.IATetoMensalDolares))
	river.AddWorker(workers, agente.NewLeitor(pool, m.modelo, cfg.IATetoMensalDolares, m.chaveCPF))
	river.AddWorker(workers, agente.NewAvisoCliente(m.turno.Dependencias, templateDoNome(e.templates, templateMovimentacao)))
	river.AddWorker(workers, agente.NewRetornador(m.turno, templateDoNome(e.templates, templateRetorno)))
	river.AddWorker(workers, agente.NewRespondedor(m.turno))
	river.AddWorker(workers, agente.NewCobrador(pool))
	river.AddWorker(workers, agente.NewAvisadorDeRascunhos(pool))
}

// templateMovimentacao é o nome do template de movimentação na Meta (spec 026, cenário 33): corpo com duas variáveis,
// o número final e o resumo ao cliente, nessa ordem. Criar na Meta só com o ok do Thiago.
const templateMovimentacao = "novidade_processo"

// templateRetorno é o template do retorno combinado fora da janela (spec 028, cenário 7), sem variáveis. Criar na Meta só com o ok do Thiago.
const templateRetorno = "retorno"

// templateDoNome acha o template aprovado com esse nome no espelho dos templates do escritório (spec 009).
func templateDoNome(t *whatsapp.Templates, nome string) agente.TemplateDoAviso {
	return func(ctx context.Context, tenant pgtype.UUID) (conversa.Modelo, bool, error) {
		ts, err := t.Listar(ctx, tenant)
		if err != nil {
			return conversa.Modelo{}, false, err
		}
		for _, tpl := range ts {
			var id pgtype.UUID
			if tpl.Nome != nome || tpl.Situacao != "aprovado" || id.Scan(tpl.ID) != nil {
				continue
			}
			m, err := t.Modelo(ctx, tenant, id)
			return m, err == nil, err
		}
		return conversa.Modelo{}, false, nil
	}
}

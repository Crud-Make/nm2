package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/agente"
	"github.com/Crud-Make/nm2/api/internal/agente/acervo"
	"github.com/Crud-Make/nm2/api/internal/agente/analise"
	"github.com/Crud-Make/nm2/api/internal/agente/atendimento"
	"github.com/Crud-Make/nm2/api/internal/agente/comercial"
	agctl "github.com/Crud-Make/nm2/api/internal/agente/controladoria"
	"github.com/Crud-Make/nm2/api/internal/agente/email"
	"github.com/Crud-Make/nm2/api/internal/agente/ensino"
	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/agente/financas"
	"github.com/Crud-Make/nm2/api/internal/agente/jurisprudencia"
	"github.com/Crud-Make/nm2/api/internal/agente/leis"
	"github.com/Crud-Make/nm2/api/internal/agente/processos"
	"github.com/Crud-Make/nm2/api/internal/agente/registros"
	"github.com/Crud-Make/nm2/api/internal/agente/reunioes"
	"github.com/Crud-Make/nm2/api/internal/agente/tarefas"
	"github.com/Crud-Make/nm2/api/internal/chat"
	"github.com/Crud-Make/nm2/api/internal/conhecimento"
	"github.com/Crud-Make/nm2/api/internal/controladoria"
	"github.com/Crud-Make/nm2/api/internal/midia"
	"github.com/Crud-Make/nm2/api/internal/orquestrador"
	"github.com/Crud-Make/nm2/api/internal/plataforma/chaves"
	"github.com/Crud-Make/nm2/api/internal/plataforma/cifra"
	"github.com/Crud-Make/nm2/api/internal/plataforma/config"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	mcpleis "github.com/Crud-Make/nm2/api/internal/plataforma/leis"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/plataforma/transcricao"
	"github.com/Crud-Make/nm2/api/internal/processo"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
	"github.com/Crud-Make/nm2/api/internal/usuario"
)

// montarInterno liga o agente da equipe (spec 057): os agentes de domínio (três da 057 e quatro da 063) com o modelo da plataforma (025) e o
// teto do mês (023).
func montarInterno(cfg config.Config, pool *pgxpool.Pool, m modulos) *orquestrador.Interno {
	chave := agente.NovaConsultaEstruturada(pool, nil)
	return orquestrador.NovoInterno(pool, m.modelo, tetoInterno(cfg, pool), agentesDoCaco(cfg, pool, m), pessoasDoCaco(pool)).
		ComTempoReal(m.hub.Publicar).ComEnsino(m.base).ComConsultaEstruturada(chave.Ligada).ComBase(baseInstitucional(pool, m.base)).
		ComInternet(nomesDoEscritorio(pool)).ComCoordenador()
}

func pessoasDoCaco(pool *pgxpool.Pool) orquestrador.Pessoas {
	usuarios := usuario.New(pool)
	return orquestrador.Pessoas{Identidade: usuarios.Identidade, Donos: tarefa.Donos{Nomes: usuarios.Nomes}, Equipe: nomesDaEquipe}
}

// nomesDaEquipe é o módulo usuario dizendo quem é da equipe, para o nome dela não passar por cliente (spec 116, item 6).
func nomesDaEquipe(ctx context.Context, b controladoria.Banco, tenant pgtype.UUID, palavras []string) ([]string, error) {
	return usuario.NomesDeUsuariosComPalavra(ctx, b, tenant, palavras)
}

// agentesDoCaco monta os agentes de cada área; os de leis e de jurisprudência só entram com o servidor deles ligado.
func agentesDoCaco(cfg config.Config, pool *pgxpool.Pool, m modulos) orquestrador.Agentes {
	usuarios := usuario.New(pool)
	donos := tarefa.Donos{Nomes: usuarios.Nomes}
	leisMCP := mcpleis.Novo(cfg.LeisMCPURL, nil)
	jurisMCP := mcpleis.Novo(cfg.MCPBrasilURL, nil)
	operador := novoOperador(pool, usuarios, m.agenda)
	agentes := orquestrador.Agentes{
		Leituras: leiturasComuns(pool, operador),
		Financeiro: financas.New(pool, func(ctx context.Context, t pgtype.UUID, mes time.Time) (any, error) {
			return agente.LerConsumoDaIA(ctx, pool, t, mes)
		}, m.modelo),
		Analise:       analise.New(pool, usuarios.Nomes, novoResumidor(cfg, pool, m, usuarios.Nomes), novoBomDia(cfg, pool, m, usuarios.Nomes), m.modelo).ComOperacao(operador),
		Tarefas:       tarefas.NovaConversa(pool, donos, usuarios.Equipe, m.ligacoes, m.modelo).ComPasta(pastaDoCliente{pool: pool, base: m.base}),
		Agenda:        reunioes.New(m.agenda, m.modelo),
		Processos:     processosComRedigir(cfg, pool, m),
		Comercial:     comercial.New(pool, novoAnalisadorVenda(cfg, pool, m), m.modelo),
		Atendimento:   atendimento.New(pool, m.conversas, m.automacao, m.modelo),
		Ensino:        ensino.New(m.agentes, m.modelo).ComBase(m.base),
		Acervo:        acervoDeQuem{acervoComDrive(cfg, pool, m, acervo.New(buscaHibrida(pool, m, leisMCP, jurisMCP, semCorrecaoPrivada(pool, m.base.BuscarComDocumentos)), m.modelo).ComAuditoria(auditarAcervo(pool, m.base)).ComValidacao(validarFragmentos(pool, m.base)).ComTarefaPorID(verTarefaClickUp(pool)).ComHistoricoDoCliente(historicoDoCliente(pool)))},
		Email:         email.New(abrirGmail(cfg, pool), m.modelo),
		Controladoria: agctl.New(portaControladoria{pool, midiasDoCaco(cfg, pool), m.base}, m.modelo).ComDatajud(novoDatajud(cfg)),
	}
	if a := leis.New(leisMCP, m.modelo); a != nil {
		agentes.Leis = a.ComTarja(semDadoNoRegistro(pool))
	}
	if a := jurisprudencia.New(jurisprudencia.NovaConsulta(jurisMCP, nomesDoEscritorio(pool).TemaOuRecusa), m.modelo); a != nil {
		agentes.Jurisprudencia = a
	}
	if h, err := moduloHistorico(cfg, pool, m.base); err == nil { // spec 094: só responde com a chave ligada
		agentes.Registros = registros.New(h, m.modelo)
	}
	return agentes
}

// montarOuvido liga a transcrição do áudio da conversa com o agente (spec 063) à chave da OpenAI da Central (decisão
// 018) e ao teto do mês. Sem Client.Timeout: o prazo é por chamada, pelo contexto.
func montarOuvido(cfg config.Config, pool *pgxpool.Pool, m modulos, arq controladoria.Arquivos) ouvidoComMemoria {
	teto := tetoInterno(cfg, pool)
	porta := portaControladoria{pool, arq, m.base}
	return ouvidoComMemoria{orquestrador.NovoOuvido(teto, transcricao.NovoOpenAI(m.chaves.Fonte().De(chaves.OpenAI), &http.Client{})), m.base, m.modelo, teto,
		agctl.New(porta, m.modelo).ComDatajud(novoDatajud(cfg)), porta, &sync.Map{}}
}

// ouvidoComMemoria junta o ouvido do áudio com a memória: documento anexado na conversa com o agente vira material
// da base de conhecimento (chat.Memoria) e o acervo passa a responder por ele.
type ouvidoComMemoria struct {
	*orquestrador.Ouvido
	base   *conhecimento.Servico
	modelo ia.Modelo
	teto   orquestrador.Teto
	pasta  *agctl.Agente
	porta  portaControladoria
	// shortcut: última pasta por pessoa só em memória (perde no restart), trocar por consulta ao histórico se precisar
	ultimas *sync.Map
}

// Guardar envia o arquivo à base com o nome dele (até 120 caracteres) e devolve o que o agente diz na conversa.
func (o ouvidoComMemoria) Guardar(ctx context.Context, quem sessao.Identidade, pasta pgtype.UUID, nome string, arquivo *midia.Parcial) (string, chat.Cartao) {
	titulo := nome
	if r := []rune(titulo); len(r) > 120 {
		titulo = string(r[:120])
	}
	fonte, err := o.base.EnviarConteudo(ctx, quem, titulo, nome, arquivo.Conteudo())
	if motivo, recusado := conhecimento.MotivoDaRecusa(err); recusado {
		return fmt.Sprintf("Não guardei %q: %s", nome, motivo), nil
	}
	if err != nil {
		slog.WarnContext(ctx, "agente_interno.guardar_documento", "tenant_id", quem.TenantID.String(), "erro", err)
		return "Não consegui guardar o arquivo agora. Tente de novo em instantes.", nil
	}
	guardado := fmt.Sprintf("Guardei %q na memória do escritório; dá para perguntar sobre ele aqui.", nome)
	explicacao := o.explicar(ctx, quem, nome, arquivo)
	resposta := strings.TrimSpace(explicacao + "\n\n" + guardado)
	lancado, cartao := o.lancar(ctx, quem, pasta, &equipe.Anexo{FonteID: fonte.ID, Nome: nome}, arquivo, explicacao)
	if lancado != "" {
		resposta += "\n\n" + lancado
	}
	return resposta, cartao
}

// tetoInterno é o gasto de IA do mês (spec 023) visto pelo agente da equipe.
func tetoInterno(cfg config.Config, pool *pgxpool.Pool) orquestrador.Teto {
	return tetoDe(cfg, pool, "agente_interno")
}

// tetoDe é o teto do mês com a função que aparece no detalhe por dia da tela de custos.
func tetoDe(cfg config.Config, pool *pgxpool.Pool, funcao string) orquestrador.Teto {
	return orquestrador.Teto{
		Estourado: func(ctx context.Context, tenant pgtype.UUID) bool {
			return agente.TetoEstourado(ctx, pool, tenant, cfg.IATetoMensalDolares)
		},
		Somar: func(ctx context.Context, tenant pgtype.UUID, centavos float64) {
			agente.SomarGastoIA(ctx, pool, tenant, cfg.IATetoMensalDolares, funcao, centavos)
		},
		SomarDe: func(ctx context.Context, tenant pgtype.UUID, f string, centavos float64) {
			agente.SomarGastoIA(ctx, pool, tenant, cfg.IATetoMensalDolares, f, centavos)
		},
	}
}

// abrirGmail é a porta do módulo processo que abre a caixa do Gmail do tenant para o agente de e-mail (spec 067).
func abrirGmail(cfg config.Config, pool *pgxpool.Pool) email.Abrir {
	c, err := cifra.New(cfg.ChaveCifra)
	if err != nil {
		slog.Error("agente de e-mail: chave de cifra", "erro", err)
		return func(context.Context, pgtype.UUID) (email.Caixa, error) { return nil, email.ErrDesconectado }
	}
	p := processo.New(pool, c, nil)
	p.LigarGmail(gmailDoAmbiente(), chaveGmail(cfg))
	return func(ctx context.Context, t pgtype.UUID) (email.Caixa, error) {
		cx, err := p.CaixaGmail(ctx, t)
		if errors.Is(err, processo.ErrGmailDesconectado) {
			return nil, email.ErrDesconectado
		}
		if err != nil {
			return nil, err
		}
		return cx, nil
	}
}

// buscaHibrida é o RAG do acervo (spec 080): a base do escritório e, em paralelo, a lei oficial do leis-mcp e a
// jurisprudência do mcp-brasil quando a pergunta pede precedente (spec 082).
func buscaHibrida(pool *pgxpool.Pool, m modulos, leisMCP, jurisMCP *mcpleis.Cliente, naBase buscarNaBase) acervo.Buscar {
	consulta := jurisprudencia.NovaConsulta(jurisMCP, nomesDoEscritorio(pool).TemaOuRecusa)
	return func(ctx context.Context, t, pasta pgtype.UUID, cliente, pergunta string) ([]acervo.Trecho, error) {
		citado := acharCitado(ctx, pool, t, pasta, cliente, pergunta)
		lei := make(chan []string, 1) // RAG híbrido (spec 080): a lei oficial em paralelo com o acervo
		go func() {
			tl, err := leis.Trechos(ctx, leisMCP, conhecimento.PerguntaCompleta(ctx, pergunta))
			if err != nil {
				slog.WarnContext(ctx, "acervo: legislacao", "erro", err)
			}
			lei <- tl
		}()
		juris := make(chan []acervo.Trecho, 1)
		go func() {
			completa := conhecimento.PerguntaCompleta(ctx, pergunta)
			juris <- trechosDeJurisprudencia(ctx, consulta, t, completa, pergunta+"\n"+completa+"\ncliente "+cliente)
		}()
		base, err := trechosDaBase(ctx, pool, naBase, t, citado.pasta, citado.busca)
		if err == nil && len(base) == 0 && citado.porNome {
			base, err = trechosDaBase(ctx, pool, naBase, t, pgtype.UUID{}, citado.busca)
		}
		inicio := time.Now()
		tls, tjs := <-lei, <-juris
		slog.InfoContext(ctx, "agente_interno.etapa", "etapa", "espera_leis_juris", "dur_ms", time.Since(inicio).Milliseconds())
		ts := make([]acervo.Trecho, 0, len(tls)+len(tjs)+len(base))
		for _, tl := range tls {
			ts = append(ts, acervo.Trecho{Conteudo: tl, Nota: 1, Fonte: leis.Fonte})
		}
		return comAviso(append(append(ts, tjs...), base...), citado.aviso), err
	}
}

// buscarNaBase é a busca na base do escritório: o chat usa a BuscarComDocumentos; a voz, que só lê 6 trechos, a simples.
type buscarNaBase func(ctx context.Context, tenant, cliente pgtype.UUID, pergunta string, limite int) (conhecimento.Resultado, error)

// trechosDaBase busca na base do escritório e põe o caminho e o link nos trechos do Drive (spec 089, item 3).
func trechosDaBase(ctx context.Context, pool *pgxpool.Pool, naBase buscarNaBase, t, pasta pgtype.UUID, pergunta string) ([]acervo.Trecho, error) {
	inicio := time.Now()
	r, err := naBase(ctx, t, pasta, pergunta, 8)
	quantas, espera := conhecimento.MedidaDaReformulacao(ctx) // sem a espera do classificador, que não é da busca
	slog.InfoContext(ctx, "agente_interno.etapa", "etapa", "busca_base", "dur_ms", (time.Since(inicio) - espera).Milliseconds(), "reformulacoes", quantas)
	ts := make([]acervo.Trecho, 0, len(r.Itens))
	for _, i := range r.Itens {
		ts = append(ts, acervo.Trecho{Conteudo: i.Conteudo, Nota: i.Nota, Fonte: i.Fonte, Situacao: i.Situacao, Mencao: i.Mencao})
	}
	if e := comLinksDoDrive(ctx, pool, t, ts); e != nil {
		slog.WarnContext(ctx, "acervo: links do drive", "erro", e) // sem link o rodapé sai só com o nome
	}
	if e := comLinksDasTarefas(ctx, pool, t, ts); e != nil {
		slog.WarnContext(ctx, "acervo: links das tarefas", "erro", e)
	}
	return ts, err
}

// novoDatajud fica desligado: a base do escritório é a do ClickUp, não o DataJud (Thiago, 16/12/2026).
func novoDatajud(config.Config) agctl.Datajud { return nil }

// processosComRedigir dá ao Processos da equipe o redigir_documento do Caco da Produção (spec 090), o relatório
// (spec 111) e as ferramentas de cálculo (spec 094).
func processosComRedigir(cfg config.Config, pool *pgxpool.Pool, m modulos) *processos.Equipe {
	usuarios := usuario.New(pool)
	return processos.NovaEquipe(pool, m.modelo).ComRedigir().ComRelatorio(usuarios.Nomes).ComPessoas(usuarios.Equipe).ComCalculos(servicoDeCalculosParaCaco(cfg, pool, m))
}

// acervoComDrive liga ao acervo a leitura do Google Drive conectado; sem a chave de cifra fica sem as ferramentas.
func acervoComDrive(cfg config.Config, pool *pgxpool.Pool, m modulos, a *acervo.Agente) *acervo.Agente {
	d, err := moduloDrive(cfg, pool, m.base)
	if err != nil {
		return a
	}
	return a.ComDrive(d).ComLeitura(leitorSemCorrecaoPrivada{d, pool}).ComImportarPasta(pool)
}

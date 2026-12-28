package orquestrador

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

const (
	confiancaMinimaInterna = 0.6  // abaixo, o pedido fica fora do escopo
	tetoDoClassificador    = 1024 // só o JSON: a folga do raciocínio quem soma é o ia (decisão 038)
)

// linhasDoAcervo é a parte do prompt que muda com a consulta estruturada (spec 094).
const linhasDoAcervo = `- acervo: tudo que cita o ClickUp (o sistema antigo, diferente do ClickNM): tarefa, Espaço, lista ou comentário do ClickUp; histórico de um caso ou cliente pelo nome (o que foi feito, quem fez); quem cuida de quê, rotinas e procedimentos internos, Docs e documentos do escritório; e-mails antigos já guardados na memória; e o Google Drive do escritório (link de pasta do Drive, pedido para importar ou inventariar uma pasta do Drive, "o drive conectado", arquivos e pastas do Drive).
Se a mensagem diz "ClickUp", é acervo, mesmo pedindo para consultar ou contar tarefas.`

const instrucoesDoClassificador = `Você encaminha o pedido de uma pessoa da equipe de um escritório para o agente certo.
Domínios:
- financeiro: recebimentos, valores a receber, pagamentos de clientes.
- analise: painel empresarial ou jurídico, números e indicadores do escritório.
- tarefas: listas e tarefas do ClickNM (o sistema de tarefas atual), status de lista, ligações, criar tarefa.
- agenda: reuniões, horários, marcar ou desmarcar reunião.
- processos: processo, andamento, prazo processual; redigir, minutar ou fazer documento jurídico (petição, contrato, procuração, declaração, ofício, notificação, parecer); cálculo judicial ou planilha de cálculo (atrasados do INSS, alimentos, atualização de débito, verbas trabalhistas, execução penal, prescrição), ver ou anexar um cálculo.
- comercial: funil, leads, etapas, mover lead de etapa.
- atendimento: conversas com clientes, contatos, etiquetas, notas, automações, mandar mensagem a cliente.
- ensino: ensinar, corrigir ou mudar o jeito do atendimento automático (Dr. Carlos), o manual dele; ou contar algo para guardar na memória (fato da vida do Dr. Carlos, do escritório ou do sistema).
` + linhasDoAcervo + `
- email: a caixa de entrada do Gmail agora: e-mails, "o que chegou no e-mail", "algum e-mail de X", não lidos, ler ou resumir um e-mail.
- controladoria: pasta do cliente na controladoria: achar, abrir ou criar a pasta, lançar documento nela, registrar pendência da pasta.
- leis: legislação: o que diz uma lei, artigo, código (CLT, CPC, Código Civil...), ou a Constituição.
- jurisprudencia: como os tribunais decidem: súmula, precedente, julgado, acórdão, tema de repercussão geral, informativo do STF, STJ ou TST.
- nenhum: qualquer outra coisa.
Classifique a última mensagem da pessoa, usando as anteriores só como contexto.
Responda só com JSON, sem texto em volta: {"dominio": "<financeiro|analise|tarefas|agenda|processos|comercial|atendimento|ensino|acervo|email|controladoria|leis|jurisprudencia|nenhum>", "confianca": <0 a 1>}.`

// instrucoesComRegistros é o prompt com a consulta estruturada ligada: o acervo fica com o conteúdo e registros conta.
var instrucoesComRegistros = strings.NewReplacer(linhasDoAcervo, `- acervo: conteúdo e significado do que está no ClickUp (o sistema antigo, diferente do ClickNM): o que diz uma tarefa, Espaço, lista ou comentário, o que foi feito num caso; uma tarefa específica pelo ID; histórico de um caso ou cliente pelo nome (o que foi feito, quem fez); quem cuida de quê, rotinas e procedimentos internos, Docs e documentos do escritório; e-mails antigos já guardados na memória; e o Google Drive do escritório (link de pasta do Drive, pedido para importar ou inventariar uma pasta do Drive, "o drive conectado", arquivos e pastas do Drive).
- registros: contar, listar, filtrar, agrupar ou totalizar as tarefas do ClickUp ("quantas", "quais tarefas", "liste as tarefas", "por responsável", "por status", "inventário", "total", "quantas vencem em"), mesmo citando o ClickUp; também a conferência da fotografia histórica com o NM. Pergunta que mistura contagem com assunto ("quantas tarefas da lista X falam de INSS") é registros.
Se a mensagem diz "ClickUp", é acervo só quando pede o conteúdo ou o significado; para contar, listar ou agrupar, é registros.`,
	"|acervo|email|", "|acervo|registros|email|").Replace(instrucoesDoClassificador)

var errSemJSON = errors.New("classificador: resposta sem objeto JSON")

// classificar pergunta o domínio ao modelo rápido; domínio inventado ou confiança baixa vale nenhum. O uso volta
// mesmo na falha. Sem registros (a chave da spec 094), o prompt é o de antes dela e o domínio não existe.
func classificar(ctx context.Context, m ia.Modelo, conversa []ia.Mensagem, registros bool) (string, ia.Uso, error) {
	instrucoes := instrucoesDoClassificador
	if registros {
		instrucoes = instrucoesComRegistros
	}
	resp, err := m.Conversar(ctx, ia.Pedido{Modelo: ia.ModeloRapido, Estavel: instrucoes,
		Mensagens: conversa, MaxTokens: tetoDoClassificador, Esforco: ia.EsforcoBaixo})
	if err != nil {
		return "", resp.Uso, fmt.Errorf("classificar: %w", err)
	}
	var saida struct {
		Dominio   string  `json:"dominio"`
		Confianca float64 `json:"confianca"`
	}
	ini, fim := strings.Index(resp.Texto, "{"), strings.LastIndex(resp.Texto, "}")
	if ini < 0 || fim < ini {
		return "", resp.Uso, errSemJSON
	}
	if err := json.Unmarshal([]byte(resp.Texto[ini:fim+1]), &saida); err != nil {
		return "", resp.Uso, fmt.Errorf("classificador: ler resposta: %w", err)
	}
	if saida.Dominio == dominioRegistros && !registros {
		return dominioNenhum, resp.Uso, nil
	}
	switch saida.Dominio {
	case dominioFinanceiro, dominioAnalise, dominioTarefas, dominioAgenda, dominioProcessos, dominioComercial, dominioAtend, dominioEnsino, dominioAcervo, dominioRegistros, dominioEmail, dominioControl, dominioLeis, dominioJurisp:
		if saida.Confianca >= confiancaMinimaInterna {
			return saida.Dominio, resp.Uso, nil
		}
	}
	return dominioNenhum, resp.Uso, nil
}

// ComConsultaEstruturada liga a chave da consulta estruturada (spec 094, cenário 33); sem ela, desligada.
func (n *Interno) ComConsultaEstruturada(ligada func(ctx context.Context, tenant pgtype.UUID) (bool, error)) *Interno {
	n.consultaLigada = ligada
	return n
}

// registrosLigado diz se o domínio registros existe para o escritório; chave ilegível ou sem o agente vale desligada.
func (n *Interno) registrosLigado(ctx context.Context, tenant pgtype.UUID) bool {
	if n.consultaLigada == nil || n.agentes.Registros == nil {
		return false
	}
	ligada, err := n.consultaLigada(ctx, tenant)
	if err != nil {
		slog.WarnContext(ctx, "agente_interno.consulta_estruturada", "tenant_id", tenant.String(), "erro", err)
	}
	return err == nil && ligada
}

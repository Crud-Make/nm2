package orquestrador

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"regexp"
	"strings"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

const (
	confiancaMinimaInterna = 0.6  // abaixo, o pedido fica fora do escopo
	tetoDoClassificador    = 1024 // o Haiku 5.5 raciocina antes do JSON e o raciocínio conta no teto
)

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
- acervo: conteúdo e significado do que está no ClickUp (o sistema antigo, diferente do ClickNM): o que diz uma tarefa, Espaço, lista ou comentário, o que foi feito num caso; uma tarefa específica pelo ID; histórico de um caso ou cliente pelo nome (o que foi feito, quem fez); quem cuida de quê, rotinas e procedimentos internos, Docs e documentos do escritório; e-mails antigos já guardados na memória; e o Google Drive do escritório (link de pasta do Drive, pedido para importar ou inventariar uma pasta do Drive, "o drive conectado", arquivos e pastas do Drive).
- registros: contar, listar, filtrar, agrupar ou totalizar as tarefas do ClickUp ("quantas", "quais tarefas", "liste as tarefas", "por responsável", "por status", "inventário", "total", "quantas vencem em"), mesmo citando o ClickUp; também a conferência da fotografia histórica com o NM. Pergunta que mistura contagem com assunto ("quantas tarefas da lista X falam de INSS") é registros.
Se a mensagem diz "ClickUp", é acervo só quando pede o conteúdo ou o significado; para contar, listar ou agrupar, é registros.
- email: a caixa de entrada do Gmail agora: e-mails, "o que chegou no e-mail", "algum e-mail de X", não lidos, ler ou resumir um e-mail.
- controladoria: pasta do cliente na controladoria: achar, abrir ou criar a pasta, lançar documento nela, registrar pendência da pasta.
- leis: legislação: o que diz uma lei, artigo, código (CLT, CPC, Código Civil...), ou a Constituição.
- jurisprudencia: como os tribunais decidem: súmula, precedente, julgado, acórdão, tema de repercussão geral, informativo do STF, STJ ou TST.
- nenhum: qualquer outra coisa.
Classifique a última mensagem da pessoa, usando as anteriores só como contexto.
Responda só com JSON, sem texto em volta: {"dominio": "<financeiro|analise|tarefas|agenda|processos|comercial|atendimento|ensino|acervo|registros|email|controladoria|leis|jurisprudencia|nenhum>", "confianca": <0 a 1>}.`

var errSemJSON = errors.New("classificador: resposta sem objeto JSON")

// classificar pergunta o domínio ao modelo rápido; domínio inventado ou confiança baixa vale nenhum. O uso volta
// mesmo na falha.
func classificar(ctx context.Context, m ia.Modelo, conversa []ia.Mensagem) (string, ia.Uso, error) {
	resp, err := m.Conversar(ctx, ia.Pedido{Modelo: ia.ModeloRapido, Estavel: instrucoesDoClassificador,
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
	switch saida.Dominio {
	case dominioFinanceiro, dominioAnalise, dominioTarefas, dominioAgenda, dominioProcessos, dominioComercial, dominioAtend, dominioEnsino, dominioAcervo, dominioRegistros, dominioEmail, dominioControl, dominioLeis, dominioJurisp:
		if saida.Confianca >= confiancaMinimaInterna {
			return saida.Dominio, resp.Uso, nil
		}
	}
	return dominioNenhum, resp.Uso, nil
}

// TextoContagemIndisponivel abre a resposta do acervo quando a pergunta de contagem chega com a consulta estruturada
// desligada (spec 094, cenário 32): posto pelo código, não pelo prompt.
const TextoContagemIndisponivel = "A consulta estruturada está desativada: não posso dar contagem exata. O que segue são " +
	"trechos encontrados no acervo, uma amostra, não o total."

// motivoDesligada é o motivo da recusa gravada quando registros vai ao acervo.
const motivoDesligada = "consulta_estruturada_desligada"

// ComConsultaEstruturada liga a chave da consulta estruturada (spec 094); sem ela, registros cai no acervo com aviso.
func (n *Interno) ComConsultaEstruturada(ligada func(ctx context.Context, tenant pgtype.UUID) (bool, error)) *Interno {
	n.consultaLigada = ligada
	return n
}

// encaminhar manda registros ao acervo quando a chave está desligada, ilegível ou sem o agente: grava a recusa e
// devolve indisponivel = true para a resposta sair com o aviso fixo. Pergunta de contagem que o classificador mandou
// a outro domínio também sai com o aviso quando a chave está desligada (o código decide, não a rota).
func (n *Interno) encaminhar(ctx context.Context, tenant pgtype.UUID, dominio, pergunta string) (destino string, indisponivel bool) {
	if dominio != dominioRegistros && !perguntaDeContagem(pergunta) {
		return dominio, false
	}
	if n.consultaLigada != nil && n.agentes.Registros != nil {
		ligada, err := n.consultaLigada(ctx, tenant)
		if err == nil && ligada {
			return dominio, false
		}
		if err != nil {
			slog.WarnContext(ctx, "agente_interno.consulta_estruturada", "tenant_id", tenant.String(), "erro", err)
		}
	}
	if dominio != dominioRegistros {
		return dominio, true
	}
	equipe.Anotar(ctx, equipe.Registro{Ferramenta: "contar_registros", Resultado: equipe.ResultadoRecusada, Motivo: motivoDesligada})
	return dominioAcervo, true
}

// rePerguntaDeContagem: as palavras de contagem e de quantidade (etapa complementar da Fase 2, item 5, acrescentou
// "muita tarefa", "é muita coisa", "volume de", "quanto tem de", "tantas"). Go não trata acento em \b, por isso os
// grupos com vogal acentuada vão explícitos.
var rePerguntaDeContagem = regexp.MustCompile(`(?i)\b(quantas|quantos|quantidade|total de|totais|n[uú]mero de|contagem|` +
	`contar|conte|volume|tantas|tantos|quanto (?:tem|t[eê]m|h[aá]|existe|sobra|falta|resta|deu|d[aá])|` +
	`muit[oa]s? (?:tarefa|coisa|registro|caso|processo|cliente|pend[eê]ncia|demanda|prazo|item|itens)|` +
	`mais de [0-9]+|menos de [0-9]+)`)

// perguntaDeContagem é o detector por palavras da pergunta de contagem ou quantidade (spec 094, cenário 32).
func perguntaDeContagem(pergunta string) bool { return rePerguntaDeContagem.MatchString(pergunta) }

// TextoContagemNaoExata abre a resposta de outro domínio a uma pergunta de contagem com a chave desligada.
const TextoContagemNaoExata = "A consulta estruturada está desativada: nenhum número desta resposta é contagem exata " +
	"dos registros."

// comAvisoSe põe o aviso fixo no início do texto (uma vez só) quando a contagem está indisponível: o do acervo no
// acervo, o de contagem não exata nos outros domínios.
func comAvisoSe(indisponivel bool, dominio string, s saida) saida {
	aviso := TextoContagemIndisponivel
	if dominio != dominioAcervo {
		aviso = TextoContagemNaoExata
	}
	if indisponivel && !strings.HasPrefix(s.texto, aviso) {
		s.texto = strings.TrimSpace(aviso + "\n\n" + s.texto)
	}
	return s
}

// ultimaFala é o texto da última mensagem da pessoa, a que o detector de contagem lê.
func ultimaFala(conversa []ia.Mensagem) string {
	for i := len(conversa) - 1; i >= 0; i-- {
		if conversa[i].Papel == ia.PapelUsuario {
			return conversa[i].Texto
		}
	}
	return ""
}

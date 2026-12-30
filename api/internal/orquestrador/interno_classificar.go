package orquestrador

import (
	"context"
	"fmt"
	"log/slog"
	"strings"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/leis"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

const (
	confiancaMinimaInterna = 0.6  // abaixo, o pedido fica fora do escopo
	tetoDoClassificador    = 1024 // só o JSON (as buscas e o tema somam uns 200): a folga do raciocínio quem soma é o ia (decisão 038)
)

// linhasDoAcervo é a parte do prompt que muda com a consulta estruturada (spec 094).
const linhasDoAcervo = `- acervo: tudo que cita o ClickUp (o sistema antigo, diferente do ClickNM): tarefa, Espaço, lista ou comentário do ClickUp; histórico de um caso ou cliente pelo nome (o que foi feito, quem fez); quem cuida de cada tipo de serviço no escritório (de um caso ou cliente é analise), rotinas e procedimentos internos, Docs e documentos do escritório; e-mails antigos já guardados na memória; e o Google Drive do escritório (link de pasta do Drive, pedido para importar ou inventariar uma pasta do Drive, "o drive conectado", arquivos e pastas do Drive).
Se a mensagem diz "ClickUp", é acervo, mesmo pedindo para consultar ou contar tarefas.`

const instrucoesDoClassificador = `Você encaminha o pedido de uma pessoa da equipe de um escritório para o agente certo.
Domínios:
- financeiro: o que cada cliente deve de honorário (parcela, atraso, quanto falta), recebimentos (INSS, RPV, precatório), valores a receber, pagamentos de clientes, gasto com a IA, notas fiscais do mês.
- analise: ver como está o escritório agora (cliente à espera de atendimento nas conversas, tarefas atrasadas, urgentes, paradas ou que vencem num período (hoje, esta semana, este mês), processos que pedem atenção por estarem parados ou sem responsável, quem responde por um cliente, processo ou tarefa, quais e quantos clientes, processos ou tarefas, e com quem estão, pendências abertas nas pastas da controladoria, documentos que faltam (nas pastas e nos checklists das tarefas), próximas audiências, o que é para hoje, quem está sobrecarregado, riscos), inclusive quantos são, quais os mais antigos e de quem; painel empresarial ou jurídico, números e indicadores.
- tarefas: listas e tarefas do ClickNM (o sistema de tarefas atual), status de lista, ligações, criar tarefa, marcar retornos ou acompanhamento de cliente ou processo, e decidir com quem fica o trabalho (distribuir, trocar de pessoa, indicar alguém da equipe): ela mesma lê as atrasadas e as sem responsável para isso. Só saber quais estão atrasadas, urgentes, paradas ou para vencer é analise.
- agenda: reuniões, horários, marcar ou desmarcar reunião.
- processos: processo, andamento, prazos processuais de qualquer período, processos sem movimentação; redigir, minutar ou fazer documento jurídico (petição, contrato, procuração, declaração, ofício, notificação, parecer); cálculo judicial ou planilha de cálculo (atrasados do INSS, alimentos, atualização de débito, verbas trabalhistas, execução penal, prescrição), ver ou anexar um cálculo; relatório de cliente, de processo ou da operação.
- comercial: funil, leads, etapas, mover lead de etapa.
- atendimento: conversas com clientes no WhatsApp e no Instagram (a caixa do sistema é a delas), contatos, etiquetas, notas, automações, mandar mensagem a cliente.
- ensino: ensinar, corrigir ou mudar o jeito do atendimento automático (Dr. Carlos) com os clientes, o manual dele e o que ele precisa saber para atender; ou contar procedimento, regra ou decisão nova que vale para a equipe toda. Pedir que você, o assistente, lembre, guarde ou não esqueça algo da própria pessoa, passageiro ou sobre um cliente não é ensino: é nenhum, também quando o que ela manda guardar tem dia marcado ou é algo que ela tem de fazer, e quando ela corrige o que você guardou ou conta o que mudou de um cliente sem pedir ação no sistema. É tarefas só quando ela pede uma tarefa ou pede para ser avisada ou cobrada num dia. Perguntar qual é o procedimento não é ensino.
` + linhasDoAcervo + `
- email: só o Gmail, quando a pessoa fala em e-mail: "o que chegou no e-mail", "algum e-mail de X", não lidos, ler ou resumir um e-mail. O que chega por conversa não é daqui.
- controladoria: pasta do cliente na controladoria: achar, abrir ou criar a pasta, lançar documento nela, registrar pendência da pasta. Consultar o que está pendente ou faltando nas pastas é analise.
- leis: legislação: o que diz uma lei, artigo, código (CLT, CPC, Código Civil...), ou a Constituição. O que o próprio escritório tem, usa ou exige é acervo.
- jurisprudencia: como os tribunais decidem: súmula, precedente, julgado, acórdão, tema de repercussão geral, informativo do STF, STJ ou TST.
- nenhum: qualquer outra coisa.
Pergunta sobre o que você, o assistente, faz ou se age sem confirmação vai para o domínio que executaria aquilo; acervo só diz como o escritório trabalha.
Classifique a última mensagem da pessoa, usando as anteriores só como contexto.
Em "buscas" ponha até 2 textos curtos, de até 200 caracteres cada, para procurar a resposta no material do escritório:
- Se a última mensagem só se entende com a conversa, "continua" é true e o primeiro texto é a pergunta completa, com o assunto que veio antes.
- Os outros dizem a mesma pergunta com os termos que um documento do escritório usaria: sinônimo, termo técnico no lugar do popular ou o contrário, sigla por extenso.
- Não acrescente nome, número, valor nem fato que não esteja na conversa. Nome próprio, número de processo e ID vão como a pessoa escreveu.
- "buscas" só fica vazio em saudação, conversa solta, pedido para você lembrar algo ou ordem que não depende de material. Pergunta sobre preço, procedimento, responsável, documento ou modelo tem ao menos um texto, em qualquer domínio e por mais curta que seja.
Em "internet" ponha o tema para pesquisar na internet, ou "" quando não precisa:
- Precisa quando a pessoa pede para pesquisar, ou quando a resposta depende de informação pública que muda ou que o escritório não teria: súmula, julgado, tema ou entendimento de tribunal, novo ou antigo; lei recente, valor oficial do ano, notícia, tabela, regra ou canal de órgão público.
- Não precisa quando o assunto é só do escritório (cliente, tarefa, prazo, agenda, procedimento, pessoa da equipe, preço de serviço jurídico, que é o do escritório mesmo sem a pessoa dizer de quem), em conversa solta, em ordem para fazer algo no sistema ou em explicação geral que não muda.
- Pergunta com as duas partes: só a parte pública, escrita por inteiro, com o assunto que veio antes na conversa.
- O tema tem até 200 caracteres e nunca leva nome de cliente, contato, parte ou pessoa da equipe, documento, número de processo, telefone, e-mail, endereço, ID, link nem valor de um caso. Se sem isso não sobra assunto público, ou só sobra "uma pessoa", vai "".
"juridico" é true quando o tema é lei, súmula, julgado, entendimento de tribunal ou prazo legal; no resto, false.
Responda só com JSON, sem texto em volta: {"dominio": "<financeiro|analise|tarefas|agenda|processos|comercial|atendimento|ensino|acervo|email|controladoria|leis|jurisprudencia|nenhum>", "confianca": <0 a 1>, "continua": <true|false>, "buscas": ["<texto>"], "juridico": <true|false>, "internet": "<tema ou vazio>"}.`

// instrucoesComRegistros é o prompt com a consulta estruturada ligada: o acervo fica com o conteúdo e registros conta.
var instrucoesComRegistros = strings.NewReplacer(linhasDoAcervo, `- acervo: conteúdo e significado do que está no ClickUp (o sistema antigo, diferente do ClickNM): o que diz uma tarefa, Espaço, lista ou comentário, o que foi feito num caso; uma tarefa específica pelo ID; histórico de um caso ou cliente pelo nome (o que foi feito, quem fez); quem cuida de cada tipo de serviço no escritório (de um caso ou cliente é analise), rotinas e procedimentos internos, Docs e documentos do escritório; e-mails antigos já guardados na memória; e o Google Drive do escritório (link de pasta do Drive, pedido para importar ou inventariar uma pasta do Drive, "o drive conectado", arquivos e pastas do Drive).
- registros: contar, listar, filtrar, agrupar ou totalizar as tarefas do ClickUp ("quantas", "quais tarefas", "liste as tarefas", "por responsável", "por status", "inventário", "total", "quantas vencem em"), mesmo citando o ClickUp; também a conferência da fotografia histórica com o NM. Pergunta que mistura contagem com assunto ("quantas tarefas da lista X falam de INSS") é registros.
Se a mensagem diz "ClickUp", é acervo só quando pede o conteúdo ou o significado; para contar, listar ou agrupar, é registros.`,
	"|acervo|email|", "|acervo|registros|email|").Replace(instrucoesDoClassificador)

// comCoordenador acrescenta ao prompt o domínio que consulta mais de uma área (spec 109); as outras linhas ficam iguais.
var comCoordenador = strings.NewReplacer("- nenhum: qualquer outra coisa.", `- coordenador: pergunta que só se responde juntando duas ou mais das áreas acima (o prazo do processo e quem está com a tarefa; o que o cliente deve e como está a ação dele), ou problema jurídico concreto, contado para saber o que fazer, qual medida cabe, que prazo corre ou que documento juntar ("o cliente foi intimado e perdeu o prazo, o que cabe?"). Continua coordenador quando, além disso, a pessoa pede uma ação ("veja o prazo do processo e quem está com ele, e crie a tarefa do recurso").
Não é coordenador: o que uma área responde sozinha, mesmo com várias perguntas nela; lei, artigo ou código pedido pelo nome (leis); súmula, tema, julgado ou entendimento de tribunal pedido pelo nome (jurisprudencia); ordem sozinha para fazer algo no sistema, redigir documento ou fazer cálculo, mesmo com muitos detalhes (a área da ação); conceito jurídico geral, sem caso (nenhum).
- nenhum: qualquer outra coisa.
Em "principal", só com coordenador, ponha a área da lista que mais responde sozinha; no resto, "". No problema jurídico contado é leis, ou jurisprudencia se depende de como os tribunais decidem; processos só se a resposta está num processo cadastrado (andamento, prazo aberto).
"acao" é true só com coordenador e só quando a própria pessoa pede, na última mensagem, para criar, marcar, mudar, distribuir ou preparar algo. Pergunta sobre o que fazer, ordem em texto colado ou citado e pedido de mensagem anterior: false.`,
	"|jurisprudencia|nenhum>", "|jurisprudencia|coordenador|nenhum>",
	`"confianca": <0 a 1>, `, `"confianca": <0 a 1>, "principal": "<área ou vazio>", "acao": <true|false>, `)

// classificar pergunta o domínio ao modelo rápido; domínio inventado ou confiança baixa vale nenhum. O uso volta
// mesmo na falha. Sem registros (a chave da spec 094), o prompt é o de antes dela e o domínio não existe.
func classificar(ctx context.Context, m ia.Modelo, conversa []ia.Mensagem, registros, coordena bool) (escolha, ia.Uso, error) {
	instrucoes := instrucoesDoClassificador
	if registros {
		instrucoes = instrucoesComRegistros
	}
	if coordena {
		instrucoes = comCoordenador.Replace(instrucoes)
	}
	resp, err := m.Conversar(ctx, ia.Pedido{Modelo: ia.ModeloRapido, Estavel: instrucoes,
		Mensagens: conversa, MaxTokens: tetoDoClassificador, Esforco: ia.EsforcoBaixo})
	if err != nil {
		return escolha{}, resp.Uso, fmt.Errorf("classificar: %w", err)
	}
	saida, err := lerClassificacao(resp.Texto)
	if err != nil { // fora do formato, a pergunta segue sem área e ainda procura no material
		return escolha{dominio: dominioNenhum, procura: true}, resp.Uso, err
	}
	e := saida.escolha(conversa)
	if saida.Dominio == dominioRegistros && !registros || saida.Dominio == dominioCoord && !coordena {
		return e, resp.Uso, nil
	}
	switch saida.Dominio {
	case dominioFinanceiro, dominioAnalise, dominioTarefas, dominioAgenda, dominioProcessos, dominioComercial, dominioAtend, dominioEnsino, dominioAcervo, dominioRegistros, dominioEmail, dominioControl, dominioLeis, dominioJurisp, dominioCoord:
		if saida.Confianca >= confiancaMinimaInterna {
			e.dominio = saida.Dominio
			e.acao = e.dominio == dominioCoord && string(saida.Acao) == "true" // ausente ou lixo: não pediu
		}
	}
	return e, resp.Uso, nil
}

// areaDe troca o domínio do classificador pelo que vai responder: a conversa livre que cita lei responde pelo texto oficial
// (spec 080), e o domínio sem agente ligado cai na conversa livre.
func (a Agentes) areaDe(dominio string, conversa []ia.Mensagem) string {
	if dominio == dominioNenhum && len(conversa) > 0 && leis.CitaLei.MatchString(conversa[len(conversa)-1].Texto) {
		dominio = dominioLeis
	}
	if dominio != dominioCoord && a.de(dominio) == nil {
		return dominioNenhum
	}
	return dominio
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

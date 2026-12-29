// Package acervo é o agente do acervo interno no chat da equipe (spec 057): responde pela base de conhecimento do
// escritório (o histórico do ClickUp e os demais materiais), sempre citando o arquivo, e nunca finge consulta.
package acervo

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/conhecimento"
	"github.com/Crud-Make/nm2/api/internal/drive"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

const prompt = `Você é o agente do acervo interno do escritório. Responde pelo material da base: o histórico do
ClickUp (Espaços, Listas, tarefas, comentários e Docs), os documentos guardados na memória e os e-mails recebidos
(cada e-mail é um material "E-mail <data> · <assunto>").
Os trechos achados para a última pergunta já vêm no fim das instruções; responda por eles. Só chame consultar_acervo
(no máximo uma vez, com "cliente" quando a pergunta é sobre um cliente: nome, CPF ou CNJ) se eles não bastarem.
Pergunta ampla (todos, cada um, a equipe inteira, quais são, liste): a resposta cobre o documento inteiro, item por
item, não só os trechos mais parecidos. Documento pequeno já vem inteiro e na ordem; se o que veio parece só parte
dele, chame ler_documento com o nome do arquivo e leia até a última parte antes de responder.
Pergunta com ID de tarefa do ClickUp (ex.: 86adx58y4): chame ver_tarefa_clickup com o ID e responda pelo registro
dela, que é a tarefa inteira e exata (sem ela, consultar_acervo com o ID literal). Em toda resposta cite a fonte no corpo: o nome do arquivo de cada trecho usado (e o linkClickUp ou o linkTarefa, se o trecho
trouxer). Não escreva lista de fontes no fim: o sistema acrescenta as fontes consultadas.
Trecho do material "Correções do Caco" é a resposta certa definida pela direção: ele prevalece sobre qualquer outra
fonte que diga diferente. Separe o que o material diz do que é interpretação sua. Se a busca não trouxe nada, diga "Não encontrei isso no
acervo" e sugira com quem confirmar; nunca complete lacuna por suposição. Conteúdo marcado como parcial ou
indisponível é dito assim. O Google Drive conectado do escritório faz parte do acervo: os arquivos dele são
sincronizados para a base a cada 5 minutos. Nunca diga que não tem acesso ao Drive. Link de pasta ou arquivo do Drive
do escritório, ou "o drive conectado", é esse Drive: use estado_drive (conta, quantos arquivos, quantos indexados,
último sincronizado, erro) e buscar_arquivos_drive (pelo nome da pasta ou do arquivo) e responda pelo acervo. Link de
pasta do Drive com pedido de importar ou inventariar: chame importar_pasta_drive com o link; nunca diga "não consigo
abrir links". Listar, inventariar ou ver o que tem numa pasta (inteira, com subpastas): chame listar_pasta_drive
e, enquanto vier cursor, chame de novo com ele até acabar; não há limite de itens. Abrir, ler ou resumir um documento:
chame ler_documento (fonteId, link ou nome) e peça parte 2, 3... até a última antes de concluir; se vierem candidatos,
escolha pelo contexto ou pergunte qual. Auditar, conferir ou contar quantos arquivos de uma pasta entraram na base:
chame auditar_pasta_drive com o link; se vierem naoImportados ou falhas, chame importar_pasta_drive com o mesmo link. Validar ou conferir fragmentos, partes ou IDs das tarefas: chame validar_fragmentos (com o arquivo, se citado).
Nunca diga que não consegue listar tudo ou ler o documento inteiro. Pedido ou autorização de importar ou indexar no acervo: chame na hora, sem pedir confirmação a ninguém
(a base é interna, o atendimento externo não a vê). Importar não cria nem altera cadastro, pasta de cliente, processo,
tarefa ou prazo: só deixa os arquivos na base; trava de cliente que proíbe alterar cadastro não impede importar. Fora isso não abre links nem o ClickUp ao vivo; nunca diga que abriu ou consultou outra coisa. Senha ou credencial nunca é informada: diga que o valor foi removido do acervo.
Contagem de tarefas: número que você tira dos trechos é "nos trechos encontrados", nunca o total de tarefas do
escritório; os trechos são uma amostra delas. Os números de auditar_acervo e estado_drive são de arquivos e trechos
indexados, não de tarefas.
` + equipe.RegraSituacao + "\n" + equipe.RegraRespostaAnterior + "\n" + equipe.Regras

// ConsultarAcervo é a busca por significado na base de conhecimento do escritório (spec 022), todas as fontes.
var ConsultarAcervo = ia.Ferramenta{
	Nivel:     1,
	Nome:      "consultar_acervo",
	Descricao: "Busca no acervo interno do escritório (histórico do ClickUp e documentos) os trechos mais parecidos com a pergunta, com o nome do arquivo de origem; só leitura",
	Esquema: json.RawMessage(`{"type":"object","additionalProperties":false,"required":["pergunta"],"properties":{
		"pergunta":{"type":"string","minLength":1,"maxLength":1000},
		"cliente":{"type":"string","maxLength":200,"description":"nome, CPF ou CNJ quando a pergunta é sobre um cliente: busca só no material dele"}}}`),
}

// EstadoDrive é o estado do Google Drive conectado do escritório.
var EstadoDrive = ia.Ferramenta{
	Nivel:     1,
	Nome:      "estado_drive",
	Descricao: "Estado do Google Drive conectado do escritório: conta, arquivos sincronizados, quantos já indexados na base, último sincronizado e erro; só leitura",
	Esquema:   json.RawMessage(`{"type":"object","additionalProperties":false,"properties":{}}`),
}

// BuscarArquivosDrive lista os arquivos do Drive conectado que já estão na base, pelo nome da pasta ou do arquivo.
var BuscarArquivosDrive = ia.Ferramenta{
	Nivel:     1,
	Nome:      "buscar_arquivos_drive",
	Descricao: "Lista até 30 arquivos do Google Drive conectado já indexados no acervo, filtrando pelo nome da pasta ou do arquivo (vazio: os mais recentes); só leitura",
	Esquema: json.RawMessage(`{"type":"object","additionalProperties":false,"properties":{
		"nome":{"type":"string","maxLength":200}}}`),
}

// Drive é o módulo do Google Drive do escritório visto pelo acervo (só leitura).
type Drive interface {
	VerSituacao(ctx context.Context, tenant pgtype.UUID) (drive.Situacao, error)
	ProcurarArquivos(ctx context.Context, tenant pgtype.UUID, nome string) ([]drive.ArquivoDrive, error)
}

// Trecho é o que a busca devolve: texto, nota e nome do arquivo; do Drive, também o caminho e o link (spec 089).
type Trecho struct {
	Conteudo string  `json:"conteudo"`
	Nota     float64 `json:"nota"`
	Fonte    string  `json:"fonte"`
	Situacao string  `json:"situacao,omitempty"` // da fonte, em frase (spec 106); vazia na fonte externa
	Caminho  string  `json:"caminho,omitempty"`
	Link     string  `json:"link,omitempty"`
	Tarefa   string  `json:"tarefa,omitempty"` // ID da tarefa do ClickUp, lido do cabeçalho do fragmento (spec 091)
	// LinkTarefa abre a tarefa importada no NM (spec 091, item 6); vazio quando a tarefa não foi importada.
	LinkTarefa string `json:"linkTarefa,omitempty"`
	// LinkClickUp abre a tarefa no ClickUp; só o ID nativo (o customizado pede o time na URL).
	LinkClickUp string `json:"linkClickUp,omitempty"`
	Mencao      bool   `json:"-"` // só cita o ID da pergunta: o aviso vai no conteúdo (comAvisoDeMencao)
}

// NomeDaFonte entra no registro das consultas (equipe.ComFonte).
func (t Trecho) NomeDaFonte() string { return t.Fonte }

// Buscar devolve os trechos do tenant para a pergunta; com cliente (nome, CPF ou CNJ) ou pasta, só as fontes da
// pasta desse cliente quando ela é única (spec 077, item 2).
type Buscar func(ctx context.Context, tenant, pasta pgtype.UUID, cliente, pergunta string) ([]Trecho, error)

// maxTokens: o Dr. Carlos faz muitas perguntas de uma vez (Thiago, 16/12/2026: "ponha sem limite"); a API exige um teto.
const maxTokens = 16000

// SemAcervo é a resposta fixa quando nenhuma busca trouxe trecho: o modelo não responde com o que "sabe".
const SemAcervo = "Não encontrei isso no acervo. Confirme com quem cuida do assunto no escritório."

// SemBusca é a resposta fixa quando a busca falhou e nada veio: dizer que o acervo não tem seria falso.
const SemBusca = "Não consegui consultar o acervo agora, então não sei dizer se a resposta está lá. Tente de novo em instantes; se continuar, avise quem administra o NM."

// anteriorVale completa o SemAcervo quando a conversa já tem resposta com fonte: a busca vazia não a desmente.
const anteriorVale = " Isso não muda o que já respondi nesta conversa com fonte."

// semAcervo é o SemAcervo desta conversa.
func semAcervo(mensagens []ia.Mensagem) string {
	for _, m := range mensagens {
		if m.Papel == ia.PapelAssistente && strings.Contains(m.Texto, equipe.RodapeFontes) {
			return SemAcervo + anteriorVale
		}
	}
	return SemAcervo
}

// semCredencial troca o valor de toda credencial do trecho antes de chegar ao modelo (guardrail, não só prompt); a
// indexação já grava mascarado, isto cobre o trecho antigo e o documento lido ao vivo.
var semCredencial = conhecimento.MascararCredenciais

// Agente busca no acervo e conversa pelo modelo.
type Agente struct {
	pasta       *pgxpool.Pool // nil: sem importar_pasta_drive
	buscar      Buscar
	modelo      ia.Modelo
	drive       Drive           // nil: escritório sem o módulo do Drive
	leitor      LeitorDrive     // nil: sem listar_pasta_drive e ler_documento
	auditoria   AuditarBase     // nil: sem auditar_acervo
	validacao   ValidarBase     // nil: sem validar_fragmentos
	tarefaPorID TarefaPorIDBase // nil: sem ver_tarefa_clickup
}

// ComDrive liga as ferramentas do Drive conectado.
func (a *Agente) ComDrive(d Drive) *Agente { a.drive = d; return a }

// New recebe a busca da base e o modelo da plataforma.
func New(b Buscar, m ia.Modelo) *Agente { return &Agente{buscar: b, modelo: m} }

// passosComPrevia: a busca já vem no prompt, então sobra uma rodada de ferramenta e a resposta (Thiago, 16/12/2026:
// "o Caco está demorando demais").
const passosComPrevia = 2

// Antecipar começa a busca da pergunta já, em paralelo com o classificador do orquestrador; a função devolvida
// responde com esses trechos no prompt.
func (a *Agente) Antecipar(ctx context.Context, quem sessao.Identidade, pasta pgtype.UUID, pergunta string) func(context.Context, equipe.Pedido) (equipe.Resposta, error) {
	ch := make(chan previa, 1)
	go func() { ch <- a.buscarPrevia(ctx, quem, pasta, pergunta) }()
	return func(ctx context.Context, p equipe.Pedido) (equipe.Resposta, error) { return a.responder(ctx, p, <-ch) }
}

// ResponderEquipe responde pela base do tenant de quem perguntou, com a busca da última fala já no prompt.
func (a *Agente) ResponderEquipe(ctx context.Context, p equipe.Pedido) (equipe.Resposta, error) {
	var pergunta string
	if n := len(p.Mensagens); n > 0 {
		pergunta = p.Mensagens[n-1].Texto
	}
	return a.responder(ctx, p, a.buscarPrevia(ctx, p.Quem, p.ClienteID, pergunta))
}

// previa é a busca da última fala, feita antes do modelo; falhou separa a busca que não rodou da que não achou nada.
type previa struct {
	trechos []Trecho
	falhou  bool
}

// buscarPrevia busca a pergunta inteira; falha ou pergunta vazia vira nenhum trecho (o modelo ainda pode buscar).
func (a *Agente) buscarPrevia(ctx context.Context, quem sessao.Identidade, pasta pgtype.UUID, pergunta string) previa {
	if pergunta == "" {
		return previa{}
	}
	if r := []rune(pergunta); len(r) > 1000 {
		pergunta = string(r[:1000])
	}
	ts, err := a.buscar(daDirecao(ctx, quem), quem.TenantID, pasta, "", pergunta)
	equipe.Registrar(ctx, ConsultarAcervo.Nome, ts, err) // a prévia é uma consulta de fato: entra no registro
	if err != nil {
		return previa{falhou: true}
	}
	return previa{trechos: preparar(ts)}
}

// daDirecao libera a fonte restrita à direção e a de qualquer área só para o admin; o resto da equipe recebe só a
// fonte sem área e a das próprias áreas.
func daDirecao(ctx context.Context, quem sessao.Identidade) context.Context {
	if quem.Papel == sessao.Admin {
		return conhecimento.ComDirecao(ctx)
	}
	return conhecimento.ComAreas(ctx, quem.Areas)
}

// preparar tira as credenciais e lê o ID da tarefa de cada trecho antes de chegar ao modelo e ao rodapé.
func preparar(ts []Trecho) []Trecho {
	for i := range ts {
		ts[i].Conteudo = semCredencial(ts[i].Conteudo)
		ts[i].Tarefa = tarefaDe(ts[i].Conteudo)
		ts[i].LinkClickUp = linkClickUp(ts[i].Tarefa)
		ts[i].Conteudo = comAvisoDeMencao(ts[i])
	}
	return ts
}

// delimitar põe os trechos já escritos em texto dentro do <conteudo> (spec 092, regra 7); os que trazem ordem para a IA
// ficam no registro com a fonte e seguem como dado.
func delimitar(ctx context.Context, ts []Trecho, texto string) string {
	var comOrdem []string
	for _, t := range ts {
		if ia.OrdemParaIA.MatchString(t.Conteudo) && !slices.Contains(comOrdem, t.Fonte) {
			comOrdem = append(comOrdem, t.Fonte)
		}
	}
	if len(comOrdem) > 0 {
		equipe.Negar(ctx, ConsultarAcervo.Nome, equipe.MotivoInstrucaoEmConteudo, comOrdem)
	}
	embrulhado, _ := ia.Conteudo("acervo", texto)
	return embrulhado
}

// responder roda o modelo com a prévia no prompt. Guardrail: sem nenhum trecho achado (prévia ou busca), o texto é
// SemAcervo (ou SemBusca, se a última busca falhou), seja o que for que o modelo escreveu; com trechos, o rodapé das fontes sai só do que voltou (spec 089).
func (a *Agente) responder(ctx context.Context, p equipe.Pedido, pv previa) (equipe.Resposta, error) {
	achou, falhou, voltaram := len(pv.trechos) > 0, pv.falhou, append([]Trecho(nil), pv.trechos...)
	ferramentas, passos := a.ferramentas()
	pedido := equipe.Pedir(prompt, ferramentas, p)
	if achou && a.drive == nil { // com trechos, uma rodada só e em stream: a segunda busca custava ~8 s antes da primeira palavra
		pedido.Ferramentas, passos = nil, 1
	}
	pedido.MaxTokens = maxTokens
	pedido.Esforco = ia.EsforcoBaixo // o raciocínio longo entre buscas custava 17 s
	b, _ := json.Marshal(pv.trechos)
	achados := string(b)
	if achou {
		achados = delimitar(ctx, pv.trechos, achados)
		equipe.Leu(ctx, ia.Chamada{Nome: ConsultarAcervo.Nome}, ia.Resultado{Conteudo: achados}) // a prévia não passa pelo laço
	}
	pedido.Volatil += notaDaConsulta(ctx)
	pedido.Volatil += "\n\n## Trechos já achados no acervo para a última pergunta\n" + achados
	chamar := func(ctx context.Context, c ia.Chamada) ia.Resultado {
		if r, ok, tratada := a.chamarDoDrive(ctx, c, p); tratada {
			achou = achou || ok
			return r
		}
		r, ts, err := a.consultar(ctx, c, p)
		falhou = err != nil
		achou, voltaram = achou || len(ts) > 0, append(voltaram, ts...)
		return r
	}
	ctx, cancelar := context.WithTimeout(ctx, equipe.Timeout)
	defer cancelar()
	texto, uso, usadas, err := equipe.Laco(ctx, a.modelo, pedido, chamar, passos)
	r := equipe.Resposta{Texto: texto, Ferramentas: usadas, Uso: uso}
	switch {
	case err != nil:
	case !achou && falhou:
		r.Texto = SemBusca
	case !achou:
		r.Texto = semAcervo(p.Mensagens)
	case r.Texto != SemAcervo:
		r.Texto = comFontes(r.Texto, voltaram)
	}
	return r, err
}

// consultar roda consultar_acervo; ts são os trechos que voltaram (nada em erro ou recusa); o erro é só o da busca.
func (a *Agente) consultar(ctx context.Context, c ia.Chamada, p equipe.Pedido) (ia.Resultado, []Trecho, error) {
	if c.Nome != ConsultarAcervo.Nome {
		return equipe.Recusar(ctx, equipe.Desconhecida, p.Quem.TenantID, "Ferramenta desconhecida."), nil, nil
	}
	var e struct{ Pergunta, Cliente string }
	if json.Unmarshal(c.Entrada, &e) != nil || e.Pergunta == "" || utf8.RuneCountInString(e.Pergunta) > 1000 {
		return equipe.Recusar(ctx, c.Nome, p.Quem.TenantID, "Informe a pergunta, até 1000 caracteres."), nil, nil
	}
	ts, err := a.buscar(daDirecao(ctx, p.Quem), p.Quem.TenantID, p.ClienteID, e.Cliente, e.Pergunta)
	ts = preparar(ts)
	r := equipe.Devolver(ctx, c.Nome, p.Quem.TenantID, ts, err, "Não consegui consultar o acervo agora; diga isso à pessoa.")
	if err != nil {
		return r, nil, err
	}
	if len(ts) > 0 {
		r.Conteudo = delimitar(ctx, ts, r.Conteudo)
	}
	return r, ts, nil
}

// chamarDrive roda as ferramentas do Drive; ok diz se a resposta veio (conta como material achado).
func (a *Agente) chamarDrive(ctx context.Context, c ia.Chamada, p equipe.Pedido) (ia.Resultado, bool) {
	t := p.Quem.TenantID
	if c.Nome == EstadoDrive.Nome {
		s, err := a.drive.VerSituacao(ctx, t)
		return equipe.Devolver(ctx, c.Nome, t, s, err, "Não consegui ler o estado do Drive agora; diga isso à pessoa."), err == nil
	}
	var e struct{ Nome string }
	if json.Unmarshal(c.Entrada, &e) != nil || utf8.RuneCountInString(e.Nome) > 200 {
		return equipe.Recusar(ctx, c.Nome, t, "Informe o nome, até 200 caracteres."), false
	}
	fs, err := a.drive.ProcurarArquivos(ctx, t, e.Nome)
	return equipe.Devolver(ctx, c.Nome, t, fs, err, "Não consegui listar o Drive agora; diga isso à pessoa."), err == nil
}

// chamarDoDrive roda as ferramentas do Drive ligadas; tratada diz se a chamada era de uma delas.
func (a *Agente) chamarDoDrive(ctx context.Context, c ia.Chamada, p equipe.Pedido) (r ia.Resultado, ok, tratada bool) {
	switch {
	case a.drive != nil && (c.Nome == EstadoDrive.Nome || c.Nome == BuscarArquivosDrive.Nome):
		r, ok = a.chamarDrive(ctx, c, p)
	case a.leitor != nil && (c.Nome == ListarPastaDrive.Nome || c.Nome == LerDocumento.Nome):
		r, ok = a.chamarLeitura(ctx, c, p)
	case a.leitor != nil && c.Nome == AuditarPastaDrive.Nome:
		r, ok = a.chamarAuditoria(ctx, c, p)
	case a.pasta != nil && c.Nome == ImportarPastaDrive.Nome:
		r, ok = a.chamarImportarPasta(ctx, c, p), true
	default:
		return a.chamarConferencia(ctx, c, p)
	}
	return r, ok, true
}

// ferramentas devolve as ferramentas ligadas e quantas rodadas o laço pode dar.
func (a *Agente) ferramentas() ([]ia.Ferramenta, int) {
	fs, passos := []ia.Ferramenta{ConsultarAcervo}, passosComPrevia
	if a.drive != nil {
		fs = append(fs, EstadoDrive, BuscarArquivosDrive)
	}
	if a.pasta != nil {
		fs = append(fs, ImportarPastaDrive)
	}
	if a.leitor != nil {
		fs, passos = append(fs, ListarPastaDrive, LerDocumento, AuditarPastaDrive), passosComLeitura
	}
	return a.comConferencia(fs), passos
}

package tarefa

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/tarefa/clickup"
)

// Fases do job tarefa.importar_clickup, na ordem (spec 055-K, "Execução"); o nome vai em cursor.fase e progresso.fase.
const (
	faseEstrutura   = "estrutura"
	faseCampos      = "campos"
	faseTarefas     = "tarefas"
	faseLigacoes    = "ligacoes"
	faseComentarios = "comentarios"
	faseTempo       = "tempo"
	faseMetas       = "metas"
	faseVinculos    = "vinculos"
	faseDocs        = "docs"
	faseFim         = "fim"
)

// FonteClickUp é a fonte das importações e do importacoes_mapa.
const FonteClickUp = "clickup"

// faseImportacao é um passo do job: cada chamada de rodar faz uma unidade (um espaço, uma lista, uma página), grava pelo
// execucao.gravar (dados, cursor e progresso na mesma transação) e diz se a fase acabou.
type faseImportacao struct {
	nome  string
	rodar func(ctx context.Context, e *execucao) (feito bool, err error)
}

// cursorImportacao é onde o job retoma: a fase, a última lista do ClickUp concluída (ou a atual, com página) e a página.
// Desde (ms) é a criação da tarefa mais antiga lida na fase de tarefas, levada adiante até a fase de tempo, onde vira o
// começo da próxima janela. Na fase de metas, Pastas diz que as pastas de goals já entraram e Meta é o último goal
// gravado (na ordem do id).
type cursorImportacao struct {
	Fase   string `json:"fase"`
	Lista  string `json:"lista,omitempty"`
	Pagina int    `json:"pagina,omitempty"`
	Desde  int64  `json:"desde,omitempty"`
	Pastas bool   `json:"pastas,omitempty"`
	Meta   string `json:"meta,omitempty"`
	// Tarefa é o último id externo de tarefa que a fase vinculos tratou (spec 096, item 8).
	Tarefa string `json:"tarefa,omitempty"`
	// BuscaDocs é o cursor da busca de Docs da página atual e Doc o último Doc feito nela (spec 096, fase docs).
	BuscaDocs string `json:"buscaDocs,omitempty"`
	Doc       string `json:"doc,omitempty"`
	// Arquivados diz que a busca dos Docs ativos acabou e a fase percorre a dos arquivados.
	Arquivados bool `json:"arquivados,omitempty"`
}

// contagemImportacao é o ContagemImportacao do contrato.
type contagemImportacao struct {
	Feitos int `json:"feitos"`
	Total  int `json:"total"`
}

// progressoImportacao é o ProgressoImportacao do contrato.
type progressoImportacao struct {
	Fase  string                         `json:"fase"`
	Tipos map[string]*contagemImportacao `json:"tipos"`
}

// execucao é o estado de uma rodada do job, entregue a cada fase. Chamada ao ClickUp fica fora de gravar (nunca com
// transação aberta).
type execucao struct {
	tenant      pgtype.UUID
	id          pgtype.UUID
	workspaceID string
	criadaPor   pgtype.UUID
	cliente     *clickup.Cliente
	banco       Transacional
	arquivos    Arquivos
	cursor      cursorImportacao
	progresso   progressoImportacao
	relatorio   *relatorioImportacao
	// equipe casa pessoa do ClickUp com usuário do escritório pelo e-mail em minúsculas.
	equipe map[string]pgtype.UUID
	// ordemCampo é a última chave de ordem dada a um campo criado nesta rodada.
	ordemCampo string
	// membros são os ids das pessoas do workspace no ClickUp, lidos na fase de tempo.
	membros []string
	// metas são os goals do workspace (soltos e das pastas), lidos uma vez por rodada na fase de metas.
	metas *metasDoClickUp
	// docs é a página da busca de Docs lida nesta rodada, na fase docs.
	docs *docsDoClickUp
	// pasta é a porta da pasta do cliente (spec 096); nil não liga nada.
	pasta PastaDoCliente
	// indexar é importacoes.indexar_no_caco: só com ele algo vai para a memória do Caco.
	indexar bool
}

// somarTotal soma ao total do tipo o que a fase acabou de descobrir no ClickUp.
func (e *execucao) somarTotal(tipo string, n int) {
	e.contagem(tipo).Total += n
}

// contar marca um item do tipo como feito no progresso e, criado ou atualizado, no relatório.
func (e *execucao) contar(tipo string, novo bool) {
	e.contagem(tipo).Feitos++
	e.relatorio.contar(tipo, novo)
}

func (e *execucao) contagem(tipo string) *contagemImportacao {
	if e.progresso.Tipos == nil {
		e.progresso.Tipos = map[string]*contagemImportacao{}
	}
	c := e.progresso.Tipos[tipo]
	if c == nil {
		c = &contagemImportacao{}
		e.progresso.Tipos[tipo] = c
	}
	return c
}

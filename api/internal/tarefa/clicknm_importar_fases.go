package tarefa

import (
	"context"
	"slices"
	"time"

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
// gravado (na ordem do id). Impede e Inteiras vão junto em toda fase (gravarEstado): se já houve falha que segura o marco
// do incremental, e as listas novas no NM desde ele, lidas inteiras.
type cursorImportacao struct {
	Fase   string `json:"fase"`
	Lista  string `json:"lista,omitempty"`
	Pagina int    `json:"pagina,omitempty"`
	Desde  int64  `json:"desde,omitempty"`
	Pastas bool   `json:"pastas,omitempty"`
	Meta   string `json:"meta,omitempty"`

	Impede   bool     `json:"impede,omitempty"`
	Inteiras []string `json:"inteiras,omitempty"`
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
	// membros são as pessoas do workspace no ClickUp, lidas uma vez por rodada (membrosDoWorkspace).
	membros []clickup.Membro
	// espacoIDs são os espaços do ClickUp escolhidos; vazio = todos.
	espacoIDs []string
	// marco é desde quando o ClickUp devolve as tarefas mudadas, já com a folga; zero = lê tudo.
	marco time.Time
	// inteiras são as listas que entraram no NM depois do marco: a tarefa movida ou desarquivada nelas pode não ter
	// mudado de data, então são lidas inteiras.
	inteiras []string
	// metas são os goals do workspace (soltos e das pastas), lidos uma vez por rodada na fase de metas.
	metas *metasDoClickUp
}

// folgaDoMarco cobre a diferença de relógio e o que mudou no ClickUp enquanto a rodada anterior começava (spec 102).
const folgaDoMarco = time.Hour

// mudadasDesde é o filtro das tarefas da lista; zero = lê a lista inteira.
func (e *execucao) mudadasDesde(lista string) time.Time {
	if slices.Contains(e.inteiras, lista) {
		return time.Time{}
	}
	return e.marco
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

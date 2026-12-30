package tarefa

import (
	"context"
	"slices"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/tarefa/clickup"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// Fases do job tarefa.importar_clickup, na ordem (spec 055-K, "Execução"); o nome vai em cursor.fase e progresso.fase.
const (
	fasePrevia      = "previa"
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
// gravado (na ordem do id). Os do segundo bloco vão junto em toda fase (gravarEstado): Impede, se já houve falha que segura
// o marco do incremental; Inteiras, as listas que esta rodada lê sem filtro; Reler, as que a próxima deve ler assim;
// Lugares, as listas desta rodada que podem entrar (nulo = não se sabe, vazio = nenhuma); Nomes, os dos espaços que
// entram; Previa, o andamento da prévia; Credenciais, os itens com senha que passaram do teto do relatório; e Travadas, as
// tarefas do NM sem cliente que apontam um com o processamento travado (acharTravadas).
type cursorImportacao struct {
	Fase   string `json:"fase"`
	Lista  string `json:"lista,omitempty"`
	Pagina int    `json:"pagina,omitempty"`
	Desde  int64  `json:"desde,omitempty"`
	Pastas bool   `json:"pastas,omitempty"`
	Meta   string `json:"meta,omitempty"`
	// Tarefa é o último id externo de tarefa que a fase vinculos tratou (spec 100, item 8).
	Tarefa string `json:"tarefa,omitempty"`
	// BuscaDocs é o cursor da busca de Docs da página atual e Doc o último Doc feito nela (spec 100, fase docs).
	BuscaDocs string `json:"buscaDocs,omitempty"`
	Doc       string `json:"doc,omitempty"`
	// Arquivados diz que a busca dos Docs (ou as páginas da lista) ativos acabou e a fase percorre a dos arquivados; Ativas,
	// que a lista devolveu alguma tarefa antes disso (passada).
	Arquivados bool `json:"arquivados,omitempty"`
	Ativas     bool `json:"ativas,omitempty"`

	Impede   bool              `json:"impede,omitempty"`
	Inteiras []string          `json:"inteiras,omitempty"`
	Reler    []string          `json:"reler,omitempty"`
	Lugares  []lugarClickUp    `json:"lugares"`
	Nomes    map[string]string `json:"nomes,omitempty"`
	Previa   *andamentoPrevia  `json:"previa,omitempty"`

	Credenciais []string      `json:"credenciais,omitempty"`
	Travadas    []pgtype.UUID `json:"travadas,omitempty"`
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
	cliente     *clickup.Mascarado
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
	// equipesDoClickUp são os grupos de pessoas do workspace, lidos uma vez quando uma tarefa cita um (completarEquipe).
	equipesDoClickUp map[clickup.ID]clickup.Equipe
	// espacoIDs são os espaços do ClickUp escolhidos; vazio = todos.
	espacoIDs []string
	// marco é desde quando o ClickUp devolve as tarefas mudadas, já com a folga; zero = lê tudo.
	marco time.Time
	// inteiras são as listas que entraram no NM, ou cujo lugar foi arquivado ou desarquivado, depois do marco: a tarefa
	// delas pode não ter mudado de data, então são lidas inteiras.
	inteiras []string
	// confirmada diz que a pessoa aceitou a prévia; sem isso o job só roda a prévia (spec 102, cenário 11).
	confirmada bool
	// lugares, nomes, aReler, previa e travadas seguem no cursor (cursorImportacao).
	lugares  []lugarClickUp
	nomes    map[string]string
	aReler   []string
	previa   *andamentoPrevia
	travadas []pgtype.UUID
	// bloqueios são os anotados desde o último passo; limparBloqueios apaga antes os da rodada anterior.
	bloqueios       []db.RegistrarBloqueioParams
	limparBloqueios bool
	// conferido é o que o ClickUp já respondeu sobre privacidade nesta execução.
	conferido conferenciaClickUp
	// citadas são as tarefas liberadas que as em conflito da página citam (conferirConflitos).
	citadas []string
	// metas são os goals do workspace (soltos e das pastas), lidos uma vez por rodada na fase de metas.
	metas *metasDoClickUp
	// docs é a página da busca de Docs lida nesta rodada, na fase docs.
	docs *docsDoClickUp
	// pasta é a porta da pasta do cliente (spec 100); nil não liga nada.
	pasta PastaDoCliente
	// indexar é importacoes.indexar_no_caco: só com ele algo vai para a memória do Caco.
	indexar bool
	// tentativa é a do job, a partir de 1 (tentativasDoHistorico).
	tentativa int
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

// daRodada diz se a lista do mapa foi vista e liberada nesta rodada; a que só está no mapa de antes não é percorrida.
func (e *execucao) daRodada(lista string) bool {
	return e.lugares == nil || slices.ContainsFunc(e.lugares, func(l lugarClickUp) bool { return l.Lista == lista })
}

// lugarDaLista é onde a lista está no ClickUp.
func (e *execucao) lugarDaLista(lista string) lugarClickUp {
	if i := slices.IndexFunc(e.lugares, func(l lugarClickUp) bool { return l.Lista == lista }); i >= 0 {
		return e.lugares[i]
	}
	return lugarClickUp{Lista: lista}
}

// inteirasDaProxima são as listas que a próxima rodada lê sem filtro: as com item de fora e, com o marco parado, também
// as desta.
func (e *execucao) inteirasDaProxima() []string {
	var ls []string
	if e.relatorio.impede {
		ls = slices.Clone(e.inteiras)
	}
	ls = append(ls, e.aReler...)
	slices.Sort(ls)
	return slices.Compact(ls)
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

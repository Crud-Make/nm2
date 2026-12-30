package clickup

import "encoding/json"

// Prioridade da tarefa; Nome é urgent, high, normal ou low.
type Prioridade struct {
	ID   string `json:"id"`
	Nome string `json:"priority"`
}

// Equipe é um grupo de pessoas do ClickUp (group_assignees). Membros vazio = a tarefa não os trouxe; Equipes os lê.
type Equipe struct {
	ID      ID        `json:"id"`
	Nome    string    `json:"name"`
	Membros []Usuario `json:"members"`
}

// UnmarshalJSON aceita o objeto ou só o id: a documentação diz "object" em Get Task e "string" em Get Tasks.
func (q *Equipe) UnmarshalJSON(b []byte) error {
	type equipe Equipe
	if json.Unmarshal(b, &q.ID) == nil {
		return nil
	}
	return json.Unmarshal(b, (*equipe)(q))
}

// ItemChecklist é um item de checklist; Pai aponta o item de cima quando aninhado.
type ItemChecklist struct {
	ID          string   `json:"id"`
	Nome        string   `json:"name"`
	Ordem       Numero   `json:"orderindex"`
	Feito       bool     `json:"resolved"`
	Responsavel *Usuario `json:"assignee"`
	Equipe      *Equipe  `json:"group_assignee"`
	Pai         string   `json:"parent"`
}

// Checklist é uma checklist da tarefa.
type Checklist struct {
	ID    string          `json:"id"`
	Nome  string          `json:"name"`
	Ordem Numero          `json:"orderindex"`
	Itens []ItemChecklist `json:"items"`
}

// Tipos de Dependencia.Tipo na API do ClickUp.
const (
	DependenciaEspera   = 0 // TarefaID espera DependeDe (waiting_on)
	DependenciaBloqueia = 1 // TarefaID bloqueia DependeDe (blocking)
)

// Dependencia liga duas tarefas; Tipo é DependenciaEspera ou DependenciaBloqueia.
type Dependencia struct {
	TarefaID  string `json:"task_id"`
	DependeDe string `json:"depends_on"`
	Tipo      int    `json:"type"`
}

// Ligacao é uma tarefa ligada (linked_tasks).
type Ligacao struct {
	TarefaID string `json:"task_id"`
	LigadaA  string `json:"link_id"`
}

// Anexo é um anexo da tarefa; URL é a que BaixarAnexo aceita.
type Anexo struct {
	ID       string `json:"id"`
	Titulo   string `json:"title"`
	Extensao string `json:"extension"`
	Mime     string `json:"mimetype"`
	Tamanho  int64  `json:"size"`
	URL      string `json:"url"`
	Data     Numero `json:"date"`
}

// RefLista é a lista (ou o espaço) dona da tarefa.
type RefLista struct {
	ID ID `json:"id"`
}

// RefPasta é a pasta da tarefa; Oculta é a que o ClickUp inventa para a lista solta no espaço.
type RefPasta struct {
	ID     ID   `json:"id"`
	Oculta bool `json:"hidden"`
}

// Tarefa é uma task do ClickUp (Get Tasks com subtasks, include_closed e include_markdown_description).
type Tarefa struct {
	ID                string        `json:"id"`
	IDPersonalizado   string        `json:"custom_id"`
	TipoID            *Numero       `json:"custom_item_id"`
	Nome              string        `json:"name"`
	Descricao         string        `json:"description"`
	DescricaoMarkdown string        `json:"markdown_description"`
	Status            Status        `json:"status"`
	Prioridade        *Prioridade   `json:"priority"`
	Criador           Usuario       `json:"creator"`
	Responsaveis      []Usuario     `json:"assignees"`
	Equipes           []Equipe      `json:"group_assignees"`
	Observadores      []Usuario     `json:"watchers"`
	Tags              []Tag         `json:"tags"`
	Pai               string        `json:"parent"`
	Inicio            *Numero       `json:"start_date"`
	Prazo             *Numero       `json:"due_date"`
	PrazoComHora      *bool         `json:"due_date_time"`
	InicioComHora     *bool         `json:"start_date_time"`
	EstimativaMs      *Numero       `json:"time_estimate"`
	Pontos            *Numero       `json:"points"`
	Criada            Numero        `json:"date_created"`
	Atualizada        Numero        `json:"date_updated"`
	Fechada           *Numero       `json:"date_closed"`
	Feita             *Numero       `json:"date_done"`
	Arquivada         bool          `json:"archived"`
	Checklists        []Checklist   `json:"checklists"`
	Dependencias      []Dependencia `json:"dependencies"`
	Ligadas           []Ligacao     `json:"linked_tasks"`
	Anexos            []Anexo       `json:"attachments"`
	Campos            []Campo       `json:"custom_fields"`
	Lista             RefLista      `json:"list"`
	Pasta             RefPasta      `json:"folder"`
	Espaco            RefLista      `json:"space"`
	URL               string        `json:"url"`
	// TinhaCredencial diz que um texto daqui trazia senha ou chave, já fora (Mascarado).
	TinhaCredencial bool `json:"-"`
}

// TrechoComentario é um pedaço do texto rico do comentário.
type TrechoComentario struct {
	Texto string `json:"text"`
	Tipo  string `json:"type"`
}

// Comentario é um comentário de tarefa ou uma resposta.
type Comentario struct {
	ID        string             `json:"id"`
	Texto     string             `json:"comment_text"`
	Trechos   []TrechoComentario `json:"comment"`
	Autor     Usuario            `json:"user"`
	Resolvido bool               `json:"resolved"`
	Data      Numero             `json:"date"`
	Respostas Numero             `json:"reply_count"`
	// TinhaCredencial: como em Tarefa.
	TinhaCredencial bool `json:"-"`
}

// TipoDeTarefa é um custom item do workspace (tipo de tarefa).
type TipoDeTarefa struct {
	ID   ID     `json:"id"`
	Nome string `json:"name"`
}

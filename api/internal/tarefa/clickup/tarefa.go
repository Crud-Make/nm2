package clickup

import (
	"cmp"
	"encoding/json"
	"slices"
)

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

// Checklist é uma checklist da tarefa; Itens vem em ordem de leitura, cada um logo antes dos de dentro dele.
type Checklist struct {
	ID    string          `json:"id"`
	Nome  string          `json:"name"`
	Ordem Numero          `json:"orderindex"`
	Itens []ItemChecklist `json:"items"`
}

// UnmarshalJSON lê o item dos dois jeitos em que o ClickUp o manda: solto, com parent, ou em children do de cima.
func (c *Checklist) UnmarshalJSON(b []byte) error {
	type checklist Checklist
	var lida struct {
		checklist
		Itens []itemLido `json:"items"`
	}
	if err := json.Unmarshal(b, &lida); err != nil {
		return err
	}
	*c = Checklist(lida.checklist)
	c.Itens = emOrdemDeLeitura(semRepetir(lida.Itens))
	return nil
}

// itemLido é o item com os de dentro dele; soID é o de children que veio só com o id, porque o item vem solto.
type itemLido struct {
	ItemChecklist
	Filhos []itemLido `json:"children"`
	soID   bool
}

func (i *itemLido) UnmarshalJSON(b []byte) error {
	var id ID
	if json.Unmarshal(b, &id) == nil {
		i.ID, i.soID = string(id), true
		return nil
	}
	type lido itemLido
	return json.Unmarshal(b, (*lido)(i))
}

// semRepetir junta os itens de todos os níveis, uma vez cada, com o de cima em Pai.
func semRepetir(lidos []itemLido) []ItemChecklist {
	var itens []ItemChecklist
	vistos, acima := map[string]bool{}, map[string]string{}
	var juntar func(ls []itemLido)
	juntar = func(ls []itemLido) {
		for _, l := range ls {
			if !l.soID && !vistos[l.ID] {
				vistos[l.ID] = true
				itens = append(itens, l.ItemChecklist)
			}
			for _, f := range l.Filhos {
				acima[f.ID] = l.ID
			}
			juntar(l.Filhos)
		}
	}
	juntar(lidos)
	for i := range itens {
		itens[i].Pai = cmp.Or(itens[i].Pai, acima[itens[i].ID])
	}
	return itens
}

func emOrdemDeLeitura(itens []ItemChecklist) []ItemChecklist {
	slices.SortStableFunc(itens, func(a, b ItemChecklist) int { return cmp.Compare(a.Ordem, b.Ordem) })
	naLista, dentro := map[string]bool{}, map[string][]ItemChecklist{}
	for _, i := range itens {
		naLista[i.ID] = true
		dentro[i.Pai] = append(dentro[i.Pai], i)
	}
	saida, posto := make([]ItemChecklist, 0, len(itens)), map[string]bool{}
	var por func(i ItemChecklist)
	por = func(i ItemChecklist) {
		if posto[i.ID] {
			return
		}
		posto[i.ID] = true
		saida = append(saida, i)
		for _, f := range dentro[i.ID] {
			por(f)
		}
	}
	for _, i := range itens {
		if !naLista[i.Pai] {
			por(i)
		}
	}
	for _, i := range itens { // um dentro do outro, em laço: nenhum é de cima, e nenhum se perde
		por(i)
	}
	return saida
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

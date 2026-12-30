package clickup

import (
	"context"
	"net/url"
	"slices"
	"strconv"
	"time"
)

// TamanhoPaginaComentarios é quantos comentários o ClickUp devolve por página.
const TamanhoPaginaComentarios = 25

// ativosEArquivados lê os ativos e depois os arquivados, sem repetir: a documentação não diz se archived=true traz só os
// arquivados (developer.clickup.com/reference/getspaces, getfolders, getlists).
func ativosEArquivados[T any](id func(T) ID, ler func(archived url.Values) ([]T, error)) ([]T, error) {
	todos, err := ler(url.Values{"archived": {"false"}})
	if err != nil {
		return nil, err
	}
	arquivados, err := ler(url.Values{"archived": {"true"}})
	if err != nil {
		return nil, err
	}
	for _, a := range arquivados {
		if !slices.ContainsFunc(todos, func(t T) bool { return id(t) == id(a) }) {
			todos = append(todos, a)
		}
	}
	return todos, nil
}

// Workspaces lista os workspaces (teams) que o token alcança; serve também para validar o token.
func (c *Cliente) Workspaces(ctx context.Context) ([]Workspace, error) {
	var r struct {
		Teams []Workspace `json:"teams"`
	}
	if err := c.obter(ctx, "/team", nil, &r); err != nil {
		return nil, err
	}
	return r.Teams, nil
}

// Espacos lista os espaços do workspace, os arquivados por último.
func (c *Cliente) Espacos(ctx context.Context, workspaceID string) ([]Espaco, error) {
	return ativosEArquivados(func(e Espaco) ID { return e.ID }, func(archived url.Values) ([]Espaco, error) {
		var r struct {
			Spaces []Espaco `json:"spaces"`
		}
		err := c.obter(ctx, "/team/"+url.PathEscape(workspaceID)+"/space", archived, &r)
		return r.Spaces, err
	})
}

// Pastas lista as pastas do espaço, as arquivadas por último (subpastas vêm na mesma lista, com PastaPai).
func (c *Cliente) Pastas(ctx context.Context, espacoID string) ([]Pasta, error) {
	return ativosEArquivados(func(p Pasta) ID { return p.ID }, func(archived url.Values) ([]Pasta, error) {
		var r struct {
			Folders []Pasta `json:"folders"`
		}
		err := c.obter(ctx, "/space/"+url.PathEscape(espacoID)+"/folder", archived, &r)
		return r.Folders, err
	})
}

// Listas lista as listas da pasta, as arquivadas por último.
func (c *Cliente) Listas(ctx context.Context, pastaID string) ([]Lista, error) {
	return listasDe(ctx, c, "/folder/"+url.PathEscape(pastaID)+"/list")
}

// ListasSemPasta lista as listas que ficam direto no espaço, as arquivadas por último.
func (c *Cliente) ListasSemPasta(ctx context.Context, espacoID string) ([]Lista, error) {
	return listasDe(ctx, c, "/space/"+url.PathEscape(espacoID)+"/list")
}

func listasDe(ctx context.Context, c *Cliente, caminho string) ([]Lista, error) {
	return ativosEArquivados(func(l Lista) ID { return l.ID }, func(archived url.Values) ([]Lista, error) {
		var r struct {
			Lists []Lista `json:"lists"`
		}
		err := c.obter(ctx, caminho, archived, &r)
		return r.Lists, err
	})
}

// Campos lista os campos personalizados acessíveis na lista.
func (c *Cliente) Campos(ctx context.Context, listaID string) ([]Campo, error) {
	var r struct {
		Fields []Campo `json:"fields"`
	}
	if err := c.obter(ctx, "/list/"+url.PathEscape(listaID)+"/field", nil, &r); err != nil {
		return nil, err
	}
	return r.Fields, nil
}

// Tags lista as tags do espaço.
func (c *Cliente) Tags(ctx context.Context, espacoID string) ([]Tag, error) {
	var r struct {
		Tags []Tag `json:"tags"`
	}
	if err := c.obter(ctx, "/space/"+url.PathEscape(espacoID)+"/tag", nil, &r); err != nil {
		return nil, err
	}
	return r.Tags, nil
}

// Tarefas lê uma página (a partir de 0, até 100 tarefas) da lista, com subtarefas, fechadas e as que têm outra lista de
// origem (include_timl, em Tarefa.Lista); ultima é o last_page.
// mudadasDesde diferente de zero traz só as atualizadas depois dela (date_updated_gt em ms,
// developer.clickup.com/reference/gettasks). arquivadas pede as arquivadas, que não vêm junto com as outras.
func (c *Cliente) Tarefas(ctx context.Context, listaID string, pagina int, mudadasDesde time.Time, arquivadas bool) (tarefas []Tarefa, ultima bool, err error) {
	consulta := url.Values{
		"page":                         {strconv.Itoa(pagina)},
		"subtasks":                     {"true"},
		"include_closed":               {"true"},
		"include_timl":                 {"true"},
		"include_markdown_description": {"true"},
		"archived":                     {strconv.FormatBool(arquivadas)},
	}
	if !mudadasDesde.IsZero() {
		consulta.Set("date_updated_gt", strconv.FormatInt(mudadasDesde.UnixMilli(), 10))
	}
	var r struct {
		Tasks    []Tarefa `json:"tasks"`
		LastPage bool     `json:"last_page"`
	}
	if err := c.obter(ctx, "/list/"+url.PathEscape(listaID)+"/task", consulta, &r); err != nil {
		return nil, false, err
	}
	return r.Tasks, r.LastPage, nil
}

// Tarefa lê uma tarefa pelo id, com o lugar e a tarefa de cima (developer.clickup.com/reference/gettask).
func (c *Cliente) Tarefa(ctx context.Context, id string) (Tarefa, error) {
	var t Tarefa
	err := c.obter(ctx, "/task/"+url.PathEscape(id), nil, &t)
	return t, err
}

// Lugar é onde a lista ou a pasta está; Pasta oculta (ou vazia) = direto no espaço.
type Lugar struct {
	Pasta  Pasta  `json:"folder"`
	Espaco Espaco `json:"space"`
}

// Lugar lê onde está a lista ou a pasta (TipoLista ou TipoPasta; developer.clickup.com/reference/getlist e getfolder).
func (c *Cliente) Lugar(ctx context.Context, tipo, id string) (Lugar, error) {
	var l Lugar
	err := c.obter(ctx, "/"+tipo+"/"+url.PathEscape(id), nil, &l)
	return l, err
}

// Comentarios lê todos os comentários da tarefa, do mais novo ao mais antigo, paginando por start e start_id.
func (c *Cliente) Comentarios(ctx context.Context, tarefaID string) ([]Comentario, error) {
	caminho := "/task/" + url.PathEscape(tarefaID) + "/comment"
	var todos []Comentario
	var consulta url.Values
	for {
		var r struct {
			Comments []Comentario `json:"comments"`
		}
		if err := c.obter(ctx, caminho, consulta, &r); err != nil {
			return nil, err
		}
		todos = append(todos, r.Comments...)
		if len(r.Comments) < TamanhoPaginaComentarios {
			return todos, nil
		}
		ultimo := r.Comments[len(r.Comments)-1]
		consulta = url.Values{
			"start":    {strconv.FormatInt(int64(ultimo.Data), 10)},
			"start_id": {ultimo.ID},
		}
	}
}

// Respostas lê as respostas (thread) de um comentário; o comentário pai não vem.
func (c *Cliente) Respostas(ctx context.Context, comentarioID string) ([]Comentario, error) {
	var r struct {
		Comments []Comentario `json:"comments"`
	}
	if err := c.obter(ctx, "/comment/"+url.PathEscape(comentarioID)+"/reply", nil, &r); err != nil {
		return nil, err
	}
	return r.Comments, nil
}

// TiposDeTarefa lista os tipos de tarefa (custom items) do workspace; o id casa com Tarefa.TipoID.
func (c *Cliente) TiposDeTarefa(ctx context.Context, workspaceID string) ([]TipoDeTarefa, error) {
	var r struct {
		Itens []TipoDeTarefa `json:"custom_items"`
	}
	if err := c.obter(ctx, "/team/"+url.PathEscape(workspaceID)+"/custom_item", nil, &r); err != nil {
		return nil, err
	}
	return r.Itens, nil
}

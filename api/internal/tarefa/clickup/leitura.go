package clickup

import (
	"context"
	"net/url"
	"strconv"
	"time"
)

// TamanhoPaginaComentarios é quantos comentários o ClickUp devolve por página.
const TamanhoPaginaComentarios = 25

var semArquivados = url.Values{"archived": {"false"}}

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

// Equipes lista os grupos de pessoas do workspace, com os membros (developer.clickup.com/reference/getteams1).
func (c *Cliente) Equipes(ctx context.Context, workspaceID string) ([]Equipe, error) {
	var r struct {
		Groups []Equipe `json:"groups"`
	}
	if err := c.obter(ctx, "/group", url.Values{"team_id": {workspaceID}}, &r); err != nil {
		return nil, err
	}
	return r.Groups, nil
}

// Espacos lista os espaços não arquivados do workspace.
func (c *Cliente) Espacos(ctx context.Context, workspaceID string) ([]Espaco, error) {
	var r struct {
		Spaces []Espaco `json:"spaces"`
	}
	if err := c.obter(ctx, "/team/"+url.PathEscape(workspaceID)+"/space", semArquivados, &r); err != nil {
		return nil, err
	}
	return r.Spaces, nil
}

// Pastas lista as pastas não arquivadas do espaço (subpastas vêm na mesma lista, com PastaPai).
func (c *Cliente) Pastas(ctx context.Context, espacoID string) ([]Pasta, error) {
	var r struct {
		Folders []Pasta `json:"folders"`
	}
	if err := c.obter(ctx, "/space/"+url.PathEscape(espacoID)+"/folder", semArquivados, &r); err != nil {
		return nil, err
	}
	return r.Folders, nil
}

// Listas lista as listas não arquivadas da pasta.
func (c *Cliente) Listas(ctx context.Context, pastaID string) ([]Lista, error) {
	var r struct {
		Lists []Lista `json:"lists"`
	}
	if err := c.obter(ctx, "/folder/"+url.PathEscape(pastaID)+"/list", semArquivados, &r); err != nil {
		return nil, err
	}
	return r.Lists, nil
}

// ListasSemPasta lista as listas não arquivadas que ficam direto no espaço.
func (c *Cliente) ListasSemPasta(ctx context.Context, espacoID string) ([]Lista, error) {
	var r struct {
		Lists []Lista `json:"lists"`
	}
	if err := c.obter(ctx, "/space/"+url.PathEscape(espacoID)+"/list", semArquivados, &r); err != nil {
		return nil, err
	}
	return r.Lists, nil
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
// developer.clickup.com/reference/gettasks).
func (c *Cliente) Tarefas(ctx context.Context, listaID string, pagina int, mudadasDesde time.Time) (tarefas []Tarefa, ultima bool, err error) {
	consulta := url.Values{
		"page":                         {strconv.Itoa(pagina)},
		"subtasks":                     {"true"},
		"include_closed":               {"true"},
		"include_timl":                 {"true"},
		"include_markdown_description": {"true"},
		"archived":                     {"false"},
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

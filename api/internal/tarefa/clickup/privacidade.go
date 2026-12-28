package clickup

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strings"
)

// Acesso é o que o ClickUp diz da privacidade de um item; o valor zero é o que fecha.
type Acesso int

// Respostas de Privacidade.
const (
	AcessoNaoVerificado Acesso = iota
	AcessoPrivado
	AcessoAberto
)

// Tipos de item que Privacidade aceita.
const (
	TipoPasta  = "folder"
	TipoLista  = "list"
	TipoTarefa = "task"
)

// Privacidade pergunta se a pasta, a lista ou a tarefa é privada ela mesma (o campo private; o parent_private não conta,
// developer.clickup.com/reference/publicgetacl). Recusa, campo ausente ou corpo estranho é AcessoNaoVerificado, nunca
// aberto; token recusado, limite e queda são erro.
func (c *Cliente) Privacidade(ctx context.Context, workspaceID, tipo, id string) (Acesso, error) {
	caminho := "/workspaces/" + url.PathEscape(workspaceID) + "/" + tipo + "/" + url.PathEscape(id) + "/acls"
	corpo, status, err := c.pedir(ctx, strings.TrimSuffix(c.base, "/v2")+"/v3", caminho, nil)
	_, recusa := errors.AsType[*ErrResposta](err)
	if recusa || status == http.StatusForbidden || status == http.StatusNotFound {
		return AcessoNaoVerificado, nil
	}
	if err != nil {
		return AcessoNaoVerificado, err
	}
	var r struct {
		Data struct {
			Privado *bool `json:"private"`
		} `json:"data"`
	}
	if json.Unmarshal(corpo, &r) != nil || r.Data.Privado == nil {
		return AcessoNaoVerificado, nil
	}
	if *r.Data.Privado {
		return AcessoPrivado, nil
	}
	return AcessoAberto, nil
}

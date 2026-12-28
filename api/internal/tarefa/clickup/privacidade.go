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

// Privacidade pergunta se a pasta, a lista ou a tarefa é privada ela mesma (developer.clickup.com/reference/publicgetacl).
// O private é opcional em /acls: sem ele, só o effective_private = false (nem ela nem as de cima, publicgeteffectiveacl)
// abre. Recusa, falta dos dois ou corpo estranho é AcessoNaoVerificado, nunca aberto; token recusado, limite e queda são
// erro.
func (c *Cliente) Privacidade(ctx context.Context, workspaceID, tipo, id string) (Acesso, error) {
	caminho := "/workspaces/" + url.PathEscape(workspaceID) + "/" + tipo + "/" + url.PathEscape(id) + "/acls"
	r, ok, err := c.lerACL(ctx, caminho)
	if err != nil || !ok {
		return AcessoNaoVerificado, err
	}
	if r.Privado != nil {
		if *r.Privado {
			return AcessoPrivado, nil
		}
		return AcessoAberto, nil
	}
	if r, ok, err = c.lerACL(ctx, caminho+"/effective"); err != nil || !ok || r.Efetivo == nil || *r.Efetivo {
		return AcessoNaoVerificado, err
	}
	return AcessoAberto, nil
}

type acl struct {
	Privado *bool `json:"private"`
	Efetivo *bool `json:"effective_private"`
}

// lerACL devolve ok = false quando o ClickUp recusa ou responde outra coisa.
func (c *Cliente) lerACL(ctx context.Context, caminho string) (a acl, ok bool, err error) {
	corpo, status, err := c.pedir(ctx, strings.TrimSuffix(c.base, "/v2")+"/v3", caminho, nil)
	if _, recusa := errors.AsType[*ErrResposta](err); recusa || status == http.StatusForbidden || status == http.StatusNotFound {
		return acl{}, false, nil
	}
	if err != nil {
		return acl{}, false, err
	}
	var r struct {
		Data acl `json:"data"`
	}
	if json.Unmarshal(corpo, &r) != nil {
		return acl{}, false, nil
	}
	return r.Data, true, nil
}

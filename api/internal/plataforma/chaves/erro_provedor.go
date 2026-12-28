package chaves

import (
	"encoding/json"
	"regexp"
	"strings"
)

// erroProvedor é o erro do corpo da OpenAI; Message só serve para classificar, nunca sai daqui.
type erroProvedor struct {
	Type     string `json:"type"`
	Code     string `json:"code"`
	Message  string `json:"message"`
	situacao string // o status do objeto response: "failed" chega com HTTP 200
}

// lerErro aceita o error como objeto ou como texto; corpo fora do formato vira erro vazio, e o status HTTP decide.
func lerErro(corpo []byte) erroProvedor {
	var c struct {
		Status string          `json:"status"`
		Error  json.RawMessage `json:"error"`
	}
	_ = json.Unmarshal(corpo, &c)
	var e erroProvedor
	if json.Unmarshal(c.Error, &e.Message) != nil {
		_ = json.Unmarshal(c.Error, &e)
	}
	e.situacao = c.Status
	return e
}

// semPermissao olha também o texto: a OpenAI manda a falta de escopo com code null.
func (e erroProvedor) semPermissao() bool {
	texto := strings.ToLower(e.Message)
	return e.Code == "missing_scope" || strings.Contains(texto, "missing scopes") || strings.Contains(texto, "insufficient permissions")
}

var formatoCodigo = regexp.MustCompile(`^[a-z0-9_]{1,64}$`)

// codigoSeguro é o code que pode ir ao log e à tela; fora do formato, vazio, porque pode trazer a chave ou a mensagem.
func (e erroProvedor) codigoSeguro() string {
	if !formatoCodigo.MatchString(e.Code) {
		return ""
	}
	return e.Code
}

// rotulo é o code para a tela; sem ele, o type, que a OpenAI manda mesmo com code null.
func (e erroProvedor) rotulo() string {
	switch {
	case e.codigoSeguro() != "":
		return "código " + e.Code
	case formatoCodigo.MatchString(e.Type):
		return "sem código, tipo " + e.Type
	default:
		return "sem código"
	}
}

package ia

import (
	"context"
	"errors"
	"net/http"
)

const urlOpenAI = "https://api.openai.com"

// OpenAI chama a Responses API da OpenAI por net/http (decisão 038).
type OpenAI struct {
	chave   Chaveiro
	cliente *http.Client
	url     string
}

// NovoOpenAI pede a chave ao chaveiro a cada chamada; vazia, a chamada devolve ErrChaveRecusada sem ir à rede.
func NovoOpenAI(chave Chaveiro, cliente *http.Client) *OpenAI {
	return &OpenAI{chave: chave, cliente: cliente, url: urlOpenAI}
}

// Conversar faz uma chamada ao modelo; a chave nunca entra no erro nem no log.
func (o *OpenAI) Conversar(context.Context, Pedido) (Resposta, error) {
	return Resposta{}, errors.New("ia: adaptador da OpenAI em construção")
}

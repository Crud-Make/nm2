package equipe

import (
	"context"
	"encoding/json"
	"errors"
)

// Tipos de Alvo; os módulos, que não importam o agente, escrevem o texto.
const (
	AlvoCliente  = "cliente"
	AlvoProcesso = "processo"
	AlvoTarefa   = "tarefa"
)

// Alvo diz de quem ou do que foi a consulta, só pelo ID (spec 116, item 13): o do NM ou, na tarefa que só está no ClickUp, o de lá.
type Alvo struct {
	Tipo string `json:"tipo"`
	ID   string `json:"id"`
}

// ComAlvo é o resultado que sabe de qual cliente, processo ou tarefa a ferramenta leu; id vazio quando não foi de um só.
type ComAlvo interface {
	AlvoDaConsulta() (tipo, id string)
}

func soOAlvo(tipo, id string) json.RawMessage {
	if id == "" {
		return nil
	}
	b, _ := json.Marshal(map[string]Alvo{"alvo": {tipo, id}}) // só texto: não falha
	return b
}

// Envio é o que a consulta mandou ao servidor de julgados ou de leis, como saiu (spec 115, item 12a), quanto levou e se ele respondeu
// sem nada (spec 116, item 14).
type Envio struct {
	Ferramenta string         `json:"ferramenta"` // o nome no servidor
	Argumentos map[string]any `json:"argumentos"`
	DurMs      *int64         `json:"durMs"` // ausente no registro anterior à spec 116
	Vazia      bool           `json:"vazia,omitempty"`
}

// AnotarEnvio grava a consulta que saiu; ferramenta é a do Caco. Com erro, o texto pode já ter chegado ao servidor, e por isso fica. A
// vazia e a que a resposta de outra área encerrou não são erro.
func AnotarEnvio(ctx context.Context, ferramenta string, e Envio, err error) {
	r := Registro{Ferramenta: ferramenta, Resultado: ResultadoOk}
	r.Parametros, _ = json.Marshal(e) // os argumentos vieram de JSON: não falha
	switch {
	case err == nil && !e.Vazia:
		r.Itens = 1
	case err != nil && !errors.Is(context.Cause(ctx), context.Canceled):
		r.Resultado = ResultadoErro
	}
	Anotar(ctx, r)
}

// LerParametros lê de volta o que o registro guardou; o da consulta estruturada (spec 094) tem outros campos e volta vazio.
func LerParametros(b []byte) (Envio, *Alvo) {
	var p struct {
		Envio
		Alvo *Alvo `json:"alvo"`
	}
	if json.Unmarshal(b, &p) != nil {
		return Envio{}, nil
	}
	return p.Envio, p.Alvo
}

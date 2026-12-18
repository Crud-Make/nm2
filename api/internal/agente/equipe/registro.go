package equipe

import (
	"context"
	"reflect"
)

// Resultados gravados no registro das consultas (spec 089, item 7).
const (
	ResultadoOk       = "ok"
	ResultadoErro     = "erro"
	ResultadoRecusada = "recusada"
)

// Registro é uma ferramenta que o agente interno de fato executou: nunca a pergunta (spec 022).
type Registro struct {
	Ferramenta string
	Resultado  string
	Itens      int
	Fontes     []string
}

// Registrador grava o Registro; falhar não derruba a resposta (quem implementa só loga).
type Registrador func(ctx context.Context, r Registro)

// ComFonte é o item devolvido que diz de que material veio (o trecho do acervo).
type ComFonte interface {
	NomeDaFonte() string
}

type chaveRegistro struct{}

// ComRegistro liga o registro das ferramentas ao pedido; sem ele, Devolver e Recusar só logam.
func ComRegistro(ctx context.Context, r Registrador) context.Context {
	return context.WithValue(ctx, chaveRegistro{}, r)
}

// Registrar anota a ferramenta executada com o que voltou: itens é o tamanho da lista (1 para um valor só) e fontes
// os nomes distintos dos itens com fonte.
func Registrar(ctx context.Context, ferramenta string, v any, err error) {
	if err != nil {
		anotar(ctx, Registro{Ferramenta: ferramenta, Resultado: ResultadoErro})
		return
	}
	anotar(ctx, registroOk(ferramenta, v))
}

func anotar(ctx context.Context, r Registro) {
	if f, ok := ctx.Value(chaveRegistro{}).(Registrador); ok && f != nil {
		f(ctx, r)
	}
}

func registroOk(ferramenta string, v any) Registro {
	r := Registro{Ferramenta: ferramenta, Resultado: ResultadoOk, Itens: 1, Fontes: []string{}}
	lista := reflect.ValueOf(v)
	if lista.Kind() != reflect.Slice {
		return r
	}
	r.Itens = lista.Len()
	vistas := map[string]bool{}
	for i := range lista.Len() {
		f, ok := lista.Index(i).Interface().(ComFonte)
		if !ok || f.NomeDaFonte() == "" || vistas[f.NomeDaFonte()] {
			continue
		}
		vistas[f.NomeDaFonte()] = true
		r.Fontes = append(r.Fontes, f.NomeDaFonte())
	}
	return r
}

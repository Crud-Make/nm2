package equipe

import (
	"context"
	"encoding/json"
	"reflect"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

// Resultados gravados no registro das consultas (spec 089, item 7).
const (
	ResultadoOk       = "ok"
	ResultadoErro     = "erro"
	ResultadoRecusada = "recusada"
	ResultadoNegada   = "negada" // spec 092, regra 4: acesso ou ordem barrados
)

// Registro é uma ferramenta que o agente interno de fato executou: nunca a pergunta (spec 022).
type Registro struct {
	Ferramenta string
	Resultado  string
	Itens      int
	Fontes     []string
	Motivo     string // negada: sem_acesso, instrucao_em_conteudo, nivel_bloqueado; recusada da spec 094 também
	// Rastreio da consulta estruturada (spec 094, cenário 29); vazio em quem não preenche.
	Origem       string          // "caco" ou "http"; vazio grava "caco"
	FotografiaID pgtype.UUID     // fotografia consultada
	Parametros   json.RawMessage // filtros normalizados, só ids e valores do arquivo; fora da consulta estruturada, os de parametros.go
	Base         string          // historico ou atual
	Total        *int            // total devolvido pela ferramenta
	Assinatura   string          // sha256 hex da resposta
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

// Registrar anota a ferramenta executada com o que voltou: itens é o tamanho da lista (1 para um valor só), fontes
// os nomes distintos dos itens com fonte e, no resultado de um só, o alvo.
func Registrar(ctx context.Context, ferramenta string, v any, err error) {
	if err != nil {
		anotar(ctx, Registro{Ferramenta: ferramenta, Resultado: ResultadoErro})
		return
	}
	anotar(ctx, registroOk(ferramenta, v))
}

// Anotar grava o Registro montado por quem chama (a consulta estruturada, com total e assinatura, spec 094).
func Anotar(ctx context.Context, r Registro) {
	if r.Fontes == nil {
		r.Fontes = []string{}
	}
	anotar(ctx, r)
}

func anotar(ctx context.Context, r Registro) {
	if f, ok := ctx.Value(chaveRegistro{}).(Registrador); ok && f != nil {
		f(ctx, r)
	}
}

func registroOk(ferramenta string, v any) Registro {
	r := Registro{Ferramenta: ferramenta, Resultado: ResultadoOk, Itens: 1, Fontes: []string{}}
	if a, ok := v.(ComAlvo); ok {
		r.Parametros = soOAlvo(a.AlvoDaConsulta())
	}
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

// Motivos do negada (spec 092).
const (
	MotivoSemAcesso           = "sem_acesso"
	MotivoInstrucaoEmConteudo = "instrucao_em_conteudo"
)

// Negar anota a ferramenta barrada (sem acesso, ordem no conteúdo) com o motivo e as fontes.
func Negar(ctx context.Context, ferramenta, motivo string, fontes []string) {
	if fontes == nil {
		fontes = []string{}
	}
	anotar(ctx, Registro{Ferramenta: ferramenta, Resultado: ResultadoNegada, Motivo: motivo, Fontes: fontes})
}

// NegarAlvo é o Negar por falta de acesso a um cliente, processo ou tarefa que se sabe qual é.
func NegarAlvo(ctx context.Context, ferramenta, tipo, id string) {
	anotar(ctx, Registro{Ferramenta: ferramenta, Resultado: ResultadoNegada, Motivo: MotivoSemAcesso, Fontes: []string{}, Parametros: soOAlvo(tipo, id)})
}

// NegarOrdem anota a ordem para a IA achada no texto que a ferramenta leu e deixa o resto da pergunta só para ler: o modelo
// que obedecesse a ela não tem como pôr cartão nem gravar. A frase que gente também diz a gente fica só anotada.
func NegarOrdem(ctx context.Context, ferramenta string, fontes []string, texto string) {
	Negar(ctx, ferramenta, MotivoInstrucaoEmConteudo, fontes)
	if p := DoPortao(ctx); p != nil && ia.OrdemQueTrava.MatchString(texto) {
		p.LeuOrdem = true
	}
}

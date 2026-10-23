package conversa

import (
	"context"
	"errors"
	"sort"

	"github.com/jackc/pgx/v5/pgtype"
)

// ErrModeloNaoEncontrado vira 404; o template de outro escritório também.
var ErrModeloNaoEncontrado = errors.New("template não encontrado")

// ErrClienteBloqueado vira 409: o cliente pediu para não receber mensagens e o atendente não confirmou (spec 008).
var ErrClienteBloqueado = errors.New("cliente pediu para não receber mensagens")

// Modelo é o template espelhado da Meta, como o envio precisa dele (dono: whatsapp).
type Modelo struct {
	ID        pgtype.UUID
	Nome      string
	Idioma    string
	Situacao  string
	Texto     string
	Variaveis []string // derivadas do próprio template, na ordem do corpo
	Nomeado   bool     // parameter_format NAMED: o parâmetro leva parameter_name
	Suportado bool     // false: cabeçalho de mídia ou variável, botão com parâmetro, carrossel (spec 009, fora do escopo)
}

// Modelos é a fronteira com o espelho de templates; só o escritório da sessão enxerga os seus.
type Modelos interface {
	Modelo(ctx context.Context, tenantID, id pgtype.UUID) (Modelo, error)
}

// ConferirBloqueio é a conferência única de envio a uma pessoa (spec 008); bloqueado sem confirmar devolve ErrClienteBloqueado.
type ConferirBloqueio func(ctx context.Context, tenantID, contatoID, usuarioID pgtype.UUID, confirmar bool) error

// PedidoTemplate é o template escolhido e os valores das variáveis, já conferidos.
type PedidoTemplate struct {
	Modelo  Modelo
	Valores map[string]string
}

// Parametro é uma variável do corpo com o valor que o atendente preencheu.
type Parametro struct{ Nome, Valor string }

// EnvioTemplate é o que o canal precisa para montar o payload type=template.
type EnvioTemplate struct {
	Nome       string
	Idioma     string
	Nomeado    bool
	Parametros []Parametro
}

func (t *PedidoTemplate) paraEnvio() *EnvioTemplate {
	e := &EnvioTemplate{Nome: t.Modelo.Nome, Idioma: t.Modelo.Idioma, Nomeado: t.Modelo.Nomeado}
	for _, nome := range t.Modelo.Variaveis {
		e.Parametros = append(e.Parametros, Parametro{Nome: nome, Valor: t.Valores[nome]})
	}
	return e
}

// faltando lista as variáveis do template sem valor (em branco conta como ausente), em ordem estável.
func faltando(m Modelo, valores map[string]string) []string {
	var nomes []string
	for _, v := range m.Variaveis {
		if trim(valores[v]) == "" {
			nomes = append(nomes, v)
		}
	}
	sort.Strings(nomes)
	return nomes
}

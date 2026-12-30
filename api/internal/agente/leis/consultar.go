package leis

import (
	"context"
	"fmt"
	"maps"
	"regexp"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
)

// Onde é o que a direção lê no lugar do tribunal na consulta à lei (spec 116, item 14).
const Onde = "leis"

// Servidor é o leis-mcp; *mcp.Cliente cumpre.
type Servidor interface {
	Chamar(ctx context.Context, ferramenta string, args map[string]any) (string, error)
}

// Tarjar devolve o texto como ele pode ficar no registro: sem nome de gente do escritório nem documento.
type Tarjar func(ctx context.Context, tenant pgtype.UUID, texto string) string

// ComTarja liga a limpeza do que o modelo escreve na consulta; sem ela, só a referência à norma vai para o registro.
func (a *Agente) ComTarja(t Tarjar) *Agente { a.tarjar = t; return a }

// Chamada é uma ida ao servidor: Nome é a ferramenta do Caco e NoServidor, a dele.
type Chamada struct {
	Nome, NoServidor string
	Args             map[string]any
}

// Consultar chama o servidor de leis e deixa no registro do pedido o que saiu e quanto levou (spec 116, item 14), como na de julgado; a
// norma que ele não entendeu vai mais uma vez. O modelo pode pôr no texto o nome do cliente: o registro fica com o texto tarjado.
func Consultar(ctx context.Context, s Servidor, tarjar Tarjar, tenant pgtype.UUID, c Chamada) (string, error) {
	inicio := time.Now()
	texto, err := s.Chamar(ctx, c.NoServidor, c.Args)
	if corrigirNorma(c.Args, err) {
		texto, err = s.Chamar(ctx, c.NoServidor, c.Args)
	}
	saiu := maps.Clone(c.Args)
	for campo, v := range saiu {
		if escrito, ok := v.(string); ok && !rePublico.MatchString(strings.TrimSpace(escrito)) {
			saiu[campo] = semDado(ctx, tarjar, tenant, escrito)
		}
	}
	equipe.AnotarEnvio(ctx, c.Nome, equipe.Envio{Ferramenta: c.NoServidor, Argumentos: saiu, DurMs: new(time.Since(inicio).Milliseconds()),
		Vazia: err == nil && strings.TrimSpace(texto) == ""}, err)
	return texto, err
}

// rePublico é a norma, o número dela ou o do dispositivo sozinhos: ali não cabe nome nem documento.
var rePublico = regexp.MustCompile(`(?i)^(?:` + normaPeloNome + `|(?:` + especieDaNorma + `)?(?:\d{1,3}|\d{1,2}\.?\d{3})(?:/\d{2,4})?[ºª°]?(?:-[a-z])?|` +
	`(?:xc|xl|l?x{0,3})(?:ix|iv|v?i{0,3})|[a-z]|caput|[uú]nico)$`)

func semDado(ctx context.Context, tarjar Tarjar, tenant pgtype.UUID, texto string) string {
	if tarjar == nil {
		return ""
	}
	return tarjar(ctx, tenant, texto)
}

// ParaADirecao diz numa linha o que a consulta registrada procurou, na ordem em que se lê a lei.
func ParaADirecao(e equipe.Envio) string {
	var saiu []string
	for _, c := range [...]struct{ campo, rotulo string }{{"referencia", ""}, {"numero", "nº "}, {"ano", "ano "}, {"norma", ""}, {"artigo", "art. "},
		{"paragrafo", "§ "}, {"inciso", "inciso "}, {"alinea", "alínea "}, {"consulta", ""}} {
		if v := e.Argumentos[c.campo]; v != nil && v != "" {
			saiu = append(saiu, c.rotulo+fmt.Sprint(v))
		}
	}
	return strings.Join(saiu, ", ")
}

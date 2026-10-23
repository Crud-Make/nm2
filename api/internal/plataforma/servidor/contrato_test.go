package servidor

import (
	"net/http"
	"os"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"

	"github.com/Crud-Make/nm2/api/internal/instagram"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/whatsapp"
)

// operacao é uma operação do contrato com os campos do Endpoint Inventory (AGENTS.md).
type operacao struct {
	Metodo       string
	Caminho      string
	Auth         string    `yaml:"x-auth"`
	Papel        string    `yaml:"x-papel"`
	Tenant       string    `yaml:"x-tenant"`
	Limites      *limites  `yaml:"x-limites"`
	Externos     *[]string `yaml:"x-externos"`
	Agente       yaml.Node `yaml:"x-agente"`
	AgenteMotivo string    `yaml:"x-agente-motivo"`
}

type limites struct {
	RateLimit string `yaml:"rate-limit"`
	CorpoMax  *int   `yaml:"corpo-max"` // bytes; 0 = sem corpo
}

type ferramentaAgente struct {
	Ferramenta string `yaml:"ferramenta"`
	Autonomia  string `yaml:"autonomia"`
	Descricao  string `yaml:"descricao"`
	Evento     string `yaml:"evento"`
}

var metodosHTTP = map[string]bool{"get": true, "post": true, "put": true, "patch": true, "delete": true}

// lerContrato devolve as operações de contrato/openapi.yaml, uma por método e caminho.
func lerContrato(t *testing.T) []operacao {
	t.Helper()
	bruto, err := os.ReadFile("../../../../contrato/openapi.yaml")
	if err != nil {
		t.Fatalf("ler o contrato: %v", err)
	}
	var doc struct {
		Paths map[string]map[string]yaml.Node `yaml:"paths"`
	}
	if err := yaml.Unmarshal(bruto, &doc); err != nil {
		t.Fatalf("contrato não é YAML válido: %v", err)
	}
	var ops []operacao
	for caminho, itens := range doc.Paths {
		for metodo, no := range itens {
			if !metodosHTTP[metodo] {
				continue // parameters, summary e afins não são operação
			}
			op := operacao{Metodo: strings.ToUpper(metodo), Caminho: caminho}
			if err := no.Decode(&op); err != nil {
				t.Fatalf("%s %s: %v", op.Metodo, caminho, err)
			}
			ops = append(ops, op)
		}
	}
	return ops
}

// rotasDosModulos são as rotas de todos os módulos, montados sem banco: só a lista é lida aqui.
func rotasDosModulos() []rota.Rota {
	segredo := []byte("segredo-do-gate")
	return append(whatsapp.New(nil, nil, segredo).Rotas(), instagram.New(nil, nil, segredo, nil).Rotas()...)
}

func rotasRegistradas() []rota.Rota {
	return append(rotas(bancoFalso{}, "dev"), rotasDosModulos()...)
}

func TestInventarioBateComRouter(t *testing.T) {
	noContrato := map[string]bool{}
	for _, op := range lerContrato(t) {
		noContrato[op.Metodo+" "+op.Caminho] = true
	}
	noRouter := map[string]bool{}
	for _, r := range rotasRegistradas() {
		chave := r.Metodo + " " + r.Caminho
		noRouter[chave] = true
		if !noContrato[chave] {
			t.Errorf("%s está no router e falta no contrato/openapi.yaml", chave)
		}
	}
	for chave := range noContrato {
		if !noRouter[chave] {
			t.Errorf("%s está no contrato e não existe no router", chave)
		}
	}
}

func TestInventarioCamposObrigatorios(t *testing.T) {
	validos := map[string]map[string]bool{
		"x-auth":   {"sessao": true, "assinatura-meta": true, "publico": true},
		"x-papel":  {"atendente": true, "admin": true, "nenhum": true},
		"x-tenant": {"sessao": true, "token-url": true, "corpo-assinado": true, "nenhum": true},
	}
	for _, op := range lerContrato(t) {
		nome := op.Metodo + " " + op.Caminho
		for campo, valor := range map[string]string{"x-auth": op.Auth, "x-papel": op.Papel, "x-tenant": op.Tenant} {
			if !validos[campo][valor] {
				t.Errorf("%s: %s inválido ou ausente (%q)", nome, campo, valor)
			}
		}
		if op.Limites == nil || op.Limites.RateLimit == "" || op.Limites.CorpoMax == nil {
			t.Errorf("%s: x-limites precisa de rate-limit e corpo-max", nome)
		}
		if op.Externos == nil {
			t.Errorf("%s: x-externos ausente (use [] quando não chama ninguém)", nome)
		}
		conferirAgente(t, nome, op)
	}
}

// conferirAgente aplica a decisão 007: toda rota é ferramenta do agente ou diz por que não é.
func conferirAgente(t *testing.T, nome string, op operacao) {
	t.Helper()
	switch op.Agente.Kind {
	case yaml.ScalarNode:
		if op.Agente.Value != "nao" || op.AgenteMotivo == "" {
			t.Errorf("%s: x-agente escalar só pode ser nao, com x-agente-motivo", nome)
		}
	case yaml.MappingNode:
		var f ferramentaAgente
		if err := op.Agente.Decode(&f); err != nil {
			t.Errorf("%s: x-agente: %v", nome, err)
			return
		}
		autonomias := map[string]bool{"sugerir": true, "com-aprovacao": true, "executar": true}
		if f.Ferramenta == "" || f.Descricao == "" || !autonomias[f.Autonomia] {
			t.Errorf("%s: x-agente precisa de ferramenta, descricao e autonomia (sugerir · com-aprovacao · executar)", nome)
		}
		if op.Metodo != http.MethodGet && f.Evento == "" {
			t.Errorf("%s: comando que muda estado declara o evento que publica (decisão 007)", nome)
		}
	default:
		t.Errorf("%s: x-agente ausente (decisão 007)", nome)
	}
}

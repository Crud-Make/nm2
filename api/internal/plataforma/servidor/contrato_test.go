package servidor

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"os"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.yaml.in/yaml/v3"

	"github.com/Crud-Make/nm2/api/internal/agenda"
	"github.com/Crud-Make/nm2/api/internal/agenda/google"
	"github.com/Crud-Make/nm2/api/internal/contato"
	"github.com/Crud-Make/nm2/api/internal/conversa"
	"github.com/Crud-Make/nm2/api/internal/midia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/cifra"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/plataforma/temporeal"
	"github.com/Crud-Make/nm2/api/internal/usuario"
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
	Corpo        struct {
		Content map[string]struct {
			Example any `yaml:"example"`
		} `yaml:"content"`
	} `yaml:"requestBody"`
}

// exemplo é o corpo JSON de exemplo do contrato, que o gate usa na rajada.
func (op operacao) exemplo(t *testing.T) []byte {
	t.Helper()
	ex := op.Corpo.Content["application/json"].Example
	if ex == nil {
		return nil
	}
	corpo, err := json.Marshal(ex)
	if err != nil {
		t.Fatalf("%s %s: exemplo do corpo: %v", op.Metodo, op.Caminho, err)
	}
	return corpo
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

// baseDoGate são as peças que mais de um rotas_<modulo>_test.go usa; sem banco (nil), só a lista e os ataques sem
// consulta valem. Sem enviadores nem Meta, Google ou Microsoft: nenhum ataque do gate sai da máquina.
type baseDoGate struct {
	pool      *pgxpool.Pool
	usuarios  *usuario.Modulo
	midias    *midia.Modulo
	conversas *conversa.Modulo
	cifra     *cifra.Cifra
	chaveCPF  contato.ChaveCPF
	agenda    *agenda.Modulo
	wa        *whatsapp.Envio
	templates *whatsapp.Templates
	hub       *temporeal.Hub
}

// registroDoGate espelha o registro de api/cmd/nm (decisão 020): cada rotas_<modulo>_test.go registra no init.
var registroDoGate []func(t *testing.T, b baseDoGate) []rota.Rota

func registrar(f func(t *testing.T, b baseDoGate) []rota.Rota) {
	registroDoGate = append(registroDoGate, f)
}

// rotasDosModulos são as rotas de todos os módulos, na ordem que for: o mux casa por método e caminho.
func rotasDosModulos(t *testing.T, pool *pgxpool.Pool) []rota.Rota {
	t.Helper()
	b := montarBaseDoGate(t, pool)
	var todas []rota.Rota
	for _, montar := range registroDoGate {
		todas = append(todas, montar(t, b)...)
	}
	return todas
}

func montarBaseDoGate(t *testing.T, pool *pgxpool.Pool) baseDoGate {
	t.Helper()
	b := baseDoGate{pool: pool, usuarios: usuario.New(pool)}
	var err error
	if b.midias, err = midia.New(pool, midia.Config{Dir: t.TempDir(), ChaveURL: bytes.Repeat([]byte("k"), 32), URLPublica: "https://gate.invalid"}); err != nil {
		t.Fatal(err)
	}
	b.conversas = conversa.New(pool, b.midias)
	if b.chaveCPF, err = contato.NovaChaveCPF(base64.StdEncoding.EncodeToString(bytes.Repeat([]byte("c"), 32))); err != nil {
		t.Fatal(err)
	}
	if b.cifra, err = cifra.New(base64.StdEncoding.EncodeToString(bytes.Repeat([]byte("k"), 32))); err != nil {
		t.Fatal(err)
	}
	if b.agenda, err = agenda.New(pool, b.cifra, googleDoGate{}, []byte("chave-do-gate")); err != nil {
		t.Fatal(err)
	}
	b.wa = whatsapp.NovoEnvio(pool, b.cifra, http.DefaultClient, "https://gate.invalid")
	b.templates = whatsapp.NovoTemplates(pool, b.wa)
	// Sem Rodar: o hub não conecta no banco; o gate só confere sessão e limite antes de o stream abrir.
	if b.hub, err = temporeal.New("postgres://gate.invalid/nm"); err != nil {
		t.Fatal(err)
	}
	return b
}

func rotasRegistradas(t *testing.T) []rota.Rota {
	return append(rotas(bancoFalso{}, "dev"), rotasDosModulos(t, nil)...)
}

func TestInventarioBateComRouter(t *testing.T) {
	noContrato := map[string]bool{}
	for _, op := range lerContrato(t) {
		noContrato[op.Metodo+" "+op.Caminho] = true
	}
	noRouter := map[string]bool{}
	for _, r := range rotasRegistradas(t) {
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
		"x-auth":   {"sessao": true, "assinatura-meta": true, "publico": true, "chave-canal": true},
		"x-papel":  {"atendente": true, "gestor": true, "admin": true, "nenhum": true, "dono_plataforma": true},
		"x-tenant": {"sessao": true, "token-url": true, "corpo-assinado": true, "nenhum": true, "chave-canal": true},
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

// googleDoGate é o Google fora do ar: nenhum ataque do gate chega ao Google de verdade.
type googleDoGate struct{}

func (googleDoGate) URLAutorizacao(string) string { return "https://google.invalid/auth" }

func (googleDoGate) Trocar(context.Context, string) ([]byte, error) {
	return nil, google.ErrIndisponivel
}

func (googleDoGate) Agenda(context.Context, []byte) (agenda.Calendario, error) {
	return nil, google.ErrIndisponivel
}

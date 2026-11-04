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

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.yaml.in/yaml/v3"

	"github.com/Crud-Make/nm2/api/internal/agenda"
	"github.com/Crud-Make/nm2/api/internal/agenda/google"
	"github.com/Crud-Make/nm2/api/internal/agente"
	"github.com/Crud-Make/nm2/api/internal/audiencia"
	"github.com/Crud-Make/nm2/api/internal/automacao"
	"github.com/Crud-Make/nm2/api/internal/automacao/acao"
	"github.com/Crud-Make/nm2/api/internal/aviso"
	"github.com/Crud-Make/nm2/api/internal/bi"
	"github.com/Crud-Make/nm2/api/internal/calculo"
	"github.com/Crud-Make/nm2/api/internal/captacao"
	"github.com/Crud-Make/nm2/api/internal/captacao/webhook"
	"github.com/Crud-Make/nm2/api/internal/chat"
	"github.com/Crud-Make/nm2/api/internal/conexao"
	"github.com/Crud-Make/nm2/api/internal/conhecimento"
	"github.com/Crud-Make/nm2/api/internal/contato"
	"github.com/Crud-Make/nm2/api/internal/controladoria"
	"github.com/Crud-Make/nm2/api/internal/conversa"
	"github.com/Crud-Make/nm2/api/internal/financeiro"
	"github.com/Crud-Make/nm2/api/internal/funil"
	"github.com/Crud-Make/nm2/api/internal/instagram"
	"github.com/Crud-Make/nm2/api/internal/marketing"
	"github.com/Crud-Make/nm2/api/internal/midia"
	"github.com/Crud-Make/nm2/api/internal/minutas"
	"github.com/Crud-Make/nm2/api/internal/orquestrador"
	"github.com/Crud-Make/nm2/api/internal/painel"
	"github.com/Crud-Make/nm2/api/internal/plataforma/chaves"
	"github.com/Crud-Make/nm2/api/internal/plataforma/cifra"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/plataforma/temporeal"
	"github.com/Crud-Make/nm2/api/internal/processo"
	"github.com/Crud-Make/nm2/api/internal/producao"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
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

// rotasDoJuridico são as rotas dos módulos do Jurídico que só precisam do validador e do pool.
func rotasDoJuridico(usuarios *usuario.Modulo, pool *pgxpool.Pool) []rota.Rota {
	todas := controladoria.Rotas(usuarios.Validador(), pool, usuarios.Nomes)
	todas = append(todas, controladoria.RotasAnexos(usuarios.Validador(), pool, nil)...)
	todas = append(todas, producao.Rotas(usuarios.Validador(), pool, usuarios.Nomes)...)
	todas = append(todas, (&producao.IAJuridica{}).Rotas(usuarios.Validador())...)
	todas = append(todas, producao.RotasLegislacao(usuarios.Validador(), pool, producao.NovoFundamentador(pool, nil, producao.Teto{}), nil)...)
	todas = append(todas, audiencia.Rotas(usuarios.Validador(), pool)...)
	todas = append(todas, tarefa.Rotas(usuarios.Validador(), pool, tarefa.Donos{Nomes: usuarios.Nomes})...)
	todas = append(todas, processo.RotasConsulta(usuarios.Validador(), pool)...)
	return append(todas, calculo.Rotas(usuarios.Validador(), pool)...)
}

// rotasDoEmpresarial são as rotas dos módulos do Empresarial (specs 036 a 041), à parte para rotasDosModulos caber
// no limite de tamanho de função conforme os módulos chegam.
func rotasDoEmpresarial(usuarios *usuario.Modulo, pool *pgxpool.Pool) []rota.Rota {
	todas := financeiro.Rotas(usuarios.Validador(), pool)
	todas = append(todas, funil.Rotas(usuarios.Validador(), pool)...)
	todas = append(todas, funil.RotasParecer(usuarios.Validador(), funil.NovoParecerista(pool, nil, funil.Teto{}, nil))...)
	todas = append(todas, marketing.Rotas(usuarios.Validador(), pool)...)
	todas = append(todas, painel.Rotas(usuarios.Validador(), pool, usuarios.Nomes)...)
	todas = append(todas, painel.RotasLembretes(usuarios.Validador(), pool)...)
	return append(todas, chat.Rotas(usuarios.Validador(), pool, usuarios.Nomes)...)
}

// rotasDosModulos são as rotas de todos os módulos; sem banco (nil), só a lista e os ataques sem consulta valem.
// Sem enviadores: nenhum ataque do gate chega a chamar a Meta.
func rotasDosModulos(t *testing.T, pool *pgxpool.Pool) []rota.Rota {
	t.Helper()
	segredo := []byte("segredo-do-gate")
	todas := append(whatsapp.New(pool, nil, segredo).Rotas(), instagram.New(pool, nil, segredo, nil).Rotas()...)
	usuarios := usuario.New(pool)
	todas = append(todas, usuarios.Rotas()...)
	midias, err := midia.New(pool, midia.Config{Dir: t.TempDir(), ChaveURL: bytes.Repeat([]byte("k"), 32), URLPublica: "https://gate.invalid"})
	if err != nil {
		t.Fatal(err)
	}
	conversas := conversa.New(pool, midias)
	todas = append(todas, conversas.RotasCaixa(usuarios.Validador(), usuarios.Nomes)...)
	todas = append(todas, conversas.RotasEnvio(usuarios.Validador(), nil)...)
	todas = append(todas, processo.Rotas(usuarios.Validador(), pool, nil)...)
	todas = append(todas, contato.Rotas(usuarios.Validador(), pool)...)
	todas = append(todas, rotasDoJuridico(usuarios, pool)...)
	chaveCPF, err := contato.NovaChaveCPF(base64.StdEncoding.EncodeToString(bytes.Repeat([]byte("c"), 32)))
	if err != nil {
		t.Fatal(err)
	}
	todas = append(todas, contato.RotasCPF(usuarios.Validador(), pool, chaveCPF)...)
	todas = append(todas, conversa.RotasCPF(usuarios.Validador(), pool, chaveCPF)...)
	todas = append(todas, rotasDoEmpresarial(usuarios, pool)...)

	todas = append(todas, midias.Rotas(usuarios.Validador())...)
	c, err := cifra.New(base64.StdEncoding.EncodeToString(bytes.Repeat([]byte("k"), 32)))
	if err != nil {
		t.Fatal(err)
	}
	ag, err := agenda.New(pool, c, googleDoGate{}, []byte("chave-do-gate"))
	if err != nil {
		t.Fatal(err)
	}
	todas = append(todas, ag.Rotas(usuarios.Validador())...)
	// Sem Meta nem Microsoft: o gate não chega a conferir token nem a abrir login.
	wa := whatsapp.NovoEnvio(pool, c, http.DefaultClient, "https://gate.invalid")
	templates := whatsapp.NovoTemplates(pool, wa)
	todas = append(todas, templates.Rotas(usuarios.Validador())...)
	todas = append(todas, wa.Rotas(usuarios.Validador())...)
	todas = append(todas, conversas.RotasEnvioTemplate(usuarios.Validador(), templates)...)
	cx := conexao.New(conexao.Dependencias{
		WhatsApp:  wa,
		Instagram: instagram.NovoEnvio(pool, c, http.DefaultClient, "https://gate.invalid"),
		Conversas: conversas, Email: processo.New(pool, c, nil), Agenda: ag,
	})
	todas = append(todas, cx.Rotas(usuarios.Validador())...)
	// Sem Rodar: o hub não conecta no banco; o gate só confere sessão e limite antes de o stream abrir.
	hub, err := temporeal.New("postgres://gate.invalid/nm")
	if err != nil {
		t.Fatal(err)
	}
	todas = append(append(todas, hub.Rotas(t.Context(), usuarios.Validador())...), chat.RotasPainel(usuarios.Validador(), pool, usuarios.Nomes, usuarios.IDsDaEquipe, hub)...)
	todas = append(todas, aviso.Rotas(usuarios.Validador(), pool)...)
	todas = append(todas, orquestrador.New(pool, conversas).Rotas(usuarios.Validador())...)
	todas = append(todas, chaves.New(pool, c, nil, http.DefaultClient).Rotas(usuarios.Validador())...)
	todas = append(todas, webhook.New(pool, c, nil).Rotas(usuarios.Validador())...)
	automacoes, err := automacao.New(pool, acao.New(pool, conversas), usuarios.Nomes)
	if err != nil {
		t.Fatal(err)
	}
	todas = append(todas, automacoes.Rotas(usuarios.Validador())...)
	agentes := agente.New(agente.Montagem{Pool: pool, TemChaveIA: func(context.Context) bool { return true }, CanalConectado: semCanal, Nomes: usuarios.Nomes})
	todas = append(todas, agentes.Rotas(usuarios.Validador())...)
	todas = append(todas, agentes.RotasRetorno(usuarios.Validador(), nil)...)
	todas = append(todas, agentes.RotasConsultaEquipe(usuarios.Validador(), nil)...)
	todas = append(todas, agentes.RotasConsultaAgente(usuarios.Validador())...)
	arquivos, err := minutas.NovoArquivos(pool, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	todas = append(todas, minutas.New(pool, nil, arquivos).Rotas(usuarios.Validador())...)
	todas = append(todas, arquivos.Rotas(usuarios.Validador(), nil)...)
	base, err := conhecimento.New(pool, nil, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	todas = append(todas, append(base.Rotas(usuarios.Validador()), biDoGate(pool).Rotas(usuarios.Validador())...)...)
	todas = append(todas, rotasRecrutamento(t, pool, c, usuarios.Validador())...)
	todas = append(todas, rotasLigacao(t, pool, c, usuarios.Validador())...)
	todas = append(todas, rotasPautas(t, pool, c, usuarios.Validador())...)
	return append(todas, captacao.New(pool, c, "https://gate.invalid", nil).Rotas(usuarios.Validador())...)
}

// biDoGate tem o teto estourado: a leitura do BI nunca chega ao provedor no gate.
func biDoGate(pool *pgxpool.Pool) *bi.Modulo {
	return bi.New(pool, nil, bi.Teto{Estourado: func(context.Context, pgtype.UUID) bool { return true }})
}

// semCanal: o gate não conecta WhatsApp nem Instagram.
func semCanal(context.Context, pgtype.UUID) (bool, error) { return false, nil }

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
		"x-auth":   {"sessao": true, "assinatura-meta": true, "publico": true},
		"x-papel":  {"atendente": true, "admin": true, "nenhum": true, "dono_plataforma": true},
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

// googleDoGate é o Google fora do ar: nenhum ataque do gate chega ao Google de verdade.
type googleDoGate struct{}

func (googleDoGate) URLAutorizacao(string) string { return "https://google.invalid/auth" }

func (googleDoGate) Trocar(context.Context, string) ([]byte, error) {
	return nil, google.ErrIndisponivel
}

func (googleDoGate) Agenda(context.Context, []byte) (agenda.Calendario, error) {
	return nil, google.ErrIndisponivel
}

package agente

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.yaml.in/yaml/v3"

	"github.com/Crud-Make/nm2/back/internal/agenda"
	"github.com/Crud-Make/nm2/back/internal/agenda/google"
	"github.com/Crud-Make/nm2/back/internal/conversa"
	"github.com/Crud-Make/nm2/back/internal/plataforma/cifra"
	"github.com/Crud-Make/nm2/back/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/back/internal/plataforma/ia/iateste"
	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
)

// Decisão 007: a ferramenta do turno é a rota do contrato, com o mesmo nome, a mesma descrição e autonomia executar.
func TestFerramentas_BatemComOContrato(t *testing.T) {
	bruto, err := os.ReadFile("../../../contrato/openapi.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Paths map[string]map[string]yaml.Node `yaml:"paths"`
	}
	if err := yaml.Unmarshal(bruto, &doc); err != nil {
		t.Fatal(err)
	}
	type xAgente struct{ Ferramenta, Autonomia, Descricao string }
	doContrato := map[string]xAgente{}
	for _, itens := range doc.Paths {
		for _, no := range itens {
			var op struct {
				Agente yaml.Node `yaml:"x-agente"`
			}
			if no.Kind != yaml.MappingNode || no.Decode(&op) != nil || op.Agente.Kind != yaml.MappingNode {
				continue
			}
			var x xAgente
			if err := op.Agente.Decode(&x); err != nil {
				t.Fatal(err)
			}
			doContrato[x.Ferramenta] = x
		}
	}
	for _, f := range append(ferramentas, consultarConhecimento, trocarDeAgente) {
		x, ok := doContrato[f.Nome]
		if !ok || x.Descricao != f.Descricao || x.Autonomia != "executar" {
			t.Errorf("%s: contrato = %+v, turno = %q", f.Nome, x, f.Descricao)
		}
	}
}

// Cenário 16: o modelo passa com o motivo dele; o aviso sai antes.
func TestTurno_ModeloPassaAoHumano(t *testing.T) {
	chamada := ia.Chamada{ID: "1", Nome: ferramentaHumano, Entrada: json.RawMessage(`{"motivo":"Caso novo com prazo correndo"}`)}
	c := novoCenario(t, iateste.Chamadas(chamada))
	conv := c.receber(t, "5511900000020", "tenho uma dúvida sobre o meu caso")
	if err := c.rodar(t, conv, 1); err != nil {
		t.Fatal(err)
	}
	if at, motivo := c.atendimento(t, conv); at != "aguardando_humano" || motivo != "Caso novo com prazo correndo" {
		t.Errorf("atendimento = %s (%s)", at, motivo)
	}
	if len(c.meta.enviados()) != 1 {
		t.Errorf("enviados = %q, quero o aviso", c.meta.enviados())
	}
	var avisoAntes bool
	err := c.pool.QueryRow(t.Context(), `SELECT (SELECT max(m.criada_em) FROM mensagens m WHERE m.tenant_id = $1
		AND m.conversa_id = $2 AND m.direcao = 'saida' AND m.autor = 'ia') < cv.aguardando_desde
		FROM conversas cv WHERE cv.tenant_id = $1 AND cv.id = $2`, c.tenant, conv).Scan(&avisoAntes)
	if err != nil || !avisoAntes {
		t.Errorf("aviso antes da passagem = %v, %v; a ordem é avisar e depois passar", avisoAntes, err)
	}
}

// googleLivre é a agenda do Google no teste: tudo livre, e o evento criado volta com o horário pedido.
type googleLivre struct{}

func (googleLivre) URLAutorizacao(string) string                   { return "" }
func (googleLivre) Trocar(context.Context, string) ([]byte, error) { return nil, nil }
func (googleLivre) Agenda(context.Context, []byte) (agenda.Calendario, error) {
	return googleLivre{}, nil
}
func (googleLivre) Calendarios(context.Context) ([]google.Calendario, error) { return nil, nil }
func (googleLivre) Livres(context.Context, string, time.Time, time.Time) ([]google.Bloco, error) {
	return nil, nil
}
func (googleLivre) CriarEvento(_ context.Context, _, chave string, e google.NovoEvento) (google.Evento, error) {
	return google.Evento{ID: chave, Inicio: e.Inicio, Fim: e.Fim}, nil
}
func (googleLivre) Evento(context.Context, string, string) (google.Evento, error) {
	return google.Evento{}, nil
}
func (googleLivre) ApagarEvento(context.Context, string, string) error { return nil }

// conectarAgenda liga a agenda do escritório do cenário a um Google falso.
func (c *cenario) conectarAgenda(t *testing.T) {
	t.Helper()
	chave := make([]byte, 32)
	if _, err := rand.Read(chave); err != nil {
		t.Fatal(err)
	}
	ci, err := cifra.New(base64.StdEncoding.EncodeToString(chave))
	if err != nil {
		t.Fatal(err)
	}
	token, err := ci.Cifrar([]byte("token"), c.tenant.Bytes[:])
	if err != nil {
		t.Fatal(err)
	}
	c.exec(t, `WITH u AS (INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
		VALUES ($1, 'admin-' || uuidv7() || '@teste.local', 'Ana', 'admin', 'x') RETURNING tenant_id, id)
		INSERT INTO agendas_google (tenant_id, token_cifrado, status, conectada_por) SELECT tenant_id, $2, 'conectada', id FROM u`,
		c.tenant, token)
	if c.turno.Agenda, err = agenda.New(c.pool, ci, googleLivre{}, chave); err != nil {
		t.Fatal(err)
	}
}

// Cenário 8: o modelo lê os horários livres e marca o primeiro.
func TestTurno_LeHorariosEMarcaReuniao(t *testing.T) {
	c := novoCenario(t)
	c.conectarAgenda(t)
	conv := c.receber(t, "5511900000021", "quero marcar uma reunião")
	var marcado time.Time
	c.turno.Modelo = &agendaRoteiro{marcado: &marcado}
	if err := c.rodar(t, conv, 1); err != nil {
		t.Fatal(err)
	}
	var reunioes int
	err := c.pool.QueryRow(t.Context(), `SELECT count(*) FROM reunioes WHERE tenant_id = $1 AND conversa_id = $2
		AND inicio = $3 AND status = 'marcada'`, c.tenant, conv, marcado).Scan(&reunioes)
	if err != nil || reunioes != 1 {
		t.Errorf("reuniões marcadas = %d, %v", reunioes, err)
	}
}

// agendaRoteiro chama ler_horarios_livres, marca o primeiro horário que veio e encerra.
type agendaRoteiro struct {
	passo   int
	marcado *time.Time
}

func (a *agendaRoteiro) Conversar(_ context.Context, p ia.Pedido) (ia.Resposta, error) {
	a.passo++
	switch a.passo {
	case 1:
		return ia.Resposta{Chamadas: []ia.Chamada{{ID: "h", Nome: ferramentaHorarios, Entrada: json.RawMessage(`{}`)}}}, nil
	case 2:
		var livres []agenda.Horario
		ultima := p.Mensagens[len(p.Mensagens)-1]
		if err := json.Unmarshal([]byte(ultima.Resultados[0].Conteudo), &livres); err != nil || len(livres) == 0 {
			return ia.Resposta{}, fmt.Errorf("horários = %q: %w", ultima.Resultados[0].Conteudo, err)
		}
		*a.marcado = livres[0].Inicio
		entrada := fmt.Sprintf(`{"inicio":%q}`, livres[0].Inicio.Format(time.RFC3339))
		return ia.Resposta{Chamadas: []ia.Chamada{{ID: "m", Nome: ferramentaMarcar, Entrada: json.RawMessage(entrada)}}}, nil
	case 3:
		return ia.Resposta{Chamadas: []ia.Chamada{enviarTexto("r", "Reunião marcada!")}}, nil
	}
	return ia.Resposta{}, nil
}

// eco responde uma vez a cada turno e encerra: serve a turnos simultâneos sem roteiro na ordem.
type eco struct{}

func (eco) Conversar(_ context.Context, p ia.Pedido) (ia.Resposta, error) {
	if len(p.Mensagens[len(p.Mensagens)-1].Resultados) > 0 {
		return ia.Resposta{}, nil
	}
	return ia.Resposta{Chamadas: []ia.Chamada{enviarTexto("1", "Olá!")}}, nil
}

// Pool pequeno (o Xavi tem 4 conexões): 4 turnos ao mesmo tempo num pool de 2 terminam sem esgotar.
func TestTurno_PoolPequenoNaoTrava(t *testing.T) {
	c := novoCenario(t)
	cfg, err := pgxpool.ParseConfig(testebanco.URL(t))
	if err != nil {
		t.Fatal(err)
	}
	cfg.MaxConns = 2
	pequeno, err := pgxpool.NewWithConfig(t.Context(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pequeno.Close)
	conversas := conversa.New(pequeno, nil)
	conversas.RotasEnvio(nil, map[string]conversa.Enviador{"whatsapp": c.meta})
	c.turno = NewTurno(Dependencias{Pool: pequeno, Modelo: eco{}, Conversas: conversas})
	c.turno.vetos = NewVetos(classificador{semVeto})
	convs := make([]string, 4)
	for i := range convs {
		convs[i] = fmt.Sprintf("55119000001%02d", i)
	}
	ctx, cancelar := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancelar()
	erros := make([]error, len(convs))
	var wg sync.WaitGroup
	for i, cliente := range convs {
		conv := c.receber(t, cliente, "oi")
		wg.Go(func() { erros[i] = c.rodarCom(ctx, conv) })
	}
	wg.Wait()
	for _, err := range erros {
		if err != nil {
			t.Fatal(err)
		}
	}
	if n := len(c.meta.enviados()); n != len(convs) {
		t.Errorf("enviados = %d, quero uma resposta por conversa", n)
	}
}

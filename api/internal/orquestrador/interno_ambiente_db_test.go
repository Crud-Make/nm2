package orquestrador

import (
	"context"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/chat"
	"github.com/Crud-Make/nm2/api/internal/controladoria"
	"github.com/Crud-Make/nm2/api/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia/iateste"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
	"github.com/Crud-Make/nm2/api/internal/usuario"
)

// agenteFalso é um agente de domínio roteirizado que conta as chamadas.
type agenteFalso struct {
	mu       sync.Mutex
	resposta equipe.Resposta
	erro     error
	pedidos  []equipe.Pedido
}

func (f *agenteFalso) ResponderEquipe(_ context.Context, p equipe.Pedido) (equipe.Resposta, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.pedidos = append(f.pedidos, p)
	return f.resposta, f.erro
}

func (f *agenteFalso) chamadas() int { f.mu.Lock(); defer f.mu.Unlock(); return len(f.pedidos) }

type tetoFalso struct {
	mu        sync.Mutex
	estourado bool
	somado    float64
}

// equipeInterna é um escritório com duas pessoas e a conversa do agente da primeira, com uma pergunta.
type equipeInterna struct {
	tenant, usuario, outro, conversa, mensagem pgtype.UUID
}

type ambiente struct{ pool *pgxpool.Pool }

func (a ambiente) scan(t *testing.T, sql string, destino any, args ...any) {
	t.Helper()
	if err := a.pool.QueryRow(t.Context(), sql, args...).Scan(destino); err != nil {
		t.Fatalf("%s: %v", sql, err)
	}
}

func (a ambiente) contar(t *testing.T, sql string, args ...any) int {
	t.Helper()
	var n int
	a.scan(t, sql, &n, args...)
	return n
}

type ambienteInterno struct {
	ambiente
	modelo                       *iateste.Falso
	financeiro, analise, tarefas *agenteFalso
	teto                         *tetoFalso
	n                            *Interno
}

func novoInterno(t *testing.T, roteiro ...iateste.Passo) ambienteInterno {
	t.Helper()
	pool := testebanco.Pool(t)
	a := ambienteInterno{ambiente: ambiente{pool: pool}, modelo: iateste.Novo(roteiro...), financeiro: &agenteFalso{},
		analise: &agenteFalso{}, tarefas: &agenteFalso{}, teto: &tetoFalso{}}
	a.n = NovoInterno(pool, a.modelo, Teto{
		Estourado: func(context.Context, pgtype.UUID) bool { return a.teto.estourado },
		Somar: func(_ context.Context, _ pgtype.UUID, c float64) {
			a.teto.mu.Lock()
			defer a.teto.mu.Unlock()
			a.teto.somado += c
		},
	}, Agentes{Financeiro: a.financeiro, Analise: a.analise, Tarefas: a.tarefas}, pessoasDoTeste(pool))
	return a
}

func pessoasDoTeste(pool *pgxpool.Pool) Pessoas {
	u := usuario.New(pool)
	return Pessoas{Identidade: u.Identidade, Donos: tarefa.Donos{Nomes: u.Nomes},
		Equipe: func(ctx context.Context, b controladoria.Banco, tenant pgtype.UUID, palavras []string) ([]string, error) {
			return usuario.NomesDeUsuariosComPalavra(ctx, b, tenant, palavras)
		}}
}

func (a ambienteInterno) equipe(t *testing.T) equipeInterna {
	t.Helper()
	var e equipeInterna
	a.scan(t, `INSERT INTO tenants (nome) VALUES ('Escritório 057') RETURNING id`, &e.tenant)
	usuario := `INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
		VALUES ($1, uuidv7()::text || '@t.br', 'Bia', 'atendente', 'x') RETURNING id`
	a.scan(t, usuario, &e.usuario, e.tenant)
	a.scan(t, usuario, &e.outro, e.tenant)
	a.scan(t, `INSERT INTO chat_conversas (tenant_id, tipo, nome, criado_por) VALUES ($1, 'agente', 'Agente da equipe', $2)
		RETURNING id`, &e.conversa, e.tenant, e.usuario)
	a.scan(t, `INSERT INTO chat_participantes (tenant_id, conversa_id, usuario_id) VALUES ($1, $2, $3) RETURNING conversa_id`,
		new(pgtype.UUID), e.tenant, e.conversa, e.usuario)
	a.scan(t, `INSERT INTO chat_mensagens (tenant_id, conversa_id, autor_id, texto) VALUES ($1, $2, $3, 'quanto recebi?')
		RETURNING id`, &e.mensagem, e.tenant, e.conversa, e.usuario)
	return e
}

// perguntar roda o assinante como o Entregador rodaria para a pergunta da pessoa.
func (a ambienteInterno) perguntar(t *testing.T, e equipeInterna) {
	t.Helper()
	var id pgtype.UUID
	a.scan(t, `SELECT uuidv7()`, &id)
	if err := a.n.Responder(t.Context(), recebidoDe(e, id)); err != nil {
		t.Fatal(err)
	}
}

func recebidoDe(e equipeInterna, id pgtype.UUID) eventos.Recebido {
	return eventos.Recebido{TenantID: e.tenant, ID: id, Nome: chat.EventoPerguntaAoAgente, Dados: eventos.Dados{
		"conversaId": e.conversa.String(), "mensagemId": e.mensagem.String(), "usuarioId": e.usuario.String()}}
}

// respostas devolve os textos do agente na conversa.
func (a ambienteInterno) respostas(t *testing.T, e equipeInterna) []string {
	t.Helper()
	linhas, err := a.pool.Query(t.Context(), `SELECT texto FROM chat_mensagens WHERE tenant_id = $1 AND conversa_id = $2
		AND do_agente ORDER BY criada_em`, e.tenant, e.conversa)
	if err != nil {
		t.Fatal(err)
	}
	defer linhas.Close()
	var out []string
	for linhas.Next() {
		var s string
		if err := linhas.Scan(&s); err != nil {
			t.Fatal(err)
		}
		out = append(out, s)
	}
	return out
}

// pedido devolve o domínio e o resultado gravados para a pergunta.
func (a ambienteInterno) pedido(t *testing.T, e equipeInterna) (dominio, resultado pgtype.Text) {
	t.Helper()
	if err := a.pool.QueryRow(t.Context(), `SELECT dominio, resultado FROM pedidos_agente_interno
		WHERE tenant_id = $1 AND mensagem_id = $2`, e.tenant, e.mensagem).Scan(&dominio, &resultado); err != nil {
		t.Fatal(err)
	}
	return dominio, resultado
}

// propostaDaConversa devolve o id do cartão da última resposta do agente.
func (a ambienteInterno) propostaDaConversa(t *testing.T, e equipeInterna) pgtype.UUID {
	t.Helper()
	var id pgtype.UUID
	a.scan(t, `SELECT proposta_id FROM chat_mensagens WHERE tenant_id = $1 AND conversa_id = $2 AND do_agente
		ORDER BY criada_em DESC LIMIT 1`, &id, e.tenant, e.conversa)
	return id
}

func quem(tenant, usuario pgtype.UUID) sessao.Identidade {
	return sessao.Identidade{TenantID: tenant, UsuarioID: usuario, Papel: sessao.Atendente}
}

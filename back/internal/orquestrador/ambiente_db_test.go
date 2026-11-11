package orquestrador

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/back/internal/conversa"
	"github.com/Crud-Make/nm2/back/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
)

// enviadorFalso grava o que o aprovar mandaria ao cliente; erro simula a recusa do envio.
type enviadorFalso struct {
	mu      sync.Mutex
	pedidos []conversa.PedidoDoAgente
	erro    error
	status  string
	durante func() // roda no meio do envio, com a proposta em executando
}

func (f *enviadorFalso) EnviarDoAgente(_ context.Context, p conversa.PedidoDoAgente) (conversa.Item, error) {
	if f.durante != nil {
		f.durante()
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.pedidos = append(f.pedidos, p)
	return conversa.Item{Status: f.status}, f.erro
}

func (f *enviadorFalso) total() int { f.mu.Lock(); defer f.mu.Unlock(); return len(f.pedidos) }

// escritorio tem uma conversa cujo contato está na pasta, com audiência sem ciente em 5 dias e prazo em 2 dias úteis.
type escritorio struct {
	tenant, usuario, outro, cliente, conversa, audiencia, item, prazo, processo pgtype.UUID
}

type ambiente struct {
	pool *pgxpool.Pool
	m    *Modulo
	env  *enviadorFalso
}

func novoAmbiente(t *testing.T) ambiente {
	t.Helper()
	pool := testebanco.Pool(t)
	env := &enviadorFalso{}
	return ambiente{pool: pool, m: New(pool, env), env: env}
}

func (a ambiente) scan(t *testing.T, sql string, destino any, args ...any) {
	t.Helper()
	if err := a.pool.QueryRow(t.Context(), sql, args...).Scan(destino); err != nil {
		t.Fatalf("%s: %v", sql, err)
	}
}

func (a ambiente) escritorio(t *testing.T, comPasta bool) escritorio {
	t.Helper()
	var e escritorio
	a.scan(t, `INSERT INTO tenants (nome) VALUES ('Escritório 044') RETURNING id`, &e.tenant)
	usuario := `INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
		VALUES ($1, uuidv7()::text || '@t.br', 'Dra. Ana', 'atendente', 'x') RETURNING id`
	a.scan(t, usuario, &e.usuario, e.tenant)
	a.scan(t, usuario, &e.outro, e.tenant)
	a.scan(t, `INSERT INTO clientes (tenant_id, nome) VALUES ($1, 'Cliente') RETURNING id`, &e.cliente, e.tenant)
	var contato pgtype.UUID
	a.scan(t, `INSERT INTO contatos (tenant_id, canal, id_externo, nome) VALUES ($1, 'whatsapp', uuidv7()::text, 'Maria')
		RETURNING id`, &contato, e.tenant)
	a.scan(t, `INSERT INTO conversas (tenant_id, contato_id, canal, ultima_mensagem_em) VALUES ($1, $2, 'whatsapp', now())
		RETURNING id`, &e.conversa, e.tenant, contato)
	if comPasta {
		a.scan(t, `INSERT INTO clientes_contatos (tenant_id, cliente_id, contato_id) VALUES ($1, $2, $3) RETURNING cliente_id`,
			new(pgtype.UUID), e.tenant, e.cliente, contato)
	}
	a.scan(t, `INSERT INTO audiencias (tenant_id, cliente_id, tipo, data_hora, criado_por)
		VALUES ($1, $2, 'una', now() + interval '5 days', $3) RETURNING id`, &e.audiencia, e.tenant, e.cliente, e.usuario)
	a.scan(t, `INSERT INTO itens_barema_audiencia (tenant_id, audiencia_id, categoria, rotulo, ordem)
		VALUES ($1, $2, 'geral', 'Cliente ciente da audiência', 1) RETURNING id`, &e.item, e.tenant, e.audiencia)
	a.scan(t, `INSERT INTO processos (tenant_id, numero_cnj, contato_id, ligado_por)
		VALUES ($1, '0000001' || lpad((random() * 1e13)::bigint::text, 13, '0'), $2, 'equipe') RETURNING id`,
		&e.processo, e.tenant, contato)
	var mov pgtype.UUID
	a.scan(t, `INSERT INTO movimentacoes (tenant_id, processo_id, origem, email_id_externo, remetente, assunto, recebido_em,
		data_movimento, texto) VALUES ($1, $2, 'email', uuidv7()::text, 'a@b', 'assunto', now(), current_date, 'texto')
		RETURNING id`, &mov, e.tenant, e.processo)
	a.scan(t, `INSERT INTO prazos (tenant_id, movimentacao_id, dias, corrido, data_limite) VALUES ($1, $2, 2, false, $3)
		RETURNING id`, &e.prazo, e.tenant, mov, pgtype.Date{Time: doisDiasUteis(), Valid: true})
	return e
}

func doisDiasUteis() time.Time {
	d, n := time.Now(), 0
	for n < 2 {
		d = d.AddDate(0, 0, 1)
		if d.Weekday() != time.Saturday && d.Weekday() != time.Sunday {
			n++
		}
	}
	return d
}

// mensagem roda o assinante como o Entregador rodaria para uma mensagem recebida na conversa.
func (a ambiente) mensagem(t *testing.T, e escritorio) {
	t.Helper()
	var id pgtype.UUID
	a.scan(t, `SELECT uuidv7()`, &id)
	r := eventos.Recebido{TenantID: e.tenant, ID: id, Nome: conversa.EventoMensagemRecebida,
		Dados: eventos.Dados{"conversaId": e.conversa.String()}}
	if err := a.m.Propor(t.Context(), r); err != nil {
		t.Fatal(err)
	}
}

func (a ambiente) contar(t *testing.T, sql string, args ...any) int {
	t.Helper()
	var n int
	a.scan(t, sql, &n, args...)
	return n
}

// proposta devolve a proposta aberta da regra.
func (a ambiente) proposta(t *testing.T, e escritorio, regra string) pgtype.UUID {
	t.Helper()
	var id pgtype.UUID
	a.scan(t, `SELECT id FROM propostas WHERE tenant_id = $1 AND regra = $2 ORDER BY criada_em DESC LIMIT 1`, &id, e.tenant, regra)
	return id
}

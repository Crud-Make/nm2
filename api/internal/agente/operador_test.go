package agente

import (
	"errors"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia/iateste"
)

type conversaDeTeste struct {
	tenant, conversa, contato pgtype.UUID
}

func novaConversa(t *testing.T, pool *pgxpool.Pool, tenant pgtype.UUID, nome string) conversaDeTeste {
	t.Helper()
	c := conversaDeTeste{tenant: tenant}
	err := pool.QueryRow(t.Context(), `WITH ct AS (
			INSERT INTO contatos (tenant_id, canal, id_externo, nome) VALUES ($1, 'whatsapp', gen_random_uuid()::text, $2) RETURNING id)
		INSERT INTO conversas (tenant_id, contato_id, canal, ultima_mensagem_em)
		SELECT $1, ct.id, 'whatsapp', now() FROM ct RETURNING id, contato_id`, tenant, nome).Scan(&c.conversa, &c.contato)
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range [][2]string{{"entrada", "Oi, aqui é a Maria Souza, fui demitida"}, {"saida", "Oi, Maria! Pode me contar?"}} {
		_, err := pool.Exec(t.Context(), `INSERT INTO mensagens (tenant_id, conversa_id, canal, id_externo, direcao, tipo, conteudo, status, enviada_em)
			VALUES ($1, $2, 'whatsapp', gen_random_uuid()::text, $3, 'text', jsonb_build_object('text', jsonb_build_object('body', $4::text)), 'recebida', now())`,
			tenant, c.conversa, m[0], m[1])
		if err != nil {
			t.Fatal(err)
		}
	}
	return c
}

func ligarOperador(t *testing.T, pool *pgxpool.Pool, tenant pgtype.UUID) {
	t.Helper()
	err := pgx.BeginFunc(t.Context(), pool, func(tx pgx.Tx) error {
		_, err := Ligar(t.Context(), tx, tenant, PapelOperador, true)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}

func fechar(t *testing.T, f *Fechador, c conversaDeTeste) error {
	t.Helper()
	job := &river.Job[FechamentoArgs]{JobRow: &rivertype.JobRow{Attempt: 1, MaxAttempts: 5},
		Args: FechamentoArgs{TenantID: c.tenant.String(), ConversaID: c.conversa.String()}}
	return f.Work(t.Context(), job)
}

func (c conversaDeTeste) ficha(t *testing.T, pool *pgxpool.Pool) (resumo, compromissos, nome string) {
	t.Helper()
	err := pool.QueryRow(t.Context(), `SELECT cv.resumo, cv.compromissos::text, ct.nome FROM conversas cv
		JOIN contatos ct ON ct.id = cv.contato_id WHERE cv.tenant_id = $1 AND cv.id = $2`, c.tenant, c.conversa).Scan(&resumo, &compromissos, &nome)
	if err != nil {
		t.Fatal(err)
	}
	return resumo, compromissos, nome
}

// Cenário 22: o Operador desligado não chama o modelo nem mexe na ficha.
func TestFechamentoComOperadorDesligado(t *testing.T) {
	a := novoAmbiente(t)
	c := novaConversa(t, a.pool, a.tenantA, "")
	m := iateste.Novo()
	if err := fechar(t, NewFechador(a.pool, m), c); err != nil {
		t.Fatal(err)
	}
	if len(m.Pedidos()) != 0 {
		t.Errorf("chamou o modelo %d vezes com o operador desligado", len(m.Pedidos()))
	}
}

// Cenários 21 e 22: sem ferramentas, modelo rápido, uma correção do JSON, resumo e nome gravados.
func TestFechamentoGravaResumoENome(t *testing.T) {
	a := novoAmbiente(t)
	ligarOperador(t, a.pool, a.tenantA)
	c := novaConversa(t, a.pool, a.tenantA, "")
	m := iateste.Novo(iateste.Texto("Claro! Segue o resumo."),
		iateste.Texto("```json\n{\"resumo\":\"Maria foi demitida e quer orientação.\",\"compromissos\":[\"Enviar a carteira de trabalho até sexta\",\" \"],\"nomeDoContato\":\"Maria Souza\"}\n```"))
	if err := fechar(t, NewFechador(a.pool, m), c); err != nil {
		t.Fatal(err)
	}
	if len(m.Pedidos()) != 2 {
		t.Fatalf("pedidos = %d, quero 2 (uma correção)", len(m.Pedidos()))
	}
	p := m.Pedidos()[0]
	if p.Modelo != ia.ModeloRapido || len(p.Ferramentas) != 0 {
		t.Errorf("pedido com modelo %q e %d ferramentas; quero o rápido e nenhuma", p.Modelo, len(p.Ferramentas))
	}
	if !strings.Contains(p.Mensagens[0].Texto, "Cliente: Oi, aqui é a Maria Souza") {
		t.Errorf("conversa fora do pedido: %q", p.Mensagens[0].Texto)
	}
	resumo, compromissos, nome := c.ficha(t, a.pool)
	if resumo != "Maria foi demitida e quer orientação." || compromissos != `["Enviar a carteira de trabalho até sexta"]` || nome != "Maria Souza" {
		t.Errorf("ficha = %q %s %q", resumo, compromissos, nome)
	}
}

// Cenários 22 e 23: nome já preenchido não muda; o resumo anterior entra no pedido para acumular.
func TestFechamentoNaoTrocaNomeEAcumulaResumo(t *testing.T) {
	a := novoAmbiente(t)
	ligarOperador(t, a.pool, a.tenantA)
	c := novaConversa(t, a.pool, a.tenantA, "Maria (WhatsApp)")
	f := NewFechador(a.pool, iateste.Novo(iateste.Texto(`{"resumo":"Primeiro.","compromissos":[],"nomeDoContato":"Maria Souza"}`)))
	if err := fechar(t, f, c); err != nil {
		t.Fatal(err)
	}
	m := iateste.Novo(iateste.Texto(`{"resumo":"Segundo.","compromissos":[],"nomeDoContato":""}`))
	if err := fechar(t, NewFechador(a.pool, m), c); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(m.Pedidos()[0].Volatil, "Resumo anterior: Primeiro.") {
		t.Errorf("resumo anterior fora do pedido: %q", m.Pedidos()[0].Volatil)
	}
	if resumo, _, nome := c.ficha(t, a.pool); resumo != "Segundo." || nome != "Maria (WhatsApp)" {
		t.Errorf("ficha = %q %q", resumo, nome)
	}
}

func TestFechamentoFalhas(t *testing.T) {
	a := novoAmbiente(t)
	ligarOperador(t, a.pool, a.tenantA)
	c := novaConversa(t, a.pool, a.tenantA, "")
	var cancelado *river.JobCancelError
	err := fechar(t, NewFechador(a.pool, iateste.Novo(iateste.Texto("nada"), iateste.Texto("ainda nada"))), c)
	if !errors.As(err, &cancelado) {
		t.Errorf("JSON inválido duas vezes = %v, quero cancelar", err)
	}
	for _, e := range []error{ia.ErrChaveRecusada, ia.ErrRecusado} {
		if err := fechar(t, NewFechador(a.pool, iateste.Novo(iateste.Falha(e))), c); !errors.As(err, &cancelado) {
			t.Errorf("%v = %v, quero cancelar", e, err)
		}
	}
	err = fechar(t, NewFechador(a.pool, iateste.Novo(iateste.Falha(ia.ErrIndisponivel))), c)
	if err == nil || errors.As(err, &cancelado) {
		t.Errorf("indisponível = %v, quero repetir", err)
	}
	if resumo, _, _ := c.ficha(t, a.pool); resumo != "" {
		t.Errorf("falha gravou resumo %q", resumo)
	}
}

// Isolamento: o job com o tenant B e a conversa de A não lê nem grava nada.
func TestFechamentoOutroTenant(t *testing.T) {
	a := novoAmbiente(t)
	ligarOperador(t, a.pool, a.tenantA)
	ligarOperador(t, a.pool, a.tenantB)
	c := novaConversa(t, a.pool, a.tenantA, "")
	m := iateste.Novo(iateste.Texto(`{"resumo":"Vazou.","compromissos":[],"nomeDoContato":"X"}`))
	err := fechar(t, NewFechador(a.pool, m), conversaDeTeste{tenant: a.tenantB, conversa: c.conversa})
	var cancelado *river.JobCancelError
	if !errors.As(err, &cancelado) || len(m.Pedidos()) != 0 {
		t.Errorf("outro tenant = %v, %d pedidos", err, len(m.Pedidos()))
	}
	if resumo, _, nome := c.ficha(t, a.pool); resumo != "" || nome != "" {
		t.Errorf("ficha de A mexida: %q %q", resumo, nome)
	}
}

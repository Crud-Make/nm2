package temporeal

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/conversa"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

const prazo = 5 * time.Second

type cenario struct {
	pool *pgxpool.Pool
	hub  *Hub
}

// novoCenario sobe um hub só deste teste, parado no fim pelo contexto.
func novoCenario(t *testing.T) cenario {
	t.Helper()
	pool := testebanco.Pool(t)
	hub, err := Novo(testebanco.URL(t))
	if err != nil {
		t.Fatal(err)
	}
	hub.esperaInicial = 20 * time.Millisecond
	ctx, parar := context.WithCancel(context.Background())
	parou := make(chan struct{})
	go func() {
		defer close(parou)
		if err := hub.Rodar(ctx); err != nil {
			t.Errorf("hub parou com erro: %v", err)
		}
	}()
	t.Cleanup(func() { parar(); <-parou })
	c := cenario{pool: pool, hub: hub}
	c.aquecer(t)
	return c
}

func (c cenario) novoTenant(t *testing.T) pgtype.UUID {
	t.Helper()
	var id pgtype.UUID
	if err := c.pool.QueryRow(t.Context(), `INSERT INTO tenants (nome) VALUES ('Escritório de teste') RETURNING id`).Scan(&id); err != nil {
		t.Fatalf("criar tenant: %v", err)
	}
	return id
}

func (c cenario) novoContato(t *testing.T, tenant pgtype.UUID) pgtype.UUID {
	t.Helper()
	var id pgtype.UUID
	err := c.pool.QueryRow(t.Context(),
		`INSERT INTO contatos (tenant_id, canal, id_externo) VALUES ($1, 'whatsapp', $2) RETURNING id`,
		tenant, time.Now().String()).Scan(&id)
	if err != nil {
		t.Fatalf("criar contato: %v", err)
	}
	return id
}

// confirmar roda fn numa transação confirmada: o NOTIFY só sai no commit.
func (c cenario) confirmar(t *testing.T, fn func(pgx.Tx) error) {
	t.Helper()
	if err := pgx.BeginFunc(t.Context(), c.pool, fn); err != nil {
		t.Fatal(err)
	}
}

func (c cenario) recebida(t *testing.T, tenant, contato pgtype.UUID, idExterno string) {
	t.Helper()
	c.confirmar(t, func(tx pgx.Tx) error {
		return conversa.RegistrarRecebida(t.Context(), tx, conversa.Mensagem{
			TenantID: tenant, ContatoID: contato, Canal: "whatsapp", IDExterno: idExterno,
			Tipo: "text", Previa: "Olá", Conteudo: []byte(`{}`), EnviadaEm: time.Now(),
		})
	})
}

// avisarCru publica direto no canal, sem passar pela conversa.
func (c cenario) avisarCru(t *testing.T, a Aviso) {
	t.Helper()
	payload, err := json.Marshal(a)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.pool.Exec(t.Context(), `SELECT pg_notify($1, $2)`, Canal, string(payload)); err != nil {
		t.Fatalf("pg_notify: %v", err)
	}
}

// aquecer espera o LISTEN estar de pé: o hub conecta em segundo plano e o aviso de antes se perde.
func (c cenario) aquecer(t *testing.T) {
	t.Helper()
	tenant := c.novoTenant(t)
	avisos, cancelar := c.hub.Assinar(tenant)
	defer cancelar()
	limite := time.After(prazo)
	for {
		c.avisarCru(t, Aviso{TenantID: tenant, ConversaID: tenant, Tipo: "aquecimento"})
		select {
		case <-avisos:
			return
		case <-time.After(50 * time.Millisecond):
		case <-limite:
			t.Fatal("o hub não começou a escutar")
		}
	}
}

func receber(t *testing.T, avisos <-chan Aviso) Aviso {
	t.Helper()
	select {
	case a := <-avisos:
		return a
	case <-time.After(prazo):
		t.Fatal("o aviso não chegou")
		return Aviso{}
	}
}

func nadaChega(t *testing.T, avisos <-chan Aviso) {
	t.Helper()
	select {
	case a := <-avisos:
		t.Fatalf("não devia chegar aviso; veio %+v", a)
	case <-time.After(300 * time.Millisecond):
	}
}

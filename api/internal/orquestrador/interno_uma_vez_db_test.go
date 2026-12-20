package orquestrador

import (
	"context"
	"encoding/json"
	"slices"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/tarefas"
	"github.com/Crud-Make/nm2/api/internal/orquestrador/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia/iateste"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
	"github.com/Crud-Make/nm2/api/internal/usuario"
)

// caiNaSegunda é o job que cai (SIGTERM) logo depois da primeira ferramenta, antes de o modelo responder.
type caiNaSegunda struct {
	*iateste.Falso
	cair func()
	caiu *bool
}

func (m caiNaSegunda) Conversar(ctx context.Context, p ia.Pedido) (ia.Resposta, error) {
	if len(m.Pedidos()) == 1 && !*m.caiu {
		*m.caiu = true
		m.cair()
		return ia.Resposta{}, ctx.Err()
	}
	return m.Falso.Conversar(ctx, p)
}

// Job repetido (PR #608): a tarefa criada na tentativa que caiu não é criada de novo e o pedido responde.
func TestInterno_RepeticaoNaoDuplicaEscritaDaFerramenta(t *testing.T) {
	a := novoInterno(t, classificou("tarefas", 0.9), classificou("tarefas", 0.9))
	e := a.equipe(t)
	if _, err := a.pool.Exec(t.Context(), `UPDATE usuarios SET nome = 'Caio' WHERE tenant_id = $1 AND id = $2`, e.tenant, e.outro); err != nil {
		t.Fatal(err)
	}
	// teto 3: o teste é da escrita direta da ferramenta; no teto padrão (2) ela vira cartão (spec 092)
	if _, err := a.pool.Exec(t.Context(), `INSERT INTO caco_config (tenant_id, teto_nivel) VALUES ($1, 3)
		ON CONFLICT (tenant_id) DO UPDATE SET teto_nivel = 3`, e.tenant); err != nil {
		t.Fatal(err)
	}
	criar := iateste.Chamadas(ia.Chamada{ID: "c1", Nome: "criar_tarefa_pela_conversa",
		Entrada: json.RawMessage(`{"descricao":"Ligar para o cliente","responsavel":"Bia","prazo":"2030-01-10"}`)})
	ctx, cair := context.WithCancel(t.Context())
	modelo := caiNaSegunda{Falso: iateste.Novo(criar, criar, iateste.Texto("Criei a tarefa.")), cair: cair, caiu: new(bool)}
	u := usuario.New(a.pool)
	a.n.agentes.Tarefas = tarefas.NovaConversa(a.pool, tarefa.Donos{Nomes: u.Nomes}, u.Equipe, nil, modelo)
	r := recebidoDe(e, pgtype.UUID{})

	if err := a.n.Responder(eventos.ComTentativa(ctx, false), r); err == nil {
		t.Fatal("tentativa que caiu terminou sem erro; o River não repetiria")
	}
	if n := a.contarTarefas(t, e); n != 1 {
		t.Fatalf("primeira tentativa criou %d tarefas, quer 1", n)
	}
	p, err := db.New(a.pool).BuscarPedidoInterno(t.Context(), db.BuscarPedidoInternoParams{TenantID: e.tenant, MensagemID: e.mensagem})
	if err != nil {
		t.Fatal(err)
	}
	if err := a.n.processar(eventos.ComTentativa(t.Context(), false), p, r); err != nil {
		t.Fatal(err)
	}
	if n := a.contarTarefas(t, e); n != 1 {
		t.Fatalf("repetição deixou %d tarefas, quer 1", n)
	}
	if got := a.respostas(t, e); !slices.Equal(got, []string{"Criei a tarefa."}) {
		t.Fatalf("respostas = %q", got)
	}
}

func (a ambienteInterno) contarTarefas(t *testing.T, e equipeInterna) int {
	t.Helper()
	var n int
	a.scan(t, `SELECT count(*) FROM tarefas WHERE tenant_id = $1 AND descricao = 'Ligar para o cliente'`, &n, e.tenant)
	return n
}

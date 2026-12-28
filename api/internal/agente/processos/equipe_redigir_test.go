package processos

import (
	"context"
	"encoding/json"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia/iateste"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/api/internal/producao"
)

// redatorFalso guarda os pedidos recebidos e devolve um documento com nome, ou o erro dado.
type redatorFalso struct {
	mu      sync.Mutex
	pedidos []producao.PedidoRedigir
	erro    error
}

func (r *redatorFalso) Redigir(_ context.Context, _ pgtype.UUID, p producao.PedidoRedigir) (producao.Documento, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.pedidos = append(r.pedidos, p)
	return producao.Documento{ID: "0190f000-0000-7000-8000-000000000001", Nome: p.TipoDocumento + " — Ana"}, r.erro
}

// redigirNaEquipe roda redigir_documento com a entrada dada e devolve o resultado dado ao modelo.
func redigirNaEquipe(t *testing.T, pool *pgxpool.Pool, quem sessao.Identidade, entrada string) (ia.Resultado, equipe.Resposta) {
	t.Helper()
	f := iateste.Novo(iateste.Chamadas(ia.Chamada{ID: "c1", Nome: RedigirDocumento.Nome, Entrada: json.RawMessage(entrada)}), iateste.Texto("pronto"))
	resp, err := NovaEquipe(pool, f).ComRedigir().ResponderEquipe(t.Context(), equipe.Pedido{Quem: quem, Agora: time.Now(),
		Mensagens: []ia.Mensagem{{Papel: ia.PapelUsuario, Texto: "redige uma procuração"}}})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.ContainsFunc(f.Pedidos()[0].Ferramentas, func(x ia.Ferramenta) bool { return x.Nome == RedigirDocumento.Nome }) {
		t.Fatal("redigir_documento fora das ferramentas da equipe ligada")
	}
	ms := f.Pedidos()[1].Mensagens
	return ms[len(ms)-1].Resultados[0], resp
}

// trabalhar roda os jobs do tenant até o fim e devolve o único aviso, conferindo a quem ele foi.
func trabalhar(t *testing.T, pool *pgxpool.Pool, quem sessao.Identidade, r Redator) string {
	t.Helper()
	avisos := make(chan string, 9)
	ws := river.NewWorkers()
	river.AddWorker(ws, NovaRedacao(pool, r, func(_ context.Context, _ pgx.Tx, q sessao.Identidade, texto string) error {
		if q.TenantID != quem.TenantID || q.UsuarioID != quem.UsuarioID {
			t.Errorf("aviso foi para %+v, quer %+v", q, quem)
		}
		avisos <- texto
		return nil
	}))
	testebanco.Fila(t, pool, quem.TenantID, ws)
	testebanco.EsperarJobs(t, pool, quem.TenantID, rivertype.JobStateCompleted, 1)
	if len(avisos) != 1 {
		t.Fatalf("avisos = %d, quer 1", len(avisos))
	}
	return <-avisos
}

var quemRedige = sessao.Identidade{TenantID: pgtype.UUID{Bytes: [16]byte{1}, Valid: true},
	UsuarioID: pgtype.UUID{Bytes: [16]byte{2}, Valid: true}, Papel: sessao.Atendente}

// Spec 090, agente integrado: o Caco enfileira na hora, um por pessoa; o job chama o Redigir com os campos do pedido, o
// autor da sessão e a chave do job, e avisa com o link.
func TestRedigir_EnfileiraEOJobRedigeComOsCampos(t *testing.T) {
	pool := testebanco.Pool(t)
	esc := novoEscritorio(t, pool, false)
	quem := sessao.Identidade{TenantID: esc.tenant, UsuarioID: esc.usuario, Papel: sessao.Atendente}
	const entrada = `{"categoria":"documento","tipoDocumento":"Procuração","area":"Cível","pedido":"procuração ad judicia com poderes gerais"}`
	res, resp := redigirNaEquipe(t, pool, quem, entrada)
	if res.Erro || !strings.Contains(res.Conteudo, "Comecei a redigir Procuração") {
		t.Fatalf("resultado = %+v", res)
	}
	if !slices.Contains(resp.Ferramentas, RedigirDocumento.Nome) || resp.Acao != nil {
		t.Errorf("resposta = %+v", resp)
	}
	if res, _ := redigirNaEquipe(t, pool, quem, entrada); !res.Erro || !strings.Contains(res.Conteudo, "Já há um documento desta pessoa sendo redigido") {
		t.Errorf("segundo pedido com o primeiro na fila = %+v", res)
	}
	r := &redatorFalso{}
	if aviso := trabalhar(t, pool, quem, r); !strings.Contains(aviso, "Procuração — Ana") || !strings.Contains(aviso, linkProducao) {
		t.Errorf("aviso = %q", aviso)
	}
	if len(r.pedidos) != 1 {
		t.Fatalf("pedidos = %d", len(r.pedidos))
	}
	p := r.pedidos[0]
	quer := producao.PedidoRedigir{Categoria: "documento", TipoDocumento: "Procuração", Area: "Cível",
		Pedido: "procuração ad judicia com poderes gerais", AutorID: quem.UsuarioID, ChaveIdempotencia: p.ChaveIdempotencia}
	if !reflect.DeepEqual(p, quer) || !strings.HasPrefix(p.ChaveIdempotencia, "processos.redigir_documento:") {
		t.Errorf("pedido = %+v", p)
	}
}

// A falha que é da IA ou do pedido avisa na hora e não chama o Redigir de novo.
func TestRedigir_FalhaAvisaENaoRepete(t *testing.T) {
	pool := testebanco.Pool(t)
	for _, c := range []struct {
		erro error
		diz  string
	}{
		{&producao.ErroIA{Motivo: "fora do ar"}, "O Caco não conseguiu redigir Contrato agora"},
		{producao.ErrTetoIA, "o limite de gasto com IA do mês acabou"},
		{producao.ErrClienteNaoEncontrado, "não achei o cliente ou o processo"},
		{producao.ErrPedidoInvalido, "o pedido veio incompleto"},
	} {
		esc := novoEscritorio(t, pool, false)
		quem := sessao.Identidade{TenantID: esc.tenant, UsuarioID: esc.usuario, Papel: sessao.Atendente}
		if res, _ := redigirNaEquipe(t, pool, quem, `{"categoria":"contrato","tipoDocumento":"Contrato","pedido":"p"}`); res.Erro {
			t.Fatalf("resultado = %+v", res)
		}
		r := &redatorFalso{erro: c.erro}
		if aviso := trabalhar(t, pool, quem, r); !strings.Contains(aviso, c.diz) || len(r.pedidos) != 1 {
			t.Errorf("%v: aviso = %q, redigiu %d vezes", c.erro, aviso, len(r.pedidos))
		}
	}
}

func TestRedigir_RecusaEntradaInvalidaESemPapel(t *testing.T) {
	casos := []struct {
		nome, entrada string
		quem          sessao.Identidade
	}{
		{"categoria fora", `{"categoria":"memorando","tipoDocumento":"X","pedido":"y"}`, quemRedige},
		{"sem pedido", `{"categoria":"contrato","tipoDocumento":"Contrato de honorários","pedido":"  "}`, quemRedige},
		{"papel desconhecido", `{"categoria":"contrato","tipoDocumento":"C","pedido":"p"}`, sessao.Identidade{TenantID: quemRedige.TenantID}},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			if res, _ := redigirNaEquipe(t, nil, c.quem, c.entrada); !res.Erro { // sem banco: a recusa vem antes da fila
				t.Errorf("resultado = %+v", res)
			}
		})
	}
}

// Isolamento: o cliente é achado só no tenant de quem pede; o de outro escritório não vira clienteId.
func TestRedigir_ClienteSoDoTenant(t *testing.T) {
	pool := testebanco.Pool(t)
	a, b := novoEscritorio(t, pool, false), novoEscritorio(t, pool, false)
	var clienteA pgtype.UUID
	scan(t, pool, `INSERT INTO clientes (tenant_id, nome, cpf_cnpj) VALUES ($1, 'Beatriz Redigir', '111.222.333-44') RETURNING id`, []any{a.tenant}, &clienteA)
	var clienteB pgtype.UUID
	scan(t, pool, `INSERT INTO clientes (tenant_id, nome) VALUES ($1, 'Carlos Outro Escritorio') RETURNING id`, []any{b.tenant}, &clienteB)
	quemA := sessao.Identidade{TenantID: a.tenant, UsuarioID: a.usuario, Papel: sessao.Atendente}

	res, _ := redigirNaEquipe(t, pool, quemA, `{"categoria":"contrato","tipoDocumento":"Contrato","pedido":"p","cliente":"Carlos Outro"}`)
	if !res.Erro || testebanco.Jobs(t, pool, a.tenant, rivertype.JobStateAvailable) != 0 {
		t.Errorf("cliente de outro escritório = %+v", res)
	}

	res, _ = redigirNaEquipe(t, pool, quemA, `{"categoria":"contrato","tipoDocumento":"Contrato de honorários","pedido":"30% no êxito","cliente":"11122233344"}`)
	if res.Erro {
		t.Fatalf("cliente do próprio escritório = %+v", res)
	}
	r := &redatorFalso{}
	trabalhar(t, pool, quemA, r)
	if p := r.pedidos[0]; p.ClienteID != clienteA {
		t.Errorf("clienteId = %v, quer %v", p.ClienteID, clienteA)
	}
}

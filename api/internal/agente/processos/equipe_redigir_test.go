package processos

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia/iateste"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/api/internal/producao"
)

// redatorFalso guarda o pedido recebido e devolve um documento com nome.
type redatorFalso struct {
	mu      sync.Mutex
	pedidos []producao.PedidoRedigir
}

func (r *redatorFalso) Redigir(_ context.Context, _ pgtype.UUID, p producao.PedidoRedigir) (producao.Documento, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.pedidos = append(r.pedidos, p)
	return producao.Documento{ID: "0190f000-0000-7000-8000-000000000001", Nome: p.TipoDocumento + " — Ana"}, nil
}

// redigirNaEquipe roda redigir_documento com a entrada dada e devolve o resultado dado ao modelo e o canal do aviso.
func redigirNaEquipe(t *testing.T, pool *pgxpool.Pool, quem sessao.Identidade, r Redator, entrada string) (ia.Resultado, <-chan string, equipe.Resposta) {
	t.Helper()
	avisos := make(chan string, 1)
	e := NovaEquipe(pool, nil).ComRedigir(r, func(_ context.Context, _ sessao.Identidade, texto string) error {
		avisos <- texto
		return nil
	})
	f := iateste.Novo(iateste.Chamadas(ia.Chamada{ID: "c1", Nome: RedigirDocumento.Nome, Entrada: json.RawMessage(entrada)}), iateste.Texto("pronto"))
	e.modelo = f
	resp, err := e.ResponderEquipe(t.Context(), equipe.Pedido{Quem: quem, Agora: time.Now(),
		Mensagens: []ia.Mensagem{{Papel: ia.PapelUsuario, Texto: "redige uma procuração"}}})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.ContainsFunc(f.Pedidos()[0].Ferramentas, func(x ia.Ferramenta) bool { return x.Nome == RedigirDocumento.Nome }) {
		t.Fatal("redigir_documento fora das ferramentas da equipe ligada")
	}
	ms := f.Pedidos()[1].Mensagens
	return ms[len(ms)-1].Resultados[0], avisos, resp
}

func esperarAviso(t *testing.T, avisos <-chan string) string {
	t.Helper()
	select {
	case a := <-avisos:
		return a
	case <-time.After(5 * time.Second):
		t.Fatal("sem aviso da redação")
		return ""
	}
}

var quemRedige = sessao.Identidade{TenantID: pgtype.UUID{Bytes: [16]byte{1}, Valid: true},
	UsuarioID: pgtype.UUID{Bytes: [16]byte{2}, Valid: true}, Papel: sessao.Atendente}

// Spec 090, agente integrado: o Caco chama o Redigir com os campos do pedido e o autor da sessão, e avisa com o link.
func TestRedigir_ChamaORedatorComOsCampos(t *testing.T) {
	r := &redatorFalso{}
	res, avisos, resp := redigirNaEquipe(t, nil, quemRedige, r,
		`{"categoria":"documento","tipoDocumento":"Procuração","area":"Cível","pedido":"procuração ad judicia com poderes gerais"}`)
	if res.Erro || !strings.Contains(res.Conteudo, "Comecei a redigir Procuração") {
		t.Fatalf("resultado = %+v", res)
	}
	if !slices.Contains(resp.Ferramentas, RedigirDocumento.Nome) || resp.Acao != nil {
		t.Errorf("resposta = %+v", resp)
	}
	aviso := esperarAviso(t, avisos)
	if !strings.Contains(aviso, "Procuração — Ana") || !strings.Contains(aviso, linkProducao) {
		t.Errorf("aviso = %q", aviso)
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.pedidos) != 1 {
		t.Fatalf("pedidos = %d", len(r.pedidos))
	}
	p := r.pedidos[0]
	if p.Categoria != "documento" || p.TipoDocumento != "Procuração" || p.Area != "Cível" ||
		p.Pedido != "procuração ad judicia com poderes gerais" || p.AutorID != quemRedige.UsuarioID || p.ClienteID.Valid || p.ProcessoID.Valid {
		t.Errorf("pedido = %+v", p)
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
			r := &redatorFalso{}
			res, _, _ := redigirNaEquipe(t, nil, c.quem, r, c.entrada)
			if !res.Erro {
				t.Errorf("resultado = %+v", res)
			}
			if len(r.pedidos) != 0 {
				t.Errorf("o Redigir rodou: %+v", r.pedidos)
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

	r := &redatorFalso{}
	res, avisos, _ := redigirNaEquipe(t, pool, quemA, r, `{"categoria":"contrato","tipoDocumento":"Contrato de honorários","pedido":"30% no êxito","cliente":"11122233344"}`)
	if res.Erro {
		t.Fatalf("cliente do próprio escritório = %+v", res)
	}
	esperarAviso(t, avisos)
	if p := r.pedidos[0]; p.ClienteID != clienteA {
		t.Errorf("clienteId = %v, quer %v", p.ClienteID, clienteA)
	}

	r = &redatorFalso{}
	res, _, _ = redigirNaEquipe(t, pool, quemA, r, `{"categoria":"contrato","tipoDocumento":"Contrato","pedido":"p","cliente":"Carlos Outro"}`)
	if !res.Erro || len(r.pedidos) != 0 {
		t.Errorf("cliente de outro escritório = %+v, pedidos %d", res, len(r.pedidos))
	}
}

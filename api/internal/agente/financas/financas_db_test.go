package financas

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia/iateste"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

// escritorio cria tenant, usuário e um recebimento; devolve a identidade e o id do recebimento.
func escritorio(t *testing.T, pool *pgxpool.Pool) (sessao.Identidade, pgtype.UUID) {
	t.Helper()
	q := sessao.Identidade{Papel: sessao.Atendente}
	var rec pgtype.UUID
	err := pool.QueryRow(t.Context(), `WITH t AS (INSERT INTO tenants (nome) VALUES ('Escritório') RETURNING id),
		u AS (INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
			SELECT id, uuidv7()::text || '@teste.local', 'Ana', 'atendente', 'x' FROM t RETURNING id, tenant_id),
		c AS (INSERT INTO clientes (tenant_id, nome) SELECT id, 'Maria' FROM t RETURNING id, tenant_id),
		r AS (INSERT INTO recebimentos (tenant_id, tipo, cliente_id) SELECT tenant_id, 'judicial', id FROM c RETURNING id)
		SELECT u.tenant_id, u.id, r.id FROM u, r`).Scan(&q.TenantID, &q.UsuarioID, &rec)
	if err != nil {
		t.Fatal(err)
	}
	return q, rec
}

// Spec 057: consultar_recebimentos devolve os recebimentos do tenant de quem perguntou, nunca os do outro.
func TestResponderEquipe_RecebimentosSoDoTenant(t *testing.T) {
	pool := testebanco.Pool(t)
	quemA, recA := escritorio(t, pool)
	_, recB := escritorio(t, pool)
	f := iateste.Novo(iateste.Chamadas(ia.Chamada{ID: "c1", Nome: ConsultarRecebimentos.Nome, Entrada: json.RawMessage(`{"tipo":"judicial"}`)}),
		iateste.Texto("Há 1 recebimento judicial aguardando."))
	r, err := New(pool, nil, f).ResponderEquipe(t.Context(), equipe.Pedido{Quem: quemA, Agora: time.Now(),
		Mensagens: []ia.Mensagem{{Papel: ia.PapelUsuario, Texto: "o que falta receber?"}}})
	if err != nil {
		t.Fatal(err)
	}
	if r.Texto != "Há 1 recebimento judicial aguardando." || len(r.Ferramentas) != 1 || r.Ferramentas[0] != ConsultarRecebimentos.Nome {
		t.Errorf("resposta = %+v", r)
	}
	ps := f.Pedidos()
	if len(ps[0].Ferramentas) != len(Ferramentas) || ps[0].MaxTokens != equipe.MaxTokens {
		t.Errorf("pedido = %d ferramentas, %d tokens", len(ps[0].Ferramentas), ps[0].MaxTokens)
	}
	ms := ps[1].Mensagens
	res := ms[len(ms)-1].Resultados[0]
	if res.Erro || res.ChamadaID != "c1" || !strings.Contains(res.Conteudo, recA.String()) || strings.Contains(res.Conteudo, recB.String()) {
		t.Errorf("resultado = %+v", res)
	}
}

// Filtro fora do esquema não chega ao banco: o modelo recebe a recusa.
func TestResponderEquipe_FiltroInvalido(t *testing.T) {
	f := iateste.Novo(iateste.Chamadas(ia.Chamada{ID: "c1", Nome: ConsultarRecebimentos.Nome, Entrada: json.RawMessage(`{"status":"atrasado"}`)}),
		iateste.Texto("ok"))
	if _, err := New(nil, nil, f).ResponderEquipe(t.Context(), equipe.Pedido{Agora: time.Now()}); err != nil {
		t.Fatal(err)
	}
	ms := f.Pedidos()[1].Mensagens
	if res := ms[len(ms)-1].Resultados[0]; !res.Erro {
		t.Errorf("resultado = %+v", res)
	}
}

// ler_consumo_da_ia é de admin, como a rota: atendente recebe a recusa e a leitura nem roda; admin lê o mês pedido.
func TestResponderEquipe_ConsumoDaIASoAdmin(t *testing.T) {
	for _, papel := range []sessao.Papel{sessao.Atendente, sessao.Admin} {
		var lido time.Time
		ler := func(_ context.Context, _ pgtype.UUID, mes time.Time) (any, error) {
			lido = mes
			return map[string]int{"total": 7}, nil
		}
		f := iateste.Novo(iateste.Chamadas(ia.Chamada{ID: "c1", Nome: LerConsumoDaIA.Nome, Entrada: json.RawMessage(`{"mes":"2026-11"}`)}),
			iateste.Texto("ok"))
		if _, err := New(nil, ler, f).ResponderEquipe(t.Context(), equipe.Pedido{Quem: sessao.Identidade{Papel: papel}, Agora: time.Now()}); err != nil {
			t.Fatal(err)
		}
		ms := f.Pedidos()[1].Mensagens
		res := ms[len(ms)-1].Resultados[0]
		admin := papel == sessao.Admin
		if res.Erro == admin || lido.IsZero() == admin || (admin && lido.Month() != time.November) {
			t.Errorf("%s: resultado = %+v, mês lido = %v", papel, res, lido)
		}
	}
}

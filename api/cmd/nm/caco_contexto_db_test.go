package main

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agenda"
	"github.com/Crud-Make/nm2/api/internal/agente/email"
	cacoproativo "github.com/Crud-Make/nm2/api/internal/caco"
	"github.com/Crud-Make/nm2/api/internal/plataforma/gmail"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/api/internal/processo"
)

// caixaFalsa é o Gmail do escritório com um e-mail não lido.
type caixaFalsa struct{ email.Caixa }

func (caixaFalsa) Buscar(context.Context, string, int) ([]gmail.Resumo, bool, error) {
	return []gmail.Resumo{{ID: "m1", Remetente: "Banco", Assunto: "Fatura do escritório"}}, false, nil
}

// A situação do escritório (voz e rodada do Caco) só cita a atrasada de espaço privado para quem a vê; a rodada, que
// não tem pessoa e cujas ações a equipe toda lê, nunca.
func TestContextoDoCaco_AtrasadasDeEspacoPrivado(t *testing.T) {
	pool := testebanco.Pool(t)
	id := func(sql string, args ...any) (id pgtype.UUID) {
		t.Helper()
		if err := pool.QueryRow(t.Context(), sql, args...).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	tenant := id(`INSERT INTO tenants (nome) VALUES ('Escritório') RETURNING id`)
	outro := id(`INSERT INTO tenants (nome) VALUES ('Outro') RETURNING id`)
	usuario := func() pgtype.UUID {
		return id(`INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
			VALUES ($1, uuidv7()::text || '@teste.br', 'u', 'atendente', 'x') RETURNING id`, tenant)
	}
	membro := usuario()
	id(`INSERT INTO tarefas (tenant_id, descricao, origem, prazo) VALUES ($1, 'Avulsa', 'pessoa', now() - interval '1 day') RETURNING id`, tenant)
	for nome, privado := range map[string]bool{"Sigilo": true, "Aberta": false} {
		espaco := id(`INSERT INTO espacos (tenant_id, nome, ordem, privado) VALUES ($1, $2, 'a', $3) RETURNING id`, tenant, nome, privado)
		if privado {
			id(`INSERT INTO espacos_membros (tenant_id, espaco_id, usuario_id) VALUES ($1, $2, $3) RETURNING espaco_id`, tenant, espaco, membro)
		}
		lista := id(`INSERT INTO listas (tenant_id, espaco_id, nome, ordem) VALUES ($1, $2, 'Lista', 'a') RETURNING id`, tenant, espaco)
		id(`INSERT INTO tarefas (tenant_id, descricao, origem, prazo, lista_id) VALUES ($1, $2, 'pessoa', now() - interval '1 day', $3) RETURNING id`, tenant, nome, lista)
	}
	for _, texto := range []string{"Resolver a Partilha do Sócio Otávio", "Trocar a senha do wi-fi"} {
		id(`INSERT INTO caco_memorias (tenant_id, tipo, texto) VALUES ($1, 'pendencia', $2) RETURNING id`, tenant, texto)
	}
	id(`INSERT INTO tarefas (tenant_id, descricao, origem, lista_id) SELECT $1, 'Partilha do sócio Otávio', 'pessoa', l.id
		FROM listas l JOIN espacos e ON e.id = l.espaco_id WHERE e.tenant_id = $1 AND e.privado RETURNING id`, tenant)
	id(`INSERT INTO caco_memorias (tenant_id, usuario_id, tipo, texto) VALUES ($1, $2, 'combinado', 'Almoço às 13h') RETURNING id`, tenant, membro)
	ag, err := agenda.New(pool, nil, nil, []byte("chave-do-state"))
	if err != nil {
		t.Fatal(err)
	}
	contexto := contextoDoCaco(func(context.Context, pgtype.UUID) (email.Caixa, error) { return caixaFalsa{}, nil }, pool, ag)
	casos := []struct {
		nome          string
		alvo          cacoproativo.Alvo
		aberta, sigil bool
	}{
		{"admin", cacoproativo.Alvo{Tenant: tenant, Responsavel: usuario(), Papel: sessao.Admin}, true, true},
		{"gestor", cacoproativo.Alvo{Tenant: tenant, Responsavel: usuario(), Papel: sessao.Gestor}, true, true},
		{"membro", cacoproativo.Alvo{Tenant: tenant, Responsavel: membro, Papel: sessao.Atendente}, true, true},
		{"fora", cacoproativo.Alvo{Tenant: tenant, Responsavel: usuario(), Papel: sessao.Atendente}, true, false},
		{"rodada, responsável membro", cacoproativo.Alvo{Tenant: tenant, Responsavel: membro}, true, false},
		{"outro escritório", cacoproativo.Alvo{Tenant: outro, Responsavel: membro, Papel: sessao.Admin}, false, false},
	}
	for _, c := range casos {
		txt, err := contexto(t.Context(), c.alvo, time.Now())
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(txt, "Sigilo") != c.sigil || strings.Contains(txt, "Aberta") != c.aberta || strings.Contains(txt, "Avulsa") != c.aberta {
			t.Errorf("%s: quero abertas=%v privada=%v, veio:\n%s", c.nome, c.aberta, c.sigil, txt)
		}
		if strings.Contains(txt, "Partilha") != c.sigil || strings.Contains(txt, "wi-fi") != c.aberta {
			t.Errorf("%s: memórias: quero comum=%v privada=%v, veio:\n%s", c.nome, c.aberta, c.sigil, txt)
		}
		if quer := c.alvo.Papel == sessao.Admin; strings.Contains(txt, "Fatura do escritório") != quer { // a rodada não lê a caixa
			t.Errorf("%s: e-mails: quero %v, veio:\n%s", c.nome, quer, txt)
		}
		if quer := c.nome == "membro"; strings.Contains(txt, "Almoço") != quer { // a pessoal, só para o dono
			t.Errorf("%s: memória pessoal: quero %v, veio:\n%s", c.nome, quer, txt)
		}
	}
}

// A rodada recebe o prazo de amanhã mesmo com mais vencidos do que a seção mostra, e o total diz que há outros.
func TestContextoDoCaco_VencidosNaoEscondemOPrazoDeAmanha(t *testing.T) {
	pool := testebanco.Pool(t)
	hoje := processo.HojeSP(time.Now())
	var tenant pgtype.UUID
	err := pool.QueryRow(t.Context(), `WITH t AS (INSERT INTO tenants (nome) VALUES ('Escritório') RETURNING id),
		u AS (INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
			SELECT id, uuidv7()::text || '@teste.br', 'u', 'atendente', 'x' FROM t RETURNING tenant_id, id),
		p AS (INSERT INTO processos (tenant_id, numero_cnj) SELECT id, '50012341720234047100' FROM t RETURNING id),
		m AS (INSERT INTO movimentacoes (tenant_id, processo_id, origem, recebido_em, data_movimento, texto, criado_por)
			SELECT u.tenant_id, p.id, 'manual', now(), '2026-03-01', 'Intimação', u.id FROM u, p, generate_series(1, 18) RETURNING tenant_id, id),
		z AS (INSERT INTO prazos (tenant_id, movimentacao_id, dias, corrido, data_limite)
			SELECT tenant_id, id, 15, false, $1::date + CASE n WHEN 1 THEN 1 WHEN 2 THEN 4 ELSE -n END
			FROM (SELECT tenant_id, id, row_number() OVER ()::int AS n FROM m) m)
		SELECT id FROM t`, hoje).Scan(&tenant)
	if err != nil {
		t.Fatal(err)
	}
	ag, err := agenda.New(pool, nil, nil, []byte("chave-do-state"))
	if err != nil {
		t.Fatal(err)
	}
	contexto := contextoDoCaco(func(context.Context, pgtype.UUID) (email.Caixa, error) { return caixaFalsa{}, nil }, pool, ag)
	txt, err := contexto(t.Context(), cacoproativo.Alvo{Tenant: tenant}, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	amanha, depois := hoje.AddDate(0, 0, 1).Format("02/01/2006"), hoje.AddDate(0, 0, 4).Format("02/01/2006")
	if !strings.Contains(txt, "- "+amanha) || !strings.Contains(txt, "são 17 até") || strings.Contains(txt, depois) {
		t.Errorf("quero o prazo de %s, o total de 17 e nada de %s, veio:\n%s", amanha, depois, txt)
	}
}

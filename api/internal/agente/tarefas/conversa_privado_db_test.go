package tarefas

import (
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia/iateste"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
	"github.com/Crud-Make/nm2/api/internal/usuario"
)

// atribuir pede atribuir_responsavel à conversa: sem aceite, como quem propõe; com aceite, como o cartão confirmado.
func atribuir(t *testing.T, pool *pgxpool.Pool, quem sessao.Identidade, id string, aceite bool) (*equipe.Portao, ia.Resultado) {
	t.Helper()
	pt := &equipe.Portao{Dominio: "tarefas", Teto: equipe.TetoPadrao}
	if aceite {
		pt.Liberada = AtribuirResponsavel.Nome
	}
	f := iateste.Novo(chamada(AtribuirResponsavel.Nome, `{"tarefaId":"`+id+`","responsavel":"Bruno"}`), iateste.Texto("pronto"))
	u := usuario.New(pool)
	_, err := NovaConversa(pool, tarefa.Donos{Nomes: u.Nomes}, u.Equipe, nil, f).ResponderEquipe(equipe.ComPortao(t.Context(), pt),
		equipe.Pedido{Quem: quem, Agora: time.Now(), Mensagens: []ia.Mensagem{{Papel: ia.PapelUsuario, Texto: "troca"}}})
	if err != nil {
		t.Fatal(err)
	}
	ms := f.Pedidos()[1].Mensagens
	return pt, ms[len(ms)-1].Resultados[0]
}

// Espaço privado (055-A1) na atribuir_responsavel: quem não vê a tarefa nem propõe nem executa, com a mesma resposta
// da tarefa que não existe; tarefa sem lista ou de espaço aberto segue como antes.
func TestAtribuirResponsavel_EspacoPrivado(t *testing.T) {
	pool := testebanco.Pool(t)
	a, b := novoEscritorio(t, pool), novoEscritorio(t, pool)
	var bruno, privada, aberta, semLista pgtype.UUID
	scan(t, pool, `INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
		VALUES ($1, uuidv7()::text || '@teste.local', 'Bruno', 'atendente', 'x') RETURNING id`, &bruno, a.tenant)
	naLista := `WITH e AS (INSERT INTO espacos (tenant_id, nome, privado, ordem) VALUES ($1, $2, $3, $4) RETURNING id),
		m AS (INSERT INTO espacos_membros (tenant_id, espaco_id, usuario_id) SELECT $1, id, $5 FROM e),
		l AS (INSERT INTO listas (tenant_id, espaco_id, nome, ordem) SELECT $1, id, 'Lista', 1 FROM e RETURNING id)
		INSERT INTO tarefas (tenant_id, descricao, origem, motivo, lista_id) SELECT $1, 'Sigilo', 'pessoa', 'x', id FROM l RETURNING id`
	scan(t, pool, naLista, &privada, a.tenant, "Sócios", true, "x8", a.usuario)
	scan(t, pool, naLista, &aberta, a.tenant, "Aberto", false, "x9", a.usuario)
	scan(t, pool, `INSERT INTO tarefas (tenant_id, descricao, origem, motivo) VALUES ($1, 'Solta', 'pessoa', 'x') RETURNING id`, &semLista, a.tenant)
	fora := sessao.Identidade{TenantID: a.tenant, UsuarioID: bruno, Papel: sessao.Atendente}
	casos := []struct {
		nome   string
		quem   sessao.Identidade
		tarefa pgtype.UUID
		ve     bool
	}{
		{"admin", sessao.Identidade{TenantID: a.tenant, UsuarioID: bruno, Papel: sessao.Admin}, privada, true},
		{"gestor", sessao.Identidade{TenantID: a.tenant, UsuarioID: bruno, Papel: sessao.Gestor}, privada, true},
		{"membro", sessao.Identidade{TenantID: a.tenant, UsuarioID: a.usuario, Papel: sessao.Atendente}, privada, true},
		{"de fora", fora, privada, false},
		{"de fora, espaço aberto", fora, aberta, true},
		{"de fora, sem lista", fora, semLista, true},
	}
	_, inexistente := atribuir(t, pool, fora, "00000000-0000-7000-8000-000000000001", true)
	for _, c := range casos {
		if _, err := pool.Exec(t.Context(), `UPDATE tarefas SET responsavel_id = NULL WHERE tenant_id = $1`, a.tenant); err != nil {
			t.Fatal(err)
		}
		pt, res := atribuir(t, pool, c.quem, c.tarefa.String(), false)
		if (pt.Proposta != nil) != c.ve || (!c.ve && res.Conteudo != inexistente.Conteudo) {
			t.Errorf("%s propôs %+v, %+v", c.nome, pt.Proposta, res)
		}
		_, res = atribuir(t, pool, c.quem, c.tarefa.String(), true)
		var resp pgtype.UUID
		scan(t, pool, `SELECT responsavel_id FROM tarefas WHERE id = $1`, &resp, c.tarefa)
		if res.Erro == c.ve || (resp == bruno) != c.ve || (!c.ve && res.Conteudo != inexistente.Conteudo) {
			t.Errorf("%s executou: %+v, responsável %v", c.nome, res, resp)
		}
	}
	pt, res := atribuir(t, pool, sessao.Identidade{TenantID: b.tenant, UsuarioID: b.usuario, Papel: sessao.Admin}, privada.String(), false)
	if pt.Proposta != nil || !res.Erro {
		t.Errorf("outro escritório propôs %+v, %+v", pt.Proposta, res)
	}
}

// Espaço privado (055-A1) na vincular_tarefa_a_pasta (spec 100): quem não vê a tarefa nem propõe nem liga, com a mesma
// resposta da tarefa que não existe, e nada fica em Ações do Caco.
func TestVincularTarefaAPasta_EspacoPrivado(t *testing.T) {
	pool := testebanco.Pool(t)
	c, b := novoCenarioPasta(t, pool), novoEscritorio(t, pool)
	var lista, fora pgtype.UUID
	scan(t, pool, `INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
		VALUES ($1, uuidv7()::text || '@teste.local', 'Bruno', 'atendente', 'x') RETURNING id`, &fora, c.tenant)
	scan(t, pool, `WITH e AS (INSERT INTO espacos (tenant_id, nome, privado, ordem) VALUES ($1, 'Sócios', true, 'x8') RETURNING id),
		m AS (INSERT INTO espacos_membros (tenant_id, espaco_id, usuario_id) SELECT $1, id, $2 FROM e)
		INSERT INTO listas (tenant_id, espaco_id, nome, ordem) SELECT $1, id, 'Lista', 1 FROM e RETURNING id`, &lista, c.tenant, c.usuario)
	scan(t, pool, `UPDATE tarefas SET lista_id = $2 WHERE id = $1 RETURNING lista_id`, &lista, c.tar, lista)
	pessoa := func(id pgtype.UUID, p sessao.Papel) sessao.Identidade {
		return sessao.Identidade{TenantID: c.tenant, UsuarioID: id, Papel: p}
	}
	inexistente, _ := pedirVinculo(t, pool, pessoa(fora, sessao.Atendente), c.outro, "Maria Souza", true)
	for _, x := range []struct {
		nome string
		quem sessao.Identidade
		ve   bool
	}{
		{"de fora", pessoa(fora, sessao.Atendente), false},
		{"outro escritório", sessao.Identidade{TenantID: b.tenant, UsuarioID: b.usuario, Papel: sessao.Admin}, false},
		{"membro", c.quem, true}, {"gestor", pessoa(fora, sessao.Gestor), true}, {"admin", pessoa(fora, sessao.Admin), true},
	} {
		if _, err := pool.Exec(t.Context(), `WITH d AS (DELETE FROM caco_acoes WHERE tenant_id = $1)
			UPDATE tarefas SET cliente_id = NULL WHERE tenant_id = $1`, c.tenant); err != nil {
			t.Fatal(err)
		}
		res, pt := pedirVinculo(t, pool, x.quem, c.tar, "Maria Souza", false)
		if (pt.Proposta != nil) != x.ve || (!x.ve && res.Conteudo != inexistente.Conteudo) {
			t.Errorf("%s propôs %+v, %+v", x.nome, pt.Proposta, res)
		}
		res, _ = pedirVinculo(t, pool, x.quem, c.tar, "Maria Souza", true)
		if res.Erro == x.ve || c.clienteDe(c.tar).Valid != x.ve || (c.acoes() == 1) != x.ve || (!x.ve && res.Conteudo != inexistente.Conteudo) {
			t.Errorf("%s ligou: %+v, cliente %v, ações %d", x.nome, res, c.clienteDe(c.tar), c.acoes())
		}
	}
}

// pedirVinculo pede vincular_tarefa_a_pasta: sem liberada, vira cartão; com liberada, liga direto, como no teto nível 3.
func pedirVinculo(t *testing.T, pool *pgxpool.Pool, quem sessao.Identidade, id pgtype.UUID, cliente string, liberada bool) (ia.Resultado, *equipe.Portao) {
	t.Helper()
	pt := &equipe.Portao{Dominio: "tarefas", Teto: equipe.TetoPadrao}
	if liberada {
		pt.Liberada = VincularTarefaAPasta.Nome
	}
	f := iateste.Novo(chamada(VincularTarefaAPasta.Nome, `{"tarefaId":"`+id.String()+`","cliente":"`+cliente+`"}`), iateste.Texto("pronto"))
	u := usuario.New(pool)
	c := NovaConversa(pool, tarefa.Donos{Nomes: u.Nomes}, u.Equipe, nil, f).ComPasta(pastaFalsa{pool: pool})
	if _, err := c.ResponderEquipe(equipe.ComPortao(t.Context(), pt),
		equipe.Pedido{Quem: quem, Agora: time.Now(), Mensagens: []ia.Mensagem{{Papel: ia.PapelUsuario, Texto: "é da Maria"}}}); err != nil {
		t.Fatal(err)
	}
	ms := f.Pedidos()[1].Mensagens
	return ms[len(ms)-1].Resultados[0], pt
}

package tarefas

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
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
	"github.com/Crud-Make/nm2/api/internal/tarefa"
	"github.com/Crud-Make/nm2/api/internal/usuario"
)

// Spec 057 contra o Postgres: a conversa do Tarefas só lê o que quem pergunta vê e só grava completa.

func chamada(nome, entrada string) iateste.Passo {
	return iateste.Chamadas(ia.Chamada{ID: "c1", Nome: nome, Entrada: json.RawMessage(entrada)})
}

// perguntar roda a conversa com uma chamada de ferramenta e devolve a resposta e o que a ferramenta deu ao modelo.
func perguntar(t *testing.T, pool *pgxpool.Pool, quem sessao.Identidade, passo iateste.Passo) (equipe.Resposta, ia.Resultado) {
	t.Helper()
	f := iateste.Novo(passo, iateste.Texto("pronto"))
	u := usuario.New(pool)
	c := NovaConversa(pool, tarefa.Donos{Nomes: u.Nomes}, u.Equipe, nil, f)
	r, err := c.ResponderEquipe(comTetoExecutivo(t), equipe.Pedido{Quem: quem, Agora: time.Now(),
		Mensagens: []ia.Mensagem{{Papel: ia.PapelUsuario, Texto: "pergunta"}}})
	if err != nil {
		t.Fatal(err)
	}
	ps := f.Pedidos()
	if len(ps) != 2 || len(ps[0].Ferramentas) != len(FerramentasDaConversa)+len(FerramentasDeProposta) {
		t.Fatalf("pedidos = %d, ferramentas = %d", len(ps), len(ps[0].Ferramentas))
	}
	ms := ps[1].Mensagens
	return r, ms[len(ms)-1].Resultados[0]
}

func entrada(t *testing.T, pool *pgxpool.Pool, quem sessao.Identidade) pgtype.UUID {
	t.Helper()
	es, err := tarefa.Arvore(t.Context(), pool, quem, false)
	if err != nil || len(es) == 0 || len(es[0].Listas) == 0 {
		t.Fatalf("árvore = %+v, %v", es, err)
	}
	var id pgtype.UUID
	if err := id.Scan(es[0].Listas[0].ID); err != nil {
		t.Fatal(err)
	}
	return id
}

func TestConversa_ListasSoDoQueAPessoaVe(t *testing.T) {
	pool := testebanco.Pool(t)
	a, b := novoEscritorio(t, pool), novoEscritorio(t, pool)
	quemA := sessao.Identidade{TenantID: a.tenant, UsuarioID: a.usuario, Papel: sessao.Atendente}
	quemB := sessao.Identidade{TenantID: b.tenant, UsuarioID: b.usuario, Papel: sessao.Atendente}
	entradaA, entradaB := entrada(t, pool, quemA), entrada(t, pool, quemB)
	var sigilo pgtype.UUID
	scan(t, pool, `WITH e AS (INSERT INTO espacos (tenant_id, nome, privado, ordem) VALUES ($1, 'Sócios', true, 9) RETURNING id)
		INSERT INTO listas (tenant_id, espaco_id, nome, ordem) SELECT $1, id, 'Sigilo', 1 FROM e RETURNING id`, &sigilo, a.tenant)
	r, res := perguntar(t, pool, quemA, chamada(ListarListas.Nome, `{}`))
	if res.Erro || !strings.Contains(res.Conteudo, entradaA.String()) || strings.Contains(res.Conteudo, "Sigilo") ||
		strings.Contains(res.Conteudo, entradaB.String()) || r.Ferramentas[0] != ListarListas.Nome {
		t.Errorf("listar_listas = %+v, %s", r, res.Conteudo)
	}
	for _, lista := range []pgtype.UUID{sigilo, entradaB} {
		_, res = perguntar(t, pool, quemA, chamada(ListarTarefasDaLista.Nome, `{"listaId":"`+lista.String()+`"}`))
		if !res.Erro || res.Conteudo != naoAchou {
			t.Errorf("lista %s sem acesso devolveu %+v", lista, res)
		}
		_, res = perguntar(t, pool, quemA, chamada(VerStatusDaLista.Nome, `{"donoTipo":"lista","id":"`+lista.String()+`"}`))
		if !res.Erro {
			t.Errorf("status da lista %s sem acesso devolveu %+v", lista, res)
		}
	}
}

func contarOrigem(t *testing.T, pool *pgxpool.Pool, tenant pgtype.UUID) int {
	t.Helper()
	var n int
	scan(t, pool, `SELECT count(*) FROM tarefas WHERE tenant_id = $1 AND origem = 'agente_interno'`, &n, tenant)
	return n
}

// Faltando prazo ou com responsável fora da equipe, vira proposta e nada é gravado.
func TestConversa_CriarTarefaFaltando(t *testing.T) {
	pool := testebanco.Pool(t)
	a := novoEscritorio(t, pool)
	quem := sessao.Identidade{TenantID: a.tenant, UsuarioID: a.usuario, Papel: sessao.Atendente}
	antes := contar(t, pool, a.tenant)
	r, res := perguntar(t, pool, quem, chamada(CriarTarefaPelaConversa.Nome, `{"descricao":"Ligar para a Maria","responsavel":"Ana"}`))
	if res.Erro || r.Proposta == nil || r.TarefaCriada.Valid || strings.Join(r.Proposta.Faltando, ",") != equipe.FaltaPrazo ||
		r.Proposta.Rascunho.ResponsavelID != a.usuario || contar(t, pool, a.tenant) != antes {
		t.Fatalf("sem prazo: %+v, %+v", r, res)
	}
	r, _ = perguntar(t, pool, quem, chamada(CriarTarefaPelaConversa.Nome, `{"descricao":"Ligar","responsavel":"Bruno","prazo":"2027-03-10"}`))
	if r.Proposta == nil || strings.Join(r.Proposta.Faltando, ",") != equipe.FaltaResponsavel || contar(t, pool, a.tenant) != antes {
		t.Fatalf("responsável de fora: %+v", r)
	}
}

// O nome inteiro de quem pede, ou "eu", é quem pede, mesmo com homônimo; o nome que serve a duas outras pessoas segue faltando.
func TestConversa_ResponsavelEQuemPede(t *testing.T) {
	pool := testebanco.Pool(t)
	a := novoEscritorio(t, pool)
	var rui pgtype.UUID
	pessoa := `INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
		VALUES ($1, uuidv7()::text || '@teste.local', $2, 'atendente', 'x') RETURNING id`
	scan(t, pool, pessoa, &rui, a.tenant, "Rui")
	for _, nome := range []string{"Rui", "Rui Campos", "Dra. Ana"} {
		scan(t, pool, pessoa, new(pgtype.UUID), a.tenant, nome)
	}
	quem := sessao.Identidade{TenantID: a.tenant, UsuarioID: rui, Papel: sessao.Atendente}
	for nome, quer := range map[string]pgtype.UUID{"Rui": rui, " rui ": rui, "eu": rui, "Dra. Ana": {}} {
		r, _ := perguntar(t, pool, quem, chamada(CriarTarefaPelaConversa.Nome, `{"descricao":"Ligar","responsavel":"`+nome+`"}`))
		if r.Proposta == nil || r.Proposta.Rascunho.ResponsavelID != quer || slices.Contains(r.Proposta.Faltando, equipe.FaltaResponsavel) == quer.Valid {
			t.Errorf("%q: proposta = %+v", nome, r.Proposta)
		}
	}
}

// A lista diz o cliente da tarefa que tem um; quem não vê o espaço privado não recebe nem a tarefa nem o cliente.
func TestConversa_ListaTrazOCliente(t *testing.T) {
	pool := testebanco.Pool(t)
	a := novoEscritorio(t, pool)
	quem := sessao.Identidade{TenantID: a.tenant, UsuarioID: a.usuario, Papel: sessao.Atendente}
	lista := entrada(t, pool, quem)
	for _, cliente := range []pgtype.UUID{a.cliente, {}} {
		n := tarefa.Nova{Descricao: "Ligar", ResponsavelID: a.usuario}
		n.ListaID, n.ClienteID = lista, cliente
		if _, err := tarefa.CriarPelaConversa(t.Context(), pool, tarefa.Donos{Nomes: usuario.New(pool).Nomes}, quem, n); err != nil {
			t.Fatal(err)
		}
	}
	listar := chamada(ListarTarefasDaLista.Nome, `{"listaId":"`+lista.String()+`"}`)
	_, res := perguntar(t, pool, quem, listar)
	if res.Erro || strings.Count(res.Conteudo, `"descricao":"Ligar"`) != 2 || strings.Count(res.Conteudo, `"cliente":"Maria Souza"`) != 1 {
		t.Errorf("lista = %+v", res)
	}
	if _, err := pool.Exec(t.Context(), `UPDATE espacos SET privado = true WHERE tenant_id = $1`, a.tenant); err != nil {
		t.Fatal(err)
	}
	if _, res = perguntar(t, pool, quem, listar); !res.Erro || res.Conteudo != naoAchou {
		t.Errorf("quem não vê o espaço recebeu %+v", res)
	}
}

func TestConversa_CriarTarefaCompleta(t *testing.T) {
	pool := testebanco.Pool(t)
	a := novoEscritorio(t, pool)
	quem := sessao.Identidade{TenantID: a.tenant, UsuarioID: a.usuario, Papel: sessao.Atendente}
	lista := entrada(t, pool, quem)
	r, res := perguntar(t, pool, quem, chamada(CriarTarefaPelaConversa.Nome,
		`{"descricao":"Ligar para a Maria","responsavel":"dra. ana","prazo":"2027-03-10T14:30","listaId":"`+lista.String()+`"}`))
	if res.Erro || r.Proposta != nil || !r.TarefaCriada.Valid || contarOrigem(t, pool, a.tenant) != 1 {
		t.Fatalf("completa: %+v, %+v", r, res)
	}
	var comHora bool
	var prazo time.Time
	scan(t, pool, `SELECT prazo, prazo_com_hora FROM tarefas WHERE tenant_id = $1 AND id = $2 AND lista_id = $3`,
		&[]any{&prazo, &comHora}, a.tenant, r.TarefaCriada, lista)
	if !comHora || !prazo.Equal(time.Date(2027, 3, 10, 14, 30, 0, 0, tarefa.FusoSP)) {
		t.Errorf("prazo = %v, com hora = %v", prazo, comHora)
	}
	_, res = perguntar(t, pool, quem, chamada(ListarTarefasDaLista.Nome, `{"listaId":"`+lista.String()+`"}`))
	if res.Erro || !strings.Contains(res.Conteudo, "Ligar para a Maria") {
		t.Errorf("listar_tarefas_da_lista = %+v", res)
	}
}

// O modelo cai depois de a tarefa estar gravada: a resposta volta com a tarefa criada junto do erro.
func TestConversa_CriadaSobreviveAoErro(t *testing.T) {
	pool := testebanco.Pool(t)
	a := novoEscritorio(t, pool)
	quem := sessao.Identidade{TenantID: a.tenant, UsuarioID: a.usuario, Papel: sessao.Atendente}
	f := iateste.Novo(chamada(CriarTarefaPelaConversa.Nome, `{"descricao":"Ligar","responsavel":"Ana","prazo":"2027-03-10"}`),
		iateste.Falha(ia.ErrIndisponivel))
	u := usuario.New(pool)
	r, err := NovaConversa(pool, tarefa.Donos{Nomes: u.Nomes}, u.Equipe, nil, f).ResponderEquipe(comTetoExecutivo(t),
		equipe.Pedido{Quem: quem, Agora: time.Now(), Mensagens: []ia.Mensagem{{Papel: ia.PapelUsuario, Texto: "pergunta"}}})
	if !errors.Is(err, ia.ErrIndisponivel) || !r.TarefaCriada.Valid || r.Proposta != nil || contarOrigem(t, pool, a.tenant) != 1 {
		t.Errorf("resposta = %+v, err = %v", r, err)
	}
}

// comTetoExecutivo é o portão do escritório que liberou o nível 3: desde a spec 092 (a48ae48) criar_tarefa_pela_conversa
// é nível 3 e, sem portão, vale o TetoPadrao (nível 2), que a nega. Estes testes são da criação, com o nível liberado.
func comTetoExecutivo(t *testing.T) context.Context {
	t.Helper()
	return equipe.ComPortao(t.Context(), &equipe.Portao{Teto: equipe.NivelExecutivo})
}

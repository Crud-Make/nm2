package tarefa

import (
	"encoding/json"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

// Spec 055-D, consulta das tarefas (decisão 025) contra o Postgres: o cenário e o dono (nó e escritório).

// cenarioConsulta: tenant A com o espaço público (Entrada e uma pasta com outra lista), um espaço privado de que a
// atendente não é membro e o tenant B; tarefas por nome.
type cenarioConsulta struct {
	c                                    clicknm
	pool                                 *pgxpool.Pool
	atendente, outra                     sessao.Identidade
	pasta, lista2, privEspaco, listaPriv pgtype.UUID
	aberto, ativo, fechado               pgtype.UUID
	tag1, tag2                           pgtype.UUID
	op1, op2                             string
	campos                               map[string]pgtype.UUID
	tarefas                              map[string]pgtype.UUID
	listaB, campoB                       pgtype.UUID
}

// semente é a tarefa gravada direto no banco, com o que a consulta lê.
type semente struct {
	nome          string
	lista, status pgtype.UUID
	prio          string
	fechada       bool
	prazo, inicio *time.Time
	pai           pgtype.UUID
	ordem         string
	resp, tags    []pgtype.UUID
	arquivada     bool
}

func (s *cenarioConsulta) semear(t *testing.T, tenant pgtype.UUID, x semente) pgtype.UUID {
	t.Helper()
	if x.prio == "" {
		x.prio = "media"
	}
	status, concluida := "pendente", pgtype.Timestamptz{}
	if x.fechada {
		status, concluida = "concluida", pgtype.Timestamptz{Time: time.Now(), Valid: true}
	}
	ordem := pgtype.Text{String: x.ordem, Valid: x.ordem != ""}
	autor := s.c.usuario
	if tenant != s.c.tenant {
		autor = pgtype.UUID{}
	}
	var id pgtype.UUID
	err := s.pool.QueryRow(t.Context(), `INSERT INTO tarefas (tenant_id, descricao, prioridade, origem, lista_id, status_id,
		status, concluida_em, prazo, inicio, tarefa_pai_id, ordem, criada_por, arquivada_em)
		VALUES ($1, $2, $3, 'pessoa', $4, $5, $6, $7, $8, $9, $10, $11, $12, CASE WHEN $13::boolean THEN now() END) RETURNING id`,
		tenant, x.nome, x.prio, x.lista, x.status, status, concluida, x.prazo, x.inicio, x.pai, ordem, autor, x.arquivada).Scan(&id)
	if err != nil {
		t.Fatalf("semear %s: %v", x.nome, err)
	}
	for i, u := range x.resp {
		s.exec(t, `INSERT INTO tarefas_responsaveis (tenant_id, tarefa_id, usuario_id, criado_em)
			VALUES ($1, $2, $3, now() + make_interval(secs => $4))`, tenant, id, u, i)
		if i == 0 {
			s.exec(t, `UPDATE tarefas SET responsavel_id = $3 WHERE tenant_id = $1 AND id = $2`, tenant, id, u)
		}
	}
	for _, g := range x.tags {
		s.exec(t, `INSERT INTO tarefas_tags (tenant_id, tarefa_id, tag_id) VALUES ($1, $2, $3)`, tenant, id, g)
	}
	s.tarefas[x.nome] = id
	return id
}

func (s *cenarioConsulta) exec(t *testing.T, sql string, args ...any) {
	t.Helper()
	if _, err := s.pool.Exec(t.Context(), sql, args...); err != nil {
		t.Fatal(err)
	}
}

// diaSP é o meio-dia (São Paulo) de hoje mais d dias.
func diaSP(d int) *time.Time {
	sp, _ := time.LoadLocation(fusoClickNM)
	h := time.Now().In(sp)
	v := time.Date(h.Year(), h.Month(), h.Day()+d, 12, 0, 0, 0, sp)
	return &v
}

func novoCenarioConsulta(t *testing.T) *cenarioConsulta {
	t.Helper()
	pool := testebanco.Pool(t)
	s := &cenarioConsulta{c: novoClickNM(t, pool), pool: pool, campos: map[string]pgtype.UUID{}, tarefas: map[string]pgtype.UUID{}}
	s.atendente = atendenteChamado(t, pool, s.c.escritorio, "Bia")
	s.outra = atendenteChamado(t, pool, s.c.escritorio, "Caio")
	q := db.New(pool)
	for _, st := range statusDaLista(t, q, s.c.tenant, s.c.lista) {
		switch st.Grupo {
		case GrupoNaoIniciado:
			s.aberto = st.ID
		case GrupoAtivo:
			s.ativo = st.ID
		case GrupoFechado:
			s.fechado = st.ID
		}
	}
	s.exec(t, `INSERT INTO pastas (tenant_id, espaco_id, nome, ordem) VALUES ($1, $2, 'Pasta', 'b')`, s.c.tenant, s.c.espaco)
	if err := pool.QueryRow(t.Context(), `SELECT id FROM pastas WHERE tenant_id = $1`, s.c.tenant).Scan(&s.pasta); err != nil {
		t.Fatal(err)
	}
	s.lista2 = novaLista(t, pool, s.c, s.pasta, "b")
	s.privEspaco, s.listaPriv, _ = privado(t, pool, s.c)
	s.semearTags(t)
	s.semearCampos(t)
	s.semearTarefas(t)
	s.semearB(t)
	return s
}

func statusDaLista(t *testing.T, q *db.Queries, tenant, lista pgtype.UUID) []db.StatusEmVigorDaListaRow {
	t.Helper()
	sts, err := q.StatusEmVigorDaLista(t.Context(), db.StatusEmVigorDaListaParams{TenantID: tenant, ListaID: lista})
	if err != nil {
		t.Fatal(err)
	}
	return sts
}

func (s *cenarioConsulta) semearTags(t *testing.T) {
	t.Helper()
	for i, nome := range []string{"Urgente", "Cliente"} {
		var id pgtype.UUID
		if err := s.pool.QueryRow(t.Context(), `INSERT INTO tags_tarefa (tenant_id, espaco_id, nome, cor)
			VALUES ($1, $2, $3, '#112233') RETURNING id`, s.c.tenant, s.c.espaco, nome).Scan(&id); err != nil {
			t.Fatal(err)
		}
		if i == 0 {
			s.tag1 = id
		} else {
			s.tag2 = id
		}
	}
}

func (s *cenarioConsulta) semearTarefas(t *testing.T) {
	t.Helper()
	l1, u := s.c.lista, s.c.usuario
	alfa := s.semear(t, s.c.tenant, semente{nome: "Alfa", lista: l1, status: s.aberto, prio: "alta", prazo: diaSP(-1),
		inicio: diaSP(-3), ordem: "a", resp: []pgtype.UUID{u}, tags: []pgtype.UUID{s.tag1}})
	s.semear(t, s.c.tenant, semente{nome: "Bravo", lista: l1, status: s.ativo, prio: "urgente", prazo: diaSP(0),
		ordem: "b", resp: []pgtype.UUID{s.outra.UsuarioID}, tags: []pgtype.UUID{s.tag2}})
	s.semear(t, s.c.tenant, semente{nome: "Charlie", lista: l1, status: s.fechado, prio: "baixa", fechada: true, ordem: "c"})
	s.semear(t, s.c.tenant, semente{nome: "Delta", lista: s.lista2, status: s.aberto, prazo: diaSP(30), ordem: "a"})
	s.semear(t, s.c.tenant, semente{nome: "Sub", lista: l1, status: s.aberto, prio: "baixa", pai: alfa,
		resp: []pgtype.UUID{s.outra.UsuarioID}})
	s.semear(t, s.c.tenant, semente{nome: "Privada", lista: s.listaPriv, status: statusDaLista(t, db.New(s.pool),
		s.c.tenant, s.listaPriv)[0].ID})
	s.semear(t, s.c.tenant, semente{nome: "Arquivada", lista: l1, status: s.aberto, arquivada: true})
	s.semearValores(t)
}

// semearB é o tenant B com uma tarefa e um campo de texto.
func (s *cenarioConsulta) semearB(t *testing.T) {
	t.Helper()
	b := novoClickNM(t, s.pool)
	s.listaB = b.lista
	s.semear(t, b.tenant, semente{nome: "Bê", lista: b.lista, status: statusDaLista(t, db.New(s.pool), b.tenant, b.lista)[0].ID})
	s.campoB = novoCampo(t, db.New(s.pool), b.escritorio, "Texto B", db.CriarCampoParams{Tipo: tipoCampoTexto, EspacoID: b.espaco}).ID
}

// consultar roda o caso de uso com a config em JSON.
func (s *cenarioConsulta) consultar(t *testing.T, quem sessao.Identidade, dono DonoVisualizacao, cfg string, grupo *string, pagina int) (ResultadoConsulta, error) {
	t.Helper()
	var c ConfigVisualizacao
	if err := json.Unmarshal([]byte(cfg), &c); err != nil {
		t.Fatalf("config %s: %v", cfg, err)
	}
	return ConsultarTarefasClickNM(t.Context(), s.pool, quem, PedidoConsulta{Dono: dono, Config: c, Grupo: grupo, Pagina: pagina})
}

func (s *cenarioConsulta) nomes(t *testing.T, quem sessao.Identidade, dono DonoVisualizacao, cfg string) []string {
	t.Helper()
	r, err := s.consultar(t, quem, dono, cfg, nil, 1)
	if err != nil {
		t.Fatalf("consultar %s: %v", cfg, err)
	}
	return nomesDe(r)
}

// nomesDe são as descrições de todas as tarefas da resposta, ordenadas e sem repetir.
func nomesDe(r ResultadoConsulta) []string {
	var ns []string
	for _, g := range r.Grupos {
		for _, t := range g.Tarefas {
			ns = append(ns, t.Descricao)
		}
	}
	slices.Sort(ns)
	return slices.Compact(ns)
}

var escritorioDono = DonoVisualizacao{Tipo: donoEscritorio}

func TestConsultaDonoEEscritorio(t *testing.T) {
	s := novoCenarioConsulta(t)
	no := func(tipo string, id pgtype.UUID) DonoVisualizacao {
		return DonoVisualizacao{Tipo: tipo, ID: id.String()}
	}
	casos := []struct {
		nome string
		quem sessao.Identidade
		dono DonoVisualizacao
		cfg  string
		quer []string
	}{
		{"escritório do admin vê o privado", s.c.quem(), escritorioDono, `{}`, []string{"Alfa", "Bravo", "Delta", "Privada"}},
		{"escritório da atendente não vê o privado", s.atendente, escritorioDono, `{}`, []string{"Alfa", "Bravo", "Delta"}},
		{"com fechadas", s.atendente, escritorioDono, `{"incluirFechadas":true}`, []string{"Alfa", "Bravo", "Charlie", "Delta"}},
		{"lista", s.atendente, no(noLista, s.c.lista), `{}`, []string{"Alfa", "Bravo"}},
		{"pasta junta as listas dela", s.atendente, no(noPasta, s.pasta), `{}`, []string{"Delta"}},
		{"espaço junta as listas e as das pastas", s.atendente, no(noEspaco, s.c.espaco), `{}`, []string{"Alfa", "Bravo", "Delta"}},
	}
	for _, k := range casos {
		if got := s.nomes(t, k.quem, k.dono, k.cfg); !slices.Equal(got, k.quer) {
			t.Errorf("%s: %v, quero %v", k.nome, got, k.quer)
		}
	}
	for _, d := range []DonoVisualizacao{no(noLista, s.listaB), no(noLista, s.listaPriv), no(noEspaco, s.privEspaco)} {
		if _, err := s.consultar(t, s.atendente, d, `{}`, nil, 1); !errors.Is(err, ErrNoNaoEncontrado) {
			t.Errorf("dono %v: %v, quero 404", d, err)
		}
	}
	if _, err := s.consultar(t, s.atendente, DonoVisualizacao{Tipo: noLista}, `{}`, nil, 1); !ehRegra(err, 422) {
		t.Errorf("lista sem id: %v, quero 422", err)
	}
}

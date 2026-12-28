package tarefa

import (
	"errors"
	"maps"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/plataforma/servidor"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// A tarefa de espaço privado nas leituras fora da lista (avisos, números da agenda, ficha): admin, gestor e membro
// veem; o atendente de fora e o outro escritório não; a sem lista e a de espaço aberto continuam de todos.

// cenarioPrivado é um escritório com espaço privado e quem lê: true = vê o privado.
type cenarioPrivado struct {
	c         clicknm
	pool      *pgxpool.Pool
	listaPriv pgtype.UUID
	leitores  map[string]sessao.Identidade
}

var vePrivado = map[string]bool{"admin": true, "gestor": true, "membro": true, "fora": false}

func novoCenarioPrivado(t *testing.T) cenarioPrivado {
	t.Helper()
	pool := testebanco.Pool(t)
	c := novoClickNM(t, pool)
	espaco, lista, _ := privado(t, pool, c)
	s := cenarioPrivado{c: c, pool: pool, listaPriv: lista, leitores: map[string]sessao.Identidade{}}
	for nome := range vePrivado {
		s.leitores[nome] = atendenteNovo(t, pool, c.escritorio)
	}
	for nome, papel := range map[string]sessao.Papel{"admin": sessao.Admin, "gestor": sessao.Gestor} {
		quem := s.leitores[nome]
		quem.Papel = papel
		s.leitores[nome] = quem
	}
	if _, err := pool.Exec(t.Context(), `INSERT INTO espacos_membros (tenant_id, espaco_id, usuario_id) VALUES ($1, $2, $3)`,
		c.tenant, espaco, s.leitores["membro"].UsuarioID); err != nil {
		t.Fatal(err)
	}
	return s
}

// nova grava a tarefa direto no banco, na lista dada (nula = sem lista).
func (s cenarioPrivado) nova(t *testing.T, descricao string, lista pgtype.UUID, p db.CriarTarefaParams) pgtype.UUID {
	t.Helper()
	p.Descricao = descricao
	q := db.New(s.pool)
	id := criar(t, q, s.c.escritorio, p).ID
	if lista.Valid {
		paraLista(t, s.pool, s.c, id, lista, statusDaLista(t, q, s.c.tenant, lista)[0].ID)
	}
	return id
}

func TestAvisoDaCobrancaNaoLevaTarefaPrivada(t *testing.T) {
	s := novoCenarioPrivado(t)
	lugares := map[string]pgtype.UUID{"Sigilo": s.listaPriv, "Aberta": s.c.lista, "Avulsa": {}}
	ids := map[string]pgtype.UUID{}
	for nome, lista := range lugares {
		ids[nome] = s.nova(t, nome, lista, db.CriarTarefaParams{Prioridade: "urgente", Prazo: prazoEm(24 * time.Hour), ResponsavelID: s.leitores["membro"].UsuarioID})
		if _, err := s.pool.Exec(t.Context(), `UPDATE tarefas SET atualizada_em = now() - interval '25 hours' WHERE id = $1`, ids[nome]); err != nil {
			t.Fatal(err)
		}
	}
	if err := Cobrar(t.Context(), s.pool, hojeAs(9, 0)); err != nil {
		t.Fatal(err)
	}
	for _, tipo := range []string{"tarefa_fatal", "tarefa_urgente_parada"} {
		for nome, id := range ids {
			av := avisoComCorpo(t, s.pool, s.c.tenant, tipo, id)
			if len(av) != 1 {
				t.Fatalf("%s de %s: %v, quero 1 aviso", tipo, nome, av)
			}
			if nome == "Sigilo" && (strings.Contains(av[0], "Sigilo") || strings.Contains(av[0], "Bia")) {
				t.Errorf("%s vazou a tarefa privada: %s", tipo, av[0])
			}
			if nome != "Sigilo" && !strings.Contains(av[0], nome) {
				t.Errorf("%s da tarefa aberta perdeu o nome: %s", tipo, av[0])
			}
		}
	}
}

func TestNumerosDaAgendaRespeitamEspacoPrivado(t *testing.T) {
	s := novoCenarioPrivado(t)
	reuniao := func(d time.Duration) db.CriarTarefaParams {
		return db.CriarTarefaParams{Tipo: pgtype.Text{String: "reuniao", Valid: true}, Inicio: prazoEm(d), DuracaoMin: pgtype.Int4{Int32: 30, Valid: true}}
	}
	s.nova(t, "Sigilo começou", s.listaPriv, reuniao(0))
	s.nova(t, "Sigilo próxima", s.listaPriv, reuniao(time.Minute))
	s.nova(t, "Aberta próxima", s.c.lista, reuniao(2*time.Minute))
	s.nova(t, "Aberta atrasada", s.c.lista, db.CriarTarefaParams{Prazo: prazoEm(-time.Hour)})
	s.nova(t, "Avulsa atrasada", pgtype.UUID{}, db.CriarTarefaParams{Prazo: prazoEm(-time.Hour)})
	sess := sessoesFalsas{"outro": gestorDe(novoEscritorio(t, s.pool))}
	for nome, quem := range s.leitores {
		sess[nome] = quem
	}
	m := mesa{pool: s.pool, h: servidor.New(s.pool, "teste", Rotas(sess, s.pool, Donos{})...)}
	for nome, ve := range vePrivado {
		st, d := m.pedir(t, nome, http.MethodGet, "/v1/agenda/numeros", "")
		if st != http.StatusOK {
			t.Fatalf("%s: %d %v", nome, st, d)
		}
		conferirNumeros(t, nome, d, ve)
	}
	if st, d := m.pedir(t, "outro", http.MethodGet, "/v1/agenda/numeros", ""); st != http.StatusOK || d["atrasadas"] != 0.0 || d["proximaReuniao"] != nil {
		t.Errorf("outro escritório = %d %v, quero zerado", st, d)
	}
}

func conferirNumeros(t *testing.T, nome string, d map[string]any, ve bool) {
	t.Helper()
	atrasadas, titulo := 2.0, "Aberta próxima"
	if ve {
		atrasadas, titulo = 3, "Sigilo próxima"
	}
	if prox, _ := d["proximaReuniao"].(map[string]any); d["atrasadas"] != atrasadas || prox["titulo"] != titulo {
		t.Errorf("%s: %v, quero %v atrasadas e %q", nome, d, atrasadas, titulo)
	}
	// a aberta pode cair no dia ou na semana seguinte perto da meia-noite; a privada que começou, não
	hoje, semana := d["hoje"].(float64), d["reunioesSemana"].(float64)
	if ve && min(hoje, semana) < 1 || !ve && max(hoje, semana) > 1 {
		t.Errorf("%s: hoje %v, reuniões da semana %v", nome, hoje, semana)
	}
}

// maeComFilhas é uma tarefa da lista aberta com uma filha privada, uma da lista aberta e uma sem lista.
func (s cenarioPrivado) maeComFilhas(t *testing.T) pgtype.UUID {
	t.Helper()
	mae := s.nova(t, "Mãe", s.c.lista, db.CriarTarefaParams{})
	for nome, lista := range map[string]pgtype.UUID{"Sigilo": s.listaPriv, "Aberta": s.c.lista, "Avulsa": {}} {
		s.nova(t, nome, lista, db.CriarTarefaParams{TarefaPaiID: mae})
	}
	return mae
}

func nomesDosItens(itens []ItemDaLista) []string {
	var nomes []string
	for _, i := range itens {
		nomes = append(nomes, i.Descricao)
	}
	slices.Sort(nomes)
	return nomes
}

func TestSubtarefaPrivadaNaoSaiNaFichaNemNaContagem(t *testing.T) {
	s := novoCenarioPrivado(t)
	mae := s.maeComFilhas(t)
	for nome, ve := range vePrivado {
		quero := []string{"Aberta", "Avulsa"}
		if ve {
			quero = append(quero, "Sigilo")
		}
		f, err := VerTarefaCompleta(t.Context(), s.pool, s.leitores[nome], mae)
		if err != nil {
			t.Fatal(err)
		}
		if got := nomesDosItens(f.SubtarefasDiretas); !slices.Equal(got, quero) || f.Subtarefas.Total != int64(len(quero)) {
			t.Errorf("ficha para %s: %v e total %d, quero %v", nome, got, f.Subtarefas.Total, quero)
		}
		p, err := Listar(t.Context(), s.pool, s.leitores[nome], Filtros{}, 1)
		if err != nil {
			t.Fatal(err)
		}
		i := slices.IndexFunc(p.Itens, func(x Tarefa) bool { return x.Descricao == "Mãe" })
		if i < 0 || p.Itens[i].Subtarefas.Total != int64(len(quero)) {
			t.Errorf("lista para %s: %+v, quero %d subtarefas na mãe", nome, p.Itens, len(quero))
		}
		c, err := ConsultarTarefasClickNM(t.Context(), s.pool, s.leitores[nome], PedidoConsulta{Dono: DonoVisualizacao(donoLista(s.c.lista))})
		if err != nil {
			t.Fatal(err)
		}
		for _, g := range c.Grupos {
			for _, x := range g.Tarefas {
				if x.Descricao == "Mãe" && x.Subtarefas.Total != int64(len(quero)) {
					t.Errorf("consulta para %s: %d subtarefas na mãe, quero %d", nome, x.Subtarefas.Total, len(quero))
				}
			}
		}
	}
	if _, err := VerTarefaCompleta(t.Context(), s.pool, gestorDe(novoEscritorio(t, s.pool)), mae); !errors.Is(err, ErrNaoEncontrada) {
		t.Errorf("outro escritório abriu a ficha: %v", err)
	}
}

// Duplicar com subtarefas copia só as que a pessoa vê: a cópia não pode revelar a privada.
func TestDuplicarNaoCopiaSubtarefaPrivadaDeQuemNaoVe(t *testing.T) {
	s := novoCenarioPrivado(t)
	mae := s.maeComFilhas(t)
	for nome, quero := range map[string]int{"fora": 2, "membro": 3} {
		copia, err := DuplicarTarefa(t.Context(), s.pool, s.leitores[nome], mae, true, false, "")
		if err != nil {
			t.Fatal(err)
		}
		var n int
		if err := s.pool.QueryRow(t.Context(), `SELECT count(*) FROM tarefas WHERE tarefa_pai_id = $1`, uuidDe(t, copia.ID)).Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n != quero {
			t.Errorf("%s duplicou %d subtarefas, quero %d", nome, n, quero)
		}
	}
}

// Recorrência com "copiar subtarefas" fechada por quem não vê a privada: o ciclo seguinte nasce com ela, na mesma lista
// privada, e nada do que volta a quem fechou a revela.
func TestRecorrenciaLevaSubtarefaPrivadaSemRevelar(t *testing.T) {
	s := novoCenarioPrivado(t)
	fora, mae := s.leitores["fora"], s.maeComFilhas(t)
	comRecorrencia(t, s.pool, s.c, mae, `{"tipo":"semanal","intervalo":1,"acao":"nova","copiar":["subtarefas"]}`, time.Now())
	for ciclo := range 2 {
		if _, err := s.pool.Exec(t.Context(), `UPDATE tarefas SET status = 'concluida', concluida_em = now() WHERE tarefa_pai_id = $1 AND descricao <> 'Sigilo'`, mae); err != nil {
			t.Fatal(err)
		}
		f, err := MudarStatus(t.Context(), s.pool, fora, mae, "concluida")
		if err != nil || slices.Contains(f.Avisos, avisoSubtarefasAbertas) || f.Subtarefas.Total != 2 {
			t.Errorf("ciclo %d: fechar revela a privada aberta: %v, %d subtarefas, %v", ciclo, f.Avisos, f.Subtarefas.Total, err)
		}
		if err := s.pool.QueryRow(t.Context(), `SELECT id FROM tarefas WHERE tenant_id = $1 AND origem = 'recorrencia' AND chave_origem = $2::text`,
			s.c.tenant, mae).Scan(&mae); err != nil {
			t.Fatal(err)
		}
		s.conferirCiclo(t, mae, fora.UsuarioID)
	}
}

// conferirCiclo: a mãe nova tem a cópia privada na lista privada, de autoria de quem fechou, que só quem vê o espaço abre.
func (s cenarioPrivado) conferirCiclo(t *testing.T, mae, autor pgtype.UUID) {
	t.Helper()
	var copia, lista, criadaPor pgtype.UUID
	if err := s.pool.QueryRow(t.Context(), `SELECT id, lista_id, criada_por FROM tarefas WHERE tarefa_pai_id = $1 AND descricao = 'Sigilo'`, mae).
		Scan(&copia, &lista, &criadaPor); err != nil || lista != s.listaPriv || criadaPor != autor {
		t.Fatalf("cópia da privada na lista %v, de %v: %v", lista, criadaPor, err)
	}
	for nome, ve := range vePrivado {
		quero := []string{"Aberta", "Avulsa"}
		if ve {
			quero = append(quero, "Sigilo")
		}
		f, err := VerTarefaCompleta(t.Context(), s.pool, s.leitores[nome], mae)
		if got := nomesDosItens(f.SubtarefasDiretas); err != nil || !slices.Equal(got, quero) || f.Subtarefas.Total != int64(len(quero)) {
			t.Errorf("ciclo novo para %s: %v e total %d, quero %v (%v)", nome, got, f.Subtarefas.Total, quero, err)
		}
		if _, err := VerTarefaCompleta(t.Context(), s.pool, s.leitores[nome], copia); errors.Is(err, ErrNaoEncontrada) == ve {
			t.Errorf("%s abre a cópia privada: %v", nome, err)
		}
	}
}

// Apagar a mãe por quem não vê o privado: só perde a mãe a privada cuja mãe some; o que está debaixo dela fica como está.
func TestApagarMaeMantemArvorePrivada(t *testing.T) {
	s := novoCenarioPrivado(t)
	// nome → mãe; a inicial diz a lista: S (sigilo) na privada, o resto na aberta
	arvore := [][2]string{{"P", ""}, {"S1", "P"}, {"S2", "S1"}, {"S3", "P"}, {"C", "S3"}, {"S4", "C"}, {"E", "P"}, {"S5", "E"}, {"F", "E"}}
	for nome, quero := range map[string]map[string]string{
		"fora":   {"S1": "", "S2": "S1", "S3": "", "C": "S3", "S4": "C", "S5": ""},
		"membro": {}, "gestor": {}, "admin": {},
	} {
		ids := map[string]pgtype.UUID{}
		for _, x := range arvore {
			lista := s.c.lista
			if strings.HasPrefix(x[0], "S") {
				lista = s.listaPriv
			}
			ids[x[0]] = s.nova(t, x[0], lista, db.CriarTarefaParams{TarefaPaiID: ids[x[1]]})
		}
		if err := Apagar(t.Context(), s.pool, s.leitores[nome], ids["P"]); err != nil {
			t.Fatal(err)
		}
		linhas, err := s.pool.Query(t.Context(), `SELECT t.descricao, coalesce(m.descricao, '') FROM tarefas t
			LEFT JOIN tarefas m ON m.tenant_id = t.tenant_id AND m.id = t.tarefa_pai_id WHERE t.id = ANY($1)`, slices.Collect(maps.Values(ids)))
		if err != nil {
			t.Fatal(err)
		}
		ficou, filha, mae := map[string]string{}, "", ""
		if _, err := pgx.ForEachRow(linhas, []any{&filha, &mae}, func() error { ficou[filha] = mae; return nil }); err != nil {
			t.Fatal(err)
		}
		if !maps.Equal(ficou, quero) {
			t.Errorf("apagada por %s ficou %v, quero %v", nome, ficou, quero)
		}
	}
}

// Fechar a tarefa que espera por uma privada aberta: só quem vê o espaço recebe o aviso.
func TestAvisoDeDependenciaNaoRevelaTarefaPrivada(t *testing.T) {
	s := novoCenarioPrivado(t)
	for nome, ve := range vePrivado {
		tarefa := s.nova(t, "Espera", s.c.lista, db.CriarTarefaParams{})
		if _, err := s.pool.Exec(t.Context(), `INSERT INTO tarefas_dependencias (tenant_id, tarefa_id, espera_por_id) VALUES ($1, $2, $3)`,
			s.c.tenant, tarefa, s.nova(t, "Sigilo", s.listaPriv, db.CriarTarefaParams{})); err != nil {
			t.Fatal(err)
		}
		f, err := MudarStatus(t.Context(), s.pool, s.leitores[nome], tarefa, "concluida")
		if err != nil || slices.Contains(f.Avisos, avisoDependenciaAberta) != ve {
			t.Errorf("avisos para %s = %v (%v), quer dependencia_aberta: %v", nome, f.Avisos, err, ve)
		}
	}
}

package tarefa

import (
	"maps"
	"slices"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/tarefa/clickup/clickupteste"
)

// Spec 102, cenários 4 e 10: a Carla é responsável por t1 no ClickUp e entra na equipe depois da importação.

func (it *importacaoTeste) carlaNaEquipe(t *testing.T) {
	t.Helper()
	it.executar(t, `UPDATE usuarios SET email = 'x' || uuidv7() || '@teste.br' WHERE email = 'carla@fora.test' AND $1::uuid IS NOT NULL`)
	it.executar(t, `INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash) VALUES ($1, 'carla@fora.test', 'Dra. Carla', 'atendente', 'x')`)
}

func (it *importacaoTeste) carlaEmT1(t *testing.T) int {
	t.Helper()
	return it.contar(t, `SELECT count(*) FROM tarefas_responsaveis r JOIN usuarios u ON u.id = r.usuario_id
		WHERE r.tenant_id = $1 AND u.email = 'carla@fora.test' AND r.tarefa_id = `+idDaT1)
}

// mudancasDeT1 é o que a prévia veria agora, com a equipe do escritório.
func (it *importacaoTeste) mudancasDeT1(t *testing.T) mudancaDosLados {
	t.Helper()
	equipe := map[string]pgtype.UUID{}
	linhas, err := it.pool.Query(t.Context(), `SELECT lower(email), id FROM usuarios WHERE tenant_id = $1`, it.e.tenant)
	if err != nil {
		t.Fatal(err)
	}
	defer linhas.Close()
	for linhas.Next() {
		var email string
		var id pgtype.UUID
		if err := linhas.Scan(&email, &id); err != nil {
			t.Fatal(err)
		}
		equipe[email] = id
	}
	ts, _, err := it.s.Cliente(clickupteste.Token).Tarefas(t.Context(), clickupteste.ListaID, 0, time.Time{}, false)
	if err != nil {
		t.Fatal(err)
	}
	ms, err := (&execucao{tenant: it.e.tenant, equipe: equipe}).mudancasDasTarefas(t.Context(), it.q, ts)
	if err != nil {
		t.Fatal(err)
	}
	return ms["t1"]
}

func TestPessoaQueEntrouDepoisNaEquipe(t *testing.T) {
	it := mudancaTeste{preparo: semAnexoGrande}.importar(t)
	it.completa(t)
	if m := it.mudancasDeT1(t); len(m.ClickUp)+len(m.NM) != 0 {
		t.Fatalf("pessoa sem par gerou mudança: %+v", m)
	}
	it.carlaNaEquipe(t)
	it.retomar(t)
	it.rodarAteOFim(t)
	if it.carlaEmT1(t) != 0 {
		t.Fatal("a incremental não relê a tarefa que não mudou")
	}
	if m := it.mudancasDeT1(t); !slices.Equal(m.ClickUp, []string{campoResponsaveis}) || len(m.NM) != 0 {
		t.Fatalf("mudanças = %+v, quer só responsaveis no ClickUp", m)
	}
	r := it.completa(t)
	if n := r.Contagens["tarefa"]; it.carlaEmT1(t) != 1 || n == nil || n.Atualizados != 1 || len(it.conflitos(t)) != 0 {
		t.Fatalf("a completa devia atribuir a Carla só em t1: contagem %+v, conflitos %+v", n, it.conflitos(t))
	}
	it.executar(t, `DELETE FROM tarefas_responsaveis WHERE tenant_id = $1 AND usuario_id = (SELECT id FROM usuarios WHERE email = 'carla@fora.test')`)
	it.completa(t)
	if it.carlaEmT1(t) != 0 || len(it.conflitos(t)) != 0 {
		t.Fatal("a pessoa tirada à mão no NM voltou")
	}
}

// Com qualquer campo mudado no NM a pessoa nova não entra nem vira conflito, nem depois de resolver.
func TestPessoaNovaNaoMexeNaEditadaNoNM(t *testing.T) {
	it := mudancaTeste{}.importar(t)
	it.editarNoNM(t, "t1", "Do NM")
	it.carlaNaEquipe(t)
	antes := it.noNM(t, "t1")
	it.completa(t)
	if m := it.mudancasDeT1(t); !maps.Equal(antes, it.noNM(t, "t1")) || len(it.conflitos(t)) != 0 || len(m.ClickUp) != 0 {
		t.Fatalf("mudanças = %+v, conflitos %+v; quer a do NM intacta", m, it.conflitos(t))
	}
	it.s.Trocar(paginaT1, tituloT1, tituloT1B)
	it.completa(t)
	if err := (Importacoes{Banco: it.pool}).resolverConflito(t.Context(), gestorDe(it.e), it.conflitos(t)["t1"].id); err != nil {
		t.Fatal(err)
	}
	it.completa(t)
	if !maps.Equal(antes, it.noNM(t, "t1")) || len(it.conflitos(t)) != 0 {
		t.Fatal("resolver mantendo a do NM não segurou a tarefa")
	}
}

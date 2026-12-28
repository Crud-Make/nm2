package tarefa

import (
	"slices"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/tarefa/clickup/clickupteste"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// Spec 102, cenário 6: a permissão nunca abre. Nas fixtures, a Ana (papel 1) e o Bruno (3) são membros do workspace e a
// Carla (4) é convidada; o espaço 7002 é público e não tem membro próprio.

type equipeImportada struct{ ana, bruno, carla pgtype.UUID }

// equipeDoClickUp dá ao escritório três atendentes com os e-mails das fixtures (o e-mail é único no banco inteiro).
func equipeDoClickUp(t *testing.T, it *importacaoTeste) equipeImportada {
	t.Helper()
	pessoa := func(email string) pgtype.UUID {
		t.Helper()
		id := outroUsuario(t, it.pool, it.e.tenant)
		if _, err := it.pool.Exec(t.Context(), `UPDATE usuarios SET email = 'x' || uuidv7() || '@teste.br' WHERE email = $1`, email); err != nil {
			t.Fatal(err)
		}
		it.executar(t, `UPDATE usuarios SET email = $3 WHERE tenant_id = $1 AND id = $2`, id, email)
		return id
	}
	return equipeImportada{pessoa("ana@escritorio.test"), pessoa("bruno@escritorio.test"), pessoa("carla@fora.test")}
}

// conferirEspaco compara o privado e os membros do espaço do ClickUp no NM.
func conferirEspaco(t *testing.T, it *importacaoTeste, externo string, privado bool, membros ...pgtype.UUID) pgtype.UUID {
	t.Helper()
	var id pgtype.UUID
	var p bool
	var ms []pgtype.UUID
	if err := it.pool.QueryRow(t.Context(), `SELECT e.id, e.privado, coalesce((SELECT array_agg(m.usuario_id) FROM espacos_membros m
		WHERE m.tenant_id = e.tenant_id AND m.espaco_id = e.id), '{}') FROM espacos e JOIN importacoes_mapa i ON i.tenant_id = e.tenant_id
		AND i.tipo = 'espaco' AND i.id_interno = e.id WHERE e.tenant_id = $1 AND i.id_externo = $2`, it.e.tenant, externo).Scan(&id, &p, &ms); err != nil {
		t.Fatal(err)
	}
	certo := len(ms) == len(membros)
	for _, m := range membros {
		certo = certo && slices.Contains(ms, m)
	}
	if p != privado || !certo {
		t.Fatalf("espaço %s: privado %v, membros %v; quer %v e %v", externo, p, ms, privado, membros)
	}
	return id
}

func (it *importacaoTeste) ve(t *testing.T, usuario, espaco pgtype.UUID) bool {
	t.Helper()
	es, err := it.q.ListarEspacosVisiveis(t.Context(), db.ListarEspacosVisiveisParams{TenantID: it.e.tenant, UsuarioID: usuario})
	if err != nil {
		t.Fatal(err)
	}
	return slices.ContainsFunc(es, func(e db.ListarEspacosVisiveisRow) bool { return e.ID == espaco })
}

func (it *importacaoTeste) deNovo(t *testing.T) {
	t.Helper()
	it.retomar(t)
	it.rodarAteOFim(t)
}

func TestEspacoPublicoNasceFechadoENuncaAbre(t *testing.T) {
	it := novaImportacaoTeste(t)
	it.s.ComDoisEspacos()
	eq := equipeDoClickUp(t, it)
	_, r := it.rodarAteOFim(t)
	conferirEspaco(t, it, clickupteste.EspacoID, true, it.e.usuario, eq.ana, eq.bruno)
	espaco := conferirEspaco(t, it, clickupteste.EspacoDois, true, eq.ana, eq.bruno)
	if !it.ve(t, eq.ana, espaco) || it.ve(t, eq.carla, espaco) {
		t.Fatal("o espaço público do ClickUp devia aparecer para a Ana e não para a convidada")
	}
	if r.Contagens["espaco_membro"] != nil {
		t.Fatal("o tipo interno do mapa apareceu no relatório")
	}
	it.deNovo(t)
	conferirEspaco(t, it, clickupteste.EspacoDois, true, eq.ana, eq.bruno)

	it.executar(t, `UPDATE espacos SET privado = false WHERE tenant_id = $1 AND id = $2`, espaco)
	it.deNovo(t)
	conferirEspaco(t, it, clickupteste.EspacoDois, false, eq.ana, eq.bruno)

	it.s.Trocar("spaces_9001_dois_espacos.json", `"name":"Administrativo","private":false`, `"name":"Administrativo","private":true`)
	it.deNovo(t)
	conferirEspaco(t, it, clickupteste.EspacoDois, true)
}

func TestMembroPostoAMaoFicaEQuemSaiuDoClickUpSai(t *testing.T) {
	it := novaImportacaoTeste(t)
	it.s.ComDoisEspacos()
	eq := equipeDoClickUp(t, it)
	it.rodarAteOFim(t)
	espaco := conferirEspaco(t, it, clickupteste.EspacoDois, true, eq.ana, eq.bruno)
	it.executar(t, `INSERT INTO espacos_membros (tenant_id, espaco_id, usuario_id) VALUES ($1, $2, $3)`, espaco, eq.carla)
	it.deNovo(t)
	conferirEspaco(t, it, clickupteste.EspacoDois, true, eq.ana, eq.bruno, eq.carla)

	it.s.Trocar("team.json", `"role":3`, `"role":4`) // o Bruno vira convidado: não vê mais o espaço público
	it.deNovo(t)
	conferirEspaco(t, it, clickupteste.EspacoDois, true, eq.ana, eq.carla)
	conferirEspaco(t, it, clickupteste.EspacoID, true, it.e.usuario, eq.ana, eq.bruno)

	// a Carla ganha e perde o acesso no ClickUp: como já era membro à mão, não é do importador e fica
	const membros = `"name":"Administrativo","private":false,"color":"#808080","avatar":null,"admin_can_manage":true,"archived":false,"members":[`
	const carla = `{"user":{"id":103,"username":"Carla Externa","email":"carla@fora.test"}}`
	it.s.Trocar("spaces_9001_dois_espacos.json", membros, membros+carla)
	it.deNovo(t)
	it.s.Trocar("spaces_9001_dois_espacos.json", membros+carla, membros)
	it.deNovo(t)
	conferirEspaco(t, it, clickupteste.EspacoDois, true, eq.ana, eq.carla)
}

// O convidado que o ClickUp devolve no próprio espaço entra; quem vem do workspace sem papel, não.
func TestConvidadoDoEspacoEntraESemPapelNao(t *testing.T) {
	it := novaImportacaoTeste(t)
	it.s.ComDoisEspacos()
	eq := equipeDoClickUp(t, it)
	it.s.Trocar("team.json", `"role":3`, `"role":null`)
	it.s.Trocar("spaces_9001_dois_espacos.json", `"archived":false,"members":[]`,
		`"archived":false,"members":[{"user":{"id":103,"username":"Carla Externa","email":"carla@fora.test"}}]`)
	it.rodarAteOFim(t)
	conferirEspaco(t, it, clickupteste.EspacoDois, true, eq.ana, eq.carla)
}

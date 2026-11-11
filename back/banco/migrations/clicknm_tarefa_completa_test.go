package migrations

import (
	"testing"

	"github.com/jackc/pgx/v5"
)

const (
	sqlTarefaCom  = `INSERT INTO tarefas (tenant_id, descricao, origem, responsavel_id) VALUES ($1, 'T', 'pessoa', $2) RETURNING id`
	sqlTarefaSem  = `INSERT INTO tarefas (tenant_id, descricao, origem) VALUES ($1, 'T', 'pessoa') RETURNING id`
	sqlObservacao = `INSERT INTO tarefas_observacoes (tenant_id, tarefa_id, autor_id, texto, criada_em)
                     VALUES ($1, $2, $3, $4, '2026-10-01T12:00:00Z') RETURNING id`
)

type copiaEsperada struct {
	tenant, comResponsavel, semResponsavel, usuario string
	observacoes                                     map[string]string // id -> texto
}

// semearTarefas045 grava, na versão 134, uma tarefa com responsável e duas observações e outra sem responsável.
func semearTarefas045(t *testing.T, conn *pgx.Conn) copiaEsperada {
	t.Helper()
	e := copiaEsperada{tenant: inserir(t, conn, sqlTenant)}
	e.usuario = inserir(t, conn, sqlUsuario, e.tenant)
	e.comResponsavel = inserir(t, conn, sqlTarefaCom, e.tenant, e.usuario)
	e.semResponsavel = inserir(t, conn, sqlTarefaSem, e.tenant)
	e.observacoes = map[string]string{}
	for _, texto := range []string{"Ligar para o cliente", "Cliente retornou"} {
		e.observacoes[inserir(t, conn, sqlObservacao, e.tenant, e.comResponsavel, e.usuario, texto)] = texto
	}
	return e
}

func conferirCopia(t *testing.T, conn *pgx.Conn, e copiaEsperada) {
	t.Helper()
	ctx := t.Context()
	for id, texto := range e.observacoes {
		var tem, tarefa, autor string
		var igualHora bool
		err := conn.QueryRow(ctx, `SELECT c.texto, c.tarefa_id, c.autor_id, c.criado_em = o.criada_em
			FROM tarefas_comentarios c JOIN tarefas_observacoes o ON o.tenant_id = c.tenant_id AND o.id = c.id
			WHERE c.tenant_id = $1 AND c.id = $2`, e.tenant, id).Scan(&tem, &tarefa, &autor, &igualHora)
		if err != nil || tem != texto || tarefa != e.comResponsavel || autor != e.usuario || !igualHora {
			t.Errorf("observação %s não virou o mesmo comentário: %q %s %s %v (%v)", id, tem, tarefa, autor, igualHora, err)
		}
	}
	var responsaveis []string
	rows, err := conn.Query(ctx, `SELECT tarefa_id || ':' || usuario_id FROM tarefas_responsaveis WHERE tenant_id = $1`, e.tenant)
	if err != nil {
		t.Fatal(err)
	}
	if responsaveis, err = pgx.CollectRows(rows, pgx.RowTo[string]); err != nil {
		t.Fatal(err)
	}
	if len(responsaveis) != 1 || responsaveis[0] != e.comResponsavel+":"+e.usuario {
		t.Errorf("responsáveis copiados: %v, queria só %s:%s", responsaveis, e.comResponsavel, e.usuario)
	}
}

func TestClickNMTarefaCompleta_CopiaEDown(t *testing.T) {
	url := esquemaIsolado(t)
	provedor := provedorDeTeste(t, url)
	conn := conectar(t, url)
	ctx := t.Context()

	if _, err := provedor.UpTo(ctx, 134); err != nil {
		t.Fatalf("migrar até a 0134: %v", err)
	}
	esperado := semearTarefas045(t, conn)
	if _, err := provedor.UpTo(ctx, 135); err != nil {
		t.Fatalf("aplicar 0135: %v", err)
	}
	conferirCopia(t, conn, esperado)
	// Valores novos dos CHECKs: o Down precisa passar por cima deles.
	if _, err := conn.Exec(ctx, `INSERT INTO tarefas (tenant_id, descricao, origem, tipo, motivo, chave_origem)
		VALUES ($1, 'R', 'recorrencia', 'marco', 'Repete', $2)`, esperado.tenant, esperado.semResponsavel); err != nil {
		t.Fatalf("tarefa com tipo e origem novos: %v", err)
	}

	if _, err := provedor.DownTo(ctx, 134); err != nil {
		t.Fatalf("desfazer 0135: %v", err)
	}
	if _, err := provedor.UpTo(ctx, 135); err != nil {
		t.Fatalf("reaplicar 0135: %v", err)
	}
	conferirCopia(t, conn, esperado)
}

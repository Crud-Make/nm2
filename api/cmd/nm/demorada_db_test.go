package main

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/agente/processos"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia/iateste"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

// modeloQueCai segura a primeira redação até o processo parar; as seguintes respondem.
type modeloQueCai struct {
	chegou   chan struct{}
	chamadas atomic.Int32
}

func (m *modeloQueCai) Conversar(ctx context.Context, _ ia.Pedido) (ia.Resposta, error) {
	if m.chamadas.Add(1) > 1 {
		return ia.Resposta{Texto: "PROCURAÇÃO ad judicia", Parada: "end_turn"}, nil
	}
	close(m.chegou)
	<-ctx.Done()
	return ia.Resposta{}, errors.New("conexão caiu")
}

// Spec 090: o documento pedido ao Caco atravessa o reinício. O job parado no meio termina no processo novo com um
// rascunho e um aviso na conversa de quem pediu; repetido depois do rascunho gravado, não redige outro.
func TestRedigirPeloCacoAtravessaOReinicio(t *testing.T) {
	pool, cfg := testebanco.Pool(t), configDeTeste(t)
	cfg.OpenAIAPIKey = "sem-valor"
	e, err := montarEnvio(cfg, pool)
	if err != nil {
		t.Fatal(err)
	}
	m, err := montarModulos(cfg, pool, e)
	if err != nil {
		t.Fatal(err)
	}
	modelo := &modeloQueCai{chegou: make(chan struct{})}
	m.modelo = modelo
	quem, outro := pessoaDeTeste(t, pool), pessoaDeTeste(t, pool)
	pedir := iateste.Novo(iateste.Chamadas(ia.Chamada{ID: "c1", Nome: processos.RedigirDocumento.Nome,
		Entrada: json.RawMessage(`{"categoria":"documento","tipoDocumento":"Procuração","pedido":"ad judicia"}`)}), iateste.Texto("ok"))
	if _, err := processos.NovaEquipe(pool, pedir).ComRedigir().ResponderEquipe(t.Context(), equipe.Pedido{Quem: quem, Agora: time.Now(),
		Mensagens: []ia.Mensagem{{Papel: ia.PapelUsuario, Texto: "redige uma procuração"}}}); err != nil {
		t.Fatal(err)
	}
	subir := func() *river.Client[pgx.Tx] {
		ws := river.NewWorkers()
		ligarDemorada(cfg, ws, pool, m)
		return testebanco.Fila(t, pool, quem.TenantID, ws)
	}
	conferir := func(quando string, tenant pgtype.UUID, documentos, avisos int) {
		t.Helper()
		var d, a int
		if err := pool.QueryRow(t.Context(), `SELECT (SELECT count(*) FROM documentos_producao WHERE tenant_id = $1 AND origem = 'caco'),
			(SELECT count(*) FROM chat_mensagens WHERE tenant_id = $1 AND do_agente)`, tenant).Scan(&d, &a); err != nil || d != documentos || a != avisos {
			t.Fatalf("%s: documentos = %d, avisos = %d (%v), quer %d e %d", quando, d, a, err, documentos, avisos)
		}
	}

	velho := subir()
	<-modelo.chegou
	if err := velho.StopAndCancel(t.Context()); err != nil {
		t.Fatal(err)
	}
	conferir("parado no meio", quem.TenantID, 0, 0)

	novo := subir()
	testebanco.EsperarJobs(t, pool, quem.TenantID, rivertype.JobStateCompleted, 1)
	conferir("retomado", quem.TenantID, 1, 1)
	var texto string
	if err := pool.QueryRow(t.Context(), `SELECT m.texto FROM chat_mensagens m JOIN chat_conversas c ON c.tenant_id = m.tenant_id AND c.id = m.conversa_id
		WHERE m.tenant_id = $1 AND c.criado_por = $2`, quem.TenantID, quem.UsuarioID).Scan(&texto); err != nil || !strings.Contains(texto, "Rascunho pronto") {
		t.Fatalf("aviso na conversa de quem pediu = %q (%v)", texto, err)
	}
	if err := novo.StopAndCancel(t.Context()); err != nil {
		t.Fatal(err)
	}

	// queda bruta entre gravar o rascunho e avisar: o job volta sem o texto gravado nele e sem o aviso.
	if _, err := pool.Exec(t.Context(), `WITH m AS (DELETE FROM chat_mensagens WHERE tenant_id = $1)
		UPDATE river_job SET state = 'available', finalized_at = NULL, metadata = metadata - 'output' WHERE args->>'tenant_id' = $1::text`, quem.TenantID); err != nil {
		t.Fatal(err)
	}
	subir()
	testebanco.EsperarJobs(t, pool, quem.TenantID, rivertype.JobStateCompleted, 1)
	conferir("repetido depois de gravado", quem.TenantID, 1, 1)
	if n := modelo.chamadas.Load(); n != 2 {
		t.Errorf("chamadas ao modelo = %d, quer 2 (a interrompida e a que terminou)", n)
	}
	conferir("outro escritório", outro.TenantID, 0, 0)
}

func pessoaDeTeste(t *testing.T, pool *pgxpool.Pool) sessao.Identidade {
	t.Helper()
	q := sessao.Identidade{Papel: sessao.Atendente}
	if err := pool.QueryRow(t.Context(), `WITH tn AS (INSERT INTO tenants (nome) VALUES ('Escritório') RETURNING id)
		INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash) SELECT id, uuidv7()::text || '@teste.br', 'Ana', 'atendente', 'x' FROM tn
		RETURNING tenant_id, id`).Scan(&q.TenantID, &q.UsuarioID); err != nil {
		t.Fatal(err)
	}
	return q
}

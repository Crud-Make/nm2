package automacao

import (
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/automacao/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

type escritorio struct {
	tenant, contato, conversa, regra, execucao pgtype.UUID
}

// novoEscritorio cria um escritório com contato, conversa parada há 3 dias (última mensagem da equipe),
// uma regra "sem resposta" ligada e uma execução concluída, só deste teste.
func novoEscritorio(t *testing.T, pool *pgxpool.Pool) escritorio {
	t.Helper()
	ctx := t.Context()
	var e escritorio
	parada := time.Now().Add(-72 * time.Hour)
	err := pool.QueryRow(ctx, `INSERT INTO tenants (nome) VALUES ('Escritório') RETURNING id`).Scan(&e.tenant)
	if err == nil {
		err = pool.QueryRow(ctx, `INSERT INTO contatos (tenant_id, canal, id_externo) VALUES ($1, 'whatsapp', '5511999990000')
			RETURNING id`, e.tenant).Scan(&e.contato)
	}
	if err == nil {
		err = pool.QueryRow(ctx, `INSERT INTO conversas (tenant_id, contato_id, canal, ultima_mensagem_em)
			VALUES ($1, $2, 'whatsapp', $3) RETURNING id`, e.tenant, e.contato, parada).Scan(&e.conversa)
	}
	if err == nil {
		_, err = pool.Exec(ctx, `INSERT INTO mensagens (tenant_id, conversa_id, canal, id_externo, direcao, tipo, conteudo,
			status, enviada_em) VALUES ($1, $2, 'whatsapp', uuidv7()::text, 'saida', 'text', '{}', 'enviada', $3)`,
			e.tenant, e.conversa, parada)
	}
	if err != nil {
		t.Fatal(err)
	}
	q := db.New(pool)
	e.regra, err = q.CriarRegra(ctx, db.CriarRegraParams{TenantID: e.tenant, Nome: "Cobrar quem sumiu", Gatilho: "sem_resposta",
		ConfigGatilho: []byte(`{"horas":48,"direcao":"do_cliente"}`), Condicoes: []byte(`[]`), Acoes: []byte(`[{"tipo":"deixar_nota","nota":"x"}]`)})
	if err != nil {
		t.Fatal(err)
	}
	if n, err := q.MudarAtivaRegra(ctx, db.MudarAtivaRegraParams{TenantID: e.tenant, ID: e.regra, Ativa: true}); err != nil || n != 1 {
		t.Fatalf("ligar: %d %v", n, err)
	}
	e.execucao, err = q.InserirExecucao(ctx, db.InserirExecucaoParams{TenantID: e.tenant, RegraID: e.regra, ChaveEvento: "ev-1", ConversaID: e.conversa})
	if err != nil {
		t.Fatal(err)
	}
	if n, err := q.AtualizarExecucao(ctx, db.AtualizarExecucaoParams{TenantID: e.tenant, ID: e.execucao, Resultado: "sucesso", Acoes: []byte(`[]`)}); err != nil || n != 1 {
		t.Fatalf("concluir: %d %v", n, err)
	}
	return e
}

func semResposta(e escritorio, tenant pgtype.UUID) db.ConversasSemRespostaParams {
	return db.ConversasSemRespostaParams{TenantID: tenant, RegraID: e.regra, Direcao: "do_cliente",
		Limite: pgtype.Timestamptz{Time: time.Now().Add(-48 * time.Hour), Valid: true}, CursorEm: pgtype.Timestamptz{Valid: true}, CursorID: pgtype.UUID{Valid: true}}
}

func TestAutomacao_TenantNaoLeOutroPeloID(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	a, b := novoEscritorio(t, pool), novoEscritorio(t, pool)
	ctx := t.Context()

	leituras := map[string]func() error{
		"regra": func() error {
			_, err := q.Regra(ctx, db.RegraParams{TenantID: a.tenant, ID: b.regra})
			return err
		},
		"execucao": func() error {
			_, err := q.Execucao(ctx, db.ExecucaoParams{TenantID: a.tenant, ID: b.execucao})
			return err
		},
		"duplicar": func() error {
			_, err := q.DuplicarRegra(ctx, db.DuplicarRegraParams{TenantID: a.tenant, ID: b.regra, Nome: "cópia"})
			return err
		},
	}
	for nome, ler := range leituras {
		if err := ler(); !errors.Is(err, pgx.ErrNoRows) {
			t.Fatalf("%s: A alcançou o B: %v", nome, err)
		}
	}
}

func TestAutomacao_ListasDoTenantSoTemOProprio(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	a, b := novoEscritorio(t, pool), novoEscritorio(t, pool)
	ctx := t.Context()

	if l, err := q.ListarRegras(ctx, a.tenant); err != nil || len(l) != 1 || l[0].ID != a.regra {
		t.Fatalf("regras do A: %v %v", l, err)
	}
	if l, err := q.RegrasAtivasPorGatilho(ctx, db.RegrasAtivasPorGatilhoParams{TenantID: a.tenant, Gatilho: "sem_resposta"}); err != nil || len(l) != 1 || l[0].ID != a.regra {
		t.Fatalf("gatilho do A: %v %v", l, err)
	}
	if l, err := q.ListarExecucoes(ctx, db.ListarExecucoesParams{TenantID: a.tenant}); err != nil || len(l) != 1 || l[0].ID != a.execucao {
		t.Fatalf("atividade do A: %v %v", l, err)
	}
	if l, err := q.ListarExecucoes(ctx, db.ListarExecucoesParams{TenantID: a.tenant, RegraID: b.regra}); err != nil || len(l) != 0 {
		t.Fatalf("A filtrou pela regra do B: %v %v", l, err)
	}
	if l, err := q.ConversasSemResposta(ctx, semResposta(a, a.tenant)); err != nil || len(l) != 1 || l[0].ID != a.conversa {
		t.Fatalf("sem resposta do A: %v %v", l, err)
	}
}

func TestAutomacao_TenantNaoAlteraOutro(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	a, b := novoEscritorio(t, pool), novoEscritorio(t, pool)
	ctx := t.Context()

	alteracoes := map[string]func() (int64, error){
		"alterar": func() (int64, error) {
			return q.AlterarRegra(ctx, db.AlterarRegraParams{TenantID: a.tenant, ID: b.regra, Nome: "x", Gatilho: "sem_resposta",
				ConfigGatilho: []byte(`{}`), Condicoes: []byte(`[]`), Acoes: []byte(`[]`)})
		},
		"pausar": func() (int64, error) {
			return q.MudarAtivaRegra(ctx, db.MudarAtivaRegraParams{TenantID: a.tenant, ID: b.regra, Ativa: false})
		},
		"execucao": func() (int64, error) {
			return q.AtualizarExecucao(ctx, db.AtualizarExecucaoParams{TenantID: a.tenant, ID: b.execucao, Resultado: "falhou", Acoes: []byte(`[]`)})
		},
		"apagar": func() (int64, error) {
			return q.ApagarRegra(ctx, db.ApagarRegraParams{TenantID: a.tenant, ID: b.regra})
		},
	}
	for nome, alterar := range alteracoes {
		if n, err := alterar(); err != nil || n != 0 {
			t.Fatalf("%s: A alterou o B (%d linhas, %v)", nome, n, err)
		}
	}
	if _, err := q.InserirExecucao(ctx, db.InserirExecucaoParams{TenantID: a.tenant, RegraID: b.regra, ChaveEvento: "ev-2"}); err == nil {
		t.Fatal("A gravou execução na regra do B")
	}
}

func TestAutomacao_ExecucaoEDisparoNaoRepetem(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	e := novoEscritorio(t, pool)
	ctx := t.Context()

	if _, err := q.InserirExecucao(ctx, db.InserirExecucaoParams{TenantID: e.tenant, RegraID: e.regra, ChaveEvento: "ev-1"}); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("execução repetida deveria não devolver linha: %v", err)
	}
	if n, err := q.AtualizarExecucao(ctx, db.AtualizarExecucaoParams{TenantID: e.tenant, ID: e.execucao, Resultado: "falhou", Acoes: []byte(`[]`)}); err != nil || n != 0 {
		t.Fatalf("execução concluída mudou: %d %v", n, err)
	}

	l, err := q.ConversasSemResposta(ctx, semResposta(e, e.tenant))
	if err != nil || len(l) != 1 {
		t.Fatalf("candidatas: %v %v", l, err)
	}
	disparo := db.RegistrarDisparoTempoParams{TenantID: e.tenant, RegraID: e.regra, ConversaID: e.conversa, Ancora: l[0].Ancora}
	if _, err := q.RegistrarDisparoTempo(ctx, disparo); err != nil {
		t.Fatal(err)
	}
	if _, err := q.RegistrarDisparoTempo(ctx, disparo); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("disparo repetido deveria não devolver linha: %v", err)
	}
	if l, err := q.ConversasSemResposta(ctx, semResposta(e, e.tenant)); err != nil || len(l) != 0 {
		t.Fatalf("âncora disparada voltou: %v %v", l, err)
	}
}

func TestAutomacao_UmEnvioPorContatoEm24hMesmoEmCorrida(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	e := novoEscritorio(t, pool)
	ctx := t.Context()
	reserva := db.ReservarEnvioContatoParams{TenantID: e.tenant, ContatoID: e.contato}

	var passaram atomic.Int32
	var wg sync.WaitGroup
	for range 10 {
		wg.Go(func() {
			_, err := q.ReservarEnvioContato(ctx, reserva)
			switch {
			case err == nil:
				passaram.Add(1)
			case !errors.Is(err, pgx.ErrNoRows):
				t.Error(err)
			}
		})
	}
	wg.Wait()
	if passaram.Load() != 1 {
		t.Fatalf("esperava 1 envio, passaram %d", passaram.Load())
	}

	if _, err := pool.Exec(ctx, `UPDATE ultimo_envio_automacao SET enviado_em = now() - interval '25 hours'
		WHERE tenant_id = $1 AND contato_id = $2`, e.tenant, e.contato); err != nil {
		t.Fatal(err)
	}
	enviado, err := q.ReservarEnvioContato(ctx, reserva)
	if err != nil {
		t.Fatalf("depois de 24 h deveria passar: %v", err)
	}
	desfazer := db.DesfazerReservaEnvioParams{TenantID: e.tenant, ContatoID: e.contato, EnviadoEm: enviado}
	if n, err := q.DesfazerReservaEnvio(ctx, desfazer); err != nil || n != 1 {
		t.Fatalf("desfazer: %d %v", n, err)
	}
	if _, err := q.ReservarEnvioContato(ctx, reserva); err != nil {
		t.Fatalf("depois de desfeita deveria passar: %v", err)
	}
}

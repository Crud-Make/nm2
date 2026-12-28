package equipe

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"sync/atomic"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

type argsTeste struct {
	TenantID pgtype.UUID `json:"tenant_id" river:"unique"`
	Chave    string      `json:"chave" river:"unique"`
	Pedido   string      `json:"pedido"`
}

func (argsTeste) Kind() string { return "equipe.teste" }

// trabalhador conta quantas vezes o trabalho e o aviso rodaram; cada função recebe o número da vez.
type trabalhador struct {
	river.WorkerDefaults[argsTeste]
	pool           *pgxpool.Pool
	fazer          func(ctx context.Context, vez int32) (string, bool, error)
	falhaDoAviso   func(vez int32) error
	feitos, avisos atomic.Int32
	ditos          chan string
}

func (w *trabalhador) Work(ctx context.Context, job *river.Job[argsTeste]) error {
	avisar := func(_ context.Context, _ pgx.Tx, quem sessao.Identidade, texto string) error {
		if quem.TenantID != job.Args.TenantID {
			return errors.New("aviso a outro escritório")
		}
		if vez := w.avisos.Add(1); w.falhaDoAviso != nil && w.falhaDoAviso(vez) != nil {
			return w.falhaDoAviso(vez)
		}
		w.ditos <- texto
		return nil
	}
	return Demorada(ctx, w.pool, job, sessao.Identidade{TenantID: job.Args.TenantID}, avisar,
		func() (string, bool, error) { return w.fazer(ctx, w.feitos.Add(1)) })
}

func (w *trabalhador) ligar(t *testing.T, tenant pgtype.UUID) *river.Client[pgx.Tx] {
	t.Helper()
	ws := river.NewWorkers()
	river.AddWorker(ws, w)
	return testebanco.Fila(t, w.pool, tenant, ws)
}

func (w *trabalhador) conferir(t *testing.T, feitos int32, ditos ...string) {
	t.Helper()
	if n := w.feitos.Load(); n != feitos {
		t.Errorf("o trabalho rodou %d vezes, quer %d", n, feitos)
	}
	if len(w.ditos) != len(ditos) {
		t.Fatalf("avisos = %d, quer %d", len(w.ditos), len(ditos))
	}
	for _, quer := range ditos {
		if d := <-w.ditos; d != quer {
			t.Errorf("aviso = %q, quer %q", d, quer)
		}
	}
}

func novoTrabalhador(t *testing.T, fazer func(context.Context, int32) (string, bool, error)) (*trabalhador, pgtype.UUID) {
	t.Helper()
	tenant := pgtype.UUID{Valid: true}
	if _, err := rand.Read(tenant.Bytes[:]); err != nil {
		t.Fatal(err)
	}
	return &trabalhador{pool: testebanco.Pool(t), fazer: fazer, ditos: make(chan string, 9)}, tenant
}

func enfileirar(t *testing.T, w *trabalhador, a argsTeste, querRepetido bool) {
	t.Helper()
	repetido, err := Enfileirar(t.Context(), w.pool, ia.Chamada{Nome: "teste"}, a)
	if err != nil || repetido != querRepetido {
		t.Fatalf("enfileirar %s: repetido = %v (%v), quer %v", a.Pedido, repetido, err, querRepetido)
	}
}

// Um por vez: o igual é recusado na fila e rodando, o de outro escritório entra, e o terminado libera o próximo.
func TestDemorada_UmPorVez(t *testing.T) {
	rodando, solta := make(chan struct{}, 2), make(chan struct{})
	w, a := novoTrabalhador(t, func(context.Context, int32) (string, bool, error) {
		rodando <- struct{}{}
		<-solta
		return "pronto", false, nil
	})
	_, b := novoTrabalhador(t, nil)
	enfileirar(t, w, argsTeste{a, "x", "primeiro"}, false)
	enfileirar(t, w, argsTeste{a, "x", "segundo, na fila"}, true)
	enfileirar(t, w, argsTeste{b, "x", "de outro escritório"}, false)
	w.ligar(t, a)
	<-rodando
	enfileirar(t, w, argsTeste{a, "x", "terceiro, rodando"}, true)
	close(solta)
	testebanco.EsperarJobs(t, w.pool, a, rivertype.JobStateCompleted, 1)
	enfileirar(t, w, argsTeste{a, "x", "depois de pronto"}, false)
	w.conferir(t, 1, "pronto")
}

// O processo para no meio: a pessoa não ouve falha, nenhuma tentativa é gasta e o processo novo termina com um aviso.
func TestDemorada_ParadaNoMeioTerminaNoProcessoNovo(t *testing.T) {
	rodando := make(chan struct{})
	w, a := novoTrabalhador(t, func(ctx context.Context, vez int32) (string, bool, error) {
		if vez == 1 {
			close(rodando)
			<-ctx.Done()
			return "não consegui", false, errors.New("modelo caiu") // a falha chega sem dizer que foi a parada
		}
		return "pronto", false, nil
	})
	enfileirar(t, w, argsTeste{a, "x", "p"}, false)
	velho := w.ligar(t, a)
	<-rodando
	if err := velho.StopAndCancel(t.Context()); err != nil {
		t.Fatal(err)
	}
	w.conferir(t, 1)
	enfileirar(t, w, argsTeste{a, "x", "de novo, parado"}, true)
	var tentativas int
	if err := w.pool.QueryRow(t.Context(), `SELECT attempt FROM river_job WHERE args->>'tenant_id' = $1 AND state = 'available'`, a.String()).Scan(&tentativas); err != nil || tentativas != 0 {
		t.Fatalf("tentativas gastas = %d (%v)", tentativas, err)
	}
	w.ligar(t, a)
	testebanco.EsperarJobs(t, w.pool, a, rivertype.JobStateCompleted, 1)
	w.conferir(t, 2, "pronto")
}

func TestDemorada_OQueRepete(t *testing.T) {
	falha := errors.New("fora do ar")
	casos := []struct {
		nome           string
		fazer          func(context.Context, int32) (string, bool, error)
		falhaDoAviso   func(int32) error
		feitos, avisos int32
		dito           string
	}{
		{nome: "falha definitiva avisa e encerra", feitos: 1, avisos: 1, dito: "não deu",
			fazer: func(context.Context, int32) (string, bool, error) { return "não deu", false, falha }},
		{nome: "falha do banco repete e segue", feitos: 2, avisos: 1, dito: "pronto",
			fazer: func(_ context.Context, vez int32) (string, bool, error) {
				if vez == 1 {
					return "não deu", true, falha
				}
				return "pronto", false, nil
			}},
		{nome: "na última tentativa a pessoa ouve a falha", feitos: 3, avisos: 1, dito: "não deu",
			fazer: func(context.Context, int32) (string, bool, error) { return "não deu", true, falha }},
		{nome: "só o aviso falhou: avisa sem refazer, com sucesso", feitos: 1, avisos: 2, dito: "pronto",
			fazer:        func(context.Context, int32) (string, bool, error) { return "pronto", false, nil },
			falhaDoAviso: soNaPrimeira(falha)},
		{nome: "só o aviso falhou: avisa sem refazer, com falha", feitos: 1, avisos: 2, dito: "não deu",
			fazer:        func(context.Context, int32) (string, bool, error) { return "não deu", false, falha },
			falhaDoAviso: soNaPrimeira(falha)},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			w, a := novoTrabalhador(t, c.fazer)
			w.falhaDoAviso = c.falhaDoAviso
			enfileirar(t, w, argsTeste{a, "x", "p"}, false)
			w.ligar(t, a)
			testebanco.EsperarJobs(t, w.pool, a, rivertype.JobStateCompleted, 1)
			w.conferir(t, c.feitos, c.dito)
			if n := w.avisos.Load(); n != c.avisos {
				t.Errorf("tentativas de aviso = %d, quer %d", n, c.avisos)
			}
		})
	}
}

// A conversa que o River repete depois de o trabalho terminar não o pede de novo; pedido novo da pessoa entra.
func TestEnfileirar_ConversaRepetidaNaoPedeDeNovo(t *testing.T) {
	w, a := novoTrabalhador(t, func(context.Context, int32) (string, bool, error) { return "pronto", false, nil })
	conversa, chamada := ComFeitas(t.Context(), feitasEmMemoria{}), ia.Chamada{Nome: "teste", Entrada: []byte(`{"pedido":"p"}`)}
	pedir := func() {
		t.Helper()
		if repetido, err := Enfileirar(conversa, w.pool, chamada, argsTeste{a, "x", "p"}); err != nil || repetido {
			t.Fatalf("repetido = %v (%v)", repetido, err)
		}
	}
	pedir()
	w.ligar(t, a)
	testebanco.EsperarJobs(t, w.pool, a, rivertype.JobStateCompleted, 1)
	pedir()
	if n := testebanco.Jobs(t, w.pool, a, rivertype.JobStateAvailable); n != 0 {
		t.Fatalf("a conversa repetida pôs %d jobs", n)
	}
	enfileirar(t, w, argsTeste{a, "x", "p"}, false)
}

type feitasEmMemoria map[string]json.RawMessage

func (f feitasEmMemoria) Buscar(_ context.Context, chave string) (json.RawMessage, bool, error) {
	r, ok := f[chave]
	return r, ok, nil
}

func (f feitasEmMemoria) Gravar(_ context.Context, chave string, r json.RawMessage) error {
	f[chave] = r
	return nil
}

func soNaPrimeira(err error) func(int32) error {
	return func(vez int32) error {
		if vez == 1 {
			return err
		}
		return nil
	}
}

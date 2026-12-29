package acervo

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/drive"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

// importadorFalso responde pelo número da vez; a conta conectada é sempre a mesma.
type importadorFalso struct {
	vezes    atomic.Int32
	importar func(ctx context.Context, vez int32) (drive.ResultadoPasta, error)
}

func (f *importadorFalso) ImportarPasta(ctx context.Context, _ pgtype.UUID, _ string) (drive.ResultadoPasta, error) {
	return f.importar(ctx, f.vezes.Add(1))
}

func (*importadorFalso) VerSituacao(context.Context, pgtype.UUID) (drive.Situacao, error) {
	return drive.Situacao{Endereco: "conta@escritorio"}, nil
}

func (f *importadorFalso) ligar(t *testing.T, pool *pgxpool.Pool, quem sessao.Identidade, avisos chan<- string) *river.Client[pgx.Tx] {
	t.Helper()
	ws := river.NewWorkers()
	river.AddWorker(ws, NovaImportacao(pool, f, func(_ context.Context, _ pgx.Tx, q sessao.Identidade, txt string) error {
		if q.TenantID != quem.TenantID || q.UsuarioID != quem.UsuarioID {
			t.Errorf("aviso foi para %+v, quer %+v", q, quem)
		}
		avisos <- txt
		return nil
	}))
	return testebanco.Fila(t, pool, quem.TenantID, ws)
}

func pedirPasta(t *testing.T, pool *pgxpool.Pool, quem sessao.Identidade) string {
	t.Helper()
	c := ia.Chamada{Nome: ImportarPastaDrive.Nome, Entrada: json.RawMessage(`{"pasta":"https://drive.google.com/drive/folders/1AbCdEfGhIjKlMnOpQrStUvWxYz"}`)}
	return New(nil, nil).ComImportarPasta(pool).chamarImportarPasta(t.Context(), c, equipe.Pedido{Quem: quem}).Conteudo
}

func quemImporta(t *testing.T, pool *pgxpool.Pool) sessao.Identidade {
	t.Helper()
	q := sessao.Identidade{Papel: sessao.Admin}
	if err := pool.QueryRow(t.Context(), `SELECT gen_random_uuid(), gen_random_uuid()`).Scan(&q.TenantID, &q.UsuarioID); err != nil {
		t.Fatal(err)
	}
	return q
}

func TestImportarPastaUmaVezEAvisaSemAcesso(t *testing.T) {
	pool := testebanco.Pool(t)
	a, b := quemImporta(t, pool), quemImporta(t, pool)
	if r := pedirPasta(t, pool, a); !strings.HasPrefix(r, "Comecei") {
		t.Fatalf("primeira chamada: %q", r)
	}
	if r := pedirPasta(t, pool, a); !strings.Contains(r, "já está em andamento") {
		t.Fatalf("repetida: %q", r)
	}
	if r := pedirPasta(t, pool, b); !strings.HasPrefix(r, "Comecei") {
		t.Fatalf("a mesma pasta em outro escritório: %q", r)
	}
	f, avisos := &importadorFalso{importar: func(context.Context, int32) (drive.ResultadoPasta, error) {
		return drive.ResultadoPasta{}, drive.ErrSemAcesso
	}}, make(chan string, 9)
	f.ligar(t, pool, a, avisos)
	testebanco.EsperarJobs(t, pool, a.TenantID, rivertype.JobStateCompleted, 1)
	if len(avisos) != 1 || f.vezes.Load() != 1 {
		t.Fatalf("avisos = %d, importou %d vezes", len(avisos), f.vezes.Load())
	}
	if txt := <-avisos; !strings.Contains(txt, "compartilhada") || !strings.Contains(txt, "conta@escritorio") {
		t.Fatalf("aviso: %q", txt)
	}
}

// Parada no meio: o processo novo termina e a pessoa ouve só o resultado. Se a sincronização do Drive estiver rodando na
// retomada, a importação espera por ela em vez de pedir o link de novo; no primeiro pedido, avisa como sempre.
func TestImportarPastaRetomaDepoisDaParada(t *testing.T) {
	pool := testebanco.Pool(t)
	quem, avisos, rodando := quemImporta(t, pool), make(chan string, 9), make(chan struct{})
	f := &importadorFalso{importar: func(ctx context.Context, vez int32) (drive.ResultadoPasta, error) {
		switch vez {
		case 1:
			close(rodando)
			<-ctx.Done()
			return drive.ResultadoPasta{}, errors.New("listar pasta do drive: caiu")
		case 2:
			return drive.ResultadoPasta{}, drive.ErrOcupado
		}
		return drive.ResultadoPasta{Nome: "Contratos", Encontrados: 3, Importados: 1, JaTinha: 2}, nil
	}}
	pedirPasta(t, pool, quem)
	velho := f.ligar(t, pool, quem, avisos)
	<-rodando
	if err := velho.StopAndCancel(t.Context()); err != nil {
		t.Fatal(err)
	}
	f.ligar(t, pool, quem, avisos)
	testebanco.EsperarJobs(t, pool, quem.TenantID, rivertype.JobStateScheduled, 1)
	if len(avisos) != 0 {
		t.Fatalf("avisou antes de terminar: %q", <-avisos)
	}
	if _, err := pool.Exec(t.Context(), `UPDATE river_job SET state = 'available', scheduled_at = now() WHERE args->>'tenant_id' = $1`, quem.TenantID.String()); err != nil {
		t.Fatal(err)
	}
	testebanco.EsperarJobs(t, pool, quem.TenantID, rivertype.JobStateCompleted, 1)
	if len(avisos) != 1 {
		t.Fatalf("avisos = %d, quer 1", len(avisos))
	}
	if txt := <-avisos; !strings.Contains(txt, "Importação da pasta Contratos concluída: 3 arquivos encontrados, 1 importados, 2 já estavam") {
		t.Errorf("aviso: %q", txt)
	}
}

func TestImportarPastaOcupadoNoPrimeiroPedidoAvisa(t *testing.T) {
	pool := testebanco.Pool(t)
	quem, avisos := quemImporta(t, pool), make(chan string, 9)
	f := &importadorFalso{importar: func(context.Context, int32) (drive.ResultadoPasta, error) {
		return drive.ResultadoPasta{}, drive.ErrOcupado
	}}
	pedirPasta(t, pool, quem)
	f.ligar(t, pool, quem, avisos)
	testebanco.EsperarJobs(t, pool, quem.TenantID, rivertype.JobStateCompleted, 1)
	if txt := <-avisos; !strings.Contains(txt, "Me mande o link de novo") {
		t.Errorf("aviso: %q", txt)
	}
}

// Importação que não trouxe tudo não se diz concluída: diz o que falta e pede o link de novo.
func TestTextoDaImportacaoDizOQueFalta(t *testing.T) {
	r := drive.ResultadoPasta{Nome: "Casos", Encontrados: 2100, Importados: 2000, JaTinha: 100}
	if txt, _ := (&Importacao{}).texto(t.Context(), pgtype.UUID{}, "x", r, nil); !strings.Contains(txt, "concluída") {
		t.Fatalf("inteira: %q", txt)
	}
	r.Resta, r.NaoVieram = true, 2
	txt, _ := (&Importacao{}).texto(t.Context(), pgtype.UUID{}, "x", r, nil)
	for _, quer := range []string{"feita em parte", "não entregou 2 agora", "Ainda há arquivos por importar"} {
		if !strings.Contains(txt, quer) {
			t.Fatalf("falta %q em %q", quer, txt)
		}
	}
}

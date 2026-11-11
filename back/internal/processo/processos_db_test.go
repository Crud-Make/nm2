package processo

import (
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/back/internal/processo/internal/db"
)

// Spec 026, "Dados": cadastro, linha do tempo, leitura e prazo no banco; a equipe vence o agente e cada aviso sai uma vez.

func novoUsuario(t *testing.T, pool *pgxpool.Pool, tenant pgtype.UUID) pgtype.UUID {
	t.Helper()
	var id pgtype.UUID
	err := pool.QueryRow(t.Context(), `INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
		VALUES ($1, uuidv7()::text || '@teste.local', 'Ana', 'atendente', 'x') RETURNING id`, tenant).Scan(&id)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func contatoDeTeste(t *testing.T, pool *pgxpool.Pool, tenant pgtype.UUID, nome string) pgtype.UUID {
	t.Helper()
	var id pgtype.UUID
	err := pool.QueryRow(t.Context(), `INSERT INTO contatos (tenant_id, canal, id_externo, nome)
		VALUES ($1, 'whatsapp', uuidv7()::text, $2) RETURNING id`, tenant, nome).Scan(&id)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func dia(ano int, mes time.Month, d int) pgtype.Date {
	return pgtype.Date{Time: time.Date(ano, mes, d, 0, 0, 0, 0, time.UTC), Valid: true}
}

// escritorioDeTeste tem um tenant, uma usuária e um processo cadastrado pela equipe.
type escritorioDeTeste struct {
	tenant, usuario, processo pgtype.UUID
}

func novoEscritorioDeTeste(t *testing.T, pool *pgxpool.Pool) escritorioDeTeste {
	t.Helper()
	e := escritorioDeTeste{tenant: novoTenant(t, pool)}
	e.usuario = novoUsuario(t, pool, e.tenant)
	id, err := db.New(pool).CadastrarProcesso(t.Context(), db.CadastrarProcessoParams{
		TenantID: e.tenant, NumeroCnj: cnjAleatorio(t), Situacao: "ativo", CriadoPor: e.usuario,
	})
	if err != nil {
		t.Fatal(err)
	}
	e.processo = id
	return e
}

func (e escritorioDeTeste) lancar(t *testing.T, pool *pgxpool.Pool, data pgtype.Date, texto string) pgtype.UUID {
	t.Helper()
	m, err := db.New(pool).LancarMovimentacao(t.Context(), db.LancarMovimentacaoParams{
		TenantID: e.tenant, ProcessoID: e.processo, DataMovimento: data, Texto: texto, CriadoPor: e.usuario,
	})
	if err != nil {
		t.Fatal(err)
	}
	return m.ID
}

func TestCadastrarProcesso_NumeroRepetidoAbreOExistente(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	e := novoEscritorioDeTeste(t, pool)
	cnj, err := q.VerProcesso(t.Context(), db.VerProcessoParams{TenantID: e.tenant, ID: e.processo, Hoje: dia(2026, 10, 28)})
	if err != nil || cnj.LigadoPor != "ninguem" || cnj.Situacao != "ativo" {
		t.Fatalf("processo cadastrado: %+v, %v", cnj, err)
	}

	_, err = q.CadastrarProcesso(t.Context(), db.CadastrarProcessoParams{
		TenantID: e.tenant, NumeroCnj: cnj.NumeroCnj, Situacao: "suspenso", CriadoPor: e.usuario,
	})
	if !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("número repetido devia não inserir: %v", err)
	}
	existente, err := q.ProcessoPorNumero(t.Context(), db.ProcessoPorNumeroParams{TenantID: e.tenant, NumeroCnj: cnj.NumeroCnj})
	if err != nil || existente != e.processo {
		t.Fatalf("devia abrir o existente: %v, %v", existente, err)
	}

	outro := novoTenant(t, pool)
	if _, err := q.CadastrarProcesso(t.Context(), db.CadastrarProcessoParams{
		TenantID: outro, NumeroCnj: cnj.NumeroCnj, Situacao: "ativo", CriadoPor: novoUsuario(t, pool, outro),
	}); err != nil {
		t.Fatalf("o mesmo número em outro escritório é outro processo: %v", err)
	}
}

func TestLinhaDoTempo_EmailEManualJuntasPelaDataEUltimaReal(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	e := novoEscritorioDeTeste(t, pool)
	numero, err := q.VerProcesso(t.Context(), db.VerProcessoParams{TenantID: e.tenant, ID: e.processo, Hoje: dia(2026, 10, 28)})
	if err != nil {
		t.Fatal(err)
	}
	// O e-mail chega hoje; a manual, lançada depois, é de agosto: a última real é a do e-mail (cenário 4).
	if _, _, err := lerEmail(t, pool, e.tenant, numero.NumeroCnj, "email-1"); err != nil {
		t.Fatal(err)
	}
	manual := e.lancar(t, pool, dia(2026, 8, 1), "Despacho: cite-se")

	linha, err := q.LinhaDoTempo(t.Context(), db.LinhaDoTempoParams{TenantID: e.tenant, ProcessoID: e.processo})
	if err != nil || len(linha) != 2 {
		t.Fatalf("linha do tempo: %d, %v", len(linha), err)
	}
	if linha[0].Origem != "email" || linha[1].ID != manual || linha[1].Assunto.Valid {
		t.Fatalf("ordem ou campos errados: %+v", linha)
	}
	hoje := time.Now().In(saoPaulo(t))
	p, err := q.VerProcesso(t.Context(), db.VerProcessoParams{TenantID: e.tenant, ID: e.processo, Hoje: dia(hoje.Year(), hoje.Month(), hoje.Day())})
	if err != nil || p.UltimaMovimentacao != linha[0].DataMovimento || p.DiasParado != 0 {
		t.Fatalf("última movimentação devia ser a maior data: %+v, %v", p, err)
	}
}

func saoPaulo(t *testing.T) *time.Location {
	t.Helper()
	sp, err := time.LoadLocation("America/Sao_Paulo")
	if err != nil {
		t.Fatal(err)
	}
	return sp
}

func TestListarProcessos_ParadoSoAtivoComMaisDe31Dias(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	e := novoEscritorioDeTeste(t, pool)
	e.lancar(t, pool, dia(2026, 9, 1), "Juntada")
	listar := func(hoje pgtype.Date) []db.ListarProcessosRow {
		t.Helper()
		ps, err := q.ListarProcessos(t.Context(), db.ListarProcessosParams{
			TenantID: e.tenant, Hoje: hoje, SoParados: true, Limite: 10,
			CursorEm: pgtype.Timestamptz{InfinityModifier: pgtype.Infinity, Valid: true}, CursorID: uuidMaximo(),
		})
		if err != nil {
			t.Fatal(err)
		}
		return ps
	}
	if ps := listar(dia(2026, 10, 2)); len(ps) != 0 {
		t.Fatalf("31 dias ainda não é parado: %+v", ps)
	}
	if ps := listar(dia(2026, 10, 3)); len(ps) != 1 || ps[0].DiasParado != 32 {
		t.Fatalf("32 dias é parado: %+v", ps)
	}
	if _, err := q.EditarProcesso(t.Context(), db.EditarProcessoParams{
		TenantID: e.tenant, ID: e.processo, Situacao: pgtype.Text{String: "suspenso", Valid: true},
	}); err != nil {
		t.Fatal(err)
	}
	if ps := listar(dia(2026, 10, 3)); len(ps) != 0 {
		t.Fatalf("suspenso não é parado: %+v", ps)
	}
}

func uuidMaximo() pgtype.UUID {
	var u pgtype.UUID
	for i := range u.Bytes {
		u.Bytes[i] = 0xff
	}
	u.Valid = true
	return u
}

func TestEditarProcesso_DistingueNaoMudarDeApagar(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	e := novoEscritorioDeTeste(t, pool)
	editar := func(p db.EditarProcessoParams) db.VerProcessoRow {
		t.Helper()
		p.TenantID, p.ID = e.tenant, e.processo
		if _, err := q.EditarProcesso(t.Context(), p); err != nil {
			t.Fatal(err)
		}
		v, err := q.VerProcesso(t.Context(), db.VerProcessoParams{TenantID: e.tenant, ID: e.processo, Hoje: dia(2026, 10, 28)})
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	v := editar(db.EditarProcessoParams{MudaArea: true, Area: pgtype.Text{String: "Trabalhista", Valid: true},
		SegredoJustica: pgtype.Bool{Bool: true, Valid: true}})
	if v.Area.String != "Trabalhista" || !v.SegredoJustica {
		t.Fatalf("devia gravar área e segredo: %+v", v)
	}
	if v = editar(db.EditarProcessoParams{}); v.Area.String != "Trabalhista" || !v.SegredoJustica {
		t.Fatalf("sem campo não muda nada: %+v", v)
	}
	if v = editar(db.EditarProcessoParams{MudaArea: true}); v.Area.Valid {
		t.Fatalf("muda_area com nulo apaga: %+v", v)
	}
}

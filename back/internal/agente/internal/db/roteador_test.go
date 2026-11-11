package db_test

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/agente/internal/db"
)

// Spec 029, cenários 7, 10 e 14: onde cada agente atende, quem o roteador vê e o registro da escolha.

func ligado(t *testing.T, q *db.Queries, tenant pgtype.UUID, nome string) pgtype.UUID {
	t.Helper()
	id := criarOk(t, q, tenant, nome)
	if _, err := q.MudarLigado(t.Context(), db.MudarLigadoParams{TenantID: tenant, AgenteID: id, Ligado: true}); err != nil {
		t.Fatal(err)
	}
	return id
}

func elegiveis(t *testing.T, q *db.Queries, tenant pgtype.UUID, canal string, num pgtype.UUID) []string {
	t.Helper()
	p := db.AgentesElegiveisParams{TenantID: tenant, CanalWhatsappID: num}
	if canal != "" {
		p.Canal = pgtype.Text{String: canal, Valid: true}
	}
	l, err := q.AgentesElegiveis(t.Context(), p)
	if err != nil {
		t.Fatal(err)
	}
	nomes := make([]string, len(l))
	for i, a := range l {
		nomes[i] = a.Nome
	}
	return nomes
}

func TestElegiveisPorCanalENumero(t *testing.T) {
	tx, q, a, _ := preparar(t)
	n1, n2 := numero(t, tx, a), numero(t, tx, a)
	ligado(t, q, a, "A todos")
	so1 := ligado(t, q, a, "B só n1")
	soIg := ligado(t, q, a, "C só Instagram")
	criarOk(t, q, a, "D desligado")
	if err := definirNumeros(t, q, a, so1, false, n1, n1); err != nil {
		t.Fatal(err)
	}
	if err := definirNumeros(t, q, a, soIg, true); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		canal string
		num   pgtype.UUID
		quer  []string
	}{
		{"whatsapp", n1, []string{"A todos", "B só n1"}},
		{"whatsapp", n2, []string{"A todos"}},
		{"instagram", pgtype.UUID{}, []string{"A todos", "C só Instagram"}},
		{"", pgtype.UUID{}, []string{"A todos", "B só n1", "C só Instagram"}},
	} {
		if got := elegiveis(t, q, a, c.canal, c.num); !slices.Equal(got, c.quer) {
			t.Fatalf("%s %v: %v, queria %v", c.canal, c.num, got, c.quer)
		}
	}
}

func TestDefinirNumerosTrocaOConjunto(t *testing.T) {
	tx, q, a, b := preparar(t)
	n1, n2, alheio := numero(t, tx, a), numero(t, tx, a), numero(t, tx, b)
	id := criarOk(t, q, a, "Família")
	definir := func(nums ...pgtype.UUID) error { return definirNumeros(t, q, a, id, false, nums...) }
	if err := definir(n1); err != nil {
		t.Fatal(err)
	}
	if err := definir(n2, alheio); !errors.Is(err, errNumeroAlheio) {
		t.Fatalf("número de outro tenant: nada muda: %v", err)
	}
	ler := func() db.ListarPapeisRow {
		l, err := q.ListarPapeis(t.Context(), a)
		if err != nil || len(l) != 1 {
			t.Fatalf("%v %v", l, err)
		}
		return l[0]
	}
	if l := ler(); l.TodosOsNumeros || !slices.Equal(l.Numeros, []pgtype.UUID{n1}) {
		t.Fatalf("segue só o n1: %+v", l)
	}
	if err := definir(n2); err != nil {
		t.Fatal(err)
	}
	if l := ler(); !slices.Equal(l.Numeros, []pgtype.UUID{n2}) {
		t.Fatalf("a lista vira a do pedido: %+v", l)
	}
}

func TestEscolhaUmaPorTurno(t *testing.T) {
	tx, q, a, _ := preparar(t)
	id := ligado(t, q, a, "Previdência")
	conversa, mensagem := gatilho(t, tx, a)
	turno, err := q.AbrirTurno(t.Context(), db.AbrirTurnoParams{TenantID: a, ConversaID: conversa, MensagemGatilhoID: mensagem})
	if err != nil {
		t.Fatal(err)
	}
	gravar := func(q *db.Queries, agente pgtype.UUID, confianca pgtype.Float4, resultado string) (int64, error) {
		return q.GravarEscolhaDeAgente(t.Context(), db.GravarEscolhaDeAgenteParams{TenantID: a, ConversaID: conversa,
			TurnoID: turno, AgenteID: agente, Confianca: confianca, Resultado: resultado})
	}
	conf := pgtype.Float4{Float32: 0.8, Valid: true}
	for _, c := range []struct {
		agente    pgtype.UUID
		confianca pgtype.Float4
		resultado string
	}{
		{pgtype.UUID{}, conf, "escolheu"},
		{id, conf, "nenhum"},
		{id, pgtype.Float4{}, "falhou"},
		{pgtype.UUID{}, conf, "falhou"},
	} {
		err := emSavepoint(t, tx, func(q *db.Queries) error { _, err := gravar(q, c.agente, c.confianca, c.resultado); return err })
		if e := (*pgconn.PgError)(nil); !errors.As(err, &e) || e.Code != "23514" {
			t.Fatalf("%s com agente %v e confiança %v viola o CHECK: %v", c.resultado, c.agente.Valid, c.confianca.Valid, err)
		}
	}
	if n, err := gravar(q, id, conf, "escolheu"); err != nil || n != 1 {
		t.Fatalf("grava a escolha: %d %v", n, err)
	}
	if n, err := gravar(q, pgtype.UUID{}, pgtype.Float4{}, "falhou"); err != nil || n != 0 {
		t.Fatalf("o job que repete não duplica: %d %v", n, err)
	}
}

func TestAtendimentosPorAgente(t *testing.T) {
	tx, q, a, _ := preparar(t)
	garantir(t, q, a)
	id := criarOk(t, q, a, "Previdência")
	geral, err := q.LerPapelParaTurno(t.Context(), db.LerPapelParaTurnoParams{TenantID: a, Papel: "atendimento"})
	if err != nil {
		t.Fatal(err)
	}
	dele, err := q.LerCriadoParaTurno(t.Context(), db.LerCriadoParaTurnoParams{TenantID: a, ID: id})
	if err != nil {
		t.Fatal(err)
	}
	for _, v := range []pgtype.UUID{geral.VersaoID, dele.VersaoID, dele.VersaoID} {
		conversa, mensagem := gatilho(t, tx, a)
		_, err := q.AbrirTurno(t.Context(), db.AbrirTurnoParams{TenantID: a, ConversaID: conversa, MensagemGatilhoID: mensagem, VersaoID: v})
		if err != nil {
			t.Fatal(err)
		}
	}
	l, err := q.ListarAtendimentos(t.Context(), db.ListarAtendimentosParams{TenantID: a, Agente: id, Limite: 50})
	if err != nil || len(l) != 2 {
		t.Fatalf("só os turnos do agente: %d %v", len(l), err)
	}
	desde := pgtype.Timestamptz{Time: time.Now().Add(-time.Hour), Valid: true}
	r, err := q.ResumoAtendimentos(t.Context(), db.ResumoAtendimentosParams{TenantID: a, Desde: desde, Agente: id})
	if err != nil || r.Total != 2 {
		t.Fatalf("o resumo segue o filtro: %+v %v", r, err)
	}
	if r, _ := q.ResumoAtendimentos(t.Context(), db.ResumoAtendimentosParams{TenantID: a, Desde: desde}); r.Total != 3 {
		t.Fatalf("sem filtro, todos: %+v", r)
	}
}

var errNumeroAlheio = errors.New("número de outro tenant")

// definirNumeros faz o que o caso de uso faz: trava o criado, confere os números e troca a lista (cenário 7).
func definirNumeros(t *testing.T, q *db.Queries, tenant, id pgtype.UUID, instagram bool, nums ...pgtype.UUID) error {
	t.Helper()
	ctx := t.Context()
	if _, err := q.TravarCriado(ctx, db.TravarCriadoParams{TenantID: tenant, ID: id}); err != nil {
		return err
	}
	alheios, err := q.ContarNumerosAlheios(ctx, db.ContarNumerosAlheiosParams{TenantID: tenant, Numeros: nums})
	if err != nil || alheios > 0 {
		return errors.Join(err, errNumeroAlheio)
	}
	if err := q.DefinirOndeAtende(ctx, db.DefinirOndeAtendeParams{TenantID: tenant, ID: id, AtendeInstagram: instagram}); err != nil {
		return err
	}
	if err := q.ApagarNumerosDoAgente(ctx, db.ApagarNumerosDoAgenteParams{TenantID: tenant, AgenteID: id}); err != nil {
		return err
	}
	return q.LigarNumerosAoAgente(ctx, db.LigarNumerosAoAgenteParams{TenantID: tenant, AgenteID: id, Numeros: nums})
}

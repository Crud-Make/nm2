package db_test

import (
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/internal/db"
)

// Spec 024: lista, detalhe e resumo dos atendimentos, só do próprio tenant.

// atendimentos abre três turnos no tenant, cada um numa conversa: respondeu com a versão publicada, passou sem
// versão (turno de antes da spec 024) e um em andamento. Devolve os ids na ordem em que abriram.
func atendimentos(t *testing.T, tx pgx.Tx, q *db.Queries, tenant pgtype.UUID) (ids, conversas []pgtype.UUID) {
	t.Helper()
	garantir(t, q, tenant)
	papel, err := q.LerPapelParaTurno(t.Context(), db.LerPapelParaTurnoParams{TenantID: tenant, Papel: "atendimento"})
	if err != nil {
		t.Fatal(err)
	}
	turnos := []struct {
		versao pgtype.UUID
		fechar *db.FecharTurnoParams
	}{
		{papel.VersaoID, &db.FecharTurnoParams{Resultado: "respondeu", Vetos: []byte(`["promessa"]`),
			Ferramentas: []byte(`["responder_cliente", "buscar_ficha"]`), FalhasFerramentas: []byte(`["buscar_ficha"]`)}},
		{pgtype.UUID{}, &db.FecharTurnoParams{Resultado: "passou", Motivo: "pediu advogado",
			Vetos: []byte(`["promessa", "termo_interno"]`), Ferramentas: []byte(`["responder_cliente"]`),
			FalhasFerramentas: []byte(`[]`)}},
		{papel.VersaoID, nil},
	}
	for _, tu := range turnos {
		conversa, mensagem := gatilho(t, tx, tenant)
		id, err := q.AbrirTurno(t.Context(), db.AbrirTurnoParams{TenantID: tenant, ConversaID: conversa,
			MensagemGatilhoID: mensagem, VersaoID: tu.versao})
		if err != nil {
			t.Fatal(err)
		}
		if tu.fechar != nil {
			tu.fechar.TenantID, tu.fechar.ID = tenant, id
			if n, err := q.FecharTurno(t.Context(), *tu.fechar); err != nil || n != 1 {
				t.Fatalf("fechar turno: %d %v", n, err)
			}
		}
		ids, conversas = append(ids, id), append(conversas, conversa)
	}
	return ids, conversas
}

func listar(t *testing.T, q *db.Queries, p db.ListarAtendimentosParams) []pgtype.UUID {
	t.Helper()
	if p.Limite == 0 {
		p.Limite = 51
	}
	linhas, err := q.ListarAtendimentos(t.Context(), p)
	if err != nil {
		t.Fatal(err)
	}
	ids := make([]pgtype.UUID, 0, len(linhas))
	for _, l := range linhas {
		ids = append(ids, l.ID)
	}
	return ids
}

func iguais(t *testing.T, onde string, veio, quer []pgtype.UUID) {
	t.Helper()
	if len(veio) != len(quer) {
		t.Fatalf("%s: %d atendimentos, quer %d", onde, len(veio), len(quer))
	}
	for i := range quer {
		if veio[i] != quer[i] {
			t.Fatalf("%s: posição %d trocada", onde, i)
		}
	}
}

func TestListarAtendimentosFiltrosECursor(t *testing.T) {
	tx, q, a, _ := preparar(t)
	ids, conversas := atendimentos(t, tx, q, a)
	texto := func(s string) pgtype.Text { return pgtype.Text{String: s, Valid: true} }

	iguais(t, "todos, o mais novo primeiro", listar(t, q, db.ListarAtendimentosParams{TenantID: a}),
		[]pgtype.UUID{ids[2], ids[1], ids[0]})
	iguais(t, "passou", listar(t, q, db.ListarAtendimentosParams{TenantID: a, Resultado: texto("passou")}), ids[1:2])
	iguais(t, "em andamento", listar(t, q, db.ListarAtendimentosParams{TenantID: a, Resultado: texto("em_andamento")}), ids[2:])
	iguais(t, "da conversa", listar(t, q, db.ListarAtendimentosParams{TenantID: a, ConversaID: conversas[0]}), ids[:1])

	pagina, err := q.ListarAtendimentos(t.Context(), db.ListarAtendimentosParams{TenantID: a, Limite: 2})
	if err != nil || len(pagina) != 2 {
		t.Fatalf("primeira página: %d %v", len(pagina), err)
	}
	ultimo := pagina[1]
	iguais(t, "depois do cursor", listar(t, q, db.ListarAtendimentosParams{TenantID: a,
		AntesEm: ultimo.IniciadoEm, AntesID: ultimo.ID}), ids[:1])

	if pagina[0].Resultado.Valid || pagina[0].TerminadoEm.Valid || pagina[0].Versao.Int32 != 1 {
		t.Fatalf("em andamento sem resultado, com a versão lida: %+v", pagina[0])
	}
	if ultimo.Versao.Valid || ultimo.Motivo != "pediu advogado" {
		t.Fatalf("turno sem versão gravada e com o motivo: %+v", ultimo)
	}
}

func TestLerAtendimento(t *testing.T) {
	tx, q, a, _ := preparar(t)
	ids, conversas := atendimentos(t, tx, q, a)
	at, err := q.LerAtendimento(t.Context(), db.LerAtendimentoParams{TenantID: a, ID: ids[0]})
	if err != nil {
		t.Fatal(err)
	}
	if at.ConversaID != conversas[0] || !at.MensagemGatilhoID.Valid || at.Resultado.String != "respondeu" ||
		at.Versao.Int32 != 1 || !at.TerminadoEm.Valid || string(at.Ferramentas) != `["responder_cliente", "buscar_ficha"]` {
		t.Fatalf("detalhe do atendimento: %+v", at)
	}
}

func TestResumoAtendimentos(t *testing.T) {
	tx, q, a, _ := preparar(t)
	atendimentos(t, tx, q, a)
	desde := pgtype.Timestamptz{Time: time.Now().Add(-30 * 24 * time.Hour), Valid: true}

	r, err := q.ResumoAtendimentos(t.Context(), db.ResumoAtendimentosParams{TenantID: a, Desde: desde})
	if err != nil || r != (db.ResumoAtendimentosRow{Total: 3, Respondeu: 1, Passou: 1}) {
		t.Fatalf("em andamento só no total: %+v %v", r, err)
	}
	vetos, err := q.VetosDoResumo(t.Context(), db.VetosDoResumoParams{TenantID: a, Desde: desde})
	if err != nil || len(vetos) != 2 || vetos[0] != (db.VetosDoResumoRow{Codigo: "promessa", Vezes: 2}) ||
		vetos[1] != (db.VetosDoResumoRow{Codigo: "termo_interno", Vezes: 1}) {
		t.Fatalf("vetos, o mais comum primeiro: %+v %v", vetos, err)
	}
	ferramentas, err := q.FerramentasDoResumo(t.Context(), db.FerramentasDoResumoParams{TenantID: a, Desde: desde})
	if err != nil || len(ferramentas) != 2 ||
		ferramentas[0] != (db.FerramentasDoResumoRow{Nome: "responder_cliente", Vezes: 2}) ||
		ferramentas[1] != (db.FerramentasDoResumoRow{Nome: "buscar_ficha", Vezes: 1, Falhas: 1}) {
		t.Fatalf("ferramentas com as falhas: %+v %v", ferramentas, err)
	}

	depois := pgtype.Timestamptz{Time: time.Now().Add(time.Hour), Valid: true}
	if r, err := q.ResumoAtendimentos(t.Context(), db.ResumoAtendimentosParams{TenantID: a, Desde: depois}); err != nil || r.Total != 0 {
		t.Fatalf("período sem atendimento: %+v %v", r, err)
	}
}

func TestAtendimentosIsolamentoDeTenant(t *testing.T) {
	tx, q, a, b := preparar(t)
	ids, conversas := atendimentos(t, tx, q, a)
	desde := pgtype.Timestamptz{Time: time.Now().Add(-time.Hour), Valid: true}

	iguais(t, "lista do B", listar(t, q, db.ListarAtendimentosParams{TenantID: b}), nil)
	iguais(t, "conversa do A pelo B", listar(t, q, db.ListarAtendimentosParams{TenantID: b, ConversaID: conversas[0]}), nil)
	if _, err := q.LerAtendimento(t.Context(), db.LerAtendimentoParams{TenantID: b, ID: ids[0]}); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("tenant B não lê o atendimento do A: %v", err)
	}
	if r, err := q.ResumoAtendimentos(t.Context(), db.ResumoAtendimentosParams{TenantID: b, Desde: desde}); err != nil || r.Total != 0 {
		t.Fatalf("resumo do B sem os turnos do A: %+v %v", r, err)
	}
	if v, err := q.VetosDoResumo(t.Context(), db.VetosDoResumoParams{TenantID: b, Desde: desde}); err != nil || len(v) != 0 {
		t.Fatalf("vetos do B: %+v %v", v, err)
	}
	if f, err := q.FerramentasDoResumo(t.Context(), db.FerramentasDoResumoParams{TenantID: b, Desde: desde}); err != nil || len(f) != 0 {
		t.Fatalf("ferramentas do B: %+v %v", f, err)
	}
}

// A FK composta recusa o turno do tenant B apontando a versão do A.
func TestTurnoNaoUsaVersaoDeOutroTenant(t *testing.T) {
	tx, q, a, b := preparar(t)
	garantir(t, q, a)
	papel, err := q.LerPapelParaTurno(t.Context(), db.LerPapelParaTurnoParams{TenantID: a, Papel: "atendimento"})
	if err != nil {
		t.Fatal(err)
	}
	conversa, mensagem := gatilho(t, tx, b)
	if _, err := q.AbrirTurno(t.Context(), db.AbrirTurnoParams{TenantID: b, ConversaID: conversa,
		MensagemGatilhoID: mensagem, VersaoID: papel.VersaoID}); err == nil {
		t.Fatal("turno do B com a versão do A devia ser recusado")
	}
}

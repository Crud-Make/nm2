package tarefa

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/back/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

// Spec 055-A1 contra o Postgres: o espaço privado não vaza pelo tempo real nem pelo PUT tarefas/{id}/lugar.

// privado cria um espaço privado (o admin do clicknm é o membro) com uma lista e devolve o espaço, a lista e os
// status em vigor nela.
func privado(t *testing.T, pool *pgxpool.Pool, c clicknm) (espaco, lista pgtype.UUID, st map[string]string) {
	t.Helper()
	esp, err := CriarEspaco(t.Context(), pool, c.quem(), corpoEspaco{Nome: ptr("Sócios"), Cor: ptr("#112233"), Privado: ptr(true)})
	if err != nil {
		t.Fatal(err)
	}
	espaco = uuidDe(t, esp.ID)
	l, err := CriarLista(t.Context(), pool, c.quem(), espaco, pgtype.UUID{}, corpoLista{Nome: ptr("Sigilo")})
	if err != nil {
		t.Fatal(err)
	}
	lista = uuidDe(t, l.ID)
	return espaco, lista, statusPorNome(t, pool, c, noLista, lista)
}

// avisoDoTenant espera o próximo clicknm.mudou.v1 do tenant e devolve os campos dele.
func avisoDoTenant(t *testing.T, conn *pgxpool.Conn, tenant pgtype.UUID) map[string]any {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	for {
		n, err := conn.Conn().WaitForNotification(ctx)
		if err != nil {
			t.Fatalf("esperar aviso: %v", err)
		}
		var a map[string]any
		if err := json.Unmarshal([]byte(n.Payload), &a); err != nil {
			t.Fatalf("aviso fora do formato: %v", err)
		}
		if a["tenantId"] == tenant.String() && a["tipo"] == "clicknm.mudou.v1" {
			return a
		}
	}
}

func TestAvisoDoEspacoPrivadoSaiSemIds(t *testing.T) {
	pool := testebanco.Pool(t)
	c := novoClickNM(t, pool)
	espaco, lista, _ := privado(t, pool, c)
	conn, err := pool.Acquire(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(conn.Release)
	if _, err := conn.Exec(t.Context(), "LISTEN conversas"); err != nil {
		t.Fatal(err)
	}
	q := db.New(pool)
	casos := []struct {
		nome          string
		espaco, lista pgtype.UUID
		comIds        bool
	}{
		{"privado com espaço e lista", espaco, lista, false},
		{"privado só com a lista", pgtype.UUID{}, lista, false},
		{"público", c.espaco, c.lista, true},
	}
	for _, k := range casos {
		if err := avisarClickNM(t.Context(), q, c.tenant, k.espaco, k.lista); err != nil {
			t.Fatal(err)
		}
		a := avisoDoTenant(t, conn, c.tenant)
		if (a["espacoId"] != nil) != k.comIds || (a["listaId"] != nil) != k.comIds {
			t.Fatalf("%s: aviso %v, com ids = %v", k.nome, a, k.comIds)
		}
	}
}

func TestMudarLugarDaListaPrivadaE404ParaNaoMembro(t *testing.T) {
	pool := testebanco.Pool(t)
	ctx := t.Context()
	c := novoClickNM(t, pool)
	_, lista, st := privado(t, pool, c)
	entrada := statusPorNome(t, pool, c, noLista, c.lista)
	tarefa := naEntrada(t, pool, c, db.CriarTarefaParams{})
	if _, err := MudarLugar(ctx, pool, c.quem(), tarefa, uuidDe(t, st["A fazer"]), lista); err != nil {
		t.Fatal(err)
	}
	fora := atendenteNovo(t, pool, c.escritorio)
	for _, destino := range []pgtype.UUID{c.lista, {}} {
		_, err := MudarLugar(ctx, pool, fora, tarefa, uuidDe(t, entrada["A fazer"]), destino)
		if !errors.Is(err, ErrNoNaoEncontrado) {
			t.Fatalf("não membro mexeu na tarefa da lista privada (destino %v): %v, quer 404", destino, err)
		}
	}
	if l := lugarDe(t, pool, c, tarefa); l.ListaID != lista || l.StatusID.String() != st["A fazer"] {
		t.Fatalf("a tarefa saiu do privado: %+v", l)
	}
	// a 045 também respeita o privado (spec 055-B, "Acesso"): o não membro leva 404; o gestor conclui sem tirar do privado
	if _, err := MudarStatus(ctx, pool, fora, tarefa, "concluida"); !errors.Is(err, ErrNaoEncontrada) {
		t.Fatalf("não membro mudou o status pela 045: %v, quer 404", err)
	}
	if _, err := MudarStatus(ctx, pool, gestorDe(c.escritorio), tarefa, "concluida"); err != nil {
		t.Fatal(err)
	}
	if l := lugarDe(t, pool, c, tarefa); l.ListaID != lista || l.StatusID.String() != st["Concluído"] {
		t.Fatalf("a 045 devia concluir sem tirar do privado: %+v", l)
	}
	if _, err := MudarLugar(ctx, pool, gestorDe(c.escritorio), tarefa, uuidDe(t, entrada["A fazer"]), c.lista); err != nil {
		t.Fatalf("gestor pode tirar do privado: %v", err)
	}
}

func TestMudarStatusPela045PublicaStatusMudouEAvisa(t *testing.T) {
	pool := testebanco.Pool(t)
	ctx := t.Context()
	c := novoClickNM(t, pool)
	tarefa := naEntrada(t, pool, c, db.CriarTarefaParams{})
	conn, err := pool.Acquire(ctx)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(conn.Release)
	if _, err := conn.Exec(ctx, "LISTEN conversas"); err != nil {
		t.Fatal(err)
	}
	if _, err := MudarStatus(ctx, pool, c.quem(), tarefa, "concluida"); err != nil {
		t.Fatal(err)
	}
	if a := avisoDoTenant(t, conn, c.tenant); a["listaId"] != c.lista.String() {
		t.Fatalf("aviso da 045 sem a lista pública: %v", a)
	}
	// o concluir da 045 publica uma conclusão só (a do MudarStatus) e o status_mudou do lugar
	esperarEventos(t, pool, c.tenant, map[eventos.Nome]int{EventoStatusMudou: 1, EventoConcluida: 1})
	if _, err := MudarStatus(ctx, pool, c.quem(), tarefa, "concluida"); err != nil {
		t.Fatal(err)
	}
	esperarEventos(t, pool, c.tenant, map[eventos.Nome]int{EventoStatusMudou: 1, EventoConcluida: 1})
}

package conversa

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
)

// Critérios da spec 012 cobertos aqui: 8, 9, 10, 11 e 12 na camada do caso de uso.

func TestDefinirEtiquetas_NormalizaEEhIdempotente(t *testing.T) {
	e := novoEscritorio(t, testebanco.Pool(t))
	e.receber(t, "whatsapp", "551190", "w1", base)
	conversa := e.todas(t, Filtro{})[0].ID
	for range 2 { // critério 8: a lista inteira; repetir dá o mesmo resultado
		got, err := DefinirEtiquetas(t.Context(), e.pool, e.tenant, conversa, []string{" Urgente ", "urgente", "Cível"})
		if err != nil || fmt.Sprint(got) != "[Urgente Cível]" {
			t.Fatalf("definir = %v %v, quero [Urgente Cível]", got, err)
		}
	}
	if got := e.todas(t, Filtro{})[0].Etiquetas; fmt.Sprint(got) != "[Urgente Cível]" {
		t.Errorf("lista mostra %v, quero [Urgente Cível]", got)
	}
	got, err := DefinirEtiquetas(t.Context(), e.pool, e.tenant, conversa, []string{})
	if err != nil || got == nil || len(got) != 0 {
		t.Fatalf("tirar todas = %#v %v, quero []", got, err)
	}
	if got := e.todas(t, Filtro{})[0].Etiquetas; got == nil || len(got) != 0 {
		t.Errorf("sem etiqueta a lista mostra %#v, quero []", got)
	}
	if _, err := DefinirEtiquetas(t.Context(), e.pool, e.tenant, conversa, []string{"  "}); !errors.Is(err, ErrEtiquetasInvalidas) {
		t.Errorf("etiqueta só de espaço = %v, quero ErrEtiquetasInvalidas", err)
	}
}

func TestEtiquetas_ModoEOu(t *testing.T) {
	e := novoEscritorio(t, testebanco.Pool(t))
	marcadas := map[string][]string{"a": {"civel", "urgente"}, "b": {"civel"}, "c": {"trabalhista"}, "d": nil}
	for i, previa := range []string{"a", "b", "c", "d"} {
		e.receber(t, "whatsapp", fmt.Sprint("55119", i), previa, base.Add(time.Duration(i)*time.Minute))
	}
	for _, c := range e.todas(t, Filtro{}) {
		if _, err := DefinirEtiquetas(t.Context(), e.pool, e.tenant, c.ID, marcadas[c.Previa]); err != nil {
			t.Fatal(err)
		}
	}
	casos := []struct {
		etiquetas []string
		ou        bool
		quero     string
	}{
		{[]string{"civel"}, false, "b a"},
		{[]string{"civel", "urgente"}, false, "a"},        // E: todas as escolhidas
		{[]string{"urgente", "trabalhista"}, false, ""},   // E sem ninguém com as duas
		{[]string{"urgente", "trabalhista"}, true, "c a"}, // OU: pelo menos uma
		{[]string{"civel", "urgente", "trabalhista"}, true, "c b a"},
		{nil, true, "d c b a"}, // sem etiqueta, o modo não corta nada
	}
	for _, c := range casos {
		if got := previas(e.todas(t, Filtro{Etiquetas: c.etiquetas, ModoOu: c.ou, Limite: 1})); got != c.quero {
			t.Errorf("etiquetas %v ou=%v = %q, quero %q", c.etiquetas, c.ou, got, c.quero)
		}
	}
}

func TestEtiquetas_OutroTenantNaoVeNemMexe(t *testing.T) {
	pool := testebanco.Pool(t)
	a, b := novoEscritorio(t, pool), novoEscritorio(t, pool)
	a.receber(t, "whatsapp", "551190", "w-a", base)
	b.receber(t, "whatsapp", "551191", "w-b", base)
	conversaA, conversaB := a.todas(t, Filtro{})[0].ID, b.todas(t, Filtro{})[0].ID
	if _, err := DefinirEtiquetas(t.Context(), pool, a.tenant, conversaA, []string{"urgente", "civel", "segredo do A"}); err != nil {
		t.Fatal(err)
	}
	if _, err := DefinirEtiquetas(t.Context(), pool, b.tenant, conversaB, []string{"trabalhista", "civel"}); err != nil {
		t.Fatal(err)
	}
	// Critério 12: pôr etiqueta em conversa de outro tenant é "não encontrada", e nada muda.
	if _, err := DefinirEtiquetas(t.Context(), pool, b.tenant, conversaA, []string{"invasao"}); !errors.Is(err, ErrNaoEncontrada) {
		t.Errorf("B etiquetar a do A = %v, quero ErrNaoEncontrada", err)
	}
	if _, err := DefinirEtiquetas(t.Context(), pool, a.tenant, pgtype.UUID{Valid: true}, []string{"x"}); !errors.Is(err, ErrNaoEncontrada) {
		t.Errorf("conversa que não existe = %v, quero ErrNaoEncontrada", err)
	}
	// Critério 10: em uso, distintas e em ordem alfabética; critério 12: só as do próprio escritório.
	emUsoA, err := ListarEtiquetasEmUso(t.Context(), pool, a.tenant)
	if err != nil || fmt.Sprint(emUsoA) != "[civel segredo do A urgente]" {
		t.Errorf("em uso no A = %v %v, quero [civel segredo do A urgente]", emUsoA, err)
	}
	emUsoB, err := ListarEtiquetasEmUso(t.Context(), pool, b.tenant)
	if err != nil || fmt.Sprint(emUsoB) != "[civel trabalhista]" {
		t.Errorf("em uso no B = %v %v, quero [civel trabalhista]", emUsoB, err)
	}
	vazio, err := ListarEtiquetasEmUso(t.Context(), pool, novoEscritorio(t, pool).tenant)
	if err != nil || vazio == nil || len(vazio) != 0 {
		t.Errorf("escritório sem etiqueta = %#v %v, quero []", vazio, err)
	}
}

// TestDefinirEtiquetas_AvisaSoQuandoMuda: decisão 007, o evento declarado sai na transação; a mesma lista não avisa.
func TestDefinirEtiquetas_AvisaSoQuandoMuda(t *testing.T) {
	pool := testebanco.Pool(t)
	e := novoEscritorio(t, pool)
	e.receber(t, "whatsapp", "551190", "w1", base)
	conversa := e.todas(t, Filtro{})[0].ID
	escuta := escutarConversas(t, pool)
	if _, err := DefinirEtiquetas(t.Context(), pool, e.tenant, conversa, []string{"Urgente"}); err != nil {
		t.Fatal(err)
	}
	if got := proximoAviso(t, escuta, conversa); got != AvisoEtiquetasDefinidas {
		t.Fatalf("aviso = %q, quero %q", got, AvisoEtiquetasDefinidas)
	}
	if _, err := DefinirEtiquetas(t.Context(), pool, e.tenant, conversa, []string{" Urgente ", "urgente"}); err != nil {
		t.Fatal(err) // depois de normalizada é a mesma lista: nada muda
	}
	if _, err := pool.Exec(t.Context(), `SELECT pg_notify('conversas', json_build_object(
		'tenantId', $1::uuid, 'conversaId', $2::uuid, 'tipo', 'sentinela')::text)`, e.tenant, conversa); err != nil {
		t.Fatal(err)
	}
	if got := proximoAviso(t, escuta, conversa); got != "sentinela" {
		t.Errorf("repetir a lista avisou %q, quero nenhum aviso antes da sentinela", got)
	}
}

// escutarConversas segura uma conexão em LISTEN no canal dos avisos de tempo real.
func escutarConversas(t *testing.T, pool *pgxpool.Pool) *pgxpool.Conn {
	t.Helper()
	conn, err := pool.Acquire(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(conn.Release)
	if _, err := conn.Exec(t.Context(), "LISTEN conversas"); err != nil {
		t.Fatal(err)
	}
	return conn
}

// proximoAviso devolve o tipo do próximo aviso da conversa, pulando os de outros testes.
func proximoAviso(t *testing.T, conn *pgxpool.Conn, conversa pgtype.UUID) string {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	for {
		n, err := conn.Conn().WaitForNotification(ctx)
		if err != nil {
			t.Fatalf("esperar aviso: %v", err)
		}
		var a struct{ ConversaID, Tipo string }
		if err := json.Unmarshal([]byte(n.Payload), &a); err != nil {
			t.Fatalf("aviso fora do formato: %v", err)
		}
		if a.ConversaID == conversa.String() {
			return a.Tipo
		}
	}
}

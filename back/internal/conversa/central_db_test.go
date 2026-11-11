package conversa

import (
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
)

// Spec 013, itens 11, 13, 14 e 18: o fato abre o aviso na Central e a causa sumir o fecha.

// avisosAbertos conta os avisos abertos do tipo; ref inválido conta os do escritório inteiro.
func (e escritorio) avisosAbertos(t *testing.T, tipo string, ref pgtype.UUID) int {
	t.Helper()
	var n int
	err := e.pool.QueryRow(t.Context(), `SELECT count(*) FROM avisos WHERE tenant_id = $1 AND tipo = $2
		AND ref_id IS NOT DISTINCT FROM $3 AND status = 'aberto'`, e.tenant, tipo, ref).Scan(&n)
	if err != nil {
		t.Fatal(err)
	}
	return n
}

func TestCentral_ConversaAguardandoAbreEAssumirFecha(t *testing.T) {
	pool := testebanco.Pool(t)
	e, outro := novoEscritorio(t, pool), novoEscritorio(t, pool)
	e.receberTexto(t, "5511900101", "w1", "me deixa em paz")
	conversa := e.todas(t, Filtro{})[0].ID
	if n := e.avisosAbertos(t, "conversa_aguardando", conversa); n != 1 {
		t.Fatalf("passar ao humano abre 1 aviso, ficaram %d", n)
	}
	if n := outro.avisosAbertos(t, "conversa_aguardando", conversa); n != 0 {
		t.Errorf("o aviso vazou para outro escritório: %d", n)
	}
	var titulo string
	if err := pool.QueryRow(t.Context(), `SELECT titulo || corpo FROM avisos WHERE tenant_id = $1`, e.tenant).Scan(&titulo); err != nil {
		t.Fatal(err)
	}
	if titulo != "Conversa aguardando atendenteA IA passou a conversa para um atendente." {
		t.Errorf("título e corpo fixos, sem dado do cliente: %q", titulo)
	}
	if _, err := Assumir(t.Context(), outro.pool, outro.tenant, conversa, outro.atendente(t, "Bia")); err == nil {
		t.Error("outro escritório assumiu a conversa")
	}
	if n := e.avisosAbertos(t, "conversa_aguardando", conversa); n != 1 {
		t.Errorf("assumir de outro escritório não fecha o aviso: %d", n)
	}
	if _, err := Assumir(t.Context(), pool, e.tenant, conversa, e.atendente(t, "Ana")); err != nil {
		t.Fatal(err)
	}
	if n := e.avisosAbertos(t, "conversa_aguardando", conversa); n != 0 {
		t.Errorf("assumir fecha o aviso, ficaram %d abertos", n)
	}
}

func TestCentral_DevolverFechaOAviso(t *testing.T) {
	e := novoEscritorio(t, testebanco.Pool(t))
	e.receber(t, "whatsapp", "551191", "w1", base)
	conversa := e.todas(t, Filtro{})[0].ID
	ana := e.atendente(t, "Ana")
	if _, err := Assumir(t.Context(), e.pool, e.tenant, conversa, ana); err != nil {
		t.Fatal(err)
	}
	_, err := e.pool.Exec(t.Context(), `INSERT INTO avisos (tenant_id, tipo, gravidade, titulo, corpo, ref_tipo, ref_id)
		VALUES ($1, 'conversa_aguardando', 'atencao', 'x', '', 'conversa', $2)`, e.tenant, conversa)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Devolver(t.Context(), e.pool, e.tenant, conversa, ana); err != nil {
		t.Fatal(err)
	}
	if n := e.avisosAbertos(t, "conversa_aguardando", conversa); n != 0 {
		t.Errorf("devolver fecha o aviso, ficaram %d abertos", n)
	}
}

func TestCentral_PresasUmAvisoPorEscritorio(t *testing.T) {
	pool := testebanco.Pool(t)
	a, b := novoEscritorio(t, pool), novoEscritorio(t, pool)
	a.receber(t, "whatsapp", "551182", "p1", base)
	ca := a.todas(t, Filtro{})[0].ID
	a.presa(t, ca, "enviando", 6*time.Minute)
	a.presa(t, ca, "enviando", 7*time.Minute)
	if _, err := FalharPresas(t.Context(), pool, time.Now()); err != nil {
		t.Fatal(err)
	}
	a.presa(t, ca, "enviando", 8*time.Minute)
	if _, err := FalharPresas(t.Context(), pool, time.Now()); err != nil {
		t.Fatal(err)
	}
	if n := a.avisosAbertos(t, "mensagem_presa", pgtype.UUID{}); n != 1 {
		t.Errorf("três presas em duas rodadas dão 1 aviso aberto, ficaram %d", n)
	}
	if n := b.avisosAbertos(t, "mensagem_presa", pgtype.UUID{}); n != 0 {
		t.Errorf("escritório sem presa ganhou aviso: %d", n)
	}
}

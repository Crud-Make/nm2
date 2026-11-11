package conversa

import (
	"bytes"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/conversa/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
)

// Spec 026, cenários 12, 13 e 23: o CPF confere no banco, 3 erradas bloqueiam o dia, e um escritório não toca no outro.

func (e escritorio) conversaComCpf(t *testing.T, contato string, hash []byte) pgtype.UUID {
	t.Helper()
	conversa := e.comIA(t, contato)
	_, err := e.pool.Exec(t.Context(), `UPDATE contatos SET cpf_hash = $3, cpf_final = '09'
		WHERE tenant_id = $1 AND id = (SELECT contato_id FROM conversas WHERE tenant_id = $1 AND id = $2)`, e.tenant, conversa, hash)
	if err != nil {
		t.Fatal(err)
	}
	return conversa
}

func TestCpfDaConversa_ConfereEConfirma(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	e := novoEscritorio(t, pool)
	certo, errado := bytes.Repeat([]byte{1}, 32), bytes.Repeat([]byte{2}, 32)
	conversa := e.conversaComCpf(t, "5511900000001", certo)

	estado, err := q.CpfDaConversa(t.Context(), db.CpfDaConversaParams{TenantID: e.tenant, ID: conversa})
	if err != nil || !estado.TemCpf || estado.Confirmado || estado.Bloqueado {
		t.Fatalf("estado inicial: %+v, %v", estado, err)
	}
	if _, err := q.ConfirmarCpf(t.Context(), db.ConfirmarCpfParams{TenantID: e.tenant, ID: conversa, CpfHash: errado}); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("CPF errado não confirma: %v", err)
	}
	if r, err := q.ConfirmarCpf(t.Context(), db.ConfirmarCpfParams{TenantID: e.tenant, ID: conversa, CpfHash: certo}); err != nil || r.JaConfirmada || !r.CpfConfirmadoAte.Valid {
		t.Fatalf("CPF certo confirma: %+v, %v", r, err)
	}
	if estado, _ := q.CpfDaConversa(t.Context(), db.CpfDaConversaParams{TenantID: e.tenant, ID: conversa}); !estado.Confirmado {
		t.Fatalf("devia ficar confirmada: %+v", estado)
	}

	sem := e.comIA(t, "5511900000002")
	if estado, err := q.CpfDaConversa(t.Context(), db.CpfDaConversaParams{TenantID: e.tenant, ID: sem}); err != nil || estado.TemCpf {
		t.Fatalf("contato sem CPF: %+v, %v", estado, err)
	}
}

func TestSomarTentativaCpf_TerceiraBloqueiaAteOFimDoDia(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	e := novoEscritorio(t, pool)
	certo := bytes.Repeat([]byte{1}, 32)
	conversa := e.conversaComCpf(t, "5511900000003", certo)
	somar := func() (bool, error) {
		return q.SomarTentativaCpf(t.Context(), db.SomarTentativaCpfParams{TenantID: e.tenant, ID: conversa})
	}
	for i := range 2 {
		if bloqueou, err := somar(); err != nil || bloqueou {
			t.Fatalf("tentativa %d não bloqueia: %v, %v", i+1, bloqueou, err)
		}
	}
	if bloqueou, err := somar(); err != nil || !bloqueou {
		t.Fatalf("a 3ª errada bloqueia: %v, %v", bloqueou, err)
	}
	if _, err := somar(); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("bloqueada não soma mais: %v", err)
	}
	if _, err := q.ConfirmarCpf(t.Context(), db.ConfirmarCpfParams{TenantID: e.tenant, ID: conversa, CpfHash: certo}); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatal("bloqueada não confirma nem com o CPF certo")
	}
	var ate time.Time
	if err := pool.QueryRow(t.Context(), `SELECT cpf_bloqueado_ate FROM conversas WHERE id = $1`, conversa).Scan(&ate); err != nil {
		t.Fatal(err)
	}
	sp, err := time.LoadLocation("America/Sao_Paulo")
	if err != nil {
		t.Fatal(err)
	}
	if l := ate.In(sp); l.Hour() != 0 || l.Minute() != 0 || !l.After(time.Now()) || time.Until(l) > 24*time.Hour {
		t.Fatalf("bloqueio devia ir até a próxima meia-noite de São Paulo: %v", l)
	}
}

func TestCpfDaConversa_EscritorioANaoTocaNoB(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	a, b := novoEscritorio(t, pool), novoEscritorio(t, pool)
	certo := bytes.Repeat([]byte{1}, 32)
	conversaB := b.conversaComCpf(t, "5511900000004", certo)

	if _, err := q.CpfDaConversa(t.Context(), db.CpfDaConversaParams{TenantID: a.tenant, ID: conversaB}); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("A leu o estado do CPF do B: %v", err)
	}
	if _, err := q.ConfirmarCpf(t.Context(), db.ConfirmarCpfParams{TenantID: a.tenant, ID: conversaB, CpfHash: certo}); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("A confirmou o CPF na conversa do B: %v", err)
	}
	if _, err := q.SomarTentativaCpf(t.Context(), db.SomarTentativaCpfParams{TenantID: a.tenant, ID: conversaB}); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("A somou tentativa na conversa do B: %v", err)
	}
	resumo, err := q.VerConversa(t.Context(), db.VerConversaParams{TenantID: b.tenant, ID: conversaB, Janela: pgtype.Interval{Days: 1, Valid: true}})
	if err != nil || resumo.ContatoCpfFinal.String != "09" {
		t.Fatalf("o resumo da conversa traz o final do CPF: %+v, %v", resumo.ContatoCpfFinal, err)
	}
}

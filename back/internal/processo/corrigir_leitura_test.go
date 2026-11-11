package processo

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/back/internal/aviso"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
)

// Spec 026, cenários 26 e 29: a equipe corrige a leitura "a conferir"; o aviso fecha quando não sobra nenhuma e o
// cliente recebe o Aviso, como se o agente tivesse lido.

func abrirAConferir(t *testing.T, pool *pgxpool.Pool, e escritorioDeTeste) {
	t.Helper()
	err := aviso.Abrir(t.Context(), pool, aviso.Novo{
		TenantID: e.tenant, Tipo: aviso.MovimentacaoAConferir, Gravidade: aviso.Atencao, RefTipo: "processo", RefID: e.processo,
		Titulo: "Movimentação a conferir", Corpo: "O agente não entendeu o texto.",
	})
	if err != nil {
		t.Fatal(err)
	}
}

func aConferirAberto(t *testing.T, pool *pgxpool.Pool, e escritorioDeTeste) bool {
	t.Helper()
	var n int
	err := pool.QueryRow(t.Context(), `SELECT count(*) FROM avisos WHERE tenant_id = $1 AND tipo = $2 AND ref_id = $3
		AND status = 'aberto'`, e.tenant, string(aviso.MovimentacaoAConferir), e.processo).Scan(&n)
	if err != nil {
		t.Fatal(err)
	}
	return n > 0
}

func TestCorrigirLeitura_FechaOAConferirEAvisaOCliente(t *testing.T) {
	pool := testebanco.Pool(t)
	e := novoEscritorioDeTeste(t, pool)
	if _, err := pool.Exec(t.Context(), `UPDATE processos SET contato_id = $2, ligado_por = 'equipe' WHERE id = $1`,
		e.processo, contatoDeTeste(t, pool, e.tenant, "Maria")); err != nil {
		t.Fatal(err)
	}
	m1, m2 := e.lancar(t, pool, dia(2026, 10, 1), "Ilegível"), e.lancar(t, pool, dia(2026, 10, 2), "Ilegível")
	lerComo(t, pool, e.tenant, m1, LeituraAConferir, "")
	lerComo(t, pool, e.tenant, m2, LeituraAConferir, "")
	abrirAConferir(t, pool, e)
	fila := filaDeTeste(t, pool)
	corrigir := func(tenant, mov pgtype.UUID) error {
		c := Correcao{Tipo: "despacho", ResumoEquipe: "Despacho.", ResumoCliente: "Andou.", EditadaPor: e.usuario}
		_, err := CorrigirLeitura(t.Context(), pool, fila, tenant, mov, c)
		return err
	}

	if err := corrigir(e.tenant, m1); err != nil {
		t.Fatal(err)
	}
	if !aConferirAberto(t, pool, e) {
		t.Error("fechou o aviso com outra leitura do processo ainda a conferir")
	}
	if err := corrigir(e.tenant, m2); err != nil {
		t.Fatal(err)
	}
	if aConferirAberto(t, pool, e) {
		t.Error("corrigir a última a conferir não fechou o aviso")
	}
	if err := corrigir(e.tenant, m1); err != nil { // corrigir de novo não duplica o job
		t.Fatal(err)
	}
	if movs, quero := jobsDoAviso(t, pool, e.tenant), []string{m1.String(), m2.String()}; !slices.Equal(movs, quero) {
		t.Errorf("jobs do aviso = %v, quero %v", movs, quero)
	}
	outro := novoEscritorioDeTeste(t, pool)
	if err := corrigir(outro.tenant, m1); !errors.Is(err, ErrNaoEncontrada) {
		t.Errorf("B corrigiu a leitura de A: %v", err)
	}
}

func TestCorrigirLeitura_SemClienteFechaOAvisoMasNaoEnfileira(t *testing.T) {
	pool := testebanco.Pool(t)
	e := novoEscritorioDeTeste(t, pool)
	mov := e.lancar(t, pool, dia(2026, 10, 1), "Ilegível")
	lerComo(t, pool, e.tenant, mov, LeituraAConferir, "")
	abrirAConferir(t, pool, e)
	c := Correcao{Tipo: "despacho", ResumoEquipe: "Despacho.", ResumoCliente: "Andou.", EditadaPor: e.usuario}
	if _, err := CorrigirLeitura(t.Context(), pool, filaDeTeste(t, pool), e.tenant, mov, c); err != nil {
		t.Fatal(err)
	}
	if aConferirAberto(t, pool, e) {
		t.Error("o aviso a conferir continuou aberto")
	}
	if movs := jobsDoAviso(t, pool, e.tenant); len(movs) != 0 {
		t.Errorf("processo sem cliente enfileirou aviso: %v", movs)
	}
}

// O ligar lê o corpo como as outras rotas: campo fora do contrato é 400; corpo sem Content-Length acima do limite, 413.
func TestLigarHTTP_CorpoComoAsOutrasRotas(t *testing.T) {
	pool := testebanco.Pool(t)
	e := novoEscritorioDeTeste(t, pool)
	c := novaCaixa(t, pool, map[string]pgtype.UUID{"a": e.tenant})
	url := "/v1/processos/" + e.processo.String() + "/contato"
	ana := contatoDeTeste(t, pool, e.tenant, "Ana").String()
	if st, _ := c.pedir(t, "a", http.MethodPut, url, `{"contatoId":"`+ana+`","nome":"x"}`); st != http.StatusBadRequest {
		t.Errorf("campo fora do contrato = %d, quero 400", st)
	}
	r := httptest.NewRequestWithContext(t.Context(), http.MethodPut, url,
		strings.NewReader(`{"contatoId":"`+ana+`","x":"`+strings.Repeat("a", corpoMaxLigar)+`"}`))
	r.ContentLength = -1
	r.Header.Set("Cookie", sessao.NomeCookie+"=a")
	w := httptest.NewRecorder()
	c.h.ServeHTTP(w, r)
	if w.Code != http.StatusRequestEntityTooLarge {
		t.Errorf("corpo sem Content-Length acima do limite = %d, quero 413", w.Code)
	}
}

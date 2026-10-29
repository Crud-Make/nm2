package aviso

import (
	"errors"
	"net/http"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
)

func TestLote_AbreSemDuplicarEResolvePorRefs(t *testing.T) {
	c := novoCenario(t)
	r1, r2 := uuidAleatorio(t, c.pool), uuidAleatorio(t, c.pool)
	novo := func(ref pgtype.UUID) Novo {
		return Novo{TenantID: c.tenantA, Tipo: ConversaAguardando, Gravidade: Atencao, Titulo: "Conversa aguardando atendente", RefID: ref}
	}
	if err := AbrirLote(t.Context(), c.pool, []Novo{novo(r1), novo(r2), novo(r1)}); err != nil {
		t.Fatal(err)
	}
	if err := AbrirLote(t.Context(), c.pool, []Novo{novo(r1), {TenantID: c.tenantA, Tipo: MensagemPresa, Gravidade: Atencao, Titulo: "Mensagem presa"}}); err != nil {
		t.Fatal(err)
	}
	var cont struct{ Abertos int }
	if c.pedir(http.MethodGet, "/v1/avisos/contagem", "admin", "", &cont); cont.Abertos != 3 {
		t.Fatalf("abertos depois do lote: %d, quer 3", cont.Abertos)
	}
	if err := ResolverLote(t.Context(), c.pool, c.tenantA, ConversaAguardando, []pgtype.UUID{r1, r2}); err != nil {
		t.Fatal(err)
	}
	if c.pedir(http.MethodGet, "/v1/avisos/contagem", "admin", "", &cont); cont.Abertos != 1 {
		t.Fatalf("abertos depois de resolver o lote: %d, quer 1", cont.Abertos)
	}
}

func TestMudar_MesmoStatusDevolveAtualSemRegravar(t *testing.T) {
	c := novoCenario(t)
	c.abrir(ConexaoCaiu, Critico, pgtype.UUID{})
	var l lista
	c.pedir(http.MethodGet, "/v1/avisos", "admin", "", &l)
	caminho := "/v1/avisos/" + l.Itens[0].ID
	var primeiro, segundo Aviso
	c.pedir(http.MethodPatch, caminho, "admin", `{"status":"resolvido"}`, &primeiro)
	if c.pedir(http.MethodPatch, caminho, "atendente", `{"status":"resolvido"}`, &segundo) != http.StatusOK {
		t.Fatal("repetir resolver deveria dar 200")
	}
	if primeiro.ResolvidoEm == nil || segundo.ResolvidoEm == nil || !primeiro.ResolvidoEm.Equal(*segundo.ResolvidoEm) {
		t.Fatalf("resolvidoEm regravado: %v, %v", primeiro.ResolvidoEm, segundo.ResolvidoEm)
	}
	if c.pedir(http.MethodPatch, caminho, "de-fora", `{"status":"resolvido"}`, nil) != http.StatusNotFound {
		t.Fatal("outro tenant deveria dar 404")
	}
}

// O lote da troca resolve o aberto de título antigo e abre o novo; o de mesmo título não duplica (spec 021, cenário 10).
func TestTrocarLote_TrocaOTituloSemDuplicar(t *testing.T) {
	c := novoCenario(t)
	r1, r2 := uuidAleatorio(t, c.pool), uuidAleatorio(t, c.pool)
	novo := func(ref pgtype.UUID, titulo string) Novo {
		return Novo{TenantID: c.tenantA, Tipo: ConsultaEquipe, Gravidade: Atencao, Titulo: titulo, RefTipo: "conversa", RefID: ref}
	}
	if err := AbrirLote(t.Context(), c.pool, []Novo{novo(r1, "cobrança 1"), novo(r2, "cobrança 1")}); err != nil {
		t.Fatal(err)
	}
	if err := TrocarLote(t.Context(), c.pool, ConsultaEquipe, []Novo{novo(r1, "cobrança 2"), novo(r2, "cobrança 1")}); err != nil {
		t.Fatal(err)
	}
	var abertos, resolvidos int
	err := c.pool.QueryRow(t.Context(), `SELECT count(*) FILTER (WHERE status = 'aberto'), count(*) FILTER (WHERE status = 'resolvido')
		FROM avisos WHERE tenant_id = $1 AND tipo = 'consulta_equipe'`, c.tenantA).Scan(&abertos, &resolvidos)
	if err != nil || abertos != 2 || resolvidos != 1 {
		t.Errorf("abertos %d, resolvidos %d (%v), quero 2 e 1", abertos, resolvidos, err)
	}
	if err := TrocarLote(t.Context(), c.pool, ConsultaEquipe, []Novo{{TenantID: c.tenantA, Tipo: MensagemPresa}}); !errors.Is(err, ErrTipoInvalido) {
		t.Errorf("tipo misturado = %v, quero ErrTipoInvalido", err)
	}
}

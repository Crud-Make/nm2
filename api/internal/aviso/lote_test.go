package aviso

import (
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

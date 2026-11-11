package temporeal

import (
	"encoding/json"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
)

// Spec 055: o aviso do ClickNM traz lista e espaço; os avisos antigos continuam sem esses campos.
func TestAviso_ClickNMLevaListaEEspaco(t *testing.T) {
	var lista, espaco, tenant pgtype.UUID
	_ = lista.Scan("11111111-1111-1111-1111-111111111111")
	_ = espaco.Scan("22222222-2222-2222-2222-222222222222")
	_ = tenant.Scan("33333333-3333-3333-3333-333333333333")
	cru := `{"tenantId":"` + tenant.String() + `","tipo":"clicknm.mudou.v1","listaId":"` + lista.String() +
		`","espacoId":"` + espaco.String() + `"}`
	var a Aviso
	if err := json.Unmarshal([]byte(cru), &a); err != nil {
		t.Fatal(err)
	}
	if a.ListaID != lista || a.EspacoID != espaco {
		t.Fatalf("aviso sem os ids: %+v", a)
	}
	antigo, err := json.Marshal(Aviso{TenantID: tenant, Tipo: "chat.mensagem_nova"})
	if err != nil {
		t.Fatal(err)
	}
	var campos map[string]any
	if err := json.Unmarshal(antigo, &campos); err != nil {
		t.Fatal(err)
	}
	if _, tem := campos["listaId"]; tem {
		t.Fatalf("aviso antigo ganhou listaId: %s", antigo)
	}
}

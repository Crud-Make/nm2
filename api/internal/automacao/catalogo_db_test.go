package automacao

import (
	"encoding/json"
	"net/http"
	"reflect"
	"testing"
)

// TestCatalogoPelaRota: só o admin lê, e todo escritório recebe o mesmo catálogo dos registros.
func TestCatalogoPelaRota(t *testing.T) {
	a := novoMotor(t)
	if resp := a.chamar(t, http.MethodGet, "/v1/automacoes/catalogo", "", ""); resp.Code != http.StatusUnauthorized {
		t.Errorf("sem sessão = %d", resp.Code)
	}
	if resp := a.chamar(t, http.MethodGet, "/v1/automacoes/catalogo", "atend-a", ""); resp.Code != http.StatusForbidden {
		t.Errorf("atendente = %d", resp.Code)
	}
	for _, admin := range []string{"admin-a", "admin-b"} {
		resp := a.chamar(t, http.MethodGet, "/v1/automacoes/catalogo", admin, "")
		var c Catalogo
		if err := json.NewDecoder(resp.Body).Decode(&c); err != nil || resp.Code != http.StatusOK {
			t.Fatalf("%s = %d %v", admin, resp.Code, err)
		}
		if !reflect.DeepEqual(c, MontarCatalogo()) {
			t.Errorf("%s recebeu outro catálogo: %+v", admin, c)
		}
	}
}

package agente

import (
	"errors"
	"testing"
)

// Spec 026, cenário 37: o Aviso ao cliente só liga com o Leitor ligado, e desligar o Leitor desliga o Aviso.
func TestLigar_AvisoDependeDoLeitor(t *testing.T) {
	a := novoAmbiente(t)
	_, err := a.m.Ligar(t.Context(), a.tenantA, PapelAvisoCliente, true)
	if b, ok := errors.AsType[*ErroBloqueio](err); !ok || b.Motivo != "Ligue antes o Leitor de movimentações" {
		t.Fatalf("ligar o Aviso sem o Leitor = %v, quero o 409 com o motivo", err)
	}
	for _, p := range []string{PapelLeitor, PapelAvisoCliente} {
		if _, err := a.m.Ligar(t.Context(), a.tenantA, p, true); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := a.m.Ligar(t.Context(), a.tenantA, PapelLeitor, false); err != nil {
		t.Fatal(err)
	}
	por := a.listar(t, "admin-a")
	if por[PapelLeitor].Ligado || por[PapelAvisoCliente].Ligado {
		t.Errorf("desligar o Leitor deixou leitor %v, aviso %v", por[PapelLeitor].Ligado, por[PapelAvisoCliente].Ligado)
	}
	resp := a.chamar(t, "PUT", "/v1/agentes/aviso_cliente/ligado", "admin-a", `{"ligado": true}`)
	if resp.Code != 409 {
		t.Errorf("PUT ligado do Aviso sem o Leitor = %d, quero 409", resp.Code)
	}
}

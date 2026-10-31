package conversa

import (
	"testing"

	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

// Spec 043-B: etiquetas, nota e troca de agente publicam no barramento na transação da mudança, só no tenant dela.
func TestEventos_EtiquetasNotaETrocaPublicam(t *testing.T) {
	pool := testebanco.Pool(t)
	e, outro := novoEscritorio(t, pool), novoEscritorio(t, pool)
	e.receber(t, "whatsapp", "551192", "w1", base)
	conv := e.todas(t, Filtro{})[0].ID
	for _, lista := range [][]string{{"Urgente"}, {" Urgente "}, {"Urgente", "Cível"}} {
		if _, err := DefinirEtiquetas(t.Context(), pool, e.tenant, conv, lista); err != nil {
			t.Fatal(err)
		}
	}
	e.anotar(t, conv, "cliente antigo")
	if grudou, err := GrudarAgente(t.Context(), pool, e.tenant, conv, e.agenteCriado(t, "Trabalhista")); err != nil || !grudou {
		t.Fatalf("grudar = %v %v", grudou, err)
	}
	if err := TrocarAgente(t.Context(), pool, e.tenant, conv, "não é meu"); err != nil {
		t.Fatal(err)
	}
	quero := map[string]int{AvisoEtiquetasDefinidas: 2, AvisoNotaCriada: 1, AvisoAgenteTrocado: 1}
	for nome, n := range quero {
		if got := testebanco.Eventos(t, pool, e.tenant, nome); got != n {
			t.Errorf("%s = %d, quero %d (a mesma lista não publica)", nome, got, n)
		}
		if got := testebanco.Eventos(t, pool, outro.tenant, nome); got != 0 {
			t.Errorf("%s vazou para outro tenant: %d", nome, got)
		}
	}
}

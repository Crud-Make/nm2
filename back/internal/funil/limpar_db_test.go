package funil

import (
	"net/http"
	"testing"

	"github.com/riverqueue/river"

	"github.com/Crud-Make/nm2/back/internal/plataforma/ia/iateste"
)

// Spec 036 (Dados): o parecer com mais de 30 dias some; o recente fica.
func TestLimpar_Pareceres30Dias(t *testing.T) {
	m := novaMesa(t)
	m.comParecer(t, iateste.Novo(iateste.Texto(parecerOK), iateste.Texto(parecerOK)), false)
	c := m.conversando(t, "a", "Maria", "5511999990001", "Quero me aposentar")
	if st, _ := m.pedir(t, "a", http.MethodGet, "/v1/contatos/"+c+"/parecer", ""); st != http.StatusOK {
		t.Fatalf("primeiro parecer = %d", st)
	}
	if _, err := m.pool.Exec(t.Context(), `UPDATE pareceres_contato SET id = uuidv7(- interval '31 days')
		WHERE tenant_id = $1`, m.tenant["a"]); err != nil {
		t.Fatal(err)
	}
	m.mensagemNova(t, "a", c, "Mandei o documento")
	if st, _ := m.pedir(t, "a", http.MethodGet, "/v1/contatos/"+c+"/parecer", ""); st != http.StatusOK {
		t.Fatalf("segundo parecer = %d", st)
	}
	if err := NewLimpador(m.pool).Work(t.Context(), &river.Job[LimparArgs]{}); err != nil {
		t.Fatal(err)
	}
	if n := m.pareceresGuardados(t); n != 1 {
		t.Errorf("pareceres depois da limpeza = %d, quero 1 (o recente)", n)
	}
}

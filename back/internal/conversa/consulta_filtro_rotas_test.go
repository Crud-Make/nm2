package conversa

import (
	"net/http"
	"testing"

	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
)

// Spec 021, cenário 12: comConsulta=true deixa na caixa e na contagem só as conversas com consulta à equipe aberta.
func TestRotasCaixa_ComConsulta(t *testing.T) {
	e := novoEscritorio(t, testebanco.Pool(t))
	comConsulta := e.comIA(t, "551180")
	e.comIA(t, "551181")
	_, err := e.pool.Exec(t.Context(), `INSERT INTO consultas (tenant_id, conversa_id, tipo, titulo, situacao, falta, origem)
		VALUES ($1, $2, 'duvida', 'Aceita o caso?', 'situação', 'falta', 'agente')`, e.tenant, comConsulta)
	if err != nil {
		t.Fatal(err)
	}
	c := novaCaixaDeTeste(t, e, nil)
	c.logar("ana", e, e.atendente(t, "Ana"))
	st, corpo := c.pedir(t, "ana", http.MethodGet, "/v1/conversas?comConsulta=true")
	itens, _ := corpo["itens"].([]any)
	if st != http.StatusOK || len(itens) != 1 || itens[0].(map[string]any)["id"] != comConsulta.String() {
		t.Errorf("com consulta = %d %v, quero só a conversa com consulta", st, corpo)
	}
	if _, corpo := c.pedir(t, "ana", http.MethodGet, "/v1/conversas/contagem?comConsulta=true"); corpo["todas"] != 1.0 {
		t.Errorf("contagem com consulta = %v, quero 1", corpo)
	}
	if _, corpo := c.pedir(t, "ana", http.MethodGet, "/v1/conversas?comConsulta=false"); len(corpo["itens"].([]any)) != 2 {
		t.Errorf("sem o filtro = %v, quero as 2", corpo)
	}
	for _, ruim := range []string{"?comConsulta=talvez", "/contagem?comConsulta=talvez"} {
		if st, _ := c.pedir(t, "ana", http.MethodGet, "/v1/conversas"+ruim); st != http.StatusBadRequest {
			t.Errorf("%s = %d, quero 400", ruim, st)
		}
	}
	if st, _ := c.pedir(t, "", http.MethodGet, "/v1/conversas?comConsulta=true"); st != http.StatusUnauthorized {
		t.Errorf("sem sessão = %d, quero 401", st)
	}
}

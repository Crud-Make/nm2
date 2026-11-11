package conversa

import (
	"net/http"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
)

// agenteCriado grava um agente criado do escritório, direto no banco: o cadastro é do módulo agente.
func (e escritorio) agenteCriado(t *testing.T, nome string) pgtype.UUID {
	t.Helper()
	var id pgtype.UUID
	err := e.pool.QueryRow(t.Context(), `
		WITH ids AS MATERIALIZED (SELECT uuidv7() AS a, uuidv7() AS v),
		ag AS (INSERT INTO agentes (id, tenant_id, papel, versao_publicada_id, nome, assunto, exemplos)
		       SELECT a, $1, 'criado', v, $2, 'assunto', ARRAY['um', 'dois', 'três'] FROM ids RETURNING id),
		ve AS (INSERT INTO versoes_agente (id, tenant_id, agente_id, numero, status, instrucoes, palavras_passagem, publicada_em)
		       SELECT v, $1, a, 1, 'publicada', 'instruções do agente', '{}', now() FROM ids)
		SELECT id FROM ag`, e.tenant, nome).Scan(&id)
	if err != nil {
		t.Fatalf("criar agente: %v", err)
	}
	return id
}

func (e escritorio) agenteDa(t *testing.T, conversa pgtype.UUID) pgtype.UUID {
	t.Helper()
	var id pgtype.UUID
	if err := e.pool.QueryRow(t.Context(), `SELECT agente_id FROM conversas WHERE id = $1`, conversa).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

// Spec 029, cenário 12: a rota solta o agente; sem sessão 401, motivo fora da régua 400, outro escritório 404.
func TestRotasCaixa_TrocarAgente(t *testing.T) {
	pool := testebanco.Pool(t)
	e, outro := novoEscritorio(t, pool), novoEscritorio(t, pool)
	e.receber(t, "whatsapp", "551191", "w1", base)
	conv := e.todas(t, Filtro{})[0].ID
	ag := e.agenteCriado(t, "Trabalhista")
	if grudou, err := GrudarAgente(t.Context(), pool, e.tenant, conv, ag); err != nil || !grudou {
		t.Fatalf("grudar = %v %v", grudou, err)
	}
	if grudou, err := GrudarAgente(t.Context(), pool, e.tenant, conv, e.agenteCriado(t, "Outro")); err != nil || grudou {
		t.Fatalf("grudou por cima de outro agente: %v %v", grudou, err)
	}
	c := novaCaixaDeTeste(t, e, nil)
	c.logar("ana", e, e.atendente(t, "Ana"))
	c.logar("bia", outro, outro.atendente(t, "Bia"))
	url := "/v1/conversas/" + conv.String() + "/trocar-agente"
	casos := []struct {
		token, corpo string
		status       int
	}{
		{"", `{"motivo":"não é meu"}`, http.StatusUnauthorized},
		{"bia", `{"motivo":"não é meu"}`, http.StatusNotFound},
		{"ana", `{"motivo":""}`, http.StatusBadRequest},
		{"ana", `{"motivo":"x","extra":1}`, http.StatusBadRequest},
	}
	for _, cs := range casos {
		if st, _ := c.pedirCom(t, cs.token, http.MethodPost, url, cs.corpo); st != cs.status {
			t.Errorf("%s %s = %d, quero %d", cs.token, cs.corpo, st, cs.status)
		}
	}
	if !e.agenteDa(t, conv).Valid {
		t.Fatal("pedido recusado soltou o agente")
	}
	if st, _ := c.pedirCom(t, "ana", http.MethodPost, url, `{"motivo":"não é meu"}`); st != http.StatusOK || e.agenteDa(t, conv).Valid {
		t.Errorf("trocar = %d; agente ainda na conversa: %v", st, e.agenteDa(t, conv).Valid)
	}
}

// Spec 029, cenário 15: a linha mostra o agente e o filtro "Agente" corta lista e contagem.
func TestRotasCaixa_AgenteNaLinhaENoFiltro(t *testing.T) {
	e := novoEscritorio(t, testebanco.Pool(t))
	e.receber(t, "whatsapp", "551192", "w1", base)
	e.receber(t, "whatsapp", "551193", "w2", base)
	todas := e.todas(t, Filtro{})
	ag := e.agenteCriado(t, "Trabalhista")
	if _, err := GrudarAgente(t.Context(), e.pool, e.tenant, todas[0].ID, ag); err != nil {
		t.Fatal(err)
	}
	c := novaCaixaDeTeste(t, e, nil)
	c.logar("ana", e, e.atendente(t, "Ana"))
	st, corpo := c.pedir(t, "ana", http.MethodGet, "/v1/conversas?agente="+ag.String())
	itens, _ := corpo["itens"].([]any)
	if st != http.StatusOK || len(itens) != 1 {
		t.Fatalf("filtro agente = %d, %d itens", st, len(itens))
	}
	agente, _ := itens[0].(map[string]any)["agente"].(map[string]any)
	if agente["id"] != ag.String() || agente["nome"] != "Trabalhista" {
		t.Errorf("agente da linha = %v", agente)
	}
	if st, corpo := c.pedir(t, "ana", http.MethodGet, "/v1/conversas/contagem?agente="+ag.String()); st != http.StatusOK || corpo["todas"] != float64(1) {
		t.Errorf("contagem = %d %v", st, corpo)
	}
	if st, _ := c.pedir(t, "ana", http.MethodGet, "/v1/conversas?agente=nao-e-uuid"); st != http.StatusBadRequest {
		t.Errorf("agente inválido = %d, quero 400", st)
	}
}

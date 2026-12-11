package funil

import (
	"context"
	"net/http"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

// semRetornos faz o papel de agente.CancelarRetornosDoContato (o agente importa o funil; o teste do cancelamento é dele).
func semRetornos(context.Context, pgx.Tx, pgtype.UUID, pgtype.UUID, pgtype.UUID) error { return nil }

// Spec 061: motivo obrigatório, coluna Perdido, mover recusa, reabrir volta à etapa de origem, 401 e isolamento.
func TestPerda_MarcarEReabrir(t *testing.T) {
	m := novaMesa(t)
	maria := m.lead(t, "a", "Maria Souza", "5511999990001", "lead_novo")
	caminho := "/v1/contatos/" + maria + "/perda"

	if st, _ := m.pedir(t, "", http.MethodPost, caminho, `{"motivo":"preco"}`); st != http.StatusUnauthorized {
		t.Fatalf("sem sessão = %d, quero 401", st)
	}
	if st, _ := m.pedir(t, "b", http.MethodPost, caminho, `{"motivo":"preco"}`); st != http.StatusNotFound {
		t.Fatalf("outro escritório = %d, quero 404", st)
	}
	for _, corpo := range []string{`{}`, `{"motivo":"inventado"}`, `{"motivo":"outro"}`} {
		if st, _ := m.pedir(t, "a", http.MethodPost, caminho, corpo); st != http.StatusUnprocessableEntity && st != http.StatusBadRequest {
			t.Errorf("motivo %s = %d, quero recusa", corpo, st)
		}
	}
	if st, d := m.pedir(t, "a", http.MethodPost, caminho, `{"motivo":"preco"}`); st/100 != 2 {
		t.Fatalf("marcar = %d %v", st, d)
	}
	if st, _ := m.pedir(t, "a", http.MethodPost, caminho, `{"motivo":"preco"}`); st != http.StatusConflict {
		t.Errorf("marcar de novo = %d, quero 409", st)
	}
	_, q := m.pedir(t, "a", http.MethodGet, "/v1/funil", "")
	if p := q["perdidos"].([]any); len(p) != 1 {
		t.Fatalf("coluna Perdido = %v", p)
	}
	if st, _ := m.pedir(t, "a", http.MethodPost, "/v1/contatos/"+maria+"/etapa-funil",
		`{"de":"`+m.etapa(t, "a", "lead_novo")+`","para":"`+m.etapa(t, "a", "qualificacao")+`"}`); st != http.StatusConflict {
		t.Errorf("mover perdido = %d, quero 409", st)
	}
	if st, _ := m.pedir(t, "b", http.MethodDelete, caminho, ""); st != http.StatusNotFound {
		t.Errorf("reabrir de outro escritório = %d, quero 404", st)
	}
	if st, d := m.pedir(t, "a", http.MethodDelete, caminho, ""); st/100 != 2 {
		t.Fatalf("reabrir = %d %v", st, d)
	}
	if c := m.colunas(t, "a", ""); len(c["lead_novo"][1].([]string)) != 1 {
		t.Errorf("não voltou à etapa de origem: %v", c)
	}
}

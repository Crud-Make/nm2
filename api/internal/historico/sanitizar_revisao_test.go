package historico

import "testing"

// Spec 094, Fase 2: registro com credencial mascarada nasce "a revisar"; registro limpo não.
func TestSanitizadoNasceARevisar(t *testing.T) {
	sujo := sanitizarLinha(map[string]any{"clickup_id": "t1", "titulo": "token " + chaveFalsa, "metadados_parciais": map[string]any{"obs": "senha=" + senhaFalsa}})
	if !sujo.aRevisar || len(sujo.campos) != 2 {
		t.Fatalf("com credencial: aRevisar=%v campos=%v, quero true e 2 campos", sujo.aRevisar, sujo.campos)
	}
	limpo := sanitizarLinha(map[string]any{"clickup_id": "t2", "titulo": "Tarefa comum", "metadados_parciais": map[string]any{"obs": "sem nota"}})
	if limpo.aRevisar || len(limpo.campos) != 0 {
		t.Fatalf("sem credencial: aRevisar=%v campos=%v, quero false e nenhum campo", limpo.aRevisar, limpo.campos)
	}
}

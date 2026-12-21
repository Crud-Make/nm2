package fatos

import "testing"

// Quarta auditoria, M1 e M2: "nunca"/"jamais" negam como "não"; "inexiste" e "não recebeu" são ausência.
func TestAud4AusenciaNuncaInexiste(t *testing.T) {
	evs := comNomes(evidenciasDeTeste())
	for _, texto := range []string{"a tarefa nunca teve dono.", "inexiste responsável na tarefa.",
		"a tarefa não recebeu responsável.", "a tarefa não ganhou dono.", "a tarefa jamais teve responsável.",
		"o cpf inexiste na tarefa."} {
		reprova(t, texto, MotivoAusencia, evs)
	}
	legitimosPassam(t, evs)
}

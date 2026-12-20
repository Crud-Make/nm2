package orquestrador

import (
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
)

// Revisão da Fase 2, achado 7: com a chave desligada, pergunta de contagem que o classificador mandou ao acervo, às
// tarefas ou à conversa livre também sai com o aviso; ligada, ou pergunta que não é de contagem, passa sem aviso.
func TestEncaminhar_ContagemEmOutroDominioSaiComAviso(t *testing.T) {
	desligada := (&Interno{agentes: Agentes{Registros: &agenteFixo{}}}).ComConsultaEstruturada(ligadaFixa(false))
	ligada := (&Interno{agentes: Agentes{Registros: &agenteFixo{}}}).ComConsultaEstruturada(ligadaFixa(true))
	casos := []struct {
		n                 *Interno
		dominio, pergunta string
		indisponivel      bool
		aviso             string
	}{
		{desligada, dominioAcervo, "Quantas tarefas do INSS temos no ClickUp?", true, TextoContagemIndisponivel},
		{desligada, dominioTarefas, "qual o número de tarefas da lista Trabalhista?", true, TextoContagemNaoExata},
		{desligada, dominioNenhum, "Quantos casos abertos?", true, TextoContagemNaoExata},
		{desligada, dominioAcervo, "o que diz a tarefa c01?", false, ""},
		{ligada, dominioAcervo, "quantas tarefas temos?", false, ""},
	}
	for _, c := range casos {
		d, ind := c.n.encaminhar(t.Context(), pgtype.UUID{}, c.dominio, c.pergunta)
		s := comAvisoSe(ind, d, saida{texto: "Encontrei 42 tarefas."})
		t.Logf("%s / %q -> indisponivel=%v texto=%q", c.dominio, c.pergunta, ind, s.texto)
		if d != c.dominio || ind != c.indisponivel || (ind && !strings.HasPrefix(s.texto, c.aviso)) || (!ind && s.texto != "Encontrei 42 tarefas.") {
			t.Errorf("%s %q: destino %s indisponivel %v texto %q", c.dominio, c.pergunta, d, ind, s.texto)
		}
	}
}

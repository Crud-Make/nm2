package orquestrador

import (
	"context"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/conhecimento"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Spec 112, itens 1 e 7: a resposta certa de quem não é da direção vira proposta e fica valendo só para a pessoa; a que
// leu caso ou tarefa vai sem resposta, que só retira a sugestão anterior.
func TestAvaliacao_CorrecaoDeQuemNaoEDaDirecaoViraProposta(t *testing.T) {
	for _, c := range []struct {
		nome, certa string
		ferramentas []string
		propoe      bool
	}{
		{"comum", "O prazo interno é de 5 dias", []string{}, true},
		{"ferramenta sem caso", "O prazo interno é de 5 dias", []string{"buscar_lei"}, true},
		{"leu processo", "O prazo é dia 15", []string{"ver_processo"}, false},
		{"leu tarefa", "O sócio sai em março", []string{"listar_tarefas_da_lista"}, false},
		{"cita tarefa privada", "Veja " + tituloPrivado, []string{}, false},
		{"sem resposta certa", "", []string{}, false},
	} {
		t.Run(c.nome, func(t *testing.T) {
			s := novaMemoriaPrivada(t)
			var veio []conhecimento.Sugestao
			s.n.ComPropostas(func(_ context.Context, _ sessao.Identidade, g conhecimento.Sugestao) (bool, error) {
				veio = append(veio, g)
				return true, nil
			}).ComCorrecoes(func(context.Context, sessao.Identidade, string, string) error {
				t.Error("entrou na base sem a direção")
				return nil
			})
			msg := s.respostaDoCaco(t, s.e, c.ferramentas)
			if _, err := s.n.AvaliarResposta(t.Context(), quem(s.e.tenant, s.e.usuario), msg, -1, "errado", c.certa); err != nil {
				t.Fatal(err)
			}
			if len(veio) != 1 || veio[0].Mensagem != msg || veio[0].Pergunta == "" || veio[0].RespostaDada == "" || (veio[0].Resposta == c.certa && c.certa != "") != c.propoe {
				t.Fatalf("sugestões = %+v, quero propor = %v", veio, c.propoe)
			}
			if n := s.contar(t, `SELECT count(*) FROM caco_memorias WHERE tenant_id = $1 AND usuario_id = $2`, s.e.tenant, s.e.usuario); n != 1 {
				t.Fatalf("memórias da pessoa = %d, quero 1", n)
			}
		})
	}
}

package orquestrador

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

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
		pasta       bool // de cliente, aberta na pergunta: a correção é da memória dele (spec 108)
	}{
		{"comum", "O prazo interno é de 5 dias", []string{}, true, false},
		{"pasta de cliente aberta", "O prazo interno é de 5 dias", []string{}, false, true},
		{"coordenada sem caso", "O prazo interno é de 5 dias", []string{"consultar_area", "calcular_prazo", "buscar_lei"}, true, false},
		{"coordenada que leu tarefa", "O sócio sai em março", []string{"consultar_area", "listar_tarefas_da_lista"}, false, false},
		{"ferramenta sem caso", "O prazo interno é de 5 dias", []string{"buscar_lei"}, true, false},
		{"leu processo", "O prazo é dia 15", []string{"ver_processo"}, false, false},
		{"leu tarefa", "O sócio sai em março", []string{"listar_tarefas_da_lista"}, false, false},
		{"cita tarefa privada", "Veja " + tituloPrivado, []string{}, false, false},
		{"sem resposta certa", "", []string{}, false, false},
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
			var cliente pgtype.UUID
			if c.pasta {
				cliente = s.cliente(t, s.e.tenant, "Maria Souza")
				s.scan(t, `UPDATE pedidos_agente_interno SET cliente_id = $2 WHERE mensagem_id = $1 RETURNING id`, new(pgtype.UUID), s.e.mensagem, cliente)
			}
			if _, err := s.n.AvaliarResposta(t.Context(), quem(s.e.tenant, s.e.usuario), msg, -1, "errado", c.certa); err != nil {
				t.Fatal(err)
			}
			if len(veio) != 1 || veio[0].Mensagem != msg || veio[0].Pergunta == "" || veio[0].RespostaDada == "" || (veio[0].Resposta == c.certa && c.certa != "") != c.propoe {
				t.Fatalf("sugestões = %+v, quero propor = %v", veio, c.propoe)
			}
			if n := s.contar(t, `SELECT count(*) FROM caco_memorias WHERE tenant_id = $1 AND usuario_id IS NOT DISTINCT FROM $2
				AND cliente_id IS NOT DISTINCT FROM $3`, s.e.tenant, pgtype.UUID{Bytes: s.e.usuario.Bytes, Valid: !c.pasta}, cliente); n != 1 {
				t.Fatalf("memórias da pessoa, ou do cliente com a pasta aberta = %d, quero 1", n)
			}
		})
	}
}

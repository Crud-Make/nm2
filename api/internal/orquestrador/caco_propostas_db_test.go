package orquestrador

import (
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/conhecimento"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Spec 112, itens 1 e 7, e 113, itens 11 e 12: a resposta certa de quem não é da direção vira proposta e fica valendo só para
// a pessoa; a que cita um caso vai sem resposta, que só retira a sugestão anterior. Se o Caco pode ter lido tarefa, a proposta
// vai sem o que ele disse.
func TestAvaliacao_CorrecaoDeQuemNaoEDaDirecaoViraProposta(t *testing.T) {
	for _, c := range []struct {
		nome, certa string
		ferramentas []string
		propoe      bool
		semDito     bool // a proposta vai sem o que o Caco respondeu
		doCliente   bool // pasta aberta na pergunta ou nome citado: a correção é da memória dele (spec 108)
	}{
		{"comum", "O prazo interno é de 5 dias", []string{}, true, false, false},
		{"pasta de cliente aberta", "O prazo interno é de 5 dias", []string{}, false, true, true},
		{"coordenada sem caso", "O prazo interno é de 5 dias", []string{"consultar_area", "calcular_prazo", "buscar_lei"}, true, false, false},
		{"coordenada que leu tarefa", "O prazo interno é de 5 dias", []string{"consultar_area", "listar_tarefas_da_lista"}, true, true, false},
		{"ferramenta sem caso", "O prazo interno é de 5 dias", []string{"buscar_lei"}, true, false, false},
		{"leu processo", "O prazo interno é de 5 dias", []string{"ver_processo"}, true, false, false},
		{"leu o acervo", "O prazo interno é de 5 dias", []string{"consultar_acervo"}, true, true, false},
		{"leu tarefa", "O prazo interno é de 5 dias", []string{"listar_tarefas_da_lista"}, true, true, false},
		{"cita tarefa privada", "Veja " + tituloPrivado, []string{}, false, true, false},
		{"cita cliente", "Para Maria Souza são 5 dias", []string{}, false, true, true},
		{"cita processo", "No 0001234-55.2026.8.05.0001 são 5 dias", []string{}, false, true, false},
		{"sem resposta certa", "", []string{}, false, true, false},
	} {
		t.Run(c.nome, func(t *testing.T) {
			s := novaMemoriaPrivada(t)
			var veio []conhecimento.Sugestao
			av := s.avaliacao(func(quem sessao.Identidade, g conhecimento.Sugestao) {
				if quem.Papel.Alcanca(sessao.Admin) {
					t.Error("entrou na base sem a direção")
				}
				veio = append(veio, g)
			})
			msg := s.respostaDoCaco(t, s.e, c.ferramentas)
			var cliente pgtype.UUID
			if c.doCliente {
				cliente = s.cliente(t, s.e.tenant, "Maria Souza")
				if !strings.Contains(c.certa, "Maria") {
					s.scan(t, `UPDATE pedidos_agente_interno SET cliente_id = $2 WHERE mensagem_id = $1 RETURNING id`, new(pgtype.UUID), s.e.mensagem, cliente)
				}
			}
			if _, err := av.AvaliarResposta(t.Context(), quem(s.e.tenant, s.e.usuario), msg, -1, "errado", c.certa); err != nil {
				t.Fatal(err)
			}
			if len(veio) != 1 || veio[0].Mensagem != msg || veio[0].Pergunta == "" || (veio[0].RespostaDada == "") != c.semDito || (veio[0].Resposta == c.certa && c.certa != "") != c.propoe {
				t.Fatalf("sugestões = %+v, quero propor = %v", veio, c.propoe)
			}
			if n := s.contar(t, `SELECT count(*) FROM caco_memorias WHERE tenant_id = $1 AND usuario_id IS NOT DISTINCT FROM $2
				AND cliente_id IS NOT DISTINCT FROM $3`, s.e.tenant, pgtype.UUID{Bytes: s.e.usuario.Bytes, Valid: !c.doCliente}, cliente); n != 1 {
				t.Fatalf("memórias da pessoa, ou do cliente com a pasta aberta = %d, quero 1", n)
			}
		})
	}
}

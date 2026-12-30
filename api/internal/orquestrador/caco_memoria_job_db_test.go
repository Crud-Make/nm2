package orquestrador

import (
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia/iateste"
)

// Ninguém pediu para lembrar: a direção só perguntou, a resposta leu dado só dela e o job tira a memória da pergunta.
func TestMemoria_JobSemPedidoFicaComADirecao(t *testing.T) {
	for nome, c := range map[string]struct{ fala, texto, resto string }{
		"de cliente":    {"quanto a Jandira Umbuzeiro já pagou dos 5 mil que combinou com a direção?", "Jandira Umbuzeiro combinou pagar R$ 5 mil", `"cliente":true`},
		"do escritório": {"quanto já saiu dos 5 mil que combinamos com o perito?", "O perito recebe R$ 5 mil", `"escritorio":true`},
	} {
		t.Run(nome, func(t *testing.T) {
			s := novaMemoriaPrivada(t)
			s.semEspacoPrivado(t)
			s.promover(t)
			jandira := s.cliente(t, s.e.tenant, "Jandira Umbuzeiro")
			pedido := func(fala pgtype.UUID, ferramentas []string) (id pgtype.UUID) {
				s.scan(t, `INSERT INTO pedidos_agente_interno (tenant_id, usuario_id, conversa_id, mensagem_id, ferramentas, resultado)
					VALUES ($1, $2, $3, $4, $5, 'respondeu') RETURNING id`, &id, s.e.tenant, s.e.usuario, s.e.conversa, fala, ferramentas)
				return id
			}
			pedido(s.e.mensagem, []string{})
			p := pedido(s.falar(t, false, 2, c.fala), []string{"consultar_recebimentos"})
			resposta := s.falar(t, true, 4, "Já foram R$ 2 mil.")
			s.n.modelo = iateste.Novo(iateste.Texto(`{"operacoes":[{"acao":"lembrar","tipo":"combinado","texto":"` + c.texto + `",` + c.resto + `}]}`))
			if err := s.memoria().Memorizar(t.Context(), eventos.Recebido{TenantID: s.e.tenant, Dados: eventos.Dados{"usuarioId": s.e.usuario.String(),
				"conversaId": s.e.conversa.String(), "respostaId": resposta.String(), "pedidoId": p.String(), "resultado": resultadoRespondeu}}); err != nil {
				t.Fatal(err)
			}
			dono := s.dono(t, c.texto, map[pgtype.UUID]string{jandira: "cliente"})
			ms, err := memoriasDoContexto(t.Context(), s.pool, quem(s.e.tenant, s.e.outro), jandira, "", memoriasNoContexto)
			if err != nil || dono != "pessoa" || len(ms) != 0 {
				t.Errorf("dado que a direção citou ao perguntar do financeiro foi para %s, e o atendente recebe %d (%v)", dono, len(ms), err)
			}
		})
	}
}

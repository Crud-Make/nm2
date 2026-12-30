package orquestrador

import (
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/tarefas"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia/iateste"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
	"github.com/Crud-Make/nm2/api/internal/usuario"
)

// A pessoa pede a tarefa e, na mesma fala, que guarde uma informação.
func TestLembrete_TarefaNaMesmaFalaEAvisada(t *testing.T) {
	nova := chama(tarefas.CriarTarefaPelaConversa.Nome, `{"descricao":"Ligar para a Jandira na sexta"}`)
	guarda := pedeParaLembrar("x", "")
	leu := leuDasFalas("lembrar", "A Jandira só atende à tarde", "")
	for nome, passos := range map[string][]iateste.Passo{
		"tarefa e depois memória": {iateste.Chamadas(nova), iateste.Chamadas(guarda), leu},
		"memória e depois tarefa": {iateste.Chamadas(guarda), leu, iateste.Chamadas(nova)},
	} {
		t.Run(nome, func(t *testing.T) {
			s := novaMemoriaPrivada(t)
			s.promover(t)
			s.scan(t, `UPDATE chat_mensagens SET texto = $2 WHERE id = $1 RETURNING id`, new(pgtype.UUID), s.e.mensagem,
				"cria uma tarefa para eu ligar para a Jandira na sexta e guarda que ela só atende à tarde")
			s.modelo = iateste.Novo(append(append([]iateste.Passo{classificou(dominioTarefas, 0.9)}, passos...), iateste.Texto("TEXTO DO MODELO"))...)
			s.n.modelo = s.modelo
			u := usuario.New(s.pool)
			s.n.agentes.Tarefas = tarefas.NovaConversa(s.pool, tarefa.Donos{Nomes: u.Nomes}, u.Equipe, nil, s.modelo)
			s.perguntar(t, s.e)
			// uma ação por resposta: a memória fica, o cartão não, e o modelo ouve que a outra parte tem de ser pedida de novo
			ps := s.modelo.Pedidos()
			avisou := false
			for _, m := range ps[len(ps)-1].Mensagens {
				for _, r := range m.Resultados {
					avisou = avisou || strings.Contains(r.Conteudo, "peça em outra mensagem")
				}
			}
			if n := s.contar(t, `SELECT count(*) FROM propostas_agente_interno WHERE tenant_id = $1`, s.e.tenant); n != 0 || s.vivas(t) != 1 || !avisou {
				t.Errorf("cartões = %d, memórias = %d, avisou = %v", n, s.vivas(t), avisou)
			}
		})
	}
}

package orquestrador

import (
	"net/http"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/ensino"
)

// Spec 116, item 19: a memória do cliente com processamento travado só a direção recebe, nas quatro leituras, e só ela muda.
func TestMemoriaTravada_SoADirecao(t *testing.T) {
	s := novaMemoriaPrivada(t)
	maria := s.cliente(t, s.e.tenant, "Maria Souza")
	id := s.guardarDoCliente(t, s.e.tenant, maria, "Acordo em 3 vezes")
	s.scan(t, `UPDATE clientes SET processamento_autorizado = false WHERE id = $1 RETURNING id`, new(pgtype.UUID), maria)
	for _, nome := range []string{"gestor", "membro", "fora", "admin"} {
		q, ve := s.leitores[nome], nome == "admin"
		buscadas, err := memoriasDaFala(t.Context(), s.pool, q, maria, "acordo", memoriasDaPergunta)
		if err != nil || (len(buscadas) == 1) != ve {
			t.Errorf("%s: pela palavra = %+v, %v", nome, buscadas, err)
		}
		recentes, err := memoriasDoContexto(t.Context(), s.pool, q, maria, "", memoriasNoContexto) // sem assunto, só as recentes
		if err != nil || (len(recentes) == 1) != ve {
			t.Errorf("%s: recentes = %+v, %v", nome, recentes, err)
		}
		if _, tela := s.pedir(t, s.memoria().listarMemoriasHTTP, q, id, ""); strings.Contains(tela, "3 vezes") != ve || strings.Contains(tela, "Maria Souza") != ve {
			t.Errorf("%s: tela = %s", nome, tela)
		}
		quer := map[bool][2]int{true: {http.StatusOK, http.StatusNoContent}, false: {http.StatusNotFound, http.StatusNotFound}}[ve]
		if st, corpo := s.pedir(t, s.memoria().editarMemoriaHTTP, q, id, `{"tipo":"fato"}`); st != quer[0] {
			t.Errorf("%s: editar = %d %s", nome, st, corpo)
		}
		if st, corpo := s.pedir(t, s.memoria().esquecerMemoriaHTTP, q, id, ""); st != quer[1] {
			t.Errorf("%s: esquecer = %d %s", nome, st, corpo)
		}
		s.scan(t, `UPDATE caco_memorias SET esquecida_em = NULL WHERE id = $1 RETURNING id`, &id, id) // o próximo ainda a encontra
	}
}

// Quem não é da direção ouve que não recebe de volta o que mandou lembrar do cliente travado.
func TestMemoriaTravada_AvisaQuemNaoRecebe(t *testing.T) {
	for _, c := range []struct{ travado, direcao, avisa bool }{{true, false, true}, {true, true, false}, {false, false, false}} {
		s := novaMemoriaPrivada(t)
		s.scan(t, `UPDATE clientes SET processamento_autorizado = $2 WHERE id = $1 RETURNING id`, new(pgtype.UUID), s.cliente(t, s.e.tenant, "Maria Souza"), !c.travado)
		if c.direcao {
			s.promover(t)
		}
		s.respostaDoCaco(t, s.e, []string{ensino.Lembrar.Nome}) // a conversa não leu dado restrito
		r := s.pedirDizendo(t, dominioNenhum, "lembra que a Maria Souza prefere falar de manhã", lembrando("Maria Souza prefere falar de manhã", doCliente)...)
		if r.Erro || !strings.Contains(r.Conteudo, `"cliente`) || strings.Contains(r.Conteudo, avisoDoTravado) != c.avisa {
			t.Errorf("%+v: a ferramenta devolveu %+v", c, r)
		}
	}
}

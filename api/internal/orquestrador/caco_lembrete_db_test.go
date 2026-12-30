package orquestrador

import (
	"fmt"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/ensino"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia/iateste"
)

// Spec 116, itens 16 e 17, contra o Postgres com o modelo falso: prova o encanamento, não a escolha do modelo.

const (
	lembreteDela = "Em 31/12 ligar para Maria Souza"
	fatoDaMaria  = "Maria Souza prefere ligação à tarde"
	doCliente    = `,"cliente":true`
	soDela       = `,"cliente":true,"pessoal":true`
)

// Item 16: o que é de quem falou fica com ela mesmo citando cliente, sem perguntar quem ele é; o fato continua do cliente. O pedido
// de sigilo vale mesmo que o modelo marque outra coisa.
func TestLembrete_FicaComQuemPediu(t *testing.T) {
	for _, c := range []struct{ fala, resto, texto, quero string }{
		{"lembra que eu tenho que ligar pra Maria Souza amanhã", soDela, lembreteDela, "pessoa"},
		{"lembra que eu acho o Belmiro enrolado", soDela, "Acha o Belmiro enrolado", "pessoa"}, // fora do cadastro
		{"Só pra mim: a Maria Souza prefere ligação à tarde", doCliente, fatoDaMaria, "pessoa"},
		{"guarda isso, mas fica só entre nós", `,"escritorio":true`, comum, "pessoa"},
		{"lembra disso da Maria Souza e não conta pra ninguém", doCliente, fatoDaMaria, "pessoa"},
		{"guarda isso pra mim: a Maria Souza prefere ligação à tarde", doCliente, fatoDaMaria, "cliente"},
		{"lembra do acordo entre nós e a Maria Souza", doCliente, "Acordo com Maria Souza em 3 vezes", "cliente"},
		{"lembra que o escritório fecha às 18h", `,"escritorio":true`, comum, "escritório"},
	} {
		for _, peloJob := range []bool{false, true} {
			s := novaMemoriaPrivada(t)
			s.promover(t)
			maria := s.cliente(t, s.e.tenant, "Maria Souza")
			s.respostaDoCaco(t, s.e, []string{ensino.Lembrar.Nome})
			if peloJob {
				s.e.mensagem = s.falar(t, false, 0, c.fala)
				s.memorizarCom(t, pgtype.UUID{}, []string{}, `{"acao":"lembrar","tipo":"fato","texto":"`+c.texto+`"`+c.resto+`}`)
			} else if r := s.pedirDizendo(t, dominioNenhum, c.fala, lembrando(c.texto, c.resto)...); !strings.Contains(r.Conteudo, `"de":["`+c.quero+`"]`) {
				t.Errorf("%q: a ferramenta devolveu %+v", c.fala, r)
			}
			if dono := s.dono(t, c.texto, map[pgtype.UUID]string{maria: "cliente"}); dono != c.quero {
				t.Errorf("%q, pelo job = %v: ficou com %s, quero %s", c.fala, peloJob, dono, c.quero)
			}
			if ms, err := memoriasDoContexto(t.Context(), s.pool, quem(s.e.tenant, s.e.outro), maria, c.texto, memoriasNoContexto); err != nil || (len(ms) == 1) != (c.quero != "pessoa") {
				t.Errorf("%q, pelo job = %v: a colega recebeu %+v, %v", c.fala, peloJob, ms, err)
			}
		}
	}
}

// Item 16: o que é só dela não mexe na memória do cliente nem na do escritório; a dela muda e continua dela.
func TestLembrete_AtualizarEEsquecerRespeitamODono(t *testing.T) {
	const fala, sigilo = "lembra que eu tenho que ligar pra Maria Souza amanhã", "só pra mim: tenho que ligar pra Maria Souza amanhã"
	for _, c := range []struct {
		antiga, acao, fala, resto string
		sai                       bool
	}{
		{"cliente", "atualizar", fala, `,"pessoal":true`, false},
		{"cliente", "atualizar", sigilo, "", false},
		{"escritório", "atualizar", fala, `,"pessoal":true`, false},
		{"pessoa", "atualizar", fala, `,"pessoal":true`, true},
		{"pessoa", "atualizar", sigilo, "", true},
		{"pessoa", "esquecer", fala, `,"pessoal":true`, true},
		{"cliente", "esquecer", "só pra mim, esquece aquilo da Maria Souza", "", true},
	} {
		s := novaMemoriaPrivada(t)
		s.promover(t)
		maria := s.cliente(t, s.e.tenant, "Maria Souza")
		s.respostaDoCaco(t, s.e, []string{ensino.Lembrar.Nome})
		antiga := map[string]func() pgtype.UUID{"cliente": func() pgtype.UUID { return s.guardarDoCliente(t, s.e.tenant, maria, "Pediu retorno") },
			"escritório": func() pgtype.UUID { return s.guardar(t, pgtype.UUID{}, "Retornar em um dia") },
			"pessoa":     func() pgtype.UUID { return s.guardar(t, s.e.usuario, "Retornar a ligação") }}[c.antiga]()
		s.pedirDizendo(t, dominioNenhum, c.fala, iateste.Chamadas(pedeParaLembrar("x", "")), leuDasFalas(c.acao, lembreteDela, c.resto+`,"id":"`+antiga.String()+`"`))
		if n := s.contar(t, `SELECT count(*) FROM caco_memorias WHERE id = $1 AND esquecida_em IS NULL`, antiga); (n == 0) != c.sai {
			t.Errorf("%s a de %s, %q: ficou = %d", c.acao, c.antiga, c.fala, n)
		}
		if c.acao == "atualizar" && s.dono(t, lembreteDela, nil) != "pessoa" {
			t.Errorf("a nova no lugar da de %s, %q: ficou com %s", c.antiga, c.fala, s.dono(t, lembreteDela, nil))
		}
	}
}

// conversaNova abre outra conversa com o Caco e devolve o que ele recebeu para responder a esta pergunta.
func (s *memoriaPrivada) conversaNova(t *testing.T, pessoa pgtype.UUID, pergunta string, pasta pgtype.UUID) string {
	t.Helper()
	s.e.usuario = pessoa
	s.scan(t, `INSERT INTO chat_conversas (tenant_id, tipo, nome, criado_por) VALUES ($1, 'agente', 'Outra', $2) RETURNING id`, &s.e.conversa, s.e.tenant, pessoa)
	return s.dizer(t, dominioNenhum, pergunta, "", pasta)
}

// Item 17: o que a pessoa mandou lembrar de um cliente volta para ela em conversa nova, com o nome dele, e para mais ninguém.
func TestLembrete_DoClienteVoltaAQuemPediu(t *testing.T) {
	const doJoao, semPedido = "João Lima prefere ligação cedo", "Maria Souza prefere ligação de vídeo"
	s := novaMemoriaPrivada(t)
	maria, joao, dela := s.cliente(t, s.e.tenant, "Maria Souza"), s.cliente(t, s.e.tenant, "João Lima"), s.e.usuario
	s.respostaDoCaco(t, s.e, []string{ensino.Lembrar.Nome})
	s.guardarDoCliente(t, s.e.tenant, maria, semPedido)
	s.guardarDoCliente(t, s.e.tenant, joao, doJoao) // mais antiga que a dela
	s.pedirDizendo(t, dominioNenhum, "lembra que a Maria Souza prefere ligação à tarde", lembrando(fatoDaMaria, doCliente)...)
	for _, pergunta := range []string{"o que eu te pedi pra lembrar?", "quem prefere ligação?"} { // uma vem pela data, a outra pela palavra
		got := s.conversaNova(t, dela, pergunta, pgtype.UUID{})
		if !strings.Contains(got, "[fato, cliente Maria Souza, ") || !strings.Contains(got, fatoDaMaria) || strings.Contains(got, doJoao) || strings.Contains(got, semPedido) {
			t.Errorf("%q: %s", pergunta, got)
		}
		if got := s.conversaNova(t, s.e.outro, pergunta, pgtype.UUID{}); strings.Contains(got, fatoDaMaria) {
			t.Errorf("%q: a colega recebeu %s", pergunta, got)
		}
		if got := s.conversaNova(t, dela, pergunta, joao); !strings.Contains(got, fatoDaMaria) || !strings.Contains(got, doJoao) || strings.Index(got, doJoao) > strings.Index(got, fatoDaMaria) {
			t.Errorf("%q: a do cliente da conversa não veio primeiro: %s", pergunta, got)
		}
	}
	for nome, muda := range map[string][2]string{
		"cliente arquivado":   {`UPDATE clientes SET arquivado_em = now()`, `UPDATE clientes SET arquivado_em = NULL`},
		"cliente travado":     {`UPDATE clientes SET processamento_autorizado = false`, `UPDATE clientes SET processamento_autorizado = true`},
		"cita tarefa privada": {`UPDATE caco_memorias SET texto = texto || '. Ver ` + tituloPrivado + `'`, `UPDATE caco_memorias SET texto = replace(texto, '. Ver ` + tituloPrivado + `', '')`},
	} {
		s.scan(t, muda[0]+` WHERE tenant_id = $1 RETURNING id`, new(pgtype.UUID), s.e.tenant)
		if got := s.conversaNova(t, dela, "quem prefere ligação?", pgtype.UUID{}); strings.Contains(got, fatoDaMaria) {
			t.Errorf("%s: %s", nome, got)
		}
		s.scan(t, muda[1]+` WHERE tenant_id = $1 RETURNING id`, new(pgtype.UUID), s.e.tenant)
	}
}

// Item 17: a memória que já existia passa a voltar para quem pediu, e a de outro cliente na lista não engole o mesmo fato do cliente
// da conversa.
func TestLembrete_MesmoTexto(t *testing.T) {
	const fato = "Prefere ligação à tarde"
	s := novaMemoriaPrivada(t)
	maria, joao, dela := s.cliente(t, s.e.tenant, "Maria Souza"), s.cliente(t, s.e.tenant, "João Lima"), s.e.usuario
	s.respostaDoCaco(t, s.e, []string{ensino.Lembrar.Nome})
	antiga := s.guardarDoCliente(t, s.e.tenant, maria, fato) // o job guardou, ninguém pediu
	s.scan(t, `UPDATE caco_memorias SET tipo = 'fato' WHERE id = $1 RETURNING id`, &antiga, antiga)
	s.pedirDizendo(t, dominioNenhum, "lembra que a Maria Souza prefere ligação à tarde", lembrando(fato, doCliente)...)
	if got := s.conversaNova(t, dela, "o que eu te pedi pra lembrar?", pgtype.UUID{}); strings.Count(got, fato) != 1 || s.vivas(t) != 1 {
		t.Errorf("ficaram %d memórias: %s", s.vivas(t), got)
	}
	leu := s.memorizarCom(t, joao, []string{}, fmt.Sprintf(`{"acao":"lembrar","tipo":"fato","texto":%q,"cliente":true}`, fato))
	for nome, cliente := range map[string]pgtype.UUID{"Maria": maria, "João": joao} {
		if n := s.contar(t, `SELECT count(*) FROM caco_memorias WHERE cliente_id = $1 AND texto = $2 AND esquecida_em IS NULL`, cliente, fato); n != 1 {
			t.Errorf("%s tem %d", nome, n)
		}
	}
	if !strings.Contains(leu, "cliente de outra conversa") || strings.Contains(leu, "Maria Souza") {
		t.Errorf("o modelo da memória leu %s", leu)
	}
}

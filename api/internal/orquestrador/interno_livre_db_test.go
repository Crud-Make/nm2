package orquestrador

import (
	"slices"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/ensino"
	"github.com/Crud-Make/nm2/api/internal/chat"
	"github.com/Crud-Make/nm2/api/internal/conhecimento"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia/iateste"
)

// Spec 112, itens 2, 7 e 11, contra o Postgres com o modelo falso: prova o encanamento, não a escolha do modelo.

const (
	regraDita   = "anota: a partir de hoje procuração sai com duas testemunhas"
	ensinamento = `{"pergunta":"Quantas testemunhas na procuração?","resposta":"Duas."}`
)

// comEnsino liga a base de verdade ao agente de ensino e à conversa livre.
func (s *memoriaPrivada) comEnsino(t *testing.T) {
	t.Helper()
	base, err := conhecimento.New(s.pool, nil, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	base.LigarNomes(chat.Nomes(pessoasDoTeste(s.pool).Donos.Nomes))
	s.n.agentes.Ensino = ensino.New(nil, s.modelo).ComBase(base)
	s.n.ComEnsino(base)
}

func (s memoriaPrivada) propostas(t *testing.T) int {
	t.Helper()
	return s.contar(t, `SELECT count(*) FROM conhecimentos_propostos WHERE tenant_id = $1`, s.e.tenant)
}

func TestConversaLivre_EnsinarViraUmCartaoESoOAceitePropoe(t *testing.T) {
	c := chama(ensino.ProporConhecimento.Nome, ensinamento)
	s := novaMemoriaPrivada(t, classificou("nenhum", 0.9), iateste.Chamadas(c, c), iateste.Texto("Confirme no cartão."))
	s.comEnsino(t)
	s.trocarPergunta(t, s.e, regraDita)
	s.perguntar(t, s.e)
	if got := s.respostas(t, s.e); !slices.Equal(got, []string{"Confirme no cartão."}) {
		t.Fatalf("respostas = %q", got)
	}
	ms := s.modelo.Pedidos()[2].Mensagens
	if rs := ms[len(ms)-1].Resultados; len(rs) != 2 || rs[0].Erro || !strings.Contains(rs[1].Conteudo, "um por vez") {
		t.Fatalf("resultados = %+v", rs)
	}
	if n := s.contar(t, `SELECT count(*) FROM propostas_agente_interno WHERE tenant_id = $1 AND tipo = 'ensino.propor_conhecimento'`, s.e.tenant); n != 1 || s.propostas(t) != 0 {
		t.Fatalf("cartões = %d, propostas antes do aceite = %d", n, s.propostas(t))
	}
	if _, err := s.cartoes().AceitarProposta(t.Context(), quem(s.e.tenant, s.e.usuario), s.propostaDaConversa(t, s.e), Complemento{}); err != nil {
		t.Fatal(err)
	}
	if n := s.propostas(t); n != 1 {
		t.Fatalf("propostas depois do aceite = %d, quero 1", n)
	}
}

// Item 11: a pergunta que pesquisou na internet não recebe a ferramenta; chamada mesmo assim, é recusada.
func TestConversaLivre_InternetNaoEnsina(t *testing.T) {
	s := novaMemoriaPrivada(t, comTema("nenhum", "teto do INSS 2026", "false"), achouNaWeb(fatoDaWeb, fonteTeto),
		iateste.Chamadas(chama(ensino.ProporConhecimento.Nome, ensinamento)), iateste.Texto("O teto é R$ 9.999,99."))
	leituras := 0
	s.comInternet(&leituras)
	s.comEnsino(t)
	s.perguntar(t, s.e)
	ps := s.modelo.Pedidos()
	if len(ps) != 4 || len(ps[2].Ferramentas) != 0 || strings.Contains(ps[2].Estavel, instrucoesDeAprender) {
		t.Fatalf("%d pedidos; quem respondeu com a internet recebeu a ferramenta", len(ps))
	}
	s.semCartaoNemTarefa(t, s.e)
}

// Itens 7 e 11: a conversa que leu tarefa ou a internet, cita tarefa privada ou é de um cliente não monta o cartão, nem pelo agente de ensino.
func TestEnsinar_ConversaDeCasoNaoMontaCartao(t *testing.T) {
	for nome, prepara := range map[string]func(s *memoriaPrivada) (pasta pgtype.UUID, resposta string){
		"livre": func(*memoriaPrivada) (pgtype.UUID, string) { return pgtype.UUID{}, "Duas." },
		"leu tarefa": func(s *memoriaPrivada) (pgtype.UUID, string) {
			s.respostaDoCaco(t, s.e, []string{"consultar_area", "listar_tarefas_da_lista"})
			s.scan(t, `INSERT INTO chat_mensagens (tenant_id, conversa_id, autor_id, texto, criada_em) VALUES ($1, $2, $3, $4, now() + interval '2 seconds')
				RETURNING id`, &s.e.mensagem, s.e.tenant, s.e.conversa, s.e.usuario, regraDita)
			return pgtype.UUID{}, "Duas."
		},
		"leu a internet": func(s *memoriaPrivada) (pgtype.UUID, string) {
			s.respostaDoCaco(t, s.e, []string{ferramentaDaInternet})
			s.scan(t, `INSERT INTO chat_mensagens (tenant_id, conversa_id, autor_id, texto, criada_em) VALUES ($1, $2, $3, $4, now() + interval '2 seconds')
				RETURNING id`, &s.e.mensagem, s.e.tenant, s.e.conversa, s.e.usuario, "guarda isso")
			return pgtype.UUID{}, "Duas."
		},
		"tarefa privada": func(*memoriaPrivada) (pgtype.UUID, string) { return pgtype.UUID{}, "Veja " + tituloPrivado },
		"pasta aberta":   func(s *memoriaPrivada) (pgtype.UUID, string) { return s.cliente(t, s.e.tenant, "Maria Souza"), "Duas." },
	} {
		for _, dominio := range []string{dominioNenhum, dominioEnsino} {
			t.Run(nome+" "+dominio, func(t *testing.T) {
				s := novaMemoriaPrivada(t)
				pasta, resposta := prepara(&s)
				s.modelo = iateste.Novo(classificou(dominio, 0.9), iateste.Chamadas(chama(ensino.ProporConhecimento.Nome,
					`{"pergunta":"Quantas testemunhas?","resposta":"`+resposta+`"}`)), iateste.Texto("ok"))
				s.n.modelo = s.modelo
				s.comEnsino(t)
				r := recebidoDe(s.e, s.e.mensagem)
				if pasta.Valid {
					r.Dados["clienteId"] = pasta.String()
				}
				if err := s.n.Responder(t.Context(), r); err != nil {
					t.Fatal(err)
				}
				if n := s.contar(t, `SELECT count(*) FROM propostas_agente_interno WHERE tenant_id = $1`, s.e.tenant); (n == 1) != (nome == "livre") {
					t.Fatalf("cartões = %d, respostas = %q", n, s.respostas(t, s.e))
				}
			})
		}
	}
}

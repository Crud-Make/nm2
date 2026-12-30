package orquestrador

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"

	"github.com/Crud-Make/nm2/api/internal/agente/ensino"
	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/conhecimento"
	"github.com/Crud-Make/nm2/api/internal/orquestrador/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/embedding"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia/iateste"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Spec 116, item 28: a regra que a direção muda com outras palavras não fica valendo junto com a antiga.

const (
	perguntaAntiga = "Qual o prazo de retorno ao cliente?"
	respostaAntiga = "Retornamos em 48 horas."
	perguntaNova   = "Em quanto tempo devemos responder o cliente?"
	respostaNova   = "Respondemos em 24 horas."
	disseAAntiga   = "Oxe, retornamos em 48 horas.\n\n**Fontes consultadas**\n- Correções do Caco"
)

func novaRegraMudada(t *testing.T) *avaliacaoNaBase {
	t.Helper()
	s := novaAvaliacaoNaBase(t)
	s.ensinar(t, perguntaAntiga, respostaAntiga)
	s.indexar(t)
	return s
}

func (s *avaliacaoNaBase) ensinar(t *testing.T, pergunta, resposta string) {
	t.Helper()
	if err := s.base.AnotarCorrecao(t.Context(), s.direcao, conhecimento.Sugestao{Pergunta: pergunta, Resposta: resposta}); err != nil {
		t.Fatal(err)
	}
}

// ensinaANova é a chamada do modelo que ensina a regra nova.
func ensinaANova(substitui string) ia.Chamada {
	entrada, _ := json.Marshal(map[string]string{"pergunta": perguntaNova, "resposta": respostaNova, "substitui": substitui}) // só textos: não falha
	return chama(ensino.ProporConhecimento.Nome, string(entrada))
}

func (s *avaliacaoNaBase) propor(t *testing.T, quem sessao.Identidade, substitui string) (*equipe.Acao, ia.Resultado) {
	t.Helper()
	return ensino.ProporAprendizado(t.Context(), s.base, quem, ensinaANova(substitui))
}

func (s *avaliacaoNaBase) aceitar(t *testing.T, quem sessao.Identidade, a *equipe.Acao) {
	t.Helper()
	if a == nil {
		t.Fatal("não saiu cartão")
	}
	if _, err := ensino.New(nil, nil).ComBase(s.base).ExecutarAcao(t.Context(), quem, *a); err != nil {
		t.Fatal(err)
	}
}

// valem confere a tabela e a FAQ, que é o que o Caco lê.
func (s *avaliacaoNaBase) valem(t *testing.T, antiga, nova int) {
	t.Helper()
	vale := func(resposta string) [2]int {
		return [2]int{s.contar(t, `SELECT count(*) FROM conhecimentos_propostos WHERE tenant_id = $1 AND estado = 'aprovada' AND resposta = $2`, s.e.tenant, resposta),
			s.naFAQ(t, resposta)}
	}
	if a, n := vale(respostaAntiga), vale(respostaNova); a != [2]int{antiga, antiga} || n != [2]int{nova, nova} {
		t.Errorf("valendo (tabela, FAQ): antiga = %v, nova = %v; quero %d e %d", a, n, antiga, nova)
	}
}

func TestRegraMudada_PeloChatSoANovaVale(t *testing.T) {
	s := novaRegraMudada(t)
	a, r := s.propor(t, s.direcao, "")
	if a == nil { // a ferramenta mostrou a que já vale; o modelo diz que é ela que muda
		if !strings.Contains(r.Conteudo, perguntaAntiga) || !strings.Contains(r.Conteudo, respostaAntiga) {
			t.Fatalf("sem cartão e sem dizer o que já vale: %s", r.Conteudo)
		}
		if a, r = s.propor(t, s.direcao, perguntaAntiga); a == nil || !strings.Contains(a.Resumo, perguntaAntiga) || !strings.Contains(a.Resumo, respostaAntiga) {
			t.Fatalf("o cartão não mostra a que sai: %+v %s", a, r.Conteudo)
		}
	}
	s.valem(t, 1, 0) // nada muda antes do aceite
	s.aceitar(t, s.direcao, a)
	s.valem(t, 0, 1)
}

// trocaDeMensagens grava a pergunta de alguém e a resposta do Caco, que a direção vai avaliar.
func (s *avaliacaoNaBase) trocaDeMensagens(t *testing.T, resposta string) (id pgtype.UUID) {
	t.Helper()
	s.scan(t, `WITH p AS (INSERT INTO chat_mensagens (tenant_id, conversa_id, autor_id, texto, criada_em)
			VALUES ($1, $2, $3, $4, now() + interval '2 seconds') RETURNING id),
		pedido AS (INSERT INTO pedidos_agente_interno (tenant_id, usuario_id, conversa_id, mensagem_id, ferramentas)
			SELECT $1, $3, $2, id, '{consultar_acervo}' FROM p)
		INSERT INTO chat_mensagens (tenant_id, conversa_id, texto, do_agente, criada_em)
		VALUES ($1, $2, $5, true, now() + interval '3 seconds') RETURNING id`, &id, s.e.tenant, s.e.conversa, s.e.usuario, perguntaNova, resposta)
	return id
}

const ficou, saiu = "continua valendo", "tirei do ar"

// avisos conta os recados do que houve com a regra antiga: todos e os da conversa de quem corrigiu.
func (s *avaliacaoNaBase) avisos(t *testing.T, oQueHouve string) (n [2]int) {
	t.Helper()
	s.scan(t, `SELECT ARRAY[count(*), count(*) FILTER (WHERE EXISTS (SELECT 1 FROM chat_participantes p WHERE p.conversa_id = m.conversa_id AND p.usuario_id = $3))]::int[]
		FROM chat_mensagens m WHERE tenant_id = $1 AND do_agente AND strpos(texto, $2) > 0 AND strpos(texto, $4) > 0`, &n, s.e.tenant, perguntaAntiga, s.e.usuario, oQueHouve)
	return n
}

func TestRegraMudada_PelaAvaliacaoTrocaAQueARespostaUsou(t *testing.T) {
	s := novaRegraMudada(t)
	msg := s.trocaDeMensagens(t, disseAAntiga)
	s.avaliar(t, s.direcao, msg, -1, respostaNova)
	s.valem(t, 0, 1)
	if f, sa := s.avisos(t, ficou), s.avisos(t, saiu); f != [2]int{} || sa != [2]int{1, 1} {
		t.Errorf("recados de que a antiga ficou = %v, de que saiu = %v; quero só o de que saiu, a quem corrigiu", f, sa)
	}
}

// O 👎 no resto da resposta não tira do ar a regra que ela repetiu certa.
func TestRegraMudada_OErroNoRestoDaRespostaNaoTiraARegra(t *testing.T) {
	s := novaRegraMudada(t)
	msg := s.trocaDeMensagens(t, "Retornamos em 48 horas. A reunião geral é na sexta.\n\n**Fontes consultadas**\n- Correções do Caco\n- Manual")
	s.avaliar(t, s.direcao, msg, -1, "A reunião geral é na segunda.")
	s.valem(t, 1, 0)
}

// O 👎 que vira 👍 diz que a resposta estava certa: a correção sai e a regra de antes volta, menos a vencida e a que a direção já trocou
// pela tela; a correção do meio não volta.
func TestRegraMudada_PositivaDevolveAAntiga(t *testing.T) {
	const doMeio, daTela = "Respondemos em 36 horas.", "Em 12 horas."
	corrige := func(certa string) func(*testing.T, *avaliacaoNaBase, pgtype.UUID) {
		return func(t *testing.T, s *avaliacaoNaBase, msg pgtype.UUID) { s.avaliar(t, s.direcao, msg, -1, certa) }
	}
	for nome, c := range map[string]struct {
		passos       []func(*testing.T, *avaliacaoNaBase, pgtype.UUID)
		antiga, tela int
	}{
		"uma correção":   {[]func(*testing.T, *avaliacaoNaBase, pgtype.UUID){corrige(respostaNova)}, 1, 0},
		"duas correções": {[]func(*testing.T, *avaliacaoNaBase, pgtype.UUID){corrige(doMeio), corrige(respostaNova)}, 1, 0},
		"a antiga venceu no meio": {[]func(*testing.T, *avaliacaoNaBase, pgtype.UUID){corrige(respostaNova),
			func(t *testing.T, s *avaliacaoNaBase, _ pgtype.UUID) {
				s.scan(t, `UPDATE conhecimentos_propostos SET vale_ate = '2026-01-01' WHERE tenant_id = $1 AND resposta = $2 RETURNING id`, new(pgtype.UUID), s.e.tenant, respostaAntiga)
			}}, 0, 0},
		"a antiga ensinada de novo no meio": {[]func(*testing.T, *avaliacaoNaBase, pgtype.UUID){corrige(doMeio),
			func(t *testing.T, s *avaliacaoNaBase, _ pgtype.UUID) { s.ensinar(t, perguntaAntiga, respostaAntiga) }, corrige(respostaNova)}, 1, 0},
		"a direção trocou pela tela": {[]func(*testing.T, *avaliacaoNaBase, pgtype.UUID){corrige(respostaNova),
			func(t *testing.T, s *avaliacaoNaBase, _ pgtype.UUID) { s.porNaFAQ(t, "Prazo para responder?", daTela) }}, 0, 1},
	} {
		t.Run(nome, func(t *testing.T) {
			s := novaRegraMudada(t)
			msg := s.trocaDeMensagens(t, disseAAntiga)
			for _, passo := range c.passos {
				passo(t, s, msg)
			}
			s.avaliar(t, s.direcao, msg, 1, "")
			s.valem(t, c.antiga, 0)
			if s.naFAQ(t, doMeio) != 0 || s.naFAQ(t, daTela) != c.tela {
				t.Error("a FAQ ganhou a correção do meio ou perdeu o que a direção pôs pela tela")
			}
		})
	}
}

// lembra diz se a resposta certa ainda chega, pela memória do escritório, a quem pergunta.
func (s *avaliacaoNaBase) lembra(t *testing.T, resposta string) bool {
	t.Helper()
	bloco := blocoDoContexto(t.Context(), s.pool, db.PedidosAgenteInterno{TenantID: s.e.tenant, UsuarioID: s.e.outro, ConversaID: s.e.conversa}, quem(s.e.tenant, s.e.outro),
		[]ia.Mensagem{{Papel: ia.PapelUsuario, Texto: perguntaNova}})
	return strings.Contains(bloco, resposta)
}

// A resposta certa da avaliação também é memória do escritório: quando a regra sai da base, sai de lá, e a das outras avaliações fica.
func TestRegraMudada_AMemoriaDaAvaliacaoSaiJunto(t *testing.T) {
	const outra = "São 3 vezes no cartão."
	s := novaAvaliacaoNaBase(t)
	msg := s.trocaDeMensagens(t, "Não encontrei esse prazo.")
	s.avaliar(t, s.direcao, msg, -1, "Respondemos em 36 horas.")
	s.avaliar(t, s.direcao, msg, -1, respostaAntiga) // corrigida duas vezes: a memória é a da última
	s.avaliar(t, s.direcao, s.respostaDoCaco(t, s.e, []string{}), -1, outra)
	if !s.lembra(t, respostaAntiga) || !s.lembra(t, outra) {
		t.Fatal("a avaliação não deixou a memória do escritório")
	}
	s.indexar(t)
	if err := s.base.AnotarCorrecao(t.Context(), s.direcao, conhecimento.Sugestao{Pergunta: "Qual o prazo para responder?", Resposta: respostaNova,
		Substitui: perguntaNova}); err != nil {
		t.Fatal(err)
	}
	s.valem(t, 0, 1)
	if s.lembra(t, respostaAntiga) || !s.lembra(t, outra) {
		t.Error("a memória da regra que saiu ficou, ou a de outra avaliação foi junto")
	}
}

// A mesma resposta certa, dada por mais de uma pessoa, é uma proposta só: quando ela deixa de valer, sai a memória que cada avaliação deixou.
func TestRegraMudada_AMemoriaDeQuemRepetiuSaiJunto(t *testing.T) {
	const naoSei, outra = "Não encontrei esse prazo.", "Em 36 horas."
	for nome, c := range map[string]struct {
		passos func(s *avaliacaoNaBase, segunda sessao.Identidade) error
		sai    string
	}{
		"a direção repetiu e depois mudou": {func(s *avaliacaoNaBase, _ sessao.Identidade) error {
			s.avaliar(t, s.direcao, s.trocaDeMensagens(t, naoSei), -1, respostaAntiga)
			return s.base.AnotarCorrecao(t.Context(), s.direcao, conhecimento.Sugestao{Pergunta: perguntaNova, Resposta: respostaNova})
		}, respostaAntiga},
		"outra pessoa repetiu e a direção recusou": {func(s *avaliacaoNaBase, segunda sessao.Identidade) error {
			s.avaliar(t, segunda, s.trocaDeMensagens(t, naoSei), -1, respostaAntiga)
			return s.base.RecusarProposta(t.Context(), s.direcao, s.proposta(t, respostaAntiga), "errado")
		}, respostaAntiga},
		"quem repetiu mudou de ideia, e só a nova dela foi recusada": {func(s *avaliacaoNaBase, segunda sessao.Identidade) error {
			msg := s.trocaDeMensagens(t, naoSei)
			s.avaliar(t, segunda, msg, -1, respostaAntiga)
			s.avaliar(t, segunda, msg, -1, outra)
			return errors.Join(s.base.AprovarProposta(t.Context(), s.direcao, s.proposta(t, respostaAntiga), conhecimento.Decisao{}),
				s.base.RecusarProposta(t.Context(), s.direcao, s.proposta(t, outra), "errado"))
		}, outra},
	} {
		t.Run(nome, func(t *testing.T) {
			s := novaAvaliacaoNaBase(t)
			primeira, segunda := quem(s.e.tenant, s.e.outro), s.direcao
			primeira.Papel, segunda.Papel = sessao.Atendente, sessao.Atendente
			if _, err := s.base.Sugerir(t.Context(), primeira, conhecimento.Sugestao{Pergunta: perguntaNova, Resposta: respostaAntiga}); err != nil {
				t.Fatal(err)
			}
			if err := c.passos(s, segunda); err != nil {
				t.Fatal(err)
			}
			if n := s.contar(t, `SELECT count(*) FROM caco_memorias WHERE tenant_id = $1 AND esquecida_em IS NULL AND strpos(texto, 'Resposta certa: ' || $2) > 0`,
				s.e.tenant, c.sai); n != 0 {
				t.Errorf("%q já não vale e continua em %d memórias", c.sai, n)
			}
		})
	}
}

func (s *avaliacaoNaBase) proposta(t *testing.T, resposta string) (id pgtype.UUID) {
	t.Helper()
	s.scan(t, `SELECT id FROM conhecimentos_propostos WHERE tenant_id = $1 AND estado = 'proposta' AND resposta_sugerida = $2`, &id, s.e.tenant, resposta)
	return id
}

// Some a resposta certa do escritório e a de quem a sugeriu; ficam a do cliente, a que só diz o que errou e a de outra resposta do Caco.
func TestEsquecerCorrecoes_SoAQueJaNaoVale(t *testing.T) {
	s := novaMemoriaPrivada(t)
	cliente, ninguem := s.cliente(t, s.e.tenant, "Jandira Umbuzeiro"), pgtype.UUID{}
	for _, m := range []struct {
		usuario, cliente, mensagem pgtype.UUID
		texto                      string
	}{
		{ninguem, ninguem, s.e.mensagem, "sai do escritório. Resposta certa: 48h"}, {s.e.outro, ninguem, s.e.mensagem, "sai da pessoa. Resposta certa: 48h"},
		{ninguem, cliente, s.e.mensagem, "fica a do cliente. Resposta certa: 48h"}, {s.e.outro, ninguem, s.e.mensagem, "fica o que errou. Não repetir."},
		{ninguem, ninguem, s.e.conversa, "fica a de outra. Resposta certa: 48h"},
	} {
		if _, err := s.pool.Exec(t.Context(), `INSERT INTO caco_memorias (tenant_id, usuario_id, cliente_id, tipo, texto, origem_mensagem_id)
			VALUES ($1, $2, $3, 'correcao', $4, $5)`, s.e.tenant, m.usuario, m.cliente, m.texto, m.mensagem); err != nil {
			t.Fatal(err)
		}
	}
	if err := pgx.BeginFunc(t.Context(), s.pool, func(tx pgx.Tx) error {
		return EsquecerCorrecoes(t.Context(), tx, s.e.tenant, []pgtype.UUID{s.e.mensagem})
	}); err != nil {
		t.Fatal(err)
	}
	if n := s.contar(t, `SELECT count(*) FROM caco_memorias WHERE tenant_id = $1 AND (esquecida_em IS NOT NULL) <> (texto LIKE 'sai%')`, s.e.tenant); n != 0 {
		t.Errorf("%d memórias ficaram ou saíram por engano", n)
	}
}

// O modelo roteirizado prova o encanamento: a primeira chamada devolve o que já vale e a segunda, na mesma resposta, monta o cartão.
func TestRegraMudada_SegundaChamadaMontaOCartao(t *testing.T) {
	for _, dominio := range []string{dominioNenhum, dominioEnsino} {
		t.Run(dominio, func(t *testing.T) {
			s := novaRegraMudada(t)
			if _, err := s.pool.Exec(t.Context(), `UPDATE usuarios SET papel = 'admin' WHERE tenant_id = $1 AND id = $2`, s.e.tenant, s.e.usuario); err != nil {
				t.Fatal(err)
			}
			s.modelo = iateste.Novo(classificou(dominio, 0.9), iateste.Chamadas(ensinaANova("")), iateste.Chamadas(ensinaANova(perguntaAntiga)), iateste.Texto("Confirme no cartão."))
			s.n.modelo, s.n.agentes.Ensino = s.modelo, ensino.New(nil, s.modelo).ComBase(s.base)
			s.n.ComEnsino(s.base)
			s.trocarPergunta(t, s.e, "anota: agora respondemos em 24 horas")
			s.perguntar(t, s.e)
			ms := s.modelo.Pedidos()[2].Mensagens
			if rs := ms[len(ms)-1].Resultados; len(rs) != 1 || !strings.Contains(rs[0].Conteudo, respostaAntiga) {
				t.Fatalf("a primeira chamada não devolveu a regra que já vale: %+v", rs)
			}
			if _, err := s.cartoes().AceitarProposta(t.Context(), s.direcao, s.propostaDaConversa(t, s.e), Complemento{}); err != nil {
				t.Fatal(err)
			}
			s.valem(t, 0, 1)
		})
	}
}

// Sem saber de qual regra a resposta saiu, a nova entra e quem corrigiu, só ele, ouve que a parecida continua valendo.
func TestRegraMudada_PelaAvaliacaoSemCertezaAvisaQuemCorrigiu(t *testing.T) {
	for nome, resposta := range map[string]string{
		"não cita a FAQ":      "Retornamos em 48 horas.",
		"cita sem a regra":    "O prazo depende do caso.\n\n**Fontes consultadas**\n- Correções do Caco",
		"a regra pela metade": "O prazo é de 48 horas. Fonte: Correções do Caco",
	} {
		t.Run(nome, func(t *testing.T) {
			s := novaRegraMudada(t)
			s.avaliar(t, s.direcao, s.trocaDeMensagens(t, resposta), -1, respostaNova)
			s.valem(t, 1, 1)
			if n := s.avisos(t, ficou); n != [2]int{1, 1} {
				t.Errorf("recados de que a antiga continua valendo (todos, de quem corrigiu) = %v, quero só o de quem corrigiu", n)
			}
		})
	}
}

func TestRegraMudada_OutroAssuntoMantemAsDuas(t *testing.T) {
	s := novaRegraMudada(t)
	a, r := s.propor(t, s.direcao, "outro assunto")
	if a == nil || strings.Contains(a.Resumo, "Sai do ar") || !strings.Contains(a.Resumo, respostaAntiga) {
		t.Fatalf("o cartão não diz que a antiga fica: %+v %s", a, r.Conteudo)
	}
	s.aceitar(t, s.direcao, a)
	s.valem(t, 1, 1)
}

func TestRegraMudada_SubstituiInventadoERecusado(t *testing.T) {
	s := novaRegraMudada(t)
	a, r := s.propor(t, s.direcao, "Qual o horário do escritório?")
	if a != nil || !r.Erro || !strings.Contains(r.Conteudo, perguntaAntiga) || !strings.Contains(r.Conteudo, respostaAntiga) {
		t.Fatalf("cartão = %+v, resposta = %+v", a, r)
	}
}

// porNaFAQ é a direção trocando, pela tela, tudo o que a FAQ tem por um par só.
func (s *avaliacaoNaBase) porNaFAQ(t *testing.T, pergunta, resposta string) {
	t.Helper()
	var id pgtype.UUID
	s.scan(t, `SELECT id FROM fontes_conhecimento WHERE tenant_id = $1 AND nome = $2`, &id, s.e.tenant, conhecimento.FonteCorrecoes)
	texto := "## Pergunta: " + pergunta + "\n## Resposta: " + resposta + "\n"
	if _, err := s.base.Editar(t.Context(), s.e.tenant, id, nil, &texto); err != nil {
		t.Fatal(err)
	}
}

type embedderFora struct{}

func (embedderFora) Embedar(context.Context, []string) (embedding.Resultado, error) {
	return embedding.Resultado{}, errors.New("fora do ar")
}

func TestRegraMudada_BuscaForaDoArAindaEnsina(t *testing.T) {
	s := novaRegraMudada(t)
	base, err := conhecimento.New(s.pool, embedderFora{}, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	fila, err := river.NewClient(riverpgxv5.New(s.pool), &river.Config{})
	if err != nil {
		t.Fatal(err)
	}
	base.LigarFila(fila)
	s.base = base
	a, r := s.propor(t, s.direcao, "")
	if a == nil || !strings.Contains(a.Resumo, "Não deu para conferir") {
		t.Fatalf("cartão = %+v, resposta = %s", a, r.Conteudo)
	}
	s.aceitar(t, s.direcao, a)
	s.valem(t, 1, 1)
}

// Entre o cartão e o aceite, a antiga saiu do ar pela tela: a nova entra do mesmo jeito.
func TestRegraMudada_AntigaQueJaSaiuNaoImpedeANova(t *testing.T) {
	s := novaRegraMudada(t)
	a, _ := s.propor(t, s.direcao, perguntaAntiga)
	s.porNaFAQ(t, "Quem assina?", "O sócio.")
	s.aceitar(t, s.direcao, a)
	s.valem(t, 0, 1)
	if s.naFAQ(t, "O sócio.") != 1 {
		t.Error("a troca levou o que a direção pôs pela tela")
	}
}

// Entre o cartão e o aceite, outra pessoa da direção trocou a mesma regra: as duas novas valem, e quem aceitou fica sabendo.
func TestRegraMudada_TrocadaPorOutraPessoaAvisa(t *testing.T) {
	s := novaRegraMudada(t)
	a, _ := s.propor(t, s.direcao, perguntaAntiga)
	if err := s.base.AnotarCorrecao(t.Context(), s.direcao, conhecimento.Sugestao{Pergunta: "Prazo de retorno ao cliente?", Resposta: "Em 36 horas.",
		Substitui: perguntaAntiga}); err != nil {
		t.Fatal(err)
	}
	s.indexar(t)
	s.aceitar(t, s.direcao, a)
	s.valem(t, 0, 1)
	if n := s.contar(t, `SELECT count(*) FROM chat_mensagens WHERE tenant_id = $1 AND do_agente AND strpos(texto, $2) > 0 AND strpos(texto, 'Em 36 horas.') > 0`,
		s.e.tenant, ficou); n != 1 {
		t.Errorf("recados de que a outra regra continua valendo = %d, quero 1", n)
	}
}

func TestRegraMudada_QuemNaoEDaDirecaoVaiParaAFila(t *testing.T) {
	s := novaRegraMudada(t)
	atendente := sessao.Identidade{TenantID: s.e.tenant, UsuarioID: s.e.outro, Papel: sessao.Atendente}
	a, _ := s.propor(t, atendente, perguntaAntiga)
	if a == nil || strings.Contains(a.Resumo, respostaAntiga) {
		t.Fatalf("cartão = %+v", a)
	}
	s.aceitar(t, atendente, a)
	s.valem(t, 1, 0)
	if n := s.noEstado(t, "proposta", respostaNova); n != 1 {
		t.Errorf("na fila = %d, quero 1", n)
	}
}

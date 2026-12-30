package orquestrador

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"

	"github.com/Crud-Make/nm2/api/internal/agente/ensino"
	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/conhecimento"
	"github.com/Crud-Make/nm2/api/internal/plataforma/embedding"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Spec 116, item 28: a regra que a direção muda com outras palavras não fica valendo junto com a antiga.

const (
	perguntaAntiga = "Qual o prazo de retorno ao cliente?"
	respostaAntiga = "Retornamos em 48 horas."
	perguntaNova   = "Em quanto tempo devemos responder o cliente?"
	respostaNova   = "Respondemos em 24 horas."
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

func (s *avaliacaoNaBase) propor(t *testing.T, quem sessao.Identidade, substitui string) (*equipe.Acao, ia.Resultado) {
	t.Helper()
	entrada, err := json.Marshal(map[string]string{"pergunta": perguntaNova, "resposta": respostaNova, "substitui": substitui})
	if err != nil {
		t.Fatal(err)
	}
	return ensino.ProporAprendizado(t.Context(), s.base, quem, ia.Chamada{Nome: ensino.ProporConhecimento.Nome, Entrada: entrada})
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

func (s *avaliacaoNaBase) avisosDaDirecao(t *testing.T) int {
	t.Helper()
	return s.contar(t, `SELECT count(*) FROM chat_mensagens WHERE tenant_id = $1 AND do_agente AND strpos(texto, $2) > 0 AND strpos(texto, 'Conhecimento') > 0`,
		s.e.tenant, perguntaAntiga)
}

func TestRegraMudada_PelaAvaliacaoTrocaAQueARespostaUsou(t *testing.T) {
	s := novaRegraMudada(t)
	msg := s.trocaDeMensagens(t, "Oxe, retornamos em 48 horas.\n\n**Fontes consultadas**\n- Correções do Caco")
	s.avaliar(t, s.direcao, msg, -1, respostaNova)
	s.valem(t, 0, 1)
	if n := s.avisosDaDirecao(t); n != 0 {
		t.Errorf("a troca certa ainda avisou %d pessoa(s)", n)
	}
}

// Sem saber de qual regra a resposta saiu, a nova entra e a direção ouve que a parecida continua valendo.
func TestRegraMudada_PelaAvaliacaoSemCertezaAvisaADirecao(t *testing.T) {
	for nome, resposta := range map[string]string{
		"não cita a FAQ":      "Retornamos em 48 horas.",
		"cita sem a regra":    "O prazo depende do caso.\n\n**Fontes consultadas**\n- Correções do Caco",
		"a regra pela metade": "O prazo é de 48 horas. Fonte: Correções do Caco",
	} {
		t.Run(nome, func(t *testing.T) {
			s := novaRegraMudada(t)
			s.avaliar(t, s.direcao, s.trocaDeMensagens(t, resposta), -1, respostaNova)
			s.valem(t, 1, 1)
			if n := s.avisosDaDirecao(t); n == 0 {
				t.Error("ninguém da direção soube que a antiga continua valendo")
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
	var id pgtype.UUID
	s.scan(t, `SELECT id FROM fontes_conhecimento WHERE tenant_id = $1 AND nome = $2`, &id, s.e.tenant, conhecimento.FonteCorrecoes)
	texto := "## Pergunta: Quem assina?\n## Resposta: O sócio.\n"
	if _, err := s.base.Editar(t.Context(), s.e.tenant, id, nil, &texto); err != nil {
		t.Fatal(err)
	}
	s.aceitar(t, s.direcao, a)
	s.valem(t, 0, 1)
	if s.naFAQ(t, "O sócio.") != 1 {
		t.Error("a troca levou o que a direção pôs pela tela")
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

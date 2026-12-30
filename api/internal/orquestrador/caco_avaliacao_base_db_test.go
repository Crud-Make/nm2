package orquestrador

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"

	"github.com/Crud-Make/nm2/api/internal/chat"
	"github.com/Crud-Make/nm2/api/internal/conhecimento"
	"github.com/Crud-Make/nm2/api/internal/plataforma/embedding"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// A avaliação ligada à base de conhecimento de verdade (spec 112): o que entra, o que sai e o que não fica pela metade.

const certaDaDirecao = "São 3 vezes no cartão."

type embedderIgual struct{}

func (embedderIgual) Embedar(_ context.Context, textos []string) (embedding.Resultado, error) {
	r := embedding.Resultado{Tokens: len(textos)}
	for range textos {
		v := make([]float32, embedding.Dimensoes)
		v[0] = 1
		r.Vetores = append(r.Vetores, v)
	}
	return r, nil
}

type avaliacaoNaBase struct {
	memoriaPrivada
	base    *conhecimento.Servico
	av      *Avaliacao
	direcao sessao.Identidade
	falha   error // o que a base devolve depois de gravar
}

func novaAvaliacaoNaBase(t *testing.T) *avaliacaoNaBase {
	t.Helper()
	s := &avaliacaoNaBase{memoriaPrivada: novaMemoriaPrivada(t)}
	s.direcao = sessao.Identidade{TenantID: s.e.tenant, UsuarioID: s.e.usuario, Papel: sessao.Admin}
	fila, err := river.NewClient(riverpgxv5.New(s.pool), &river.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if s.base, err = conhecimento.New(s.pool, embedderIgual{}, t.TempDir()); err != nil {
		t.Fatal(err)
	}
	s.base.LigarFila(fila)
	s.base.LigarNomes(chat.Nomes(pessoasDoTeste(s.pool).Donos.Nomes))
	s.base.LigarMemoria(EsquecerCorrecoesDoEscritorio)
	s.av = NovaAvaliacao(s.pool, func(ctx context.Context, tx pgx.Tx, quem sessao.Identidade, g conhecimento.Sugestao) (bool, func(), error) {
		foi, contar, err := s.base.EnsinarNa(ctx, tx, quem, g)
		return foi, contar, errors.Join(err, s.falha)
	})
	return s
}

func (s *avaliacaoNaBase) avaliar(t *testing.T, quem sessao.Identidade, msg pgtype.UUID, nota int16, certa string) {
	t.Helper()
	if _, err := s.av.AvaliarResposta(t.Context(), quem, msg, nota, "", certa); err != nil {
		t.Fatal(err)
	}
}

// outraResposta é a mesma pergunta feita de novo na conversa, com outra resposta do Caco.
func (s *avaliacaoNaBase) outraResposta(t *testing.T) (id pgtype.UUID) {
	t.Helper()
	s.scan(t, `WITH p AS (INSERT INTO chat_mensagens (tenant_id, conversa_id, autor_id, texto, criada_em)
			VALUES ($1, $2, $3, 'quanto recebi?', now() + interval '2 seconds') RETURNING id),
		pedido AS (INSERT INTO pedidos_agente_interno (tenant_id, usuario_id, conversa_id, mensagem_id, ferramentas)
			SELECT $1, $3, $2, id, '{}' FROM p)
		INSERT INTO chat_mensagens (tenant_id, conversa_id, texto, do_agente, criada_em)
		VALUES ($1, $2, 'Você recebeu R$ 11', true, now() + interval '3 seconds') RETURNING id`, &id, s.e.tenant, s.e.conversa, s.e.usuario)
	return id
}

func (s *avaliacaoNaBase) indexar(t *testing.T) {
	t.Helper()
	var id pgtype.UUID
	s.scan(t, `SELECT id FROM fontes_conhecimento WHERE tenant_id = $1 AND nome = $2 AND estado <> 'arquivada'`, &id, s.e.tenant, conhecimento.FonteCorrecoes)
	if err := s.base.Indexar(t.Context(), s.e.tenant, id); err != nil {
		t.Fatal(err)
	}
}

func (s *avaliacaoNaBase) responde(t *testing.T, resposta string) bool {
	t.Helper()
	r, err := s.base.Buscar(t.Context(), s.e.tenant, "", "quanto recebi?", 5, true)
	if err != nil {
		t.Fatal(err)
	}
	return slices.ContainsFunc(r.Itens, func(i conhecimento.Trecho) bool { return strings.Contains(i.Conteudo, resposta) })
}

// naFAQ conta a resposta no texto da FAQ, que é o que a próxima indexação põe no ar.
func (s *avaliacaoNaBase) naFAQ(t *testing.T, resposta string) int {
	t.Helper()
	return s.contar(t, `SELECT count(*) FROM fontes_conhecimento WHERE tenant_id = $1 AND nome = $2 AND estado <> 'arquivada' AND strpos(texto, $3) > 0`,
		s.e.tenant, conhecimento.FonteCorrecoes, resposta)
}

func (s *avaliacaoNaBase) noEstado(t *testing.T, estado, resposta string) int {
	t.Helper()
	return s.contar(t, `SELECT count(*) FROM conhecimentos_propostos WHERE tenant_id = $1 AND estado = $2 AND resposta_sugerida = $3 AND substituido_por IS NULL`,
		s.e.tenant, estado, resposta)
}

func TestAvaliacao_ReavaliarTiraDoArACorrecaoDaDirecao(t *testing.T) {
	for _, c := range []struct {
		nome, certa string
		nota        int16
	}{
		{"positiva", "", 1},
		{"negativa sem resposta certa", "", -1},
		{"resposta certa de tarefa privada", "Veja " + tituloPrivado, -1},
		{"resposta certa de nome que serve a dois clientes", "Para Otávio Prado são 5 vezes", -1},
	} {
		t.Run(c.nome, func(t *testing.T) {
			s := novaAvaliacaoNaBase(t)
			s.cliente(t, s.e.tenant, "Otávio Prado")
			s.cliente(t, s.e.tenant, "Otávio Prado")
			if err := s.base.AnotarCorrecao(t.Context(), s.direcao, conhecimento.Sugestao{Pergunta: "Quem assina?", Resposta: "O sócio."}); err != nil {
				t.Fatal(err)
			}
			msg := s.respostaDoCaco(t, s.e, []string{})
			s.avaliar(t, s.direcao, msg, -1, certaDaDirecao)
			s.indexar(t)
			if !s.responde(t, certaDaDirecao) {
				t.Fatal("a correção da direção não entrou no ar")
			}
			s.avaliar(t, s.direcao, msg, c.nota, c.certa)
			if s.responde(t, certaDaDirecao) || s.naFAQ(t, certaDaDirecao) != 0 {
				t.Error("a correção continua valendo depois da reavaliação")
			}
			if n := s.noEstado(t, "substituida", certaDaDirecao); n != 1 {
				t.Errorf("no histórico = %d, quero 1", n)
			}
			if !s.responde(t, "O sócio.") || s.naFAQ(t, "O sócio.") != 1 || c.certa != "" && s.naFAQ(t, c.certa) != 0 {
				t.Error("a FAQ perdeu o outro par ou ganhou o que não é do escritório")
			}
		})
	}
}

// O 👍 comum não espera a trava das correções, não regrava a FAQ e não põe job.
func TestAvaliacao_PositivaSemNadaAnotadoNaoMexeNaBase(t *testing.T) {
	s := novaAvaliacaoNaBase(t)
	if err := s.base.AnotarCorrecao(t.Context(), s.direcao, conhecimento.Sugestao{Pergunta: "Quem assina?", Resposta: "O sócio."}); err != nil {
		t.Fatal(err)
	}
	s.indexar(t)
	msg := s.respostaDoCaco(t, s.e, []string{})
	marca := func() (m string) {
		s.scan(t, `SELECT xmin::text || estado || texto FROM fontes_conhecimento WHERE tenant_id = $1 AND nome = $2`, &m, s.e.tenant, conhecimento.FonteCorrecoes)
		return m
	}
	antes := marca()
	if _, err := s.pool.Exec(t.Context(), `DELETE FROM river_job WHERE args->>'tenant_id' = $1`, s.e.tenant.String()); err != nil {
		t.Fatal(err)
	}
	err := pgx.BeginFunc(t.Context(), s.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(t.Context(), `SELECT pg_advisory_xact_lock(hashtextextended('correcoes-caco:' || $1::uuid::text, 0))`, s.e.tenant); err != nil {
			return err
		}
		ctx, cancelar := context.WithTimeout(t.Context(), 5*time.Second)
		defer cancelar()
		_, err := s.av.AvaliarResposta(ctx, s.direcao, msg, 1, "", "")
		return err
	})
	if err != nil {
		t.Fatalf("o 👍 esperou a trava das correções: %v", err)
	}
	if n := s.contar(t, `SELECT count(*) FROM river_job WHERE args->>'tenant_id' = $1`, s.e.tenant.String()); n != 0 || marca() != antes {
		t.Fatalf("jobs = %d, FAQ mudou = %v", n, marca() != antes)
	}
}

func TestAvaliacao_PositivaNaoTiraOQueVeioDeOutraPessoaOuMensagem(t *testing.T) {
	for nome, ensinar := range map[string]func(t *testing.T, s *avaliacaoNaBase, msg pgtype.UUID){
		"outra pessoa da direção, da mesma resposta": func(t *testing.T, s *avaliacaoNaBase, msg pgtype.UUID) {
			outra := s.leitores["admin"]
			s.scan(t, `INSERT INTO chat_participantes (tenant_id, conversa_id, usuario_id) VALUES ($1, $2, $3) RETURNING conversa_id`,
				new(pgtype.UUID), s.e.tenant, s.e.conversa, outra.UsuarioID)
			s.avaliar(t, outra, msg, -1, certaDaDirecao)
		},
		"a mesma pessoa, de outra resposta à mesma pergunta": func(t *testing.T, s *avaliacaoNaBase, msg pgtype.UUID) {
			s.avaliar(t, s.direcao, msg, -1, "São 2 vezes.")
			s.avaliar(t, s.direcao, s.outraResposta(t), -1, certaDaDirecao)
		},
		"a sugestão de outra pessoa, que a direção aprovou": func(t *testing.T, s *avaliacaoNaBase, msg pgtype.UUID) {
			if _, err := s.base.Sugerir(t.Context(), quem(s.e.tenant, s.e.outro), conhecimento.Sugestao{Pergunta: "quanto recebi?",
				Resposta: certaDaDirecao, Mensagem: msg}); err != nil {
				t.Fatal(err)
			}
			var id pgtype.UUID
			s.scan(t, `SELECT id FROM conhecimentos_propostos WHERE tenant_id = $1`, &id, s.e.tenant)
			if err := s.base.AprovarProposta(t.Context(), s.direcao, id, conhecimento.Decisao{}); err != nil {
				t.Fatal(err)
			}
		},
		"a FAQ editada à mão": func(t *testing.T, s *avaliacaoNaBase, msg pgtype.UUID) {
			s.avaliar(t, s.direcao, msg, -1, "São 2 vezes.")
			var id pgtype.UUID
			s.scan(t, `SELECT id FROM fontes_conhecimento WHERE tenant_id = $1`, &id, s.e.tenant)
			texto := "## Pergunta: quanto recebi?\n## Resposta: " + certaDaDirecao + "\n"
			if _, err := s.base.Editar(t.Context(), s.e.tenant, id, nil, &texto); err != nil {
				t.Fatal(err)
			}
		},
	} {
		t.Run(nome, func(t *testing.T) {
			s := novaAvaliacaoNaBase(t)
			msg := s.respostaDoCaco(t, s.e, []string{})
			ensinar(t, s, msg)
			s.indexar(t)
			s.avaliar(t, s.direcao, msg, 1, "")
			if !s.responde(t, certaDaDirecao) || s.naFAQ(t, certaDaDirecao) != 1 {
				t.Fatal("o 👍 tirou do ar o que não era desta avaliação")
			}
		})
	}
}

// A nota, a memória, a base e a fila da direção entram juntas; o recado a quem já tinha sugerido o mesmo só sai com elas.
func TestAvaliacao_BaseForaNaoGravaPelaMetade(t *testing.T) {
	for papel, estado := range map[sessao.Papel]string{sessao.Admin: "aprovada", sessao.Atendente: "proposta"} {
		t.Run(string(papel), func(t *testing.T) {
			s := novaAvaliacaoNaBase(t)
			avalia, bia := s.direcao, quem(s.e.tenant, s.e.outro)
			avalia.Papel = papel
			if _, err := s.base.Sugerir(t.Context(), bia, conhecimento.Sugestao{Pergunta: "Quanto recebi?", Resposta: certaDaDirecao}); err != nil {
				t.Fatal(err)
			}
			msg := s.respostaDoCaco(t, s.e, []string{})
			gravado := func() [5]int {
				return [5]int{s.contar(t, `SELECT count(*) FROM caco_avaliacoes WHERE tenant_id = $1`, s.e.tenant),
					s.contar(t, `SELECT count(*) FROM caco_memorias WHERE tenant_id = $1`, s.e.tenant),
					s.contar(t, `SELECT count(*) FROM conhecimentos_propostos WHERE tenant_id = $1 AND estado = $2 AND $3 = ANY (outros_autores)`, s.e.tenant, estado, avalia.UsuarioID),
					s.naFAQ(t, certaDaDirecao),
					s.contar(t, `SELECT count(*) FROM chat_mensagens WHERE tenant_id = $1 AND texto LIKE '%aprovou%'`, s.e.tenant)}
			}
			s.falha = errors.New("base fora do ar")
			if _, err := s.av.AvaliarResposta(t.Context(), avalia, msg, -1, "", certaDaDirecao); !errors.Is(err, s.falha) {
				t.Fatalf("erro = %v, quero o da base", err)
			}
			if g := gravado(); g != [5]int{} {
				t.Errorf("com a base fora ficou gravado (nota, memória, ensinamento, FAQ, recado) = %v", g)
			}
			s.falha = nil
			s.avaliar(t, avalia, msg, -1, certaDaDirecao)
			quero := [5]int{1, 1, 1, 0, 0}
			if papel == sessao.Admin {
				quero = [5]int{1, 1, 1, 1, 1}
			}
			if g := gravado(); g != quero {
				t.Errorf("depois de tentar de novo = %v, quero %v", g, quero)
			}
		})
	}
}

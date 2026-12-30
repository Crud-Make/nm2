package orquestrador

import (
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/conhecimento"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// A mesma resposta certa, dada mais de uma vez, é uma proposta só: quando ela deixa de valer, sai a memória que cada avaliação deixou.
func TestRegraMudada_AMemoriaDeQuemRepetiuSaiJunto(t *testing.T) {
	const naoSei, outra = "Não encontrei esse prazo.", "Em 36 horas."
	aprovaUmaERecusaAOutra := func(s *avaliacaoNaBase, t *testing.T) error {
		return errors.Join(s.base.AprovarProposta(t.Context(), s.direcao, s.proposta(t, respostaAntiga), conhecimento.Decisao{}),
			s.base.RecusarProposta(t.Context(), s.direcao, s.proposta(t, outra), "errado"))
	}
	for nome, c := range map[string]struct {
		// colega sugere a mesma resposta, sem avaliar nada; quem avalia é o atendente
		passos func(s *avaliacaoNaBase, t *testing.T, atendente sessao.Identidade, colega func()) error
		sai    string
	}{
		"a direção repetiu e depois mudou": {func(s *avaliacaoNaBase, t *testing.T, _ sessao.Identidade, colega func()) error {
			colega()
			s.avaliar(t, s.direcao, s.trocaDeMensagens(t, naoSei), -1, respostaAntiga)
			return s.base.AnotarCorrecao(t.Context(), s.direcao, conhecimento.Sugestao{Pergunta: perguntaNova, Resposta: respostaNova})
		}, respostaAntiga},
		"outra pessoa repetiu e a direção recusou": {func(s *avaliacaoNaBase, t *testing.T, atendente sessao.Identidade, colega func()) error {
			colega()
			s.avaliar(t, atendente, s.trocaDeMensagens(t, naoSei), -1, respostaAntiga)
			return s.base.RecusarProposta(t.Context(), s.direcao, s.proposta(t, respostaAntiga), "errado")
		}, respostaAntiga},
		"quem repetiu mudou de ideia, e só a nova foi recusada": {func(s *avaliacaoNaBase, t *testing.T, atendente sessao.Identidade, colega func()) error {
			colega()
			msg := s.trocaDeMensagens(t, naoSei)
			s.avaliar(t, atendente, msg, -1, respostaAntiga)
			s.avaliar(t, atendente, msg, -1, outra)
			return aprovaUmaERecusaAOutra(s, t)
		}, outra},
		"quem deu primeiro mudou de ideia, e só a nova foi recusada": {func(s *avaliacaoNaBase, t *testing.T, atendente sessao.Identidade, colega func()) error {
			msg := s.trocaDeMensagens(t, naoSei)
			s.avaliar(t, atendente, msg, -1, respostaAntiga)
			colega()
			s.avaliar(t, atendente, msg, -1, outra)
			return aprovaUmaERecusaAOutra(s, t)
		}, outra},
		"a mesma pessoa corrigiu duas, voltou atrás na primeira, e a direção recusou": {func(s *avaliacaoNaBase, t *testing.T, atendente sessao.Identidade, _ func()) error {
			msg := s.trocaDeMensagens(t, naoSei)
			s.avaliar(t, atendente, msg, -1, respostaAntiga)
			s.avaliar(t, atendente, s.trocaDeMensagens(t, naoSei), -1, respostaAntiga)
			s.avaliar(t, atendente, msg, 1, "")
			return s.base.RecusarProposta(t.Context(), s.direcao, s.proposta(t, respostaAntiga), "errado")
		}, respostaAntiga},
	} {
		t.Run(nome, func(t *testing.T) {
			s := novaAvaliacaoNaBase(t)
			colega, atendente := quem(s.e.tenant, s.e.outro), s.direcao
			colega.Papel, atendente.Papel = sessao.Atendente, sessao.Atendente
			if err := c.passos(s, t, atendente, func() {
				if _, err := s.base.Sugerir(t.Context(), colega, conhecimento.Sugestao{Pergunta: perguntaNova, Resposta: respostaAntiga}); err != nil {
					t.Fatal(err)
				}
			}); err != nil {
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

package recrutamento

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/back/internal/plataforma/ia/iateste"
)

const avaliacaoIA = "```json\n" + `{"nota_geral":8.5,"comunicacao":9,"conhecimento_tecnico":8,"postura":9,"adequacao_vaga":8,
"pontos_fortes":["clareza"],"pontos_fracos":["pouca prática"],"recomendacao":"contratar","resumo":"Boa entrevista.",
"perguntas_nao_respondidas":[]}` + "\n```"

// comEntrevista cadastra um candidato do tenant de a-atendente, põe em agendado e cria a entrevista.
func (c cenario) comEntrevista(t *testing.T, status string) (candidato, entrevista string) {
	t.Helper()
	criado := c.cadastrar(t)
	err := c.pool.QueryRow(t.Context(), `WITH st AS (UPDATE candidatos SET status = $2 WHERE id = $1 RETURNING tenant_id, id)
		INSERT INTO entrevistas (tenant_id, candidato_id, inicio, fim, link_reuniao)
		SELECT tenant_id, id, now(), now() + interval '1 hour', 'https://meet.example/x' FROM st RETURNING id::text`,
		criado.ID, status).Scan(&entrevista)
	if err != nil {
		t.Fatal(err)
	}
	return criado.ID, entrevista
}

func (c cenario) statusCandidato(t *testing.T, id string) string {
	t.Helper()
	var s string
	if err := c.pool.QueryRow(t.Context(), `SELECT status FROM candidatos WHERE id = $1`, id).Scan(&s); err != nil {
		t.Fatal(err)
	}
	return s
}

func (c cenario) postar(t *testing.T, quem, url string, corpo any) *httptest.ResponseRecorder {
	t.Helper()
	return c.chamar(t, quem, http.MethodPost, url, corpo)
}

// Cenários 9 e 12, 409 fora de agendado, 401 e isolamento de tenant.
func TestTranscricao(t *testing.T) {
	c := montar(t)
	cand, ent := c.comEntrevista(t, "agendado")
	url := "/v1/entrevistas/" + ent + "/transcricao"
	for nome, caso := range map[string]struct {
		quem  string
		corpo any
		quer  int
	}{
		"sem sessão":     {"", map[string]string{"transcricao": "oi"}, http.StatusUnauthorized},
		"outro tenant":   {"b-admin", map[string]string{"transcricao": "oi"}, http.StatusNotFound},
		"só espaços":     {"a-atendente", map[string]string{"transcricao": " \n\t "}, http.StatusUnprocessableEntity},
		"campo estranho": {"a-atendente", map[string]string{"texto": "oi"}, http.StatusBadRequest},
		"grande demais":  {"a-atendente", map[string]string{"transcricao": strings.Repeat("a", corpoTranscricao)}, http.StatusRequestEntityTooLarge},
	} {
		if w := c.postar(t, caso.quem, url, caso.corpo); w.Code != caso.quer {
			t.Fatalf("%s: %d, quero %d", nome, w.Code, caso.quer)
		}
	}
	if st := c.statusCandidato(t, cand); st != "agendado" {
		t.Fatalf("recusa mudou o status: %s", st)
	}
	w := c.postar(t, "a-atendente", url, map[string]string{"transcricao": "Entrevistador: conte sua experiência."})
	var e Entrevista
	if w.Code != http.StatusOK || json.Unmarshal(w.Body.Bytes(), &e) != nil || !e.TemTranscricao || e.SituacaoAvaliacao != avaliacaoPendente {
		t.Fatalf("gravar: %d %s", w.Code, w.Body)
	}
	if st := c.statusCandidato(t, cand); st != "entrevistado" {
		t.Fatalf("status = %s, quero entrevistado", st)
	}
	_, outra := c.comEntrevista(t, "registrado")
	if w := c.postar(t, "a-atendente", "/v1/entrevistas/"+outra+"/transcricao", map[string]string{"transcricao": "x"}); w.Code != http.StatusConflict {
		t.Fatalf("registrado: %d, quero 409", w.Code)
	}
}

// pedirEAvaliar pede a avaliação pela rota, confere o job e roda a avaliação com o falso.
func (c cenario) pedirEAvaliar(t *testing.T, ent string, roteiro ...iateste.Passo) (Entrevista, error) {
	t.Helper()
	if w := c.postar(t, "a-atendente", "/v1/entrevistas/"+ent+"/avaliacao", nil); w.Code != http.StatusAccepted {
		t.Fatalf("pedir: %d %s", w.Code, w.Body)
	}
	var args AvaliarArgs
	if err := c.pool.QueryRow(t.Context(), `SELECT args FROM river_job WHERE kind = $1 AND args->>'entrevista_id' = $2`,
		AvaliarArgs{}.Kind(), ent).Scan(&args); err != nil {
		t.Fatalf("job na mesma transação: %v", err)
	}
	c.s.LigarIA(iateste.Novo(roteiro...), Teto{
		Estourado: func(context.Context, pgtype.UUID) bool { return false },
		Somar:     func(context.Context, pgtype.UUID, float64) {},
	})
	var tenant, id pgtype.UUID
	_ = tenant.Scan(args.TenantID)
	_ = id.Scan(args.EntrevistaID)
	err := c.s.AvaliarEntrevista(t.Context(), tenant, id)
	if err != nil {
		_ = c.s.marcarFalhou(t.Context(), tenant, id)
	}
	var e Entrevista
	if qerr := c.pool.QueryRow(t.Context(), `SELECT situacao_avaliacao, coalesce(avaliacao::text, '') FROM entrevistas WHERE id = $1`, ent).
		Scan(&e.SituacaoAvaliacao, new(string)); qerr != nil {
		t.Fatal(qerr)
	}
	return e, err
}

// Cenários 10, 11 e 13: a avaliação fica pronta e não decide; provedor fora do ar fica falhou e tenta de novo.
func TestAvaliacao(t *testing.T) {
	c := montar(t)
	cand, ent := c.comEntrevista(t, "agendado")
	if w := c.postar(t, "a-atendente", "/v1/entrevistas/"+ent+"/avaliacao", nil); w.Code != http.StatusConflict {
		t.Fatalf("sem transcrição: %d, quero 409", w.Code)
	}
	if w := c.postar(t, "b-admin", "/v1/entrevistas/"+ent+"/avaliacao", nil); w.Code != http.StatusNotFound {
		t.Fatalf("outro tenant: %d, quero 404", w.Code)
	}
	if w := c.postar(t, "", "/v1/entrevistas/"+ent+"/avaliacao", nil); w.Code != http.StatusUnauthorized {
		t.Fatalf("sem sessão: %d, quero 401", w.Code)
	}
	c.postar(t, "a-atendente", "/v1/entrevistas/"+ent+"/transcricao", map[string]string{"transcricao": "Entrevista."})

	e, err := c.pedirEAvaliar(t, ent, iateste.Falha(ia.ErrIndisponivel))
	if err == nil || e.SituacaoAvaliacao != avaliacaoFalhou {
		t.Fatalf("provedor fora: err=%v situacao=%s", err, e.SituacaoAvaliacao)
	}
	if e, err = c.pedirEAvaliar(t, ent, iateste.Texto(avaliacaoIA)); err != nil || e.SituacaoAvaliacao != avaliacaoPronta {
		t.Fatalf("avaliar: err=%v situacao=%s", err, e.SituacaoAvaliacao)
	}
	if st := c.statusCandidato(t, cand); st != "entrevistado" {
		t.Fatalf("a recomendação contratar mudou o status: %s", st)
	}
	var nota float64
	var eventos int
	if err := c.pool.QueryRow(t.Context(), `SELECT nota_geral::float8, (SELECT count(*) FROM eventos WHERE nome = 'entrevista.avaliada.v1'
		AND chave = $1::text) FROM entrevistas WHERE id = $1::uuid`, ent).Scan(&nota, &eventos); err != nil || nota != 8.5 || eventos != 1 {
		t.Fatalf("nota=%v eventos=%d err=%v", nota, eventos, err)
	}
}

func TestLerAvaliacao_ForaDoFormato(t *testing.T) {
	for _, txt := range []string{"sem json", `{"nota_geral":11}`, strings.Replace(avaliacaoIA, `"contratar"`, `"Contratar já"`, 1)} {
		if _, ok := lerAvaliacao(txt); ok {
			t.Fatalf("aceitou %q", txt)
		}
	}
}

// x-limites "20/h por tenant": o 21º pedido do mesmo escritório dá 429 com Retry-After; outro escritório segue livre.
func TestAvaliacao_LimitePorTenant(t *testing.T) {
	c := montar(t)
	_, ent := c.comEntrevista(t, "agendado")
	c.postar(t, "a-atendente", "/v1/entrevistas/"+ent+"/transcricao", map[string]string{"transcricao": "Entrevista."})
	url := "/v1/entrevistas/" + ent + "/avaliacao"
	for i := range 20 {
		if w := c.postar(t, "a-atendente", url, nil); w.Code != http.StatusAccepted {
			t.Fatalf("pedido %d: %d, quero 202", i+1, w.Code)
		}
	}
	w := c.postar(t, "a-atendente", url, nil)
	if w.Code != http.StatusTooManyRequests || w.Header().Get("Retry-After") == "" {
		t.Fatalf("21º pedido: %d Retry-After=%q, quero 429 com Retry-After", w.Code, w.Header().Get("Retry-After"))
	}
	// o limite vem antes da busca: 404 (entrevista de outro tenant) prova que b não herdou a conta de a
	if w := c.postar(t, "b-admin", url, nil); w.Code != http.StatusNotFound {
		t.Fatalf("outro tenant: %d, quero 404 (não limitado)", w.Code)
	}
}

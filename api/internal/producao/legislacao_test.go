package producao

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"

	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/servidor"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

// Spec 034-B: validação, busca, sem artigo, sem chave, teto por tenant e carga sem duplicar.

type modeloFalso struct {
	chamadas int
	resposta ia.Resposta
	err      error
}

func (m *modeloFalso) Conversar(_ context.Context, _ ia.Pedido) (ia.Resposta, error) {
	m.chamadas++
	return m.resposta, m.err
}

type tetoGravado struct {
	estourado bool
	somados   []pgtype.UUID
}

func (t *tetoGravado) teto() Teto {
	return Teto{
		Estourado: func(context.Context, pgtype.UUID) bool { return t.estourado },
		Somar:     func(_ context.Context, tenant pgtype.UUID, _ float64) { t.somados = append(t.somados, tenant) },
	}
}

const paginaDaLei = `<html><head><style>p{}</style></head><body>
<p>Art. 1&ordm; Esta lei regula a responsabilidade civil por dano causado a outrem.</p>
<p>Art. 2&ordm; Aquele que causar dano a outrem fica obrigado a reparar a indeniza&ccedil;&atilde;o.</p>
<p>Art. 3 curto</p></body></html>`

func normaCarregada(t *testing.T, pool *pgxpool.Pool) pgtype.UUID {
	t.Helper()
	var id pgtype.UUID
	if err := pool.QueryRow(t.Context(), `SELECT id FROM normas_legislacao WHERE apelido = 'Código Civil'`).Scan(&id); err != nil {
		t.Fatal(err)
	}
	if err := GravarNorma(t.Context(), pool, id, FatiarArtigos(LimparHTML(paginaDaLei))); err != nil {
		t.Fatal(err)
	}
	return id
}

func TestFatiarArtigos_SeparaPorArtigoEDescartaCurto(t *testing.T) {
	artigos := FatiarArtigos(LimparHTML(paginaDaLei))
	if len(artigos) != 2 || artigos[0].Numero != "Art. 1" || artigos[1].Ordem != 1 {
		t.Fatalf("artigos = %+v", artigos)
	}
	if !strings.Contains(artigos[1].Texto, "indenização") {
		t.Fatalf("entidade não decodificada: %q", artigos[1].Texto)
	}
	if decodificar([]byte{'a', 0xe7, 0xe3}) != "açã" {
		t.Fatal("ISO-8859-1 não decodificado")
	}
}

func TestPerguntar_PerguntaCurtaNaoBuscaNemChamaIA(t *testing.T) {
	m := &modeloFalso{}
	f := NovoFundamentador(nil, m, (&tetoGravado{}).teto())
	if _, err := f.Perguntar(t.Context(), pgtype.UUID{}, "  ab ", ""); !errors.Is(err, ErrPerguntaCurta) {
		t.Fatalf("err = %v", err)
	}
	if m.chamadas != 0 {
		t.Fatal("chamou a IA")
	}
}

func TestPerguntar_BuscaRespondeESomaNoTenant(t *testing.T) {
	pool := testebanco.Pool(t)
	normaCarregada(t, pool)
	tenant := novoTenant(t, pool)
	m := &modeloFalso{resposta: ia.Resposta{Texto: "Quem causa dano repara (Código Civil, Art. 2)."}}
	teto := &tetoGravado{}
	res, err := NovoFundamentador(pool, m, teto.teto()).Perguntar(t.Context(), tenant, "quem causou dano precisa reparar?", "")
	if err != nil || !res.EncontrouArtigos || len(res.Artigos) == 0 || res.Artigos[0].Norma != "Código Civil" {
		t.Fatalf("res = %+v, err = %v", res, err)
	}
	if res.Resposta == "" || res.MotivoIA != "" || m.chamadas != 1 {
		t.Fatalf("resposta = %q, motivo = %q, chamadas = %d", res.Resposta, res.MotivoIA, m.chamadas)
	}
	if len(teto.somados) != 1 || teto.somados[0] != tenant {
		t.Fatalf("gasto somado em %v, queria só %v", teto.somados, tenant)
	}
}

func TestPerguntar_SemArtigoNaoChamaIA(t *testing.T) {
	pool := testebanco.Pool(t)
	normaCarregada(t, pool)
	m := &modeloFalso{}
	res, err := NovoFundamentador(pool, m, (&tetoGravado{}).teto()).Perguntar(t.Context(), novoTenant(t, pool), "usucapião de navio", "")
	if err != nil || res.EncontrouArtigos || res.Resposta != RespostaNaoEncontrei || m.chamadas != 0 {
		t.Fatalf("res = %+v, err = %v, chamadas = %d", res, err, m.chamadas)
	}
}

func TestPerguntar_SemChaveOuTetoDevolveOsArtigos(t *testing.T) {
	pool := testebanco.Pool(t)
	normaCarregada(t, pool)
	tenant := novoTenant(t, pool)
	semChave := &modeloFalso{err: ia.ErrChaveRecusada}
	res, err := NovoFundamentador(pool, semChave, (&tetoGravado{}).teto()).Perguntar(t.Context(), tenant, "reparar o dano", "")
	if err != nil || len(res.Artigos) == 0 || res.MotivoIA != MotivoSemChave || res.Resposta != "" {
		t.Fatalf("sem chave: res = %+v, err = %v", res, err)
	}
	m := &modeloFalso{}
	res, err = NovoFundamentador(pool, m, (&tetoGravado{estourado: true}).teto()).Perguntar(t.Context(), tenant, "reparar o dano", "")
	if err != nil || len(res.Artigos) == 0 || res.MotivoIA != MotivoTeto || m.chamadas != 0 {
		t.Fatalf("teto: res = %+v, err = %v, chamadas = %d", res, err, m.chamadas)
	}
}

func TestGravarNorma_RepetirNaoDuplica(t *testing.T) {
	pool := testebanco.Pool(t)
	id := normaCarregada(t, pool)
	if err := GravarNorma(t.Context(), pool, id, FatiarArtigos(LimparHTML(paginaDaLei))); err != nil {
		t.Fatal(err)
	}
	var artigos, contagem int
	err := pool.QueryRow(t.Context(), `SELECT (SELECT count(*) FROM artigos_legislacao WHERE norma_id = $1), artigos_count
		FROM normas_legislacao WHERE id = $1`, id).Scan(&artigos, &contagem)
	if err != nil || artigos != 2 || contagem != 2 {
		t.Fatalf("artigos = %d, contagem = %d, err = %v", artigos, contagem, err)
	}
	if err := GravarNorma(t.Context(), pool, id, nil); !errors.Is(err, ErrSemArtigos) {
		t.Fatalf("sem artigos: err = %v", err)
	}
}

func TestLegislacaoRotas_401ECargaSoDono(t *testing.T) {
	enfileirados := 0
	enfileirar := func(context.Context, river.JobArgs, *river.InsertOpts) error { enfileirados++; return nil }
	s := sessoesFalsas{
		"equipe": {Papel: sessao.Atendente},
		"dono":   {Papel: sessao.Atendente, DonoPlataforma: true},
	}
	h := servidor.New(nil, "teste", RotasLegislacao(s, nil, NovoFundamentador(nil, &modeloFalso{}, Teto{}), enfileirar)...)
	pedir := func(token, metodo, caminho, corpo string) int {
		r := httptest.NewRequestWithContext(t.Context(), metodo, caminho, strings.NewReader(corpo))
		if token != "" {
			r.Header.Set("Cookie", sessao.NomeCookie+"="+token)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w.Code
	}
	for _, c := range [][2]string{{http.MethodGet, "/v1/legislacao/normas"}, {http.MethodPost, "/v1/legislacao/perguntas"}, {http.MethodPost, "/v1/plataforma/legislacao/carga"}} {
		if got := pedir("", c[0], c[1], ""); got != http.StatusUnauthorized {
			t.Errorf("%s %s sem sessão = %d", c[0], c[1], got)
		}
	}
	if got := pedir("equipe", http.MethodPost, "/v1/legislacao/perguntas", `{"pergunta":"ab"}`); got != http.StatusUnprocessableEntity {
		t.Errorf("pergunta curta = %d", got)
	}
	if got := pedir("equipe", http.MethodPost, "/v1/plataforma/legislacao/carga", ""); got != http.StatusNotFound || enfileirados != 0 {
		t.Errorf("carga pela equipe = %d, enfileirados = %d", got, enfileirados)
	}
	if got := pedir("dono", http.MethodPost, "/v1/plataforma/legislacao/carga", ""); got != http.StatusAccepted || enfileirados != 1 {
		t.Errorf("carga pelo dono = %d, enfileirados = %d", got, enfileirados)
	}
}

package producao

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"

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

// Spec 093, item 12: sem artigo no banco, a IA responde pelos sites oficiais; sem IA, o "não encontrei" de hoje.
func TestPerguntar_SemArtigoRespondePelosSitesOficiais(t *testing.T) {
	pool := testebanco.Pool(t)
	normaCarregada(t, pool)
	tenant := novoTenant(t, pool)
	m := &modeloFalso{resposta: ia.Resposta{Texto: "Pelo site oficial.", Citacoes: []ia.Citacao{{URL: "https://www.planalto.gov.br/x", Titulo: "Lei"}}}}
	res, err := NovoFundamentador(pool, m, (&tetoGravado{}).teto()).Perguntar(t.Context(), tenant, "usucapião de navio", "")
	if err != nil || res.EncontrouArtigos || res.Resposta != "Pelo site oficial." || len(res.Fontes) != 1 || m.chamadas != 1 {
		t.Fatalf("res = %+v, err = %v, chamadas = %d", res, err, m.chamadas)
	}
	semChave := &modeloFalso{err: ia.ErrChaveRecusada}
	res, err = NovoFundamentador(pool, semChave, (&tetoGravado{}).teto()).Perguntar(t.Context(), tenant, "usucapião de navio", "")
	if err != nil || res.Resposta != RespostaNaoEncontrei || res.MotivoIA != "" {
		t.Fatalf("sem chave: res = %+v, err = %v", res, err)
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
	for _, c := range [][2]string{{http.MethodGet, "/v1/legislacao/normas"}, {http.MethodGet, "/v1/legislacao/busca?q=dano"}, {http.MethodPost, "/v1/legislacao/perguntas"}, {http.MethodPost, "/v1/plataforma/legislacao/carga"}} {
		if got := pedir("", c[0], c[1], ""); got != http.StatusUnauthorized {
			t.Errorf("%s %s sem sessão = %d", c[0], c[1], got)
		}
	}
	curta := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/v1/legislacao/perguntas", strings.NewReader(`{"pergunta":"ab"}`))
	curta.Header.Set("Cookie", sessao.NomeCookie+"=equipe")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, curta)
	if w.Code != http.StatusUnprocessableEntity || !strings.Contains(w.Body.String(), "Escreva a pergunta com um pouco mais de detalhe.") {
		t.Errorf("pergunta curta = %d, corpo = %s", w.Code, w.Body.String())
	}
	if got := pedir("equipe", http.MethodPost, "/v1/plataforma/legislacao/carga", ""); got != http.StatusNotFound || enfileirados != 0 {
		t.Errorf("carga pela equipe = %d, enfileirados = %d", got, enfileirados)
	}
	if got := pedir("dono", http.MethodPost, "/v1/plataforma/legislacao/carga", ""); got != http.StatusAccepted || enfileirados != 1 {
		t.Errorf("carga pelo dono = %d, enfileirados = %d", got, enfileirados)
	}
}

func TestFatiarCorte_EmCaracteresNaoBytes(t *testing.T) {
	texto := strings.Repeat("ação é", 600) // 3.600 caracteres, mais bytes que isso
	if got := cortar(texto, maxTextoNaIA); utf8.RuneCountInString(got) != 2200 || !utf8.ValidString(got) {
		t.Fatalf("cortado em %d caracteres, válido = %v", utf8.RuneCountInString(got), utf8.ValidString(got))
	}
	pedido := pedidoFundamentacao("pergunta", []ArtigoEncontrado{{Norma: "CC", Numero: "Art. 1", Texto: texto}})
	trecho := strings.Repeat("ação é", 367)[:len(cortar(texto, maxTextoNaIA))]
	if msg := pedido.Mensagens[0].Texto; !strings.Contains(msg, trecho+"\n") || strings.Contains(msg, trecho+"a") {
		t.Fatal("artigo não foi cortado em 2.200 caracteres no pedido à IA")
	}
}

// Spec 115, item 12b: o vetor é feito por um serviço de fora, então a pergunta vai tarjada também para ele; a busca por palavra, que
// é no nosso banco, segue com a pergunta inteira.
func TestPerguntar_VetorSemDadoDoCliente(t *testing.T) {
	pool := testebanco.Pool(t)
	normaCarregada(t, pool)
	emb := &embedderFalso{}
	res, err := NovoFundamentador(pool, &modeloFalso{resposta: ia.Resposta{Texto: "ok"}}, (&tetoGravado{}).teto()).Embedando(emb).
		Tarjando(comNomes("Quitéria Quixaba")).Perguntar(t.Context(), novoTenant(t, pool), "quiteria quixaba, CPF 529.982.247-25, precisa reparar o dano?", "")
	if err != nil || len(res.Artigos) == 0 {
		t.Fatalf("artigos = %d, err = %v", len(res.Artigos), err)
	}
	if v := strings.Join(emb.vistos, "|"); len(emb.vistos) != 1 || !strings.Contains(v, "reparar o dano") || strings.Contains(v, "quixaba") || strings.Contains(v, "529") {
		t.Errorf("foi para o serviço de vetores: %q", v)
	}
}

func TestPerguntar_NoMaximoOitoArtigos(t *testing.T) {
	pool := testebanco.Pool(t)
	id := normaCarregada(t, pool)
	var artigos []Artigo
	for i := range 12 {
		artigos = append(artigos, Artigo{Numero: fmt.Sprintf("Art. %d", i+1), Ordem: int32(i),
			Texto: "Quem causar dano a outrem fica obrigado a reparar o prejuízo, caso " + strconv.Itoa(i)})
	}
	if err := GravarNorma(t.Context(), pool, id, artigos); err != nil {
		t.Fatal(err)
	}
	res, err := NovoFundamentador(pool, &modeloFalso{resposta: ia.Resposta{Texto: "ok"}}, (&tetoGravado{}).teto()).
		Perguntar(t.Context(), novoTenant(t, pool), "dano a outrem reparar prejuízo", "")
	if err != nil || len(res.Artigos) == 0 || len(res.Artigos) > maxArtigos {
		t.Fatalf("artigos = %d, err = %v", len(res.Artigos), err)
	}
}

type transporteContado struct{ pedidos int }

// RoundTrip recusa como o Planalto: derruba a conexão de quem não se apresenta com Mozilla/5.0.
func (c *transporteContado) RoundTrip(r *http.Request) (*http.Response, error) {
	c.pedidos++
	if !strings.HasPrefix(r.UserAgent(), "Mozilla/5.0 (") {
		return nil, errors.New("connection reset by peer")
	}
	return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(paginaDaLei))}, nil
}

func TestCarregarLegislacao_JaCarregadaNaoBaixa(t *testing.T) {
	pool := testebanco.Pool(t)
	if _, err := pool.Exec(t.Context(), `UPDATE normas_legislacao SET carregada_em = now()`); err != nil {
		t.Fatal(err)
	}
	contador := &transporteContado{}
	if err := CarregarLegislacao(t.Context(), pool, Fonte{Client: &http.Client{Transport: contador}}, nil, false); err != nil {
		t.Fatal(err)
	}
	if contador.pedidos != 0 {
		t.Fatalf("baixou %d normas já carregadas", contador.pedidos)
	}
	if _, err := pool.Exec(t.Context(), `UPDATE normas_legislacao SET carregada_em = NULL WHERE apelido = 'Código Civil'`); err != nil {
		t.Fatal(err)
	}
	if err := CarregarLegislacao(t.Context(), pool, Fonte{Client: &http.Client{Transport: contador}}, nil, false); err != nil {
		t.Fatal(err)
	}
	if contador.pedidos != 1 {
		t.Fatalf("baixou %d, queria só a norma que falta", contador.pedidos)
	}
}

func TestFatiarRedirecionamento_SoNoPlanalto(t *testing.T) {
	c := ClientePlanalto()
	fora, _ := http.NewRequestWithContext(t.Context(), http.MethodGet, "https://exemplo.com/lei", nil)
	dentro, _ := http.NewRequestWithContext(t.Context(), http.MethodGet, "https://www.planalto.gov.br/ccivil_03/leis/l1.htm", nil)
	if c.CheckRedirect(fora, nil) == nil || c.CheckRedirect(dentro, nil) != nil {
		t.Fatal("redirecionamento fora do planalto aceito, ou dentro recusado")
	}
}

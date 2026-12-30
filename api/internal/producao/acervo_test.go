package producao

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/plataforma/embedding"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/api/internal/producao/internal/db"
)

// Spec 054: embedding por artigo sem repetir, carga sem chave, falha que não apaga, busca híbrida e o evento.

// embedderFalso põe o texto com "dano" num eixo e o resto no outro: o vetor acha "prejuízo" sem a palavra.
type embedderFalso struct {
	textos int
	vistos []string
	err    error
}

func (e *embedderFalso) Embedar(_ context.Context, textos []string) (embedding.Resultado, error) {
	if e.err != nil {
		return embedding.Resultado{}, e.err
	}
	e.textos += len(textos)
	e.vistos = append(e.vistos, textos...)
	r := embedding.Resultado{}
	for _, t := range textos {
		v := make([]float32, 1536)
		if strings.Contains(t, "dano") || strings.Contains(t, "prejuízo") {
			v[0] = 1
		} else {
			v[1] = 1
		}
		r.Vetores = append(r.Vetores, v)
	}
	return r, nil
}

func normaPorApelido(t *testing.T, pool *pgxpool.Pool, apelido string) pgtype.UUID {
	t.Helper()
	var id pgtype.UUID
	if err := pool.QueryRow(t.Context(), `SELECT id FROM normas_legislacao WHERE apelido = $1`, apelido).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

func TestEmbedarNorma_UmPorArtigoSemRepetirTextoIgual(t *testing.T) {
	pool := testebanco.Pool(t)
	id := normaCarregada(t, pool)
	emb := &embedderFalso{}
	if err := EmbedarNorma(t.Context(), pool, emb, id); err != nil {
		t.Fatal(err)
	}
	if emb.textos != 2 {
		t.Fatalf("embedou %d textos, queria 2 artigos", emb.textos)
	}
	if err := GravarNorma(t.Context(), pool, id, FatiarArtigos(LimparHTML(paginaDaLei))); err != nil {
		t.Fatal(err)
	}
	if err := EmbedarNorma(t.Context(), pool, emb, id); err != nil {
		t.Fatal(err)
	}
	if emb.textos != 2 {
		t.Fatalf("texto igual embedado de novo: %d", emb.textos)
	}
}

func TestCarregar_SemChaveGravaSemEmbeddingEAvisa(t *testing.T) {
	pool := testebanco.Pool(t)
	if _, err := pool.Exec(t.Context(), `UPDATE normas_legislacao SET carregada_em = now() WHERE apelido <> 'Código Civil'`); err != nil {
		t.Fatal(err)
	}
	// A tabela é da plataforma (sem tenant): outro teste pode ter carregado e embedado o Código Civil antes
	// (ex.: TestEmbedarNorma_UmPorArtigoSemRepetirTextoIgual, via normaCarregada); sem o reset do carregada_em,
	// o CarregarLegislacao abaixo pula a norma por já achar ela carregada, e o teste vê 0 artigos.
	if _, err := pool.Exec(t.Context(), `UPDATE normas_legislacao SET carregada_em = NULL WHERE apelido = 'Código Civil'`); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(t.Context(), `DELETE FROM artigos_legislacao WHERE norma_id = (SELECT id FROM normas_legislacao WHERE apelido = 'Código Civil')`); err != nil {
		t.Fatal(err)
	}
	if err := CarregarLegislacao(t.Context(), pool, Fonte{Client: &http.Client{Transport: &transporteContado{}}}, nil, false); err != nil {
		t.Fatal(err)
	}
	id := normaPorApelido(t, pool, "Código Civil")
	var artigos, comVetor int
	var aviso pgtype.Text
	err := pool.QueryRow(t.Context(), `SELECT count(*), count(embedding), (SELECT erro_carga FROM normas_legislacao WHERE id = $1)
		FROM artigos_legislacao WHERE norma_id = $1`, id).Scan(&artigos, &comVetor, &aviso)
	if err != nil {
		t.Fatal(err)
	}
	if artigos != 2 || comVetor != 0 || aviso.String != AvisoSemChaveEmbedding {
		t.Fatalf("artigos=%d com vetor=%d aviso=%q", artigos, comVetor, aviso.String)
	}
	achados, err := NovoAcervo(pool, nil).Buscar(t.Context(), "reparar o dano", "", 5)
	if err != nil || len(achados) == 0 {
		t.Fatalf("sem chave a busca por palavra deveria achar: %v %v", achados, err)
	}
}

func TestCarregar_FonteFalhaMantemArtigosEGuardaErro(t *testing.T) {
	pool := testebanco.Pool(t)
	id := normaCarregada(t, pool)
	n := db.NormasParaCarregarRow{ID: id, Apelido: "Código Civil", UrlFonte: "https://www.planalto.gov.br/ccivil_03/leis/2002/l10406compilada.htm"}
	falha := Fonte{Client: &http.Client{Transport: transporteFalho{}}}
	if err := carregarNorma(t.Context(), pool, falha, &embedderFalso{}, n, true); err == nil {
		t.Fatal("fonte fora devia falhar")
	}
	var artigos int
	var erro pgtype.Text
	if err := pool.QueryRow(t.Context(), `SELECT artigos_count, erro_carga FROM normas_legislacao WHERE id = $1`, id).Scan(&artigos, &erro); err != nil {
		t.Fatal(err)
	}
	if artigos != 2 || !erro.Valid {
		t.Fatalf("artigos=%d erro=%v: a carga anterior devia ficar e o erro ir ao painel", artigos, erro)
	}
}

func TestAcervo_HibridaAchaPorSentidoECitaFonte(t *testing.T) {
	pool := testebanco.Pool(t)
	id := normaCarregada(t, pool)
	emb := &embedderFalso{}
	if err := EmbedarNorma(t.Context(), pool, emb, id); err != nil {
		t.Fatal(err)
	}
	// "prejuízo" não está em nenhum artigo; só o vetor acha.
	achados, err := NovoAcervo(pool, emb).Buscar(t.Context(), "prejuízo", "", 5)
	if err != nil || len(achados) == 0 {
		t.Fatalf("achados=%v err=%v", achados, err)
	}
	if achados[0].Norma != "Código Civil" || !strings.HasPrefix(achados[0].URLFonte, "https://www.planalto.gov.br/") {
		t.Fatalf("primeiro = %+v", achados[0])
	}
}

func TestAcervo_ConsultarPublicaEventoSemPergunta(t *testing.T) {
	pool := testebanco.Pool(t)
	normaCarregada(t, pool)
	tenant := novoTenant(t, pool)
	if _, err := NovoAcervo(pool, nil).Consultar(t.Context(), tenant, "reparar o dano", "", 5, false); err != nil {
		t.Fatal(err)
	}
	if _, err := NovoAcervo(pool, nil).Consultar(t.Context(), tenant, "reparar o dano", "", 5, true); err != nil {
		t.Fatal(err)
	}
	var total int
	var dados string
	err := pool.QueryRow(t.Context(), `SELECT count(*), max(dados::text) FROM eventos WHERE tenant_id = $1 AND nome = $2`,
		tenant, EventoConsultada).Scan(&total, &dados)
	if err != nil {
		t.Fatal(err)
	}
	if total != 1 || strings.Contains(dados, "dano") || !strings.Contains(dados, `"resultado": "achou"`) {
		t.Fatalf("eventos=%d dados=%s (o ensaio não publica; a pergunta não entra)", total, dados)
	}
}

type transporteFalho struct{}

func (transporteFalho) RoundTrip(*http.Request) (*http.Response, error) {
	return nil, context.DeadlineExceeded
}

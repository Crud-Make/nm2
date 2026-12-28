package conhecimento

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/embedding"
)

func (c canal) consultar(t *testing.T, segredo, pergunta string) (int, []string) {
	t.Helper()
	w := c.pedir(t, segredo, http.MethodPost, "/v1/conhecimento/canal/servico/consulta", map[string]any{"pergunta": pergunta})
	var res struct{ Trechos []TrechoCanal }
	_ = json.Unmarshal(w.Body.Bytes(), &res)
	var fontes []string
	for _, x := range res.Trechos {
		fontes = append(fontes, x.Fonte)
	}
	slices.Sort(fontes)
	return w.Code, slices.Compact(fontes)
}

func (c canal) indexar(t *testing.T, b BaseCanal) pgtype.UUID {
	t.Helper()
	id := uuidDe(t, b.FonteID)
	if err := c.s.Indexar(t.Context(), c.a.TenantID, id); err != nil {
		t.Fatal(err)
	}
	return id
}

// Item 3: o canal só aperta. As marcas postas na tela ficam no reenvio, na versão nova e na base que volta de arquivada.
func TestCanalNaoSoltaOAcesso(t *testing.T) {
	c := novoCanal(t)
	ctx, tenant := t.Context(), c.a.TenantID
	b := c.enviar(t, c.segA, "honorarios", envio("Honorários", textoHonorarios), http.StatusOK)
	fonte := uuidDe(t, b.FonteID)
	conferir := func(onde, id string, quer ...string) {
		t.Helper()
		f, err := lerFonte(ctx, c.pool, tenant, uuidDe(t, id))
		if err != nil || !f.RestritaDirecao || !slices.Equal(f.Areas, quer) {
			t.Fatalf("%s: restrita=%v areas=%v (%v), quero restrita e %v", onde, f.RestritaDirecao, f.Areas, err, quer)
		}
	}
	if _, err := c.s.MarcarRestrita(ctx, tenant, fonte, true); err != nil {
		t.Fatal(err)
	}
	if _, err := c.s.MarcarAreas(ctx, tenant, fonte, []string{"financeiro", "juridico"}); err != nil {
		t.Fatal(err)
	}
	if r := c.enviar(t, c.segA, "honorarios", envio("Honorários", textoHonorarios), http.StatusOK); *r.Alterada {
		t.Fatalf("reenvio sem marcas = %+v, quero alterada false", r)
	}
	conferir("reenvio sem marcas", b.FonteID, "financeiro", "juridico")
	outra := envio("Honorários", textoHonorarios)
	outra["areas"] = []string{"comercial"}
	c.enviar(t, c.segA, "honorarios", outra, http.StatusOK)
	conferir("área de fora", b.FonteID, "financeiro", "juridico")
	outra["areas"] = []string{"financeiro"}
	if r := c.enviar(t, c.segA, "honorarios", outra, http.StatusOK); !*r.Alterada {
		t.Fatalf("menos áreas = %+v, quero alterada true", r)
	}
	conferir("menos áreas", b.FonteID, "financeiro")
	c.enviar(t, c.segA, "honorarios", envio("Honorários", "texto novo"), http.StatusOK)
	conferir("versão nova", b.FonteID, "financeiro")
	if err := c.s.Arquivar(ctx, tenant, fonte); err != nil {
		t.Fatal(err)
	}
	volta := c.enviar(t, c.segA, "honorarios", envio("Honorários", textoHonorarios), http.StatusOK)
	if volta.FonteID == b.FonteID {
		t.Fatal("a base arquivada voltou na mesma fonte")
	}
	conferir("de volta de arquivada", volta.FonteID, "financeiro")
}

// Item 7: a conferência só traz base do canal, do próprio escritório e aberta à equipe, também com o provedor fora.
func TestCanalConsultaNaoVaza(t *testing.T) {
	c := novoCanal(t)
	c.indexada(t, c.a, "Fora do canal", tipoDocumento, textoHonorarios+" Fora.")
	c.indexar(t, c.enviar(t, c.segA, "aberta", envio("Aberta", textoHonorarios), http.StatusOK))
	restrita := envio("Só direção", textoHonorarios+" Direção.")
	restrita["restritaDirecao"] = true
	c.indexar(t, c.enviar(t, c.segA, "direcao", restrita, http.StatusOK))
	comArea := envio("Do financeiro", textoHonorarios+" Financeiro.")
	comArea["areas"] = []string{"financeiro"}
	c.indexar(t, c.enviar(t, c.segA, "financeiro", comArea, http.StatusOK))
	for nome, falha := range map[string]error{"provedor no ar": nil, "provedor fora": embedding.ErrIndisponivel} {
		c.falso.err = falha
		if st, fontes := c.consultar(t, c.segA, "honorários"); st != http.StatusOK || !slices.Equal(fontes, []string{"Aberta"}) {
			t.Errorf("%s: consulta do A = %d %v, quero só Aberta", nome, st, fontes)
		}
		if _, fontes := c.consultar(t, c.segB, "honorários"); len(fontes) != 0 {
			t.Errorf("%s: o B recuperou %v do A", nome, fontes)
		}
	}
}

// Item 9 e decisão 037: segredo, texto e pergunta não vão para o log; segredo e hash da chave não voltam nas respostas.
func TestCanalLogERespostaSemSegredo(t *testing.T) {
	var log, respostas bytes.Buffer
	antigo := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(&log, nil)))
	t.Cleanup(func() { slog.SetDefault(antigo) })
	c := novoCanal(t)
	errado := envio("Honorários", textoHonorarios)
	errado["sha256"] = hashDe([]byte("outro"))
	const servico = "/v1/conhecimento/canal/servico"
	for _, p := range []struct {
		metodo, caminho string
		corpo           any
	}{
		{http.MethodPut, "/bases/honorarios", errado},
		{http.MethodPut, "/bases/honorarios", envio("Honorários", textoHonorarios)},
		{http.MethodGet, "/bases", nil},
		{http.MethodPost, "/consulta", map[string]any{"pergunta": "honorários do sigilo"}},
		{http.MethodDelete, "/bases/honorarios", nil},
	} {
		respostas.Write(c.pedir(t, c.segA, p.metodo, servico+p.caminho, p.corpo).Body.Bytes())
	}
	chaves, err := c.s.ListarChavesCanal(t.Context(), c.a.TenantID)
	if err != nil {
		t.Fatal(err)
	}
	_ = json.NewEncoder(&respostas).Encode(chaves)
	for _, proibido := range []string{c.segA, strings.TrimPrefix(c.segA, prefixoCanal), "500 reais", "sigilo"} {
		if strings.Contains(log.String(), proibido) || strings.Contains(respostas.String(), proibido) {
			t.Errorf("%q saiu no log ou na resposta", proibido)
		}
	}
	if n := strings.Count(log.String(), `"token_id":"`+c.chaveIDA.ID+`"`); n != 5 {
		t.Errorf("chamadas logadas com o id da chave = %d, quero 5: %s", n, log.String())
	}
}

// Item 3: envios simultâneos da mesma base deixam uma fonte e um job.
func TestCanalEnvioSimultaneo(t *testing.T) {
	c := novoCanal(t)
	var g sync.WaitGroup
	for range 5 {
		g.Go(func() {
			if w := c.pedir(t, c.segA, http.MethodPut, "/v1/conhecimento/canal/servico/bases/fundador", envio("Fundador", textoHonorarios)); w.Code != http.StatusOK {
				t.Errorf("envio simultâneo = %d %s", w.Code, w.Body)
			}
		})
	}
	g.Wait()
	var fontes, jobs int
	if err := c.pool.QueryRow(t.Context(), `SELECT count(*), (SELECT count(*) FROM river_job WHERE args->>'tenant_id' = $1::uuid::text)
		FROM fontes_conhecimento WHERE tenant_id = $1::uuid`, c.a.TenantID).Scan(&fontes, &jobs); err != nil || fontes != 1 || jobs != 1 {
		t.Fatalf("fontes = %d, jobs = %d (%v), quero 1 e 1", fontes, jobs, err)
	}
}

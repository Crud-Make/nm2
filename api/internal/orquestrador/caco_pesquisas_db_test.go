package orquestrador

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/minutas"
	"github.com/Crud-Make/nm2/api/internal/orquestrador/pesquisas"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia/iateste"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// doDocumento grava uma pesquisa feita fora do chat; pessoa inválida é a que o agente pediu.
func (a ambienteInterno) doDocumento(t *testing.T, e equipeInterna, origem string, pessoa pgtype.UUID, quando string) {
	t.Helper()
	if _, err := a.pool.Exec(t.Context(), `INSERT INTO pesquisas_web_documentos (tenant_id, usuario_id, origem, onde, termos, resultado, custo_centavos, criada_em)
		VALUES ($1, $2, $3, 'teste', '{"prazo [CPF_0001]"}', 'ok', 1.5, `+quando+`)`, e.tenant, pessoa, origem); err != nil {
		t.Fatal(err)
	}
}

// Item 12b: com o registro em volta do modelo, a do chat continua com uma linha só, a dela.
func TestPesquisas_ADoChatNaoDuplica(t *testing.T) {
	a := novoInterno(t, iateste.Passo{Resposta: ia.Resposta{Texto: "É R$ 8.157,41.", Citacoes: []ia.Citacao{{URL: paginaTeto, Titulo: "Teto"}}}})
	e := a.equipe(t)
	p := a.pedidosNovos(t, e, 1)[0]
	n := a.n.navegador()
	n.modelo = pesquisas.Registrar(n.modelo, a.pool, func(context.Context, pgtype.UUID, []string) ([]string, error) { return nil, nil })
	if ok, err := n.reservarPesquisa(t.Context(), p, "teto do INSS"); !ok || err != nil {
		t.Fatal(ok, err)
	}
	n.chamarInternet(t.Context(), p, "teto do INSS", false)
	itens, err := pesquisas.Listar(t.Context(), a.pool, a.n.pessoas.Donos.Nomes, e.tenant)
	if err != nil || len(itens) != 1 || itens[0].Origem != "chat" || itens[0].Resultado != internetOK {
		t.Errorf("lista = %+v, %v; quer só a do chat", itens, err)
	}
}

// Spec 115, itens 11 e 12b: só a direção do próprio escritório vê, da mais nova para a mais antiga, as do chat e as dos documentos
// juntas, com o tema, os termos ou o motivo.
func TestPesquisas_SoADirecaoDoEscritorioVe(t *testing.T) {
	a := novoInterno(t)
	e, outro := a.equipe(t), a.equipe(t)
	a.encher(t, e, 100, "now() - interval '1 day'")
	ps := a.pedidosNovos(t, e, 2)
	if ok, err := a.n.navegador().reservarPesquisa(t.Context(), ps[0], "teto do INSS"); !ok || err != nil {
		t.Fatal(ok, err)
	}
	a.n.navegador().recusar(t.Context(), ps[1], motivoFalha, nil)
	a.doDocumento(t, e, "minutonm", pgtype.UUID{}, "now() + interval '1 minute'")
	a.doDocumento(t, e, "producao", e.usuario, "now() - interval '1 hour'")
	h := pesquisas.Rotas(validadorDeTeste{
		"admin":  {TenantID: e.tenant, UsuarioID: e.outro, Papel: sessao.Admin},
		"atende": {TenantID: e.tenant, UsuarioID: e.usuario, Papel: sessao.Atendente},
		"gere":   {TenantID: e.tenant, UsuarioID: e.usuario, Papel: sessao.Gestor},
		"alheio": {TenantID: outro.tenant, UsuarioID: outro.usuario, Papel: sessao.Admin},
	}, a.pool, a.n.pessoas.Donos.Nomes)[0].Handler
	listar := func(token string) (int, []pesquisas.Pesquisa) {
		r := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/v1/caco/pesquisas", nil)
		if token != "" {
			r.AddCookie(&http.Cookie{Name: sessao.NomeCookie, Value: token, Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode})
		}
		w := httptest.NewRecorder()
		h(w, r)
		var corpo struct{ Itens []pesquisas.Pesquisa }
		if w.Code == http.StatusOK && json.Unmarshal(w.Body.Bytes(), &corpo) != nil {
			t.Fatal(w.Body)
		}
		return w.Code, corpo.Itens
	}
	for token, quer := range map[string]int{"": http.StatusUnauthorized, "atende": http.StatusForbidden, "gere": http.StatusForbidden} {
		if c, _ := listar(token); c != quer {
			t.Errorf("%q: %d, quer %d", token, c, quer)
		}
	}
	if c, itens := listar("alheio"); c != http.StatusOK || itens == nil || len(itens) != 0 {
		t.Errorf("outro escritório: %d %+v, quer 200 e lista vazia", c, itens)
	}
	c, itens := listar("admin")
	if c != http.StatusOK || len(itens) != 100 {
		t.Fatalf("admin: %d, %d itens", c, len(itens))
	}
	doAgente, recusada, saiu, daPessoa, antiga := itens[0], itens[1], itens[2], itens[3], itens[4]
	if doAgente.Origem != "minutonm" || doAgente.Quem != "Agente de IA" || !slices.Equal(doAgente.Termos, []string{"prazo [CPF_0001]"}) || doAgente.Tema != "" {
		t.Errorf("a do MinutoNM = %+v", doAgente)
	}
	if daPessoa.Origem != "producao" || daPessoa.Quem != "Bia" || daPessoa.Resultado != pesquisas.OK || daPessoa.CustoCentavos != 1.5 {
		t.Errorf("a da Produção = %+v", daPessoa)
	}
	if recusada.Origem != "chat" || saiu.Origem != "chat" || antiga.Origem != "chat" || saiu.Termos != nil {
		t.Errorf("as do chat = %+v, %+v, %+v", recusada, saiu, antiga)
	}
	if recusada.ID != ps[1].ID.String() || recusada.Resultado != internetRecusada || recusada.Motivo != motivoFalha || recusada.Tema != "" || recusada.Quem != "Bia" {
		t.Errorf("recusada = %+v", recusada)
	}
	if saiu.ID != ps[0].ID.String() || saiu.Tema != "teto do INSS" || saiu.Motivo != "" || saiu.Fontes == nil {
		t.Errorf("saiu = %+v", saiu)
	}
	if slices.ContainsFunc(itens, func(p pesquisas.Pesquisa) bool { return p.CriadaEm.IsZero() }) {
		t.Error("pesquisa sem data")
	}
}

// Spec 116, item 14: a consulta a tribunal e a lei entra na mesma lista, em ordem, com onde, o que saiu, o tempo e o resultado dela; a
// negada e as outras ferramentas, por mais que sejam, ficam de fora.
func TestPesquisas_AsDeTribunalNaMesmaLista(t *testing.T) {
	a := novoInterno(t)
	e, outro := a.equipe(t), a.equipe(t)
	gravar := GravarRegistro(a.pool)
	ctx := equipe.ComRegistro(t.Context(), func(ctx context.Context, r equipe.Registro) { gravar(ctx, quem(e.tenant, e.usuario), r) })
	encerrada, encerrar := context.WithCancel(ctx)
	encerrar()
	julgados := func(tribunal string, vazia bool) equipe.Envio {
		return equipe.Envio{Ferramenta: "jurisprudencia_buscar_jurisprudencia_" + tribunal, Argumentos: map[string]any{"query": "atraso voo"}, DurMs: new(int64(1200)), Vazia: vazia}
	}
	equipe.AnotarEnvio(ctx, "buscar_jurisprudencia", julgados("stj", false), nil)
	a.doDocumento(t, e, "producao", e.usuario, "clock_timestamp()")
	equipe.AnotarEnvio(ctx, "buscar_jurisprudencia", julgados("tst", true), nil)
	equipe.AnotarEnvio(ctx, "buscar_repercussao_geral", equipe.Envio{Ferramenta: "jurisprudencia_buscar_repercussao_geral", Argumentos: map[string]any{"tema": 1234},
		DurMs: new(int64(15000))}, context.DeadlineExceeded)
	equipe.Anotar(ctx, equipe.Registro{Ferramenta: "buscar_informativos", Resultado: equipe.ResultadoRecusada, Motivo: minutas.TemaSemAssunto})
	equipe.AnotarEnvio(encerrada, "buscar_jurisprudencia", julgados("stf", false), context.Canceled)
	equipe.AnotarEnvio(ctx, "ler_artigo", equipe.Envio{Ferramenta: "ler_artigo", Argumentos: map[string]any{"norma": "CLT", "artigo": "482"}, DurMs: new(int64(90))}, nil)
	equipe.Anotar(ctx, equipe.Registro{Ferramenta: "buscar_sumulas", Resultado: equipe.ResultadoOk, Itens: 1,
		Parametros: json.RawMessage(`{"ferramenta":"jurisprudencia_buscar_sumulas","argumentos":{"query":"` + strings.Repeat("ã", 210) + `"}}`)}) // de antes do durMs
	equipe.Negar(ctx, "buscar_jurisprudencia", equipe.MotivoNivelBloqueado, nil)
	if _, err := a.pool.Exec(t.Context(), `INSERT INTO consultas_agente_interno (tenant_id, usuario_id, ferramenta, resultado, itens)
		SELECT $1, $2, 'consultar_acervo', 'ok', 1 FROM generate_series(1, 150)`, e.tenant, e.usuario); err != nil {
		t.Fatal(err)
	}

	itens, err := pesquisas.Listar(t.Context(), a.pool, a.n.pessoas.Donos.Nomes, e.tenant)
	if err != nil {
		t.Fatal(err)
	}
	var veio []string
	for _, p := range itens {
		if p.Quem != "Bia" || p.Origem == "tribunal" && (p.CustoCentavos != 0 || p.Buscas != 0 || p.Fontes == nil || p.ID == "") {
			t.Errorf("linha = %+v", p)
		}
		veio = append(veio, strings.Join([]string{p.Origem, p.Onde, p.Tema, p.Resultado, p.Motivo, strconv.FormatInt(p.DurMs, 10)}, "|"))
	}
	quer := []string{
		"tribunal|súmulas|" + strings.Repeat("ã", 200) + "|ok||0",
		"tribunal|leis|CLT, art. 482|ok||90",
		"tribunal|acórdãos do STF|atraso voo|iniciada||1200",
		"tribunal|informativos||recusada|sem_assunto|0",
		"tribunal|repercussão geral do STF|tema 1234|falhou||15000",
		"tribunal|acórdãos do TST|atraso voo|sem_fonte||1200",
		"producao|||ok||0",
		"tribunal|acórdãos do STJ|atraso voo|ok||1200",
	}
	if !slices.Equal(veio, quer) {
		t.Errorf("lista:\n%s\nquer:\n%s", strings.Join(veio, "\n"), strings.Join(quer, "\n"))
	}
	if itens, err := pesquisas.Listar(t.Context(), a.pool, a.n.pessoas.Donos.Nomes, outro.tenant); err != nil || len(itens) != 0 {
		t.Errorf("outro escritório vê %+v, %v", itens, err)
	}
}

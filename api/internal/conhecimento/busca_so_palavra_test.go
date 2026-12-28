package conhecimento

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente"
	"github.com/Crud-Make/nm2/api/internal/plataforma/embedding"
	"github.com/Crud-Make/nm2/api/internal/plataforma/servidor"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

// falhasDoProvedor: as duas falhas que caem na busca por palavra (spec 022, cenário 20) e o erro que volta sem trecho.
var falhasDoProvedor = map[string]struct{ provedor, quer error }{
	"sem chave ou crédito": {fmt.Errorf("%w: status 429 insufficient_quota", embedding.ErrSemChave), ErrSemChave},
	"fora do ar":           {fmt.Errorf("%w: status 500", embedding.ErrIndisponivel), errProvedorFora},
}

// Provedor fora: volta o trecho por palavra do próprio escritório, sem nota; a consulta é gravada e o aviso sai sem a pergunta.
func TestBuscar_ProvedorForaSoPorPalavra(t *testing.T) {
	for nome, f := range falhasDoProvedor {
		t.Run(nome, func(t *testing.T) {
			b := novaBase(t)
			ctx, tenant := t.Context(), b.a.TenantID
			b.indexada(t, b.a, "FAQ do A", tipoFAQ, faqHonorarios)
			b.indexada(t, b.b, "Só do B", tipoDocumento, "Honorários e periculosidade do B.")
			b.falso.err = f.provedor
			var log bytes.Buffer
			antigo := slog.Default()
			slog.SetDefault(slog.New(slog.NewJSONHandler(&log, nil)))
			t.Cleanup(func() { slog.SetDefault(antigo) })
			r, err := b.s.Buscar(ctx, tenant, "", "e os honorários?", 5, false)
			if err != nil || !r.SoPorPalavra || r.MelhorNota != nil || len(r.Itens) != 1 || r.Itens[0].Fonte != "FAQ do A" || r.Itens[0].Nota != 0 {
				t.Fatalf("resultado = %+v (%v)", r, err)
			}
			if !strings.Contains(log.String(), `"level":"WARN"`) || !strings.Contains(log.String(), tenant.String()) ||
				strings.Contains(log.String(), "e os honor") {
				t.Errorf("log = %s", log.String())
			}
			conferirConsultaSemNota(t, b, tenant)
			// a palavra só existe no material do B: para o A é falha do provedor, nunca lista vazia nem trecho do B
			if r, err := b.s.Buscar(ctx, tenant, "", "periculosidade", 5, false); !errors.Is(err, f.quer) || len(r.Itens) != 0 {
				t.Errorf("sem trecho = %+v (%v), quero %v", r, err, f.quer)
			}
		})
	}
}

// conferirConsultaSemNota: a busca degradada grava a consulta com a fonte e sem melhor nota, e publica o evento.
func conferirConsultaSemNota(t *testing.T, b base, tenant pgtype.UUID) {
	t.Helper()
	var gravadas int
	if err := b.pool.QueryRow(t.Context(), `SELECT count(*) FROM consultas_conhecimento WHERE tenant_id = $1 AND acertos = 1
		AND melhor_nota IS NULL AND cardinality(fonte_ids) = 1`, tenant).Scan(&gravadas); err != nil || gravadas != 1 {
		t.Errorf("consultas gravadas = %d (%v)", gravadas, err)
	}
	if n := testebanco.Eventos(t, b.pool, tenant, EventoConsultado); n != 1 {
		t.Errorf("eventos = %d, quero 1", n)
	}
}

// Os filtros de acesso valem iguais sem o provedor: interna, vínculo com o agente, direção, área, arquivada e cliente.
func TestBuscar_ProvedorForaMesmosFiltros(t *testing.T) {
	b := novaBase(t)
	ctx, tenant := t.Context(), b.a.TenantID
	ids := map[string]pgtype.UUID{}
	for _, nome := range []string{"Livre", "Solta", "Interna", "Restrita", "Do financeiro", "Arquivada"} {
		ids[nome] = b.indexada(t, b.a, nome, tipoDocumento, "Rotina da equipe: "+nome+".")
	}
	if _, err := b.s.MarcarRestrita(ctx, tenant, ids["Restrita"], true); err != nil {
		t.Fatal(err)
	}
	if _, err := b.s.MarcarAreas(ctx, tenant, ids["Do financeiro"], []string{"financeiro"}); err != nil {
		t.Fatal(err)
	}
	vinculadas := []pgtype.UUID{ids["Livre"], ids["Interna"], ids["Restrita"], ids["Do financeiro"]}
	if err := b.s.DefinirFontesDoAgente(ctx, tenant, agente.PapelAtendimento, vinculadas); err != nil {
		t.Fatal(err)
	}
	if _, err := b.pool.Exec(ctx, "UPDATE fontes_conhecimento SET interno = true WHERE id = $1", ids["Interna"]); err != nil {
		t.Fatal(err)
	}
	if err := b.s.Arquivar(ctx, tenant, ids["Arquivada"]); err != nil {
		t.Fatal(err)
	}
	b.falso.err = embedding.ErrIndisponivel
	casos := []struct {
		nome, papel string
		ctx         context.Context
		quer        []string
	}{
		{"equipe sem área", "", ctx, []string{"Interna", "Livre", "Solta"}},
		{"financeiro", "", ComAreas(ctx, []string{"financeiro"}), []string{"Do financeiro", "Interna", "Livre", "Solta"}},
		{"direção", "", ComDirecao(ctx), []string{"Do financeiro", "Interna", "Livre", "Restrita", "Solta"}},
		{"atendimento", agente.PapelAtendimento, ComAreas(ctx, []string{"financeiro"}), []string{"Livre"}},
	}
	for _, c := range casos {
		r, err := b.s.Buscar(c.ctx, tenant, c.papel, "rotina da equipe", 10, true)
		var fontes []string
		for _, i := range r.Itens {
			fontes = append(fontes, i.Fonte)
		}
		slices.Sort(fontes)
		if err != nil || !r.SoPorPalavra || !slices.Equal(fontes, c.quer) {
			t.Errorf("%s: fontes = %v (%v), quero %v", c.nome, fontes, err, c.quer)
		}
	}
	outroCliente := pgtype.UUID{Bytes: [16]byte{1}, Valid: true}
	if r, err := b.s.BuscarDoCliente(ctx, tenant, outroCliente, "", "rotina da equipe", 10, true); !errors.Is(err, errProvedorFora) {
		t.Errorf("filtro de cliente: %+v (%v)", r, err)
	}
}

// O chat do Caco busca com documentos: sem vetor não amplia, mas devolve os trechos por palavra sem erro.
func TestBuscarComDocumentos_ProvedorFora(t *testing.T) {
	b := novaBase(t)
	b.indexada(t, b.a, "Equipe.md", tipoDocumento, manualDaEquipe(14))
	b.falso.err = embedding.ErrSemChave
	r, err := b.s.BuscarComDocumentos(t.Context(), b.a.TenantID, pgtype.UUID{}, perguntaAmpla, 8)
	if err != nil || !r.SoPorPalavra || len(r.Itens) == 0 || len(r.Itens) > 8 {
		t.Fatalf("itens = %d, soPorPalavra = %v (%v)", len(r.Itens), r.SoPorPalavra, err)
	}
}

// Na rota: 200 com soPorPalavra só quando degradou, 503 sem trecho, 401 sem sessão.
func TestBuscaHTTP_ProvedorFora(t *testing.T) {
	b := novaBase(t)
	b.indexada(t, b.a, "FAQ do A", tipoFAQ, faqHonorarios)
	h := servidor.New(nil, "dev", b.s.Rotas(sessoesFalsas{"adm": b.a})...)
	pedir := func(cookie, pergunta string) (int, map[string]any) {
		req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/v1/conhecimento/busca", strings.NewReader(`{"pergunta":"`+pergunta+`"}`))
		req.Header.Set("Content-Type", "application/json")
		if cookie != "" {
			req.AddCookie(&http.Cookie{Name: sessao.NomeCookie, Value: cookie, Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode})
		}
		resp := httptest.NewRecorder()
		h.ServeHTTP(resp, req)
		var corpo map[string]any
		if err := json.Unmarshal(resp.Body.Bytes(), &corpo); err != nil {
			t.Fatalf("corpo não é JSON: %v: %s", err, resp.Body)
		}
		return resp.Code, corpo
	}
	codigo, corpo := pedir("adm", "honorários")
	if _, tem := corpo["soPorPalavra"]; codigo != http.StatusOK || tem || corpo["melhorNota"] == nil {
		t.Fatalf("caminho normal = %d %v", codigo, corpo)
	}
	for nome, f := range falhasDoProvedor {
		b.falso.err = f.provedor
		codigo, corpo = pedir("adm", "honorários")
		itens, _ := corpo["itens"].([]any)
		if _, tem := corpo["melhorNota"]; codigo != http.StatusOK || corpo["soPorPalavra"] != true || tem || len(itens) != 1 {
			t.Fatalf("%s: %d %v", nome, codigo, corpo)
		}
		if item, _ := itens[0].(map[string]any); item["nota"] != 0.0 || item["fonte"] != "FAQ do A" {
			t.Errorf("%s: item = %v", nome, item)
		}
		if codigo, corpo = pedir("adm", "periculosidade"); codigo != http.StatusServiceUnavailable {
			t.Errorf("%s sem trecho = %d %v, quero 503", nome, codigo, corpo)
		}
	}
	if codigo, _ = pedir("", "honorários"); codigo != http.StatusUnauthorized {
		t.Errorf("sem sessão = %d, quero 401", codigo)
	}
}

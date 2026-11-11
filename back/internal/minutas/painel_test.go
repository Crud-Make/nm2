package minutas

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/servidor"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// painelTeste: no tenant A, a atendente Ana (a.usuario), o atendente Bruno e a gestora Gil; no B, um atendente com uso.
type painelTeste struct {
	ambiente
	bruno, gil pgtype.UUID
	h          http.Handler
}

func novoPainel(t *testing.T) painelTeste {
	t.Helper()
	p := painelTeste{ambiente: novoAmbiente(t)}
	p.bruno = p.usuario(t, "atendente", "Bruno")
	p.gil = p.usuario(t, "gestor", "Gil")
	p.semear(t)
	v := sessoesFalsas{
		"ana":   {TenantID: p.a.tenant, UsuarioID: p.a.usuario, Papel: sessao.Atendente},
		"gil":   {TenantID: p.a.tenant, UsuarioID: p.gil, Papel: sessao.Gestor},
		"admin": {TenantID: p.a.tenant, UsuarioID: p.gil, Papel: sessao.Admin},
	}
	p.h = servidor.New(nil, "dev", p.m.Rotas(v)...)
	return p
}

func (p painelTeste) usuario(t *testing.T, papel, nome string) pgtype.UUID {
	t.Helper()
	var id pgtype.UUID
	err := p.pool.QueryRow(t.Context(), `INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
		VALUES ($1, uuidv7()::text || '@x.com', $2, $3, 'h') RETURNING id`, p.a.tenant, nome, papel).Scan(&id)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func em(s string) time.Time {
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		panic(err)
	}
	return t
}

// minuta grava direto no banco; pronta ganha a versão 1 depois de prontaEm segundos.
func (p painelTeste) minuta(t *testing.T, esc escritorio, dono pgtype.UUID, modo, estado string, criada time.Time,
	custo float64, prontaEm int, exportada *time.Time) pgtype.UUID {
	t.Helper()
	var id pgtype.UUID
	versao := 0
	if prontaEm > 0 {
		versao = 1
	}
	err := p.pool.QueryRow(t.Context(), `INSERT INTO minutas (tenant_id, contato_id, titulo, chave_idempotencia, estado,
		modo, custo_centavos, criada_por, criada_em, versao_atual, exportada_em)
		VALUES ($1, $2, 'Peça', uuidv7(), $3, $4, $5, $6, $7, $8, $9) RETURNING id`,
		esc.tenant, esc.contato, estado, modo, custo, dono, criada, versao, exportada).Scan(&id)
	if err != nil {
		t.Fatalf("minuta: %v", err)
	}
	if prontaEm > 0 {
		_, err = p.pool.Exec(t.Context(), `INSERT INTO versoes_minuta (tenant_id, minuta_id, numero, conteudo, criada_em)
			VALUES ($1, $2, 1, '{"type":"doc"}', $3)`, esc.tenant, id, criada.Add(time.Duration(prontaEm)*time.Second))
		if err != nil {
			t.Fatalf("versão: %v", err)
		}
	}
	return id
}

// mensagem grava a pergunta (sem custo) e a resposta com custo na conversa da minuta.
func (p painelTeste) mensagem(t *testing.T, esc escritorio, dono, minuta pgtype.UUID, quando time.Time, custo float64) {
	t.Helper()
	_, err := p.pool.Exec(t.Context(), `WITH c AS (INSERT INTO conversas_minuta (tenant_id, minuta_id, criada_em)
			VALUES ($1, $2, $4) ON CONFLICT (tenant_id, minuta_id) DO UPDATE SET criada_em = conversas_minuta.criada_em
			RETURNING id),
		u AS (INSERT INTO mensagens_conversa_minuta (tenant_id, conversa_id, papel, texto, estado, chave_idempotencia,
			criada_por, criada_em) SELECT $1, id, 'usuario', 'oi', 'enviada', uuidv7(), $3, $4 FROM c)
		INSERT INTO mensagens_conversa_minuta (tenant_id, conversa_id, papel, texto, estado, custo_centavos, criada_em)
		SELECT $1, id, 'assistente', 'olá', 'respondida', $5, $4 + interval '1 second' FROM c`,
		esc.tenant, minuta, dono, quando, custo)
	if err != nil {
		t.Fatalf("mensagem: %v", err)
	}
}

func (p painelTeste) revisao(t *testing.T, esc escritorio, dono pgtype.UUID, quando time.Time, custo float64) {
	t.Helper()
	_, err := p.pool.Exec(t.Context(), `WITH a AS (INSERT INTO arquivos_minuta (tenant_id, tipo, nome_arquivo, mime,
			tamanho, sha256, estado, criado_por) VALUES ($1, 'revisao', 'peca.docx',
			'application/vnd.openxmlformats-officedocument.wordprocessingml.document', 1, uuidv7()::text, 'pronto', $2)
			RETURNING id)
		INSERT INTO revisoes_peca (tenant_id, arquivo_id, estado, custo_centavos, chave_idempotencia, criado_por, criado_em)
		SELECT $1, id, 'pronta', $4, uuidv7(), $2, $3 FROM a`, esc.tenant, dono, quando, custo)
	if err != nil {
		t.Fatalf("revisão: %v", err)
	}
}

// semear: outubro/2026 em São Paulo vai de 2026-10-01T03:00Z a 2026-11-01T03:00Z.
func (p painelTeste) semear(t *testing.T) {
	t.Helper()
	ana, exportou := p.a.usuario, em("2026-10-11T15:00:00Z")
	p.minuta(t, p.a, ana, "minuta", "pronta", em("2026-10-10T12:00:00Z"), 10.5, 90, &exportou)
	p.minuta(t, p.a, ana, "minuta", "descartada", em("2026-10-12T12:00:00Z"), 1, 0, nil)
	// O custo da resposta já está somado na minuta, como o chat grava; o painel não conta duas vezes.
	chat := p.minuta(t, p.a, ana, "chat", "pronta", em("2026-10-13T12:00:00Z"), 2, 0, nil)
	p.mensagem(t, p.a, ana, chat, em("2026-10-13T12:05:00Z"), 2)
	p.minuta(t, p.a, ana, "analise", "falhou", em("2026-10-14T12:00:00Z"), 4, 0, nil)
	p.revisao(t, p.a, ana, em("2026-10-15T12:00:00Z"), 3)
	// 31/10 às 23h em São Paulo ainda é outubro; 30/09 às 23h é setembro, mas a exportação dela foi em outubro.
	p.minuta(t, p.a, ana, "minuta", "gerando", em("2026-11-01T02:00:00Z"), 0.5, 0, nil)
	exportouDepois := em("2026-10-05T12:00:00Z")
	p.minuta(t, p.a, ana, "minuta", "pronta", em("2026-10-01T02:00:00Z"), 7, 60, &exportouDepois)
	p.minuta(t, p.a, ana, "minuta", "pronta", em("2026-11-01T03:00:00Z"), 8, 10, nil) // novembro
	p.minuta(t, p.a, p.bruno, "minuta", "pronta", em("2026-10-20T12:00:00Z"), 50, 30, nil)
	p.minuta(t, p.b, p.b.usuario, "minuta", "pronta", em("2026-10-20T12:00:00Z"), 999, 30, nil)
}

type linhaPainelTeste struct {
	PainelUso
	AdvogadoID string `json:"advogadoId"`
	Nome       string `json:"nome"`
}

type painelRespostaTeste struct {
	Mes             string             `json:"mes"`
	PlanoReferencia int                `json:"planoReferencia"`
	Total           PainelUso          `json:"total"`
	Advogados       []linhaPainelTeste `json:"advogados"`
}

func (p painelTeste) pedirPainel(t *testing.T, cookie, consulta string, quero int) painelRespostaTeste {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/v1/minutas/painel"+consulta, nil)
	if cookie != "" {
		req.AddCookie(&http.Cookie{Name: sessao.NomeCookie, Value: cookie, Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode})
	}
	resp := httptest.NewRecorder()
	p.h.ServeHTTP(resp, req)
	if resp.Code != quero {
		t.Fatalf("painel%s = %d %s, quero %d", consulta, resp.Code, resp.Body, quero)
	}
	var r painelRespostaTeste
	if quero == http.StatusOK {
		if err := json.Unmarshal(resp.Body.Bytes(), &r); err != nil {
			t.Fatal(err)
		}
	} else if !strings.Contains(resp.Header().Get("Content-Type"), "problem+json") {
		t.Errorf("erro sem problem+json: %s", resp.Header().Get("Content-Type"))
	}
	return r
}

func seg(n int) *int { return &n }

var (
	usoAna   = PainelUso{Minutas: 3, Chats: 1, Analises: 1, Exportadas: 2, Descartadas: 1, Revisoes: 1, CustoCentavos: 21, TempoMedioSeg: seg(90)}
	usoBruno = PainelUso{Minutas: 1, CustoCentavos: 50, TempoMedioSeg: seg(30)}
	usoTodos = PainelUso{Minutas: 4, Chats: 1, Analises: 1, Exportadas: 2, Descartadas: 1, Revisoes: 1, CustoCentavos: 71, TempoMedioSeg: seg(60)}
)

func conferirUso(t *testing.T, onde string, tem, quero PainelUso) {
	t.Helper()
	igual := tem.Minutas == quero.Minutas && tem.Chats == quero.Chats && tem.Analises == quero.Analises &&
		tem.Exportadas == quero.Exportadas && tem.Descartadas == quero.Descartadas && tem.Revisoes == quero.Revisoes &&
		tem.CustoCentavos == quero.CustoCentavos && (tem.TempoMedioSeg == nil) == (quero.TempoMedioSeg == nil) &&
		(tem.TempoMedioSeg == nil || *tem.TempoMedioSeg == *quero.TempoMedioSeg)
	if !igual {
		t.Errorf("%s = %+v (tempo %v), quero %+v (tempo %v)", onde, tem, tem.TempoMedioSeg, quero, quero.TempoMedioSeg)
	}
}

func TestPainelGestorVeTodosDoMaiorCusto(t *testing.T) {
	p := novoPainel(t)
	for _, cookie := range []string{"gil", "admin"} {
		r := p.pedirPainel(t, cookie, "?mes=2026-10", http.StatusOK)
		if r.Mes != "2026-10" || r.PlanoReferencia != 100 || len(r.Advogados) != 2 {
			t.Fatalf("%s: painel = %+v", cookie, r)
		}
		if r.Advogados[0].AdvogadoID != p.bruno.String() || r.Advogados[0].Nome != "Bruno" || r.Advogados[1].AdvogadoID != p.a.usuario.String() {
			t.Errorf("%s: ordem = %+v", cookie, r.Advogados)
		}
		conferirUso(t, "bruno", r.Advogados[0].PainelUso, usoBruno)
		conferirUso(t, "ana", r.Advogados[1].PainelUso, usoAna)
		conferirUso(t, "total", r.Total, usoTodos)
	}
	um := p.pedirPainel(t, "gil", "?mes=2026-10&advogadoId="+p.bruno.String(), http.StatusOK)
	if len(um.Advogados) != 1 || um.Advogados[0].AdvogadoID != p.bruno.String() {
		t.Fatalf("um advogado = %+v", um.Advogados)
	}
	conferirUso(t, "total de um", um.Total, usoBruno)
}

func TestPainelAtendenteSoVeOProprio(t *testing.T) {
	p := novoPainel(t)
	for _, consulta := range []string{"?mes=2026-10", "?mes=2026-10&advogadoId=" + p.a.usuario.String()} {
		r := p.pedirPainel(t, "ana", consulta, http.StatusOK)
		if len(r.Advogados) != 1 || r.Advogados[0].AdvogadoID != p.a.usuario.String() {
			t.Fatalf("%s: linhas = %+v", consulta, r.Advogados)
		}
		conferirUso(t, "ana", r.Advogados[0].PainelUso, usoAna)
		conferirUso(t, "total", r.Total, usoAna)
	}
	p.pedirPainel(t, "ana", "?mes=2026-10&advogadoId="+p.bruno.String(), http.StatusForbidden)
	p.pedirPainel(t, "", "?mes=2026-10", http.StatusUnauthorized)
}

func TestPainelOutroTenantNaoEntra(t *testing.T) {
	p := novoPainel(t)
	r := p.pedirPainel(t, "gil", "?mes=2026-10&advogadoId="+p.b.usuario.String(), http.StatusOK)
	if len(r.Advogados) != 0 || r.Total.CustoCentavos != 0 || r.Total.Minutas != 0 || r.Total.TempoMedioSeg != nil {
		t.Errorf("usuário do B no painel do A = %+v", r)
	}
	for _, l := range p.pedirPainel(t, "gil", "?mes=2026-10", http.StatusOK).Advogados {
		if l.AdvogadoID == p.b.usuario.String() {
			t.Errorf("linha do B no painel do A: %+v", l)
		}
	}
}

func TestPainelBordaDoMesEmSaoPaulo(t *testing.T) {
	p := novoPainel(t)
	set := p.pedirPainel(t, "ana", "?mes=2026-09", http.StatusOK)
	conferirUso(t, "setembro", set.Total, PainelUso{Minutas: 1, CustoCentavos: 7, TempoMedioSeg: seg(60)})
	nov := p.pedirPainel(t, "ana", "?mes=2026-11", http.StatusOK)
	conferirUso(t, "novembro", nov.Total, PainelUso{Minutas: 1, CustoCentavos: 8, TempoMedioSeg: seg(10)})
	vazio := p.pedirPainel(t, "gil", "?mes=2025-01", http.StatusOK)
	if vazio.Advogados == nil || len(vazio.Advogados) != 0 {
		t.Errorf("mês sem uso: advogados = %#v, quero []", vazio.Advogados)
	}
	conferirUso(t, "mês vazio", vazio.Total, PainelUso{})
	agora := p.pedirPainel(t, "ana", "", http.StatusOK)
	if agora.Mes != time.Now().In(fusoDoPainel).Format("2006-01") {
		t.Errorf("mês padrão = %q", agora.Mes)
	}
	for _, c := range []string{"?mes=2026-13", "?mes=2026-1", "?mes=outubro", "?mes=2026-10-01", "?advogadoId=xyz"} {
		p.pedirPainel(t, "gil", c, http.StatusBadRequest)
	}
}

func TestPainelNaoCaiNaRotaDoID(t *testing.T) {
	p := novoPainel(t)
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/v1/minutas/painel", nil)
	req.AddCookie(&http.Cookie{Name: sessao.NomeCookie, Value: "gil", Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode})
	resp := httptest.NewRecorder()
	p.h.ServeHTTP(resp, req)
	if resp.Code != http.StatusOK || !strings.Contains(resp.Body.String(), `"planoReferencia":100`) {
		t.Errorf("GET /v1/minutas/painel = %d %s", resp.Code, resp.Body)
	}
}

func TestDocxMarcaExportadaSoNaPrimeira(t *testing.T) {
	e := novoAmbiente(t, redacao("# Petição\n\nTexto")...)
	m := e.pedir(t, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c99")
	e.gerar(t, m.ID)
	exportada := func() pgtype.Timestamptz {
		var ts pgtype.Timestamptz
		if err := e.pool.QueryRow(t.Context(), "SELECT exportada_em FROM minutas WHERE id = $1", m.ID).Scan(&ts); err != nil {
			t.Fatal(err)
		}
		return ts
	}
	if exportada().Valid {
		t.Fatal("exportada antes de baixar")
	}
	if resp := e.chamar(t, http.MethodGet, "/v1/minutas/"+m.ID+"/docx", "sessao-a", ""); resp.Code != http.StatusOK {
		t.Fatalf("docx = %d %s", resp.Code, resp.Body)
	}
	primeira := exportada()
	if !primeira.Valid {
		t.Fatal("o primeiro .docx não marcou exportada_em")
	}
	time.Sleep(10 * time.Millisecond)
	if resp := e.chamar(t, http.MethodGet, "/v1/minutas/"+m.ID+"/docx", "sessao-a", ""); resp.Code != http.StatusOK {
		t.Fatalf("docx de novo = %d", resp.Code)
	}
	if segunda := exportada(); !segunda.Time.Equal(primeira.Time) {
		t.Errorf("exportada_em mudou no segundo .docx: %v → %v", primeira.Time, segunda.Time)
	}
}

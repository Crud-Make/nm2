package historico

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

// Credenciais falsas da carga sintética: nenhuma pode sair no corpo da resposta, na auditoria nem no log. O motivo (texto
// livre, pode ter dado pessoal) sai só no ultimaRevisao do GET, como o contrato pede; nunca na auditoria nem no log.
var credenciaisFalsas = []string{"Zx9fakeSenha77", "sk-FAKEfakeFAKEfake1234567890"}

const motivoComDadoPessoal = "motivo com CPF 123.456.789-00"

// revisaoRegistroSanitizado grava "s1" como a carga grava: a cópia passada pelo sanitizarLinha, os caminhos trocados e a
// permissão a revisar.
func revisaoRegistroSanitizado(t *testing.T, e permEscritorio) {
	t.Helper()
	dados := map[string]any{"titulo": "Acesso senha=" + credenciaisFalsas[0],
		"metadados_parciais": map[string]any{"lista": []any{"ok", "token " + credenciaisFalsas[1]}}}
	s := sanitizarLinha(dados)
	meta, _ := json.Marshal(dados["metadados_parciais"])
	ctx := t.Context()
	pool := testebanco.Pool(t)
	if _, err := pool.Exec(ctx, `INSERT INTO registros_historicos_clickup (tenant_id, fotografia_id, id_externo, linha, dados,
		hash_linha_original, hash_linha, titulo, metadados_parciais, campos_sanitizados, a_revisar) VALUES ($1, $2, 's1', 9,
		'{}', repeat('a', 64), repeat('c', 64), $3, $4, $5, true)`, e.adm.TenantID, e.foto, dados["titulo"], meta,
		append(s.campos, "caminho_que_nao_existe")); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO permissoes_registros_historicos (tenant_id, fotografia_id, id_externo, a_revisar)
		VALUES ($1, $2, 's1', true)`, e.adm.TenantID, e.foto); err != nil {
		t.Fatal(err)
	}
}

func TestRotasRevisaoSegurancaSemVazarCredencial(t *testing.T) {
	pool := testebanco.Pool(t)
	a, b := permDeTesteEscritorio(t, pool), permDeTesteEscritorio(t, pool)
	revisaoRegistroSanitizado(t, a)
	var log bytes.Buffer
	antigo := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&log, &slog.HandlerOptions{Level: slog.LevelDebug})))
	t.Cleanup(func() { slog.SetDefault(antigo) })
	var aud []Auditoria
	m := permDeTesteModulo(pool, &aud)
	mux := http.NewServeMux()
	for _, r := range m.RotasPermissoes(permValidador{"adm": a.adm, "at": a.at, "admB": b.adm}) {
		mux.HandleFunc(r.Metodo+" "+r.Caminho, r.Handler)
	}
	var corpos strings.Builder
	pedir := func(token, metodo, sufixo, corpo string, cab ...string) int {
		req := httptest.NewRequestWithContext(t.Context(), metodo, "/v1/historico/fotografias/"+a.foto.String()+"/revisao"+sufixo,
			strings.NewReader(corpo))
		if token != "" {
			req.AddCookie(&http.Cookie{Name: sessao.NomeCookie, Value: token, Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode})
		}
		for i := 0; i+1 < len(cab); i += 2 {
			req.Header.Set(cab[i], cab[i+1])
		}
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, req)
		corpos.WriteString(w.Body.String())
		return w.Code
	}
	revisaoConferirStatus(t, pedir)
	revisaoConferirAuditoria(t, aud)
	registro := log.String()
	for _, x := range aud {
		registro += string(x.Parametros) + x.Motivo + strings.Join(x.Fontes, ",")
	}
	for _, c := range credenciaisFalsas {
		if strings.Contains(corpos.String()+registro, c) {
			t.Errorf("vazou %q na resposta, no log ou na auditoria", c)
		}
	}
	if strings.Contains(registro, motivoComDadoPessoal) {
		t.Error("o motivo da revisão foi para o log ou a auditoria")
	}
	if !strings.Contains(corpos.String(), `"campo":"metadados_parciais.lista[1]","valorSanitizado":"token sk: [CREDENCIAL_REMOVIDA]"`) ||
		!strings.Contains(corpos.String(), `"campo":"caminho_que_nao_existe","valorSanitizado":null`) {
		t.Errorf("trechos fora do esperado: %s", corpos.String())
	}
}

func revisaoConferirStatus(t *testing.T, pedir func(token, metodo, sufixo, corpo string, cab ...string) int) {
	t.Helper()
	bom := `{"idsExternos":["s1","zz"],"decisao":"liberar","motivo":"` + motivoComDadoPessoal + `","versaoPermissoes":0}`
	grande := `{"idsExternos":["s1"],"decisao":"liberar","motivo":"` + strings.Repeat("x", 70000) + `","versaoPermissoes":0}`
	casos := []struct {
		nome, token, metodo, sufixo, corpo string
		cab                                []string
		status                             int
	}{
		{"sem sessão", "", http.MethodGet, "", "", nil, 401},
		{"sem sessão revisa", "", http.MethodPost, "", bom, nil, 401},
		{"atendente lista", "at", http.MethodGet, "", "", nil, 403},
		{"atendente revisa", "at", http.MethodPost, "", bom, nil, 403},
		{"outro tenant lista", "admB", http.MethodGet, "?situacao=todos", "", nil, 404},
		{"outro tenant revisa", "admB", http.MethodPost, "", bom, nil, 404},
		{"situação estranha", "adm", http.MethodGet, "?situacao=x", "", nil, 400},
		{"tamanho fora", "adm", http.MethodGet, "?tamanho=0", "", nil, 400},
		{"campo estranho", "adm", http.MethodPost, "", `{"idsExternos":["s1"],"decisao":"liberar","motivo":"conferido","versaoPermissoes":0,"x":1}`, nil, 400},
		{"motivo curto", "adm", http.MethodPost, "", `{"idsExternos":["s1"],"decisao":"liberar","motivo":"ok","versaoPermissoes":0}`, nil, 400},
		{"decisão estranha", "adm", http.MethodPost, "", `{"idsExternos":["s1"],"decisao":"apagar","motivo":"conferido","versaoPermissoes":0}`, nil, 400},
		{"repetido", "adm", http.MethodPost, "", `{"idsExternos":["s1","s1"],"decisao":"liberar","motivo":"conferido","versaoPermissoes":0}`, nil, 400},
		{"chave ruim", "adm", http.MethodPost, "", bom, []string{"Idempotency-Key", "nao-e-uuid"}, 400},
		{"grande", "adm", http.MethodPost, "", grande, nil, 413},
		{"lista", "adm", http.MethodGet, "", "", nil, 200},
		{"revisa", "adm", http.MethodPost, "", bom, []string{"Idempotency-Key", "0193f2a0-0000-7000-8000-000000000001"}, 200},
		{"versão velha", "adm", http.MethodPost, "", bom, nil, 409},
		{"revisados", "adm", http.MethodGet, "?situacao=revisados", "", nil, 200},
	}
	for _, c := range casos {
		if s := pedir(c.token, c.metodo, c.sufixo, c.corpo, c.cab...); s != c.status {
			t.Errorf("%s: status %d, quero %d", c.nome, s, c.status)
		}
	}
}

// Auditadas: as que passaram do papel e do JSON (outro tenant duas vezes, situação, motivo, decisão e repetido recusados,
// lista, revisa, 409, revisados); tamanho fora, campo estranho, chave ruim e 413 param antes.
func revisaoConferirAuditoria(t *testing.T, aud []Auditoria) {
	t.Helper()
	if len(aud) != 10 {
		t.Fatalf("auditorias = %d, quero 10: %+v", len(aud), aud)
	}
	for _, x := range aud {
		if x.Origem != "http" || x.Resultado == "" {
			t.Errorf("auditoria sem origem ou resultado: %+v", x)
		}
	}
	if aud[0].Resultado != "negada" || aud[1].Resultado != "negada" || aud[2].Resultado != "recusada" || aud[5].Resultado != "recusada" {
		t.Errorf("recusas: %+v", aud[:3])
	}
	conferirAuditoriaDaDecisao(t, aud[7], aud[8])
}

// a decisão gravada audita decisão e quantidades, sem o motivo; o 409 sai como recusada.
func conferirAuditoriaDaDecisao(t *testing.T, ok, velha Auditoria) {
	t.Helper()
	var p map[string]any
	if err := json.Unmarshal(ok.Parametros, &p); err != nil || ok.Ferramenta != "revisar_registros_historicos" ||
		ok.Resultado != "ok" || ok.Itens != 1 || p["decisao"] != "liberar" || p["ignorados"] != 1.0 || p["motivo"] != nil {
		t.Errorf("auditoria da revisão: %+v %v", ok, p)
	}
	if velha.Resultado != "recusada" {
		t.Errorf("auditoria do 409: %+v", velha)
	}
}

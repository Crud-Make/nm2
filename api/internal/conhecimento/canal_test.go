package conhecimento

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente"
)

const textoHonorarios = "Tabela de honorários: consulta inicial custa 500 reais; parcelamento em até 10 vezes."

type canal struct {
	base
	h        http.Handler
	segA     string
	segB     string
	chaveIDA ChaveCanal
}

func novoCanal(t *testing.T) canal {
	t.Helper()
	b := novaBase(t)
	mux := http.NewServeMux()
	for _, r := range b.s.RotasCanal(nil) {
		mux.HandleFunc(r.Metodo+" "+r.Caminho, r.Handler)
	}
	a, err := b.s.CriarChaveCanal(t.Context(), b.a, "Claude")
	if err != nil {
		t.Fatal(err)
	}
	cb, err := b.s.CriarChaveCanal(t.Context(), b.b, "Claude do B")
	if err != nil {
		t.Fatal(err)
	}
	return canal{base: b, h: mux, segA: a.Segredo, segB: cb.Segredo, chaveIDA: a}
}

func (c canal) pedir(t *testing.T, segredo, metodo, caminho string, corpo any) *httptest.ResponseRecorder {
	t.Helper()
	var bruto []byte
	if corpo != nil {
		bruto, _ = json.Marshal(corpo)
	}
	req := httptest.NewRequestWithContext(t.Context(), metodo, caminho, bytes.NewReader(bruto))
	if segredo != "" {
		req.Header.Set("Authorization", "Bearer "+segredo)
	}
	w := httptest.NewRecorder()
	c.h.ServeHTTP(w, req)
	return w
}

func envio(nome, texto string) map[string]any {
	return map[string]any{"nome": nome, "texto": texto, "sha256": hashDe([]byte(texto))}
}

func (c canal) enviar(t *testing.T, segredo, chave string, corpo map[string]any, status int) BaseCanal {
	t.Helper()
	w := c.pedir(t, segredo, http.MethodPut, "/v1/conhecimento/canal/servico/bases/"+chave, corpo)
	if w.Code != status {
		t.Fatalf("PUT %s = %d (%s), quero %d", chave, w.Code, w.Body, status)
	}
	var b BaseCanal
	_ = json.Unmarshal(w.Body.Bytes(), &b)
	return b
}

func uuidDe(t *testing.T, s string) pgtype.UUID {
	t.Helper()
	var id pgtype.UUID
	if err := id.Scan(s); err != nil {
		t.Fatal(err)
	}
	return id
}

// Spec 099, item 1: o segredo aparece uma vez e o banco guarda só o SHA-256.
func TestCanalChaveGuardaSoHash(t *testing.T) {
	c := novoCanal(t)
	if !strings.HasPrefix(c.segA, prefixoCanal) || len(c.segA) != len(prefixoCanal)+43 {
		t.Fatalf("segredo fora do formato: %d caracteres", len(c.segA))
	}
	soma := sha256.Sum256([]byte(c.segA))
	var n int
	if err := c.pool.QueryRow(t.Context(), `SELECT count(*) FROM tokens_canal_conhecimento WHERE hash = $1`, soma[:]).Scan(&n); err != nil || n != 1 {
		t.Fatalf("hash gravado = %d %v", n, err)
	}
	itens, err := c.s.ListarChavesCanal(t.Context(), c.a.TenantID)
	if err != nil || len(itens) != 1 || itens[0].Segredo != "" {
		t.Fatalf("lista das chaves = %+v %v", itens, err)
	}
}

// Itens 2, 6 e 7: a base nasce interna, sem cliente, com o job na transação; o CACO a recupera, o atendimento não.
func TestCanalEnviarCriaMaterialInterno(t *testing.T) {
	c := novoCanal(t)
	ctx, tenant := t.Context(), c.a.TenantID
	b := c.enviar(t, c.segA, "honorarios-2026", envio("Honorários 2026", textoHonorarios), http.StatusOK)
	if b.Alterada == nil || !*b.Alterada || b.Estado != estadoIndexando {
		t.Fatalf("base nova = %+v", b)
	}
	fonte := uuidDe(t, b.FonteID)
	var interno, semCliente, semProcesso bool
	var jobs int
	err := c.pool.QueryRow(ctx, `SELECT interno, cliente_id IS NULL, processo_id IS NULL,
		(SELECT count(*) FROM river_job WHERE args->>'fonte_id' = $3)
		FROM fontes_conhecimento WHERE tenant_id = $1 AND id = $2`, tenant, fonte, b.FonteID).Scan(&interno, &semCliente, &semProcesso, &jobs)
	if err != nil || !interno || !semCliente || !semProcesso || jobs != 1 {
		t.Fatalf("fonte do canal: interno=%v semCliente=%v semProcesso=%v jobs=%d %v", interno, semCliente, semProcesso, jobs, err)
	}
	conferirBuscasDoCanal(t, c, fonte)
}

// conferirBuscasDoCanal: o CACO (agente nulo) e a consulta do canal recuperam a base; o atendimento, ligado à força, não.
func conferirBuscasDoCanal(t *testing.T, c canal, fonte pgtype.UUID) {
	t.Helper()
	ctx, tenant := t.Context(), c.a.TenantID
	if err := c.s.Indexar(ctx, tenant, fonte); err != nil {
		t.Fatal(err)
	}
	if r, err := c.s.Buscar(ctx, tenant, "", "honorários", 5, false); err != nil || len(r.Itens) != 1 {
		t.Fatalf("busca do CACO (agente nulo) perdeu a base: %+v %v", r, err)
	}
	if _, err := c.pool.Exec(ctx, `INSERT INTO fontes_agente (tenant_id, agente_id, fonte_id)
		SELECT $1, id, $2 FROM agentes WHERE tenant_id = $1 AND papel = 'atendimento'`, tenant, fonte); err != nil {
		t.Fatal(err)
	}
	if r, err := c.s.Buscar(ctx, tenant, agente.PapelAtendimento, "honorários", 5, false); err != nil || len(r.Itens) != 0 {
		t.Fatalf("atendimento recebeu a base do canal: %+v %v", r, err)
	}
	w := c.pedir(t, c.segA, http.MethodPost, "/v1/conhecimento/canal/servico/consulta", map[string]any{"pergunta": "honorários"})
	var res struct{ Trechos []TrechoCanal }
	_ = json.Unmarshal(w.Body.Bytes(), &res)
	if w.Code != http.StatusOK || len(res.Trechos) != 1 || res.Trechos[0].Chave != "honorarios-2026" {
		t.Fatalf("consulta do canal = %d %s", w.Code, w.Body)
	}
}

// Itens 3 e 4: mesmo hash não muda nada; hash errado é 400 sem gravar; texto novo é versão da mesma fonte.
func TestCanalEnviarIdempotenteEVersiona(t *testing.T) {
	c := novoCanal(t)
	primeira := c.enviar(t, c.segA, "fundador", envio("Fundador", textoHonorarios), http.StatusOK)
	igual := c.enviar(t, c.segA, "fundador", envio("Fundador", textoHonorarios), http.StatusOK)
	if igual.Alterada == nil || *igual.Alterada || igual.FonteID != primeira.FonteID {
		t.Fatalf("reenvio igual = %+v", igual)
	}
	errado := envio("Fundador", "texto novo")
	errado["sha256"] = hashDe([]byte("outro texto"))
	c.enviar(t, c.segA, "fundador", errado, http.StatusBadRequest)
	var texto string
	if err := c.pool.QueryRow(t.Context(), `SELECT texto FROM fontes_conhecimento WHERE id = $1`, uuidDe(t, primeira.FonteID)).Scan(&texto); err != nil || texto != textoHonorarios {
		t.Fatalf("hash errado gravou: %q %v", texto, err)
	}
	nova := c.enviar(t, c.segA, "fundador", envio("Fundador", "Método CARLOS: texto novo."), http.StatusOK)
	if nova.Alterada == nil || !*nova.Alterada || nova.FonteID != primeira.FonteID || nova.Sha256 == primeira.Sha256 {
		t.Fatalf("texto novo = %+v", nova)
	}
}

// Item 3: mesmo texto com outro acesso muda só o acesso, na hora; texto editado pela tela volta ao que o canal mandou.
func TestCanalReenvioAplicaAcessoEDesfazEdicao(t *testing.T) {
	c := novoCanal(t)
	b := c.enviar(t, c.segA, "honorarios", envio("Honorários", textoHonorarios), http.StatusOK)
	restrito := envio("Honorários", textoHonorarios)
	restrito["restritaDirecao"] = true
	r := c.enviar(t, c.segA, "honorarios", restrito, http.StatusOK)
	var restrita bool
	var texto string
	ler := func() {
		t.Helper()
		if err := c.pool.QueryRow(t.Context(), `SELECT restrita_direcao, texto FROM fontes_conhecimento WHERE id = $1`,
			uuidDe(t, b.FonteID)).Scan(&restrita, &texto); err != nil {
			t.Fatal(err)
		}
	}
	if ler(); !restrita || r.Alterada == nil || !*r.Alterada {
		t.Fatalf("reenvio só para a direção: restrita=%v resposta=%+v", restrita, r)
	}
	if r = c.enviar(t, c.segA, "honorarios", restrito, http.StatusOK); *r.Alterada {
		t.Fatalf("mesmo texto e mesmo acesso = %+v, quero alterada false", r)
	}
	if _, err := c.pool.Exec(t.Context(), `UPDATE fontes_conhecimento SET texto = 'editado', hash_conteudo = $2 WHERE id = $1`,
		uuidDe(t, b.FonteID), hashDe([]byte("editado"))); err != nil {
		t.Fatal(err)
	}
	r = c.enviar(t, c.segA, "honorarios", restrito, http.StatusOK)
	if ler(); texto != textoHonorarios || !*r.Alterada {
		t.Fatalf("texto editado pela tela ficou: %q %+v", texto, r)
	}
}

// Item 5: a chave cai junto com quem a criou, desativado ou rebaixado de admin.
func TestCanalChaveDeQuemDeixouDeSerAdmin(t *testing.T) {
	for nome, muda := range map[string]string{"desativado": "ativo = false", "rebaixado": "papel = 'gestor'"} {
		c := novoCanal(t)
		if _, err := c.pool.Exec(t.Context(), `UPDATE usuarios SET `+muda+` WHERE tenant_id = $1 AND id = $2`, c.a.TenantID, c.a.UsuarioID); err != nil {
			t.Fatal(err)
		}
		if w := c.pedir(t, c.segA, http.MethodGet, "/v1/conhecimento/canal/servico/bases", nil); w.Code != http.StatusUnauthorized {
			t.Errorf("chave de admin %s = %d, quero 401", nome, w.Code)
		}
	}
}

// Item 5 e isolamento: sem chave, errada ou revogada é 401; o B não lê nem sobrescreve a base do A.
func TestCanalChaveEIsolamento(t *testing.T) {
	c := novoCanal(t)
	a := c.enviar(t, c.segA, "operacao", envio("Operação", textoHonorarios), http.StatusOK)
	for nome, seg := range map[string]string{"sem chave": "", "errada": "nmcc_errada"} {
		if w := c.pedir(t, seg, http.MethodGet, "/v1/conhecimento/canal/servico/bases", nil); w.Code != http.StatusUnauthorized {
			t.Errorf("%s = %d, quero 401", nome, w.Code)
		}
	}
	w := c.pedir(t, c.segB, http.MethodGet, "/v1/conhecimento/canal/servico/bases", nil)
	if w.Code != http.StatusOK || strings.Contains(w.Body.String(), "operacao") {
		t.Fatalf("B leu a base do A: %d %s", w.Code, w.Body)
	}
	if w := c.pedir(t, c.segB, http.MethodDelete, "/v1/conhecimento/canal/servico/bases/operacao", nil); w.Code != http.StatusNotFound {
		t.Fatalf("B arquivando a base do A = %d, quero 404", w.Code)
	}
	b := c.enviar(t, c.segB, "operacao", envio("Operação", "texto do B"), http.StatusOK)
	if b.FonteID == a.FonteID {
		t.Fatal("B sobrescreveu a fonte do A")
	}
	if w := c.pedir(t, c.segB, http.MethodDelete, "/v1/conhecimento/canal/servico/bases/inexistente", nil); w.Code != http.StatusNotFound {
		t.Fatalf("arquivar inexistente = %d, quero 404", w.Code)
	}
	if err := c.s.RevogarChaveCanal(t.Context(), c.a.TenantID, uuidDe(t, c.chaveIDA.ID)); err != nil {
		t.Fatal(err)
	}
	if w := c.pedir(t, c.segA, http.MethodGet, "/v1/conhecimento/canal/servico/bases", nil); w.Code != http.StatusUnauthorized {
		t.Fatalf("chave revogada = %d, quero 401", w.Code)
	}
	if err := c.s.RevogarChaveCanal(t.Context(), c.b.TenantID, uuidDe(t, c.chaveIDA.ID)); err == nil {
		t.Fatal("B revogou a chave do A")
	}
}

// Item 8: arquivar tira a base da busca do CACO.
func TestCanalArquivarTiraDaBusca(t *testing.T) {
	c := novoCanal(t)
	ctx, tenant := t.Context(), c.a.TenantID
	b := c.enviar(t, c.segA, "honorarios", envio("Honorários", textoHonorarios), http.StatusOK)
	if err := c.s.Indexar(ctx, tenant, uuidDe(t, b.FonteID)); err != nil {
		t.Fatal(err)
	}
	if w := c.pedir(t, c.segA, http.MethodDelete, "/v1/conhecimento/canal/servico/bases/honorarios", nil); w.Code != http.StatusNoContent {
		t.Fatalf("arquivar = %d", w.Code)
	}
	if r, err := c.s.Buscar(ctx, tenant, "", "honorários", 5, false); err != nil || len(r.Itens) != 0 {
		t.Fatalf("base arquivada segue na busca: %+v %v", r, err)
	}
	if lista, err := c.s.ListarBasesCanal(ctx, tenant); err != nil || len(lista) != 1 || lista[0].Estado != estadoArquivada {
		t.Fatalf("lista depois de arquivar = %+v %v", lista, err)
	}
	nova := c.enviar(t, c.segA, "honorarios", envio("Honorários", textoHonorarios), http.StatusOK)
	if nova.FonteID == b.FonteID || nova.Alterada == nil || !*nova.Alterada {
		t.Fatalf("reenvio depois de arquivar = %+v", nova)
	}
}

package minutas

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/ia/iateste"
)

// docDe grava um documento pronto no processo do contato.
func (e ambiente) docDe(t *testing.T, tenant, contatoID, usuario pgtype.UUID, texto string) {
	t.Helper()
	e.exec(t, `INSERT INTO arquivos_minuta (tenant_id, contato_id, tipo, origem, nome_arquivo, mime, tamanho, sha256, estado,
		texto, criado_por) VALUES ($1, $2, 'processo', 'pdf', 'processo.pdf', 'application/pdf', 1, uuidv7()::text, 'pronto', $3, $4)`,
		tenant, contatoID, texto, usuario)
}

// corpoLoteAnalise monta o pedido de análise em lote; extra troca ou acrescenta campos.
func corpoLoteAnalise(chave string, contatos []pgtype.UUID, extra map[string]any) string {
	ids := make([]string, 0, len(contatos))
	for _, c := range contatos {
		ids = append(ids, c.String())
	}
	corpo := map[string]any{"tipo": TipoLoteAnalise, "contatoIds": ids, "colunas": []string{"Risco", "Prazo"},
		"titulo": "Triagem", "instrucao": "Avalie o risco de cada caso", "chaveIdempotencia": chave}
	for k, v := range extra {
		corpo[k] = v
	}
	b, _ := json.Marshal(corpo)
	return string(b)
}

// Spec 056, item 26: uma Análise por contato, as colunas saem do bloco JSON (marcadores desfeitos, coluna faltando
// vazia), o contato sem documento nasce falhou "sem documento lido" e o lote conclui quando todas terminam.
func TestLoteAnaliseGeraEPreencheColunas(t *testing.T) {
	longa := strings.Repeat("x", 600)
	e := novoAmbiente(t,
		iateste.Texto("- fatos"), iateste.Texto("# Resumo\n\nCaso bom.\n\n```json\n{\"colunas\": {\"risco\": \"Alto para [NOME_0001]\", \"Prazo\": \""+longa+"\"}}\n```"),
		iateste.Texto("- fatos"), iateste.Texto("# Resumo\n\nSem bloco."),
	)
	outro, semDoc := novoContato(t, e, e.a.tenant), novoContato(t, e, e.a.tenant)
	e.docDe(t, e.a.tenant, e.a.contato, e.a.usuario, "Contrato de aluguel")
	e.docDe(t, e.a.tenant, outro, e.a.usuario, "Outro contrato")
	corpo := corpoLoteAnalise("0192b6a0-7c1e-7e4f-9a55-3b9d1f2e9a01", []pgtype.UUID{e.a.contato, outro, semDoc}, nil)
	l := e.lote(t, "POST", "/v1/lotes", corpo, http.StatusAccepted)
	if de := e.lote(t, "POST", "/v1/lotes", corpo, http.StatusAccepted); de.ID != l.ID {
		t.Fatalf("mesma chave criou outro lote")
	}
	if l.Tipo != TipoLoteAnalise || l.Estado != LoteGerando || len(l.Minutas) != 3 || len(l.Linhas) != 3 || e.jobsGerar(t) != 2 {
		t.Fatalf("lote de análise = %+v (jobs %d)", l, e.jobsGerar(t))
	}
	for i, li := range l.Linhas {
		if li.Numero != i+1 || li.Estado != []string{EstadoGerando, EstadoGerando, EstadoFalhou}[i] || len(li.Valores) != 2 || l.Minutas[i].Modo != ModoAnalise {
			t.Fatalf("linha %d = %+v", i, li)
		}
	}
	e.gerar(t, l.Linhas[0].MinutaID)
	if l = e.lote(t, "GET", "/v1/lotes/"+l.ID, "", http.StatusOK); l.Estado != LoteGerando {
		t.Fatalf("lote concluiu antes da última: %s", l.Estado)
	}
	e.gerar(t, l.Linhas[1].MinutaID)
	l = e.lote(t, "GET", "/v1/lotes/"+l.ID, "", http.StatusOK)
	conferirLinhasAnalise(t, e, l)
}

func conferirLinhasAnalise(t *testing.T, e ambiente, l Lote) {
	t.Helper()
	um, dois, tres := l.Linhas[0], l.Linhas[1], l.Linhas[2]
	if l.Estado != LoteConcluido || um.Estado != EstadoPronta || dois.Estado != EstadoPronta || tres.Estado != EstadoFalhou {
		t.Fatalf("lote = %s, linhas = %+v", l.Estado, l.Linhas)
	}
	if um.Valores["Risco"] != "Alto para "+nomeCliente || len([]rune(um.Valores["Prazo"])) != maxRespostaColuna {
		t.Errorf("valores da 1ª = %+v", um.Valores)
	}
	if dois.Valores["Risco"] != "" || dois.Valores["Prazo"] != "" || tres.Motivo != string(motivoSemDocumento) {
		t.Errorf("2ª = %+v, 3ª = %+v", dois, tres)
	}
	if v := e.ver(t, um.MinutaID); strings.Contains(string(v.Conteudo), "colunas") || !strings.Contains(string(v.Conteudo), "Caso bom") {
		t.Errorf("o bloco ficou no texto da análise: %s", v.Conteudo)
	}
	conferirPerguntas(t, e)
}

// conferirPerguntas: o parecer leva as perguntas das colunas e o formato do bloco; o contato sem documento não chama a IA.
func conferirPerguntas(t *testing.T, e ambiente) {
	t.Helper()
	pedidos := e.falso.Pedidos()
	if len(pedidos) != 4 {
		t.Fatalf("pedidos à IA = %d, quero 4 (o sem documento não chama)", len(pedidos))
	}
	parecer := pedidos[1].Mensagens[0].Texto
	if !strings.Contains(parecer, "Perguntas da tabela do lote") || !strings.Contains(parecer, "- Risco") || !strings.Contains(parecer, `{"colunas"`) {
		t.Errorf("parecer sem as perguntas: %s", parecer)
	}
}

// Regras do pedido por tipo: 422 fora dos limites; contatos de outro escritório, 404.
func TestLoteAnaliseValidacao(t *testing.T) {
	e := novoAmbiente(t)
	outro := novoContato(t, e, e.a.tenant)
	dois := []pgtype.UUID{e.a.contato, outro}
	onze := make([]string, 11)
	for i := range onze {
		onze[i] = "c" + string(rune('a'+i))
	}
	casos := map[string]map[string]any{
		"sem colunas":       {"colunas": []string{}},
		"onze colunas":      {"colunas": onze},
		"coluna repetida":   {"colunas": []string{"Risco", "risco"}},
		"coluna longa":      {"colunas": []string{strings.Repeat("a", 41)}},
		"coluna com quebra": {"colunas": []string{"Ris\nco"}},
		"coluna com tab":    {"colunas": []string{"Ris\tco"}},
		"sem instrucao":     {"instrucao": "  "},
		"planejada":         {"planejamento": PlanejamentoPlanejada},
		"colunas na minuta": {"tipo": TipoLoteMinuta},
		"tipo estranho":     {"tipo": "outro"},
		"com modelo":        {"modeloId": "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e9a09"},
	}
	for nome, extra := range casos {
		var c corpoLote
		if err := json.Unmarshal([]byte(corpoLoteAnalise("0192b6a0-7c1e-7e4f-9a55-3b9d1f2e9a02", dois, extra)), &c); err != nil {
			t.Fatal(err)
		}
		p, ok := c.pedido(e.a.tenant, e.a.usuario)
		if _, err := e.m.PedirLote(t.Context(), p); !ok || !errors.Is(err, ErrPedidoInvalido) {
			t.Errorf("%s = %v", nome, err)
		}
	}
	controle := corpoLoteAnalise("0192b6a0-7c1e-7e4f-9a55-3b9d1f2e9a07", dois, map[string]any{"colunas": []string{"Ris\nco"}})
	if r := e.chamar(t, "POST", "/v1/lotes", "sessao-a", controle); r.Code != http.StatusUnprocessableEntity {
		t.Errorf("coluna com quebra de linha = %d", r.Code)
	}
	um := corpoLoteAnalise("0192b6a0-7c1e-7e4f-9a55-3b9d1f2e9a03", []pgtype.UUID{e.a.contato}, nil)
	if r := e.chamar(t, "POST", "/v1/lotes", "sessao-a", um); r.Code != http.StatusUnprocessableEntity {
		t.Errorf("um contato = %d", r.Code)
	}
	if r := e.chamar(t, "POST", "/v1/lotes", "sessao-b", corpoLoteAnalise("0192b6a0-7c1e-7e4f-9a55-3b9d1f2e9a04", dois, nil)); r.Code != http.StatusNotFound {
		t.Errorf("B com contatos de A = %d", r.Code)
	}
	if e.jobsGerar(t) != 0 {
		t.Error("pedido recusado agendou geração")
	}
}

// Decisão 024: CSV UTF-8 com BOM e ';', fórmula protegida; lote minuta 409, de outro escritório 404, sem sessão 401.
func TestPlanilhaLoteAnalise(t *testing.T) {
	e := novoAmbiente(t)
	outro := novoContato(t, e, e.a.tenant)
	e.docDe(t, e.a.tenant, e.a.contato, e.a.usuario, "Contrato")
	e.docDe(t, e.a.tenant, outro, e.a.usuario, "Contrato")
	l := e.lote(t, "POST", "/v1/lotes", corpoLoteAnalise("0192b6a0-7c1e-7e4f-9a55-3b9d1f2e9a05", []pgtype.UUID{e.a.contato, outro}, nil), http.StatusAccepted)
	e.exec(t, `UPDATE minutas SET estado = 'pronta', valores_colunas = '{"Risco": "=HYPERLINK(\"x\")", "Prazo": "15; dias"}' WHERE id = $1`, l.Linhas[0].MinutaID)
	r := e.chamar(t, "GET", "/v1/lotes/"+l.ID+"/planilha", "sessao-a", "")
	if r.Code != http.StatusOK || !strings.HasPrefix(r.Header().Get("Content-Disposition"), "attachment;") ||
		!strings.HasPrefix(r.Header().Get("Content-Type"), "text/csv") {
		t.Fatalf("planilha = %d %v", r.Code, r.Header())
	}
	quero := "\ufeffContato;Risco;Prazo;Situação\r\n" + nomeCliente + `;"'=HYPERLINK(""x"")";"15; dias";Pronta` + "\r\nOutro;;;Gerando\r\n"
	if r.Body.String() != quero {
		t.Errorf("csv = %q", r.Body.String())
	}
	if r := e.chamar(t, "GET", "/v1/lotes/"+l.ID+"/planilha", "sessao-b", ""); r.Code != http.StatusNotFound {
		t.Errorf("B = %d", r.Code)
	}
	if r := e.chamar(t, "GET", "/v1/lotes/"+l.ID+"/planilha", "", ""); r.Code != http.StatusUnauthorized {
		t.Errorf("sem sessão = %d", r.Code)
	}
	minuta := `{"contatoIds":["` + e.a.contato.String() + `","` + outro.String() + `"],"titulo":"Revisional","instrucao":"x",` +
		`"chaveIdempotencia":"0192b6a0-7c1e-7e4f-9a55-3b9d1f2e9a06"}`
	lm := e.lote(t, "POST", "/v1/lotes", minuta, http.StatusAccepted)
	if lm.Tipo != TipoLoteMinuta || lm.Linhas != nil {
		t.Errorf("lote minuta = %+v", lm)
	}
	if r := e.chamar(t, "GET", "/v1/lotes/"+lm.ID+"/planilha", "sessao-a", ""); r.Code != http.StatusConflict {
		t.Errorf("planilha de lote minuta = %d", r.Code)
	}
}

func TestSepararColunas(t *testing.T) {
	colunas := []string{"Risco", "Valor"}
	devolver := func(s string) string { return strings.ReplaceAll(s, "[NOME_0001]", "Ana") }
	texto, v := separarColunas("# A\n\ntexto {\"colunas\": 1}\n\n{\"colunas\": {\"RISCO\": \"[NOME_0001] perde\", \"Valor\": 1200}}", colunas, colunas, devolver)
	if texto != "# A\n\ntexto {\"colunas\": 1}" || v["Risco"] != "Ana perde" || v["Valor"] != "1200" {
		t.Errorf("separar = %q %+v", texto, v)
	}
	texto, v = separarColunas("# A\n\n{\"colunas\": {quebrado", colunas, colunas, devolver)
	if texto != "# A" || v["Risco"] != "" || len(v) != 2 {
		t.Errorf("bloco quebrado = %q %+v", texto, v)
	}
	if c := protegerCelulas([]string{"-1", "+a", "@b", "\tc", "ok", ""}); strings.Join(c, "|") != "'-1|'+a|'@b|'\tc|ok|" {
		t.Errorf("proteger = %q", c)
	}
}

package agente

import (
	"net/http"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
)

// Cenário 6: arquivar desliga, solta as conversas e não apaga nada; escrever no arquivado é 404, ler continua.
func TestArquivarAgente(t *testing.T) {
	a := novoAmbiente(t)
	j := a.criar(t, "admin-a", "Trabalhista")
	if r := a.chamar(t, http.MethodPut, caminho(j, "/ligado"), "admin-a", `{"ligado":true}`); r.Code != http.StatusOK {
		t.Fatalf("ligar = %d %s", r.Code, r.Body)
	}
	c := novaConversa(t, a.pool, a.tenantA, "Maria")
	if _, err := a.pool.Exec(t.Context(), "UPDATE conversas SET agente_id = $1 WHERE id = $2", *j.ID, c.conversa); err != nil {
		t.Fatal(err)
	}
	r := a.chamar(t, http.MethodPost, caminho(j, "/arquivar"), "admin-a", "")
	arq := decodificar(t, r.Body.Bytes())
	if r.Code != http.StatusOK || arq.Ligado || arq.ArquivadoEm == nil {
		t.Fatalf("arquivar = %d %s", r.Code, r.Body)
	}
	var agente pgtype.UUID
	if err := a.pool.QueryRow(t.Context(), "SELECT agente_id FROM conversas WHERE id = $1", c.conversa).Scan(&agente); err != nil || agente.Valid {
		t.Fatalf("conversa ainda com o agente arquivado: %v %v", agente, err)
	}
	escritas := [][3]string{
		{http.MethodPost, "/arquivar", ""}, {http.MethodPost, "/duplicar", ""},
		{http.MethodPut, "/cadastro", corpoCadastro("Outro")}, {http.MethodPut, "/ligado", `{"ligado":true}`},
		{http.MethodPut, "/rascunho", `{"instrucoes":"Instruções novas.","palavras":[]}`}, {http.MethodPost, "/publicar", ""},
		{http.MethodPost, "/versoes/1/reverter", ""}, {http.MethodPut, "/numeros", `{"todos":true,"numeros":[],"instagram":true}`},
		{http.MethodPost, "/testar", `{"mensagem":"oi","versao":"publicada"}`},
	}
	for _, e := range escritas {
		if r := a.chamar(t, e[0], caminho(j, e[1]), "admin-a", e[2]); r.Code != http.StatusNotFound {
			t.Errorf("%s %s no arquivado = %d, quero 404", e[0], e[1], r.Code)
		}
	}
	if r := a.chamar(t, http.MethodGet, caminho(j, "/versoes"), "atend-a", ""); r.Code != http.StatusOK {
		t.Fatalf("histórico do arquivado = %d", r.Code)
	}
	por := a.listar(t, "atend-a")
	if l := por[PapelCriado]; l.ArquivadoEm == nil {
		t.Fatalf("arquivado some da lista: %+v", l)
	}
}

// Cenário 7: números do escritório entram; número de outro escritório é 400 e nada muda.
func TestNumerosDoAgente(t *testing.T) {
	a := novoAmbiente(t)
	j := a.criar(t, "admin-a", "Trabalhista")
	doA, doB := numeroDe(t, a, a.tenantA), numeroDe(t, a, a.tenantB)
	r := a.chamar(t, http.MethodPut, caminho(j, "/numeros"), "admin-a", `{"todos":false,"numeros":["`+doA.String()+`"],"instagram":false}`)
	n := decodificar(t, r.Body.Bytes()).Numeros
	if r.Code != http.StatusOK || *n.Todos || *n.Instagram || len(*n.Numeros) != 1 || (*n.Numeros)[0] != doA {
		t.Fatalf("números = %d %s", r.Code, r.Body)
	}
	r = a.chamar(t, http.MethodPut, caminho(j, "/numeros"), "admin-a", `{"todos":false,"numeros":["`+doB.String()+`"],"instagram":true}`)
	if r.Code != http.StatusBadRequest {
		t.Fatalf("número do outro escritório = %d, quero 400", r.Code)
	}
	if n := *a.listar(t, "admin-a")[PapelCriado].Numeros; *n.Instagram || len(*n.Numeros) != 1 {
		t.Fatalf("o 400 mudou os números: %+v", n)
	}
	if r := a.chamar(t, http.MethodPut, "/v1/agentes/atendimento/numeros", "admin-a", `{"todos":true,"numeros":[],"instagram":true}`); r.Code != http.StatusBadRequest {
		t.Fatalf("números do papel do sistema = %d, quero 400", r.Code)
	}
}

func numeroDe(t *testing.T, a ambiente, tenant pgtype.UUID) pgtype.UUID {
	t.Helper()
	var id pgtype.UUID
	err := a.pool.QueryRow(t.Context(), `INSERT INTO canais_whatsapp (tenant_id, waba_id, phone_number_id, token_hash,
		verify_token_hash, token_cifrado) SELECT $1, 'waba', p, sha256(p::bytea), sha256(p::bytea), 'x'
		FROM (SELECT uuidv7()::text AS p) n RETURNING id`, tenant).Scan(&id)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

// Agente criado de outro escritório: 404 em toda rota, antes de ler o corpo; atendente não escreve.
func TestCriadoSoDoTenant(t *testing.T) {
	a := novoAmbiente(t)
	j := a.criar(t, "admin-a", "Trabalhista")
	rotas := [][2]string{
		{http.MethodPut, "/cadastro"}, {http.MethodPost, "/duplicar"}, {http.MethodPost, "/arquivar"},
		{http.MethodPut, "/numeros"}, {http.MethodPut, "/ligado"}, {http.MethodPut, "/rascunho"},
		{http.MethodPost, "/publicar"}, {http.MethodGet, "/versoes"}, {http.MethodPost, "/versoes/1/reverter"},
		{http.MethodPost, "/testar"},
	}
	for _, rt := range rotas {
		if r := a.chamar(t, rt[0], caminho(j, rt[1]), "admin-b", "{"); r.Code != http.StatusNotFound {
			t.Errorf("B em %s %s = %d, quero 404", rt[0], rt[1], r.Code)
		}
		if rt[0] != http.MethodGet {
			if r := a.chamar(t, rt[0], caminho(j, rt[1]), "atend-a", "{}"); r.Code != http.StatusForbidden {
				t.Errorf("atendente em %s %s = %d, quero 403", rt[0], rt[1], r.Code)
			}
		}
	}
	if r := a.chamar(t, http.MethodPut, "/v1/agentes/qualquer/ligado", "admin-a", `{"ligado":true}`); r.Code != http.StatusBadRequest {
		t.Fatalf("chave inválida = %d, quero 400", r.Code)
	}
}

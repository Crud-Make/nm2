package producao

import (
	"net/http"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/producao/internal/db"
)

// Cenários 4 a 6 e 32: preenchido no servidor com cliente e processo do tenant; o que falta vira [marcador];
// a mesma Idempotency-Key devolve o mesmo documento.
func TestProducao_GerarPreencheDaPasta(t *testing.T) {
	e := novosEscritorios(t)
	adv := e.usuario(t, "a", "Dra. Laura", "atendente")
	cliente := e.inserir(t, `INSERT INTO clientes (tenant_id, nome, rg, advogado_id) VALUES ($1, 'Maria Souza', '12.345', $2) RETURNING id`, e.tenant["a"], adv)
	proc := e.inserir(t, `INSERT INTO processos (tenant_id, numero_cnj, parte_contraria) VALUES ($1, '00012345520268260100', 'INSS') RETURNING id`, e.tenant["a"])
	id := e.modelo(t, "a", "Inicial", "{{cliente_nome}}, RG {{cliente_rg}}, CEP {{cliente_cep}}, {{processo_numero}} no {{processo_tribunal}} {{processo_vara}} contra {{parte_contraria}}, por {{advogado_nome}}")
	corpo := `{"modeloId":"` + id + `","clienteId":"` + cliente.String() + `","processoId":"` + proc.String() + `"}`
	chave := "0190a000-0000-7000-8000-0000000000aa"
	st, d := e.pedir(t, "a", http.MethodPost, "/v1/documentos-producao", corpo, "Idempotency-Key", chave)
	quero := "Maria Souza, RG 12.345, CEP [cliente_cep], 0001234-55.2026.8.26.0100 no TJSP [processo_vara] contra INSS, por Dra. Laura"
	if st != http.StatusCreated || d["conteudo"] != quero || d["status"] != "rascunho" || d["marcadoresFaltando"] != float64(2) {
		t.Fatalf("gerar = %d %v", st, d)
	}
	if _, de_novo := e.pedir(t, "a", http.MethodPost, "/v1/documentos-producao", corpo, "Idempotency-Key", chave); de_novo["id"] != d["id"] {
		t.Errorf("repetir a chave gerou outro documento: %v", de_novo["id"])
	}
	_, sem := e.pedir(t, "a", http.MethodPost, "/v1/documentos-producao", `{"modeloId":"`+id+`"}`)
	if !strings.HasPrefix(sem["conteudo"].(string), "[cliente_nome], RG [cliente_rg]") || !strings.HasSuffix(sem["conteudo"].(string), "por Usuário a") {
		t.Errorf("sem pasta: advogado é quem gera e o resto [marcador]: %q", sem["conteudo"])
	}
	_, lista := e.pedir(t, "a", http.MethodGet, "/v1/documentos-producao?tipo=peticao&porPagina=1", "")
	if len(lista["itens"].([]any)) != 1 || lista["proximoCursor"] == nil {
		t.Fatalf("primeira página = %v", lista)
	}
	_, resto := e.pedir(t, "a", http.MethodGet, "/v1/documentos-producao?tipo=peticao&cursor="+lista["proximoCursor"].(string), "")
	item := resto["itens"].([]any)[0].(map[string]any)
	if len(resto["itens"].([]any)) != 1 || item["cliente"].(map[string]any)["nome"] != "Maria Souza" || resto["proximoCursor"] != nil {
		t.Errorf("segunda página = %v", resto)
	}
}

// Cenários 8 e 34 (A DEFINIR 7 e 13): finalizado continua editável; versão velha = 409.
func TestProducao_SalvarComVersao(t *testing.T) {
	e := novosEscritorios(t)
	_, d := e.pedir(t, "a", http.MethodPost, "/v1/documentos-producao", `{"modeloId":"`+e.modelo(t, "a", "M", "x")+`"}`)
	url := "/v1/documentos-producao/" + d["id"].(string)
	st, s := e.pedir(t, "a", http.MethodPut, url, `{"nome":"Peça","conteudo":"novo","status":"finalizado","versao":1}`)
	if st != http.StatusOK || s["versao"] != float64(2) || s["status"] != "finalizado" {
		t.Fatalf("salvar = %d %v", st, s)
	}
	if st, _ := e.pedir(t, "a2", http.MethodPut, url, `{"nome":"Peça","conteudo":"outro","status":"finalizado","versao":1}`); st != http.StatusConflict {
		t.Errorf("versão velha = %d, quero 409", st)
	}
	if st, _ := e.pedir(t, "a", http.MethodPut, url, `{"nome":"Peça","conteudo":"ainda edita","status":"finalizado","versao":2}`); st != http.StatusOK {
		t.Errorf("finalizado editar = %d", st)
	}
	for _, corpo := range []string{`{"nome":" ","conteudo":"","status":"rascunho","versao":3}`, `{"nome":"n","conteudo":"","status":"pronto","versao":3}`} {
		if st, _ := e.pedir(t, "a", http.MethodPut, url, corpo); st != http.StatusUnprocessableEntity {
			t.Errorf("salvar %s = %d, quero 422", corpo, st)
		}
	}
	if st, _ := e.pedir(t, "a", http.MethodDelete, url, ""); st != http.StatusNoContent {
		t.Errorf("apagar = %d", st)
	}
	if st, _ := e.pedir(t, "a", http.MethodGet, url, ""); st != http.StatusNotFound {
		t.Errorf("abrir apagado = %d", st)
	}
}

// Isolamento: o escritório B não lê, não edita, não favorita e não usa nada do A (404, nunca 403).
func TestProducao_TenantBNaoAlcancaA(t *testing.T) {
	e := novosEscritorios(t)
	modelo := e.modelo(t, "a", "Do A", "{{cliente_nome}}")
	cliente := e.inserir(t, `INSERT INTO clientes (tenant_id, nome) VALUES ($1, 'Cliente do A') RETURNING id`, e.tenant["a"])
	proc := e.inserir(t, `INSERT INTO processos (tenant_id, numero_cnj) VALUES ($1, '00012345520268260100') RETURNING id`, e.tenant["a"])
	_, d := e.pedir(t, "a", http.MethodPost, "/v1/documentos-producao", `{"modeloId":"`+modelo+`"}`)
	doc := "/v1/documentos-producao/" + d["id"].(string)
	meu := e.modelo(t, "b", "Do B", "{{cliente_nome}}")
	for _, p := range [][3]string{
		{http.MethodPatch, "/v1/modelos-producao/" + modelo, `{"tipo":"peticao","categoria":"c","nome":"n"}`},
		{http.MethodDelete, "/v1/modelos-producao/" + modelo, ""},
		{http.MethodPut, "/v1/modelos-producao/" + modelo + "/favorito", ""},
		{http.MethodPost, "/v1/documentos-producao", `{"modeloId":"` + modelo + `"}`},
		{http.MethodPost, "/v1/documentos-producao", `{"modeloId":"` + meu + `","clienteId":"` + cliente.String() + `"}`},
		{http.MethodPost, "/v1/documentos-producao", `{"modeloId":"` + meu + `","processoId":"` + proc.String() + `"}`},
		{http.MethodGet, doc, ""},
		{http.MethodPut, doc, `{"nome":"n","conteudo":"","status":"rascunho","versao":1}`},
		{http.MethodDelete, doc, ""},
	} {
		if st, _ := e.pedir(t, "b", p[0], p[1], p[2]); st != http.StatusNotFound {
			t.Errorf("B %s %s = %d, quero 404", p[0], p[1], st)
		}
	}
	if _, p := e.pedir(t, "b", http.MethodGet, "/v1/modelos-producao?tipo=peticao", ""); strings.Join(nomes(p), ",") != "Do B" {
		t.Errorf("B listou %v", nomes(p))
	}
	e.pedir(t, "a", http.MethodPut, "/v1/modelos-producao/"+modelo+"/favorito", "")
	var idModelo, usuarioA pgtype.UUID
	_ = idModelo.Scan(modelo)
	if err := e.pool.QueryRow(t.Context(), `SELECT usuario_id FROM favoritos_producao WHERE modelo_id = $1`, idModelo).Scan(&usuarioA); err != nil {
		t.Fatal(err)
	}
	if fav, err := db.New(e.pool).EhFavorito(t.Context(), db.EhFavoritoParams{TenantID: e.tenant["b"], ModeloID: idModelo, UsuarioID: usuarioA}); err != nil || fav {
		t.Errorf("EhFavorito pelo tenant B = %v, %v", fav, err)
	}
	if _, p := e.pedir(t, "b", http.MethodGet, "/v1/documentos-producao", ""); len(p["itens"].([]any)) != 0 {
		t.Errorf("B listou documentos do A: %v", p)
	}
}

// Decisão de 05/11 (034): protocolada só depois de finalizado, com a data da transição; voltar apaga a data.
func TestProducao_Protocolar(t *testing.T) {
	e := novosEscritorios(t)
	_, d := e.pedir(t, "a", http.MethodPost, "/v1/documentos-producao", `{"modeloId":"`+e.modelo(t, "a", "M", "x")+`"}`)
	url := "/v1/documentos-producao/" + d["id"].(string)
	if st, _ := e.pedir(t, "a", http.MethodPut, url, `{"nome":"Peça","conteudo":"x","status":"protocolada","versao":1}`); st != http.StatusUnprocessableEntity {
		t.Errorf("protocolar rascunho = %d, quero 422", st)
	}
	e.pedir(t, "a", http.MethodPut, url, `{"nome":"Peça","conteudo":"x","status":"finalizado","versao":1}`)
	st, p := e.pedir(t, "a", http.MethodPut, url, `{"nome":"Peça","conteudo":"x","status":"protocolada","versao":2}`)
	if st != http.StatusOK || p["status"] != "protocolada" || p["protocoladaEm"] == nil {
		t.Fatalf("protocolar finalizada = %d %v", st, p)
	}
	st, p = e.pedir(t, "a", http.MethodPut, url, `{"nome":"Peça","conteudo":"x","status":"finalizado","versao":3}`)
	if st != http.StatusOK || p["protocoladaEm"] != nil {
		t.Errorf("voltar a finalizado = %d %v, quero sem protocoladaEm", st, p)
	}
	if st, _ := e.pedir(t, "b", http.MethodPut, url, `{"nome":"Peça","conteudo":"x","status":"protocolada","versao":4}`); st != http.StatusNotFound {
		t.Errorf("outro escritório protocolar = %d, quero 404", st)
	}
}

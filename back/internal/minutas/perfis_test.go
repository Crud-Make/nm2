package minutas

import (
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/servidor"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// Spec 056-B1, perfis de escrita (item 11): dono, nome único por dono, campos do contrato, peças de estilo do dono em
// ordem, PUT troca tudo, POST idempotente, apagar.

const camposValidos = `{"tom": "firme e técnico", "formalidade": "formal", "extensao": "media", "usar": ["data venia"]}`

// estiloDe grava uma peça de estilo do usuário no estado dado e devolve o id.
func (e ambiente) estiloDe(t *testing.T, esc escritorio, usuario pgtype.UUID, estado, texto string) pgtype.UUID {
	t.Helper()
	return e.uuid(t, `INSERT INTO arquivos_minuta (tenant_id, tipo, nome_arquivo, mime, tamanho, sha256, estado, texto, criado_por)
		VALUES ($1, 'estilo', 'peca.pdf', 'application/pdf', 1, uuidv7()::text, $2, $3, $4) RETURNING id`, esc.tenant, estado, texto, usuario)
}

// colega é um admin do escritório A com sessão própria: nem ele vê o perfil do advogado.
func (e *ambiente) colega(t *testing.T) pgtype.UUID {
	t.Helper()
	id := e.uuid(t, `INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
		VALUES ($1, uuidv7()::text || '@x.com', 'colega', 'admin', 'h') RETURNING id`, e.a.tenant)
	v := sessoesFalsas{
		"sessao-a":      {TenantID: e.a.tenant, UsuarioID: e.a.usuario, Papel: sessao.Atendente},
		"sessao-b":      {TenantID: e.b.tenant, UsuarioID: e.b.usuario, Papel: sessao.Atendente},
		"sessao-colega": {TenantID: e.a.tenant, UsuarioID: id, Papel: sessao.Admin},
	}
	e.h = servidor.New(nil, "dev", e.m.Rotas(v)...)
	return id
}

func corpoPerfilTeste(nome, campos, chave string, pecas ...pgtype.UUID) string {
	ids := make([]string, 0, len(pecas))
	for _, p := range pecas {
		ids = append(ids, p.String())
	}
	b, _ := json.Marshal(map[string]any{"nome": nome, "campos": json.RawMessage(campos), "pecaIds": ids, "chaveIdempotencia": chave})
	return string(b)
}

func (e ambiente) criarPerfil(t *testing.T, cookie, corpo string, quero int) PerfilEscrita {
	t.Helper()
	resp := e.chamar(t, http.MethodPost, "/v1/perfis-escrita", cookie, corpo)
	if resp.Code != quero {
		t.Fatalf("criar perfil = %d %s, quero %d", resp.Code, resp.Body, quero)
	}
	var p PerfilEscrita
	_ = json.Unmarshal(resp.Body.Bytes(), &p)
	return p
}

func TestPerfilCriaIdempotenteComPecasEmOrdem(t *testing.T) {
	e := novoAmbiente(t)
	p1, p2 := e.estiloDe(t, e.a, e.a.usuario, "pronto", "a"), e.estiloDe(t, e.a, e.a.usuario, "extraindo", "")
	corpo := corpoPerfilTeste("Contestação trabalhista", camposValidos, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2eb001", p2, p1)
	p := e.criarPerfil(t, "sessao-a", corpo, http.StatusCreated)
	if p.Nome != "Contestação trabalhista" || p.Campos.Tom != "firme e técnico" || !slices.Equal(p.PecaIDs, []string{p2.String(), p1.String()}) {
		t.Fatalf("perfil = %+v", p)
	}
	if de := e.criarPerfil(t, "sessao-a", corpo, http.StatusCreated); de.ID != p.ID {
		t.Errorf("mesma chave criou outro perfil: %s != %s", de.ID, p.ID)
	}
	if n := e.contar(t, "SELECT count(*) FROM perfis_escrita WHERE tenant_id = $1", e.a.tenant); n != 1 {
		t.Errorf("perfis = %d, quero 1", n)
	}
	repetido := corpoPerfilTeste("Contestação trabalhista", camposValidos, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2eb002")
	e.criarPerfil(t, "sessao-a", repetido, http.StatusConflict)
	resp := e.chamar(t, http.MethodGet, "/v1/perfis-escrita/"+p.ID, "sessao-a", "")
	var visto PerfilEscrita
	if _ = json.Unmarshal(resp.Body.Bytes(), &visto); resp.Code != http.StatusOK || !slices.Equal(visto.PecaIDs, p.PecaIDs) {
		t.Errorf("ver = %d %s", resp.Code, resp.Body)
	}
}

func TestPerfilCamposEPecasForaDoContrato(t *testing.T) {
	e := novoAmbiente(t)
	colega := e.colega(t)
	casos := map[string]string{
		"formalidade fora da lista": `{"tom": "x", "formalidade": "rebuscada", "extensao": "media"}`,
		"sem tom":                   `{"formalidade": "formal", "extensao": "media"}`,
		"campo desconhecido":        `{"tom": "x", "formalidade": "formal", "extensao": "media", "cor": "azul"}`,
		"tom longo":                 `{"tom": "` + strings.Repeat("a", 301) + `", "formalidade": "formal", "extensao": "media"}`,
		"expressão vazia":           `{"tom": "x", "formalidade": "formal", "extensao": "media", "evitar": [""]}`,
	}
	for nome, campos := range casos {
		t.Run(nome, func(t *testing.T) {
			e.criarPerfil(t, "sessao-a", corpoPerfilTeste("P", campos, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2eb010"), http.StatusUnprocessableEntity)
		})
	}
	minha := e.estiloDe(t, e.a, e.a.usuario, "pronto", "a")
	doColega := e.estiloDe(t, e.a, colega, "pronto", "b")
	processo := e.documento(t, e.a, "pronto", "processo")
	for nome, pecas := range map[string][]pgtype.UUID{
		"peça do colega": {minha, doColega}, "documento do processo": {processo}, "repetida": {minha, minha},
	} {
		t.Run(nome, func(t *testing.T) {
			e.criarPerfil(t, "sessao-a", corpoPerfilTeste("P", camposValidos, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2eb011", pecas...), http.StatusUnprocessableEntity)
		})
	}
	if n := e.contar(t, "SELECT count(*) FROM perfis_escrita WHERE tenant_id = $1", e.a.tenant); n != 0 {
		t.Errorf("perfil inválido gravou %d linhas", n)
	}
	if resp := e.chamar(t, http.MethodPost, "/v1/perfis-escrita", "sessao-a", `{"nome": "P", "campos": {}`); resp.Code != http.StatusBadRequest {
		t.Errorf("JSON quebrado = %d, quero 400", resp.Code)
	}
}

// Nem o admin do mesmo escritório vê, edita ou apaga o perfil de outra pessoa; o outro tenant também não; sem sessão, 401.
func TestPerfilSoDoDono(t *testing.T) {
	e := novoAmbiente(t)
	e.colega(t)
	p := e.criarPerfil(t, "sessao-a", corpoPerfilTeste("Recursos", camposValidos, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2eb020"), http.StatusCreated)
	edicao := corpoPerfilTeste("Outro", camposValidos, "")
	for _, cookie := range []string{"sessao-colega", "sessao-b"} {
		for _, metodo := range []string{http.MethodGet, http.MethodPut, http.MethodDelete} {
			if resp := e.chamar(t, metodo, "/v1/perfis-escrita/"+p.ID, cookie, edicao); resp.Code != http.StatusNotFound {
				t.Errorf("%s por %s = %d, quero 404", metodo, cookie, resp.Code)
			}
		}
		resp := e.chamar(t, http.MethodGet, "/v1/perfis-escrita", cookie, "")
		if resp.Code != http.StatusOK || strings.Contains(resp.Body.String(), p.ID) {
			t.Errorf("lista de %s = %d %s", cookie, resp.Code, resp.Body)
		}
	}
	// O mesmo nome é livre para outra pessoa.
	e.criarPerfil(t, "sessao-colega", corpoPerfilTeste("Recursos", camposValidos, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2eb021"), http.StatusCreated)
	if resp := e.chamar(t, http.MethodGet, "/v1/perfis-escrita", "", ""); resp.Code != http.StatusUnauthorized {
		t.Errorf("sem sessão = %d, quero 401", resp.Code)
	}
}

func TestPerfilPutTrocaTudoEApagar(t *testing.T) {
	e := novoAmbiente(t)
	p1, p2, p3 := e.estiloDe(t, e.a, e.a.usuario, "pronto", "a"), e.estiloDe(t, e.a, e.a.usuario, "pronto", "b"), e.estiloDe(t, e.a, e.a.usuario, "pronto", "c")
	p := e.criarPerfil(t, "sessao-a", corpoPerfilTeste("Recursos", camposValidos, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2eb030", p1, p2), http.StatusCreated)
	e.criarPerfil(t, "sessao-a", corpoPerfilTeste("Iniciais", camposValidos, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2eb031"), http.StatusCreated)
	novo := corpoPerfilTeste("Recursos especiais", `{"tom": "sereno", "formalidade": "simples", "extensao": "concisa"}`, "", p3, p1)
	for range 2 { // repetir o mesmo corpo dá o mesmo resultado
		resp := e.chamar(t, http.MethodPut, "/v1/perfis-escrita/"+p.ID, "sessao-a", novo)
		var editado PerfilEscrita
		_ = json.Unmarshal(resp.Body.Bytes(), &editado)
		if resp.Code != http.StatusOK || editado.Nome != "Recursos especiais" || editado.Campos.Usar != nil ||
			!slices.Equal(editado.PecaIDs, []string{p3.String(), p1.String()}) {
			t.Fatalf("editar = %d %s", resp.Code, resp.Body)
		}
	}
	if resp := e.chamar(t, http.MethodPut, "/v1/perfis-escrita/"+p.ID, "sessao-a", corpoPerfilTeste("Iniciais", camposValidos, "")); resp.Code != http.StatusConflict {
		t.Errorf("editar para nome de outro perfil = %d, quero 409", resp.Code)
	}
	e.exec(t, "DELETE FROM arquivos_minuta WHERE id = $1", p3) // tirar a peça de estilo a tira do perfil
	if v := e.chamar(t, http.MethodGet, "/v1/perfis-escrita/"+p.ID, "sessao-a", ""); strings.Contains(v.Body.String(), p3.String()) {
		t.Errorf("peça apagada continua no perfil: %s", v.Body)
	}
	if resp := e.chamar(t, http.MethodDelete, "/v1/perfis-escrita/"+p.ID, "sessao-a", ""); resp.Code != http.StatusNoContent {
		t.Fatalf("apagar = %d", resp.Code)
	}
	if resp := e.chamar(t, http.MethodDelete, "/v1/perfis-escrita/"+p.ID, "sessao-a", ""); resp.Code != http.StatusNotFound {
		t.Errorf("apagar de novo = %d, quero 404", resp.Code)
	}
	if n := e.contar(t, "SELECT count(*) FROM arquivos_minuta WHERE id = ANY($1::uuid[])", []pgtype.UUID{p1, p2}); n != 2 {
		t.Errorf("apagar o perfil levou as peças de estilo: sobraram %d", n)
	}
}

// Mais de 10 peças é 422 no POST e no PUT; o nome repetido é 409 pelo HTTP também depois de tirar os espaços.
func TestPerfilOnzePecasENomeRepetido(t *testing.T) {
	e := novoAmbiente(t)
	onze := make([]pgtype.UUID, 0, 11)
	for range 11 {
		onze = append(onze, e.estiloDe(t, e.a, e.a.usuario, "pronto", "p"))
	}
	e.criarPerfil(t, "sessao-a", corpoPerfilTeste("Onze", camposValidos, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2eb040", onze...), http.StatusUnprocessableEntity)
	p := e.criarPerfil(t, "sessao-a", corpoPerfilTeste("  Recursos  ", camposValidos, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2eb041", onze[:10]...), http.StatusCreated)
	if p.Nome != "Recursos" || len(p.PecaIDs) != 10 {
		t.Errorf("perfil = nome %q, %d peças", p.Nome, len(p.PecaIDs))
	}
	if resp := e.chamar(t, http.MethodPut, "/v1/perfis-escrita/"+p.ID, "sessao-a", corpoPerfilTeste("Recursos", camposValidos, "", onze...)); resp.Code != http.StatusUnprocessableEntity {
		t.Errorf("PUT com 11 peças = %d, quero 422", resp.Code)
	}
	e.criarPerfil(t, "sessao-a", corpoPerfilTeste("Recursos ", camposValidos, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2eb042"), http.StatusConflict)
	e.criarPerfil(t, "sessao-a", corpoPerfilTeste("   ", camposValidos, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2eb043"), http.StatusUnprocessableEntity)
}

// Byte NUL em qualquer texto do perfil é 422, nunca o 500 do Postgres; o UTF-8 inválido também (na entrada do caso de uso).
func TestPerfilComNULOuUTF8Invalido422(t *testing.T) {
	e := novoAmbiente(t)
	casos := map[string]string{
		"nome":      corpoPerfilTeste(`a\u0000b`, camposValidos, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2eb050"),
		"tom":       corpoPerfilTeste("P", `{"tom": "a\u0000", "formalidade": "formal", "extensao": "media"}`, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2eb051"),
		"estrutura": corpoPerfilTeste("P", `{"tom": "a", "estrutura": "\u0000", "formalidade": "formal", "extensao": "media"}`, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2eb052"),
		"usar":      corpoPerfilTeste("P", `{"tom": "a", "usar": ["x\u0000"], "formalidade": "formal", "extensao": "media"}`, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2eb053"),
		"evitar":    corpoPerfilTeste("P", `{"tom": "a", "evitar": ["\u0000"], "formalidade": "formal", "extensao": "media"}`, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2eb054"),
	}
	for nome, corpo := range casos {
		t.Run(nome, func(t *testing.T) {
			e.criarPerfil(t, "sessao-a", strings.ReplaceAll(corpo, `\\u0000`, `\u0000`), http.StatusUnprocessableEntity)
		})
	}
	quem := Quem{TenantID: e.a.tenant, UsuarioID: e.a.usuario}
	invalido := EntradaPerfil{Nome: "P\xff", Campos: CamposPerfil{Tom: "a", Formalidade: "formal", Extensao: "media"}}
	if _, err := e.m.CriarPerfil(t.Context(), quem, invalido, e.uuid(t, "SELECT uuidv7()")); !errors.Is(err, ErrPerfilInvalido) {
		t.Errorf("nome com UTF-8 inválido = %v, quero ErrPerfilInvalido", err)
	}
	invalido.Nome, invalido.Campos.Usar = "P", []string{"\xff"}
	if _, err := e.m.CriarPerfil(t.Context(), quem, invalido, e.uuid(t, "SELECT uuidv7()")); !errors.Is(err, ErrPerfilInvalido) {
		t.Errorf("expressão com UTF-8 inválido = %v, quero ErrPerfilInvalido", err)
	}
}

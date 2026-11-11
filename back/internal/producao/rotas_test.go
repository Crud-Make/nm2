package producao

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/back/internal/plataforma/servidor"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/back/internal/usuario"
)

// Spec 034-A pelas rotas: modelos, favoritos, usar modelo e editor.

type sessoesFalsas map[string]sessao.Identidade

func (s sessoesFalsas) Validar(_ context.Context, hash []byte) (sessao.Identidade, error) {
	for token, id := range s {
		if string(sessao.HashToken(token)) == string(hash) {
			return id, nil
		}
	}
	return sessao.Identidade{}, sessao.ErrSemSessao
}

type escritorios struct {
	h      http.Handler
	pool   *pgxpool.Pool
	tenant map[string]pgtype.UUID
}

// novosEscritorios: "a" e "a2" são do escritório A (a2 é admin), "b" do B.
func novosEscritorios(t *testing.T) escritorios {
	t.Helper()
	pool := testebanco.Pool(t)
	e := escritorios{pool: pool, tenant: map[string]pgtype.UUID{}}
	e.tenant["a"] = e.inserir(t, `INSERT INTO tenants (nome) VALUES ('Escritório A') RETURNING id`)
	e.tenant["b"] = e.inserir(t, `INSERT INTO tenants (nome) VALUES ('Escritório B') RETURNING id`)
	e.tenant["a2"] = e.tenant["a"]
	s := sessoesFalsas{}
	for token, papel := range map[string]sessao.Papel{"a": sessao.Atendente, "a2": sessao.Admin, "b": sessao.Atendente} {
		s[token] = sessao.Identidade{TenantID: e.tenant[token], UsuarioID: e.usuario(t, token, "Usuário "+token, string(papel)), Papel: papel}
	}
	e.h = servidor.New(pool, "teste", Rotas(s, pool, usuario.New(pool).Nomes)...)
	return e
}

func (e escritorios) inserir(t *testing.T, sql string, args ...any) pgtype.UUID {
	t.Helper()
	var id pgtype.UUID
	if err := e.pool.QueryRow(t.Context(), sql, args...).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

func (e escritorios) usuario(t *testing.T, token, nome, papel string) pgtype.UUID {
	t.Helper()
	return e.inserir(t, `INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
		VALUES ($1, uuidv7()::text || '@teste.local', $2, $3, 'x') RETURNING id`, e.tenant[token], nome, papel)
}

func (e escritorios) pedir(t *testing.T, token, metodo, caminho, corpo string, cabecalhos ...string) (int, map[string]any) {
	t.Helper()
	r := httptest.NewRequestWithContext(t.Context(), metodo, caminho, strings.NewReader(corpo))
	if token != "" {
		r.Header.Set("Cookie", sessao.NomeCookie+"="+token)
	}
	for i := 0; i+1 < len(cabecalhos); i += 2 {
		r.Header.Set(cabecalhos[i], cabecalhos[i+1])
	}
	w := httptest.NewRecorder()
	e.h.ServeHTTP(w, r)
	var saida map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &saida)
	return w.Code, saida
}

func (e escritorios) modelo(t *testing.T, token, nome, conteudo string) string {
	t.Helper()
	corpo, _ := json.Marshal(map[string]string{"tipo": "peticao", "categoria": "Inicial", "nome": nome, "conteudo": conteudo})
	st, p := e.pedir(t, token, http.MethodPost, "/v1/modelos-producao", string(corpo))
	if st != http.StatusCreated {
		t.Fatalf("criar modelo = %d %v", st, p)
	}
	return p["id"].(string)
}

func nomes(p map[string]any) []string {
	var r []string
	for _, i := range p["itens"].([]any) {
		r = append(r, i.(map[string]any)["nome"].(string))
	}
	return r
}

const idQualquer = "/00000000-0000-7000-8000-000000000000"

func TestProducao_401(t *testing.T) {
	e := novosEscritorios(t)
	for _, p := range [][2]string{
		{http.MethodGet, "/v1/modelos-producao?tipo=peticao"}, {http.MethodPost, "/v1/modelos-producao"},
		{http.MethodGet, "/v1/modelos-producao/marcadores"}, {http.MethodPatch, "/v1/modelos-producao" + idQualquer},
		{http.MethodDelete, "/v1/modelos-producao" + idQualquer}, {http.MethodPut, "/v1/modelos-producao" + idQualquer + "/favorito"},
		{http.MethodDelete, "/v1/modelos-producao" + idQualquer + "/favorito"}, {http.MethodGet, "/v1/documentos-producao"},
		{http.MethodPost, "/v1/documentos-producao"}, {http.MethodGet, "/v1/documentos-producao" + idQualquer},
		{http.MethodPut, "/v1/documentos-producao" + idQualquer}, {http.MethodDelete, "/v1/documentos-producao" + idQualquer},
	} {
		if st, _ := e.pedir(t, "", p[0], p[1], `{}`); st != http.StatusUnauthorized {
			t.Errorf("%s %s sem sessão = %d, quero 401", p[0], p[1], st)
		}
	}
}

// Cenários 1, 2, 3 e 33: lista por nome com favoritos primeiro, só de quem clicou; busca; 422 com o campo.
func TestProducao_ModelosFavoritosEBusca(t *testing.T) {
	e := novosEscritorios(t)
	e.modelo(t, "a", "Contestação", "")
	recurso := e.modelo(t, "a", "Recurso", "")
	for range 2 { // repetir não duplica
		if st, _ := e.pedir(t, "a", http.MethodPut, "/v1/modelos-producao/"+recurso+"/favorito", ""); st != http.StatusNoContent {
			t.Fatalf("favoritar = %d", st)
		}
	}
	if _, p := e.pedir(t, "a", http.MethodGet, "/v1/modelos-producao?tipo=peticao", ""); strings.Join(nomes(p), ",") != "Recurso,Contestação" {
		t.Errorf("lista de quem favoritou = %v", nomes(p))
	}
	if _, p := e.pedir(t, "a2", http.MethodGet, "/v1/modelos-producao?tipo=peticao", ""); strings.Join(nomes(p), ",") != "Contestação,Recurso" {
		t.Errorf("favorito vazou para outra pessoa: %v", nomes(p))
	}
	if _, p := e.pedir(t, "a", http.MethodGet, "/v1/modelos-producao?tipo=peticao&busca=CONTES", ""); strings.Join(nomes(p), ",") != "Contestação" {
		t.Errorf("busca = %v", nomes(p))
	}
	for _, corpo := range []string{`{"tipo":"outro","categoria":"c","nome":"n"}`, `{"tipo":"peticao","categoria":" ","nome":"n"}`, `{"tipo":"peticao","categoria":"c","nome":""}`} {
		if st, _ := e.pedir(t, "a", http.MethodPost, "/v1/modelos-producao", corpo); st != http.StatusUnprocessableEntity {
			t.Errorf("criar %s = %d, quero 422", corpo, st)
		}
	}
	if st, _ := e.pedir(t, "a", http.MethodDelete, "/v1/modelos-producao/"+recurso+"/favorito", ""); st != http.StatusNoContent {
		t.Errorf("desfavoritar = %d", st)
	}
}

// A DEFINIR 5: qualquer um edita; apagar só o autor ou admin; os documentos gerados ficam.
func TestProducaoRotas_ApagarModeloSoAutorOuAdmin(t *testing.T) {
	e := novosEscritorios(t)
	id := e.modelo(t, "a2", "Do admin", "texto")
	outro := e.modelo(t, "a2", "Outro", "")
	if st, p := e.pedir(t, "a", http.MethodPatch, "/v1/modelos-producao/"+id, `{"tipo":"documento","categoria":"c","nome":"Editado"}`); st != http.StatusOK || p["nome"] != "Editado" {
		t.Fatalf("editar por outro da equipe = %d %v", st, p)
	}
	_, doc := e.pedir(t, "a", http.MethodPost, "/v1/documentos-producao", `{"modeloId":"`+id+`"}`)
	if st, _ := e.pedir(t, "a", http.MethodDelete, "/v1/modelos-producao/"+id, ""); st != http.StatusForbidden {
		t.Errorf("apagar sem ser autor nem admin = %d, quero 403", st)
	}
	if st, _ := e.pedir(t, "a2", http.MethodDelete, "/v1/modelos-producao/"+id, ""); st != http.StatusNoContent {
		t.Errorf("autor apagar = %d", st)
	}
	if st, p := e.pedir(t, "a", http.MethodGet, "/v1/documentos-producao/"+doc["id"].(string), ""); st != http.StatusOK || p["modeloId"] != nil {
		t.Errorf("documento depois de apagar o modelo = %d %v", st, p)
	}
	autorA := e.modelo(t, "a", "Do atendente", "")
	if st, _ := e.pedir(t, "a2", http.MethodDelete, "/v1/modelos-producao/"+autorA, ""); st != http.StatusNoContent {
		t.Errorf("admin apagar modelo de outro = %d", st)
	}
	if st, _ := e.pedir(t, "a2", http.MethodDelete, "/v1/modelos-producao/"+outro, ""); st != http.StatusNoContent {
		t.Errorf("apagar = %d", st)
	}
}

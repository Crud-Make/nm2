package painel

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/plataforma/servidor"
)

// Spec 088, critérios 1 a 3: admin cria, a equipe vê, outro escritório não; atendente 403; 422; idempotência; encerrar.

func novaMesaInformes(t *testing.T) mesaLembretes {
	t.Helper()
	m := novaMesaLembretes(t)
	m.h = servidor.New(m.pool, "teste", RotasInformes(m.sessoes, m.pool)...)
	return m
}

func (m mesaLembretes) listarInformes(t *testing.T, quem string) []Informe {
	t.Helper()
	rec := m.pedir(t, quem, http.MethodGet, "/v1/informes", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("listar = %d %s", rec.Code, rec.Body)
	}
	var is []Informe
	if err := json.Unmarshal(rec.Body.Bytes(), &is); err != nil {
		t.Fatal(err)
	}
	return is
}

func corpoInforme(texto string) string {
	b, _ := json.Marshal(map[string]string{"texto": texto})
	return string(b)
}

func TestInformes_AdminCriaEquipeVeOutroTenantNao(t *testing.T) {
	m := novaMesaInformes(t)
	chave := "0192f0a4-0000-7000-8000-0000000000bb"
	var criado, repetido Informe
	for i, destino := range []*Informe{&criado, &repetido} {
		rec := m.pedir(t, "admin", http.MethodPost, "/v1/informes", corpoInforme("Prioridade: habeas corpus"),
			"Idempotency-Key", chave)
		if rec.Code != http.StatusCreated {
			t.Fatalf("criar %d = %d %s", i, rec.Code, rec.Body)
		}
		if err := json.Unmarshal(rec.Body.Bytes(), destino); err != nil {
			t.Fatal(err)
		}
	}
	if criado.ID != repetido.ID || criado.AutorNome != "Rita Admin" {
		t.Fatalf("idempotência ou autor: %+v %+v", criado, repetido)
	}
	if is := m.listarInformes(t, "ana"); len(is) != 1 || is[0].ID != criado.ID || is[0].Texto != "Prioridade: habeas corpus" {
		t.Fatalf("atendente do mesmo escritório vê %+v", is)
	}
	if is := m.listarInformes(t, "outro"); len(is) != 0 {
		t.Fatalf("outro escritório vê %+v", is)
	}
	if rec := m.pedir(t, "", http.MethodGet, "/v1/informes", ""); rec.Code != http.StatusUnauthorized {
		t.Fatalf("sem sessão = %d", rec.Code)
	}
}

func TestInformes_AtendenteNaoCriaNemEncerraETextoInvalido(t *testing.T) {
	m := novaMesaInformes(t)
	if rec := m.pedir(t, "ana", http.MethodPost, "/v1/informes", corpoInforme("oi")); rec.Code != http.StatusForbidden {
		t.Fatalf("atendente criar = %d", rec.Code)
	}
	for _, texto := range []string{"", "   ", strings.Repeat("é", 501)} {
		if rec := m.pedir(t, "admin", http.MethodPost, "/v1/informes", corpoInforme(texto)); rec.Code != http.StatusUnprocessableEntity {
			t.Fatalf("texto de %d runas = %d", len([]rune(texto)), rec.Code)
		}
	}
	if rec := m.pedir(t, "admin", http.MethodPost, "/v1/informes", corpoInforme(strings.Repeat("é", 500))); rec.Code != http.StatusCreated {
		t.Fatalf("500 caracteres = %d %s", rec.Code, rec.Body)
	}
	id := m.listarInformes(t, "admin")[0].ID.String()
	if rec := m.pedir(t, "ana", http.MethodPost, "/v1/informes/"+id+"/encerrar", ""); rec.Code != http.StatusForbidden {
		t.Fatalf("atendente encerrar = %d", rec.Code)
	}
}

func TestInformes_EncerrarSomeEDeNovo404(t *testing.T) {
	m := novaMesaInformes(t)
	rec := m.pedir(t, "admin", http.MethodPost, "/v1/informes", corpoInforme("Reunião às 14h"))
	var i Informe
	if err := json.Unmarshal(rec.Body.Bytes(), &i); err != nil {
		t.Fatal(err)
	}
	caminho := "/v1/informes/" + i.ID.String() + "/encerrar"
	if rec := m.pedir(t, "outro", http.MethodPost, caminho, ""); rec.Code != http.StatusNotFound {
		t.Fatalf("outro tenant encerrar = %d", rec.Code)
	}
	if rec := m.pedir(t, "admin", http.MethodPost, caminho, ""); rec.Code != http.StatusNoContent {
		t.Fatalf("encerrar = %d %s", rec.Code, rec.Body)
	}
	if is := m.listarInformes(t, "ana"); len(is) != 0 {
		t.Fatalf("encerrado ainda aparece: %+v", is)
	}
	if rec := m.pedir(t, "admin", http.MethodPost, caminho, ""); rec.Code != http.StatusNotFound {
		t.Fatalf("encerrar de novo = %d", rec.Code)
	}
}

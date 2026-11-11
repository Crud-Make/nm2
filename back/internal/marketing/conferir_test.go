package marketing

import (
	"net/http"
	"testing"

	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
)

// Cenários 13, 14, 16 e 21 e o isolamento de tenant (cenário 10), pelas rotas contra o Postgres.

// Cenário 16: quem criou não confere; outra pessoa confere e grava o autor da sessão e o evento.
func TestConferirQuatroOlhos(t *testing.T) {
	m := novaMesa(t)
	id := m.anotado(t, "ana", EmProducao, AguardandoRevisao)
	if st, d := m.conferir(t, "ana", id, `{}`); st != http.StatusUnprocessableEntity || d["title"] != tituloQuatroOlhos {
		t.Fatalf("criadora conferindo = %d %v", st, d)
	}
	st, d := m.conferir(t, "bia", id, `{"observacao":"Sem promessa de resultado"}`)
	if st != http.StatusOK || d["situacao"] != Publicado || d["conferidoPorId"] != m.sessao["bia"].UsuarioID.String() ||
		d["conferidoEm"] == nil || d["publicadoEm"] == nil || d["observacaoConferencia"] != "Sem promessa de resultado" {
		t.Fatalf("conferir = %d %v", st, d)
	}
	if n := testebanco.Eventos(t, m.pool, m.sessao["bia"].TenantID, string(EventoConferido)); n != 1 {
		t.Fatalf("eventos conteudo.conferido.v1 = %d", n)
	}
	// Cenário 21: conferir de novo mantém a primeira conferência e não publica outro evento.
	st, d2 := m.conferir(t, "chefe", id, `{"observacao":"outra"}`)
	if st != http.StatusOK || d2["conferidoPorId"] != d["conferidoPorId"] || d2["observacaoConferencia"] != d["observacaoConferencia"] {
		t.Fatalf("segunda conferência mudou: %d %v", st, d2)
	}
	if n := testebanco.Eventos(t, m.pool, m.sessao["bia"].TenantID, string(EventoConferido)); n != 1 {
		t.Fatalf("segunda conferência publicou: %d", n)
	}
	// Publicado só sai para arquivado (cenário 12).
	if st, _ := m.mover(t, "ana", id, Arquivado); st != http.StatusOK {
		t.Fatalf("arquivar publicado = %d", st)
	}
}

// Cenário 16: o admin confere o próprio só com observação.
func TestConferirAdminProprio(t *testing.T) {
	m := novaMesa(t)
	id := m.anotado(t, "chefe", EmProducao, AguardandoRevisao)
	if st, d := m.conferir(t, "chefe", id, ""); st != http.StatusUnprocessableEntity || d["title"] != tituloObservacaoAdmin {
		t.Fatalf("admin sem observação = %d %v", st, d)
	}
	st, d := m.conferir(t, "chefe", id, `{"observacao":"Conferido sozinho: escritório de um usuário"}`)
	if st != http.StatusOK || d["situacao"] != Publicado || d["observacaoConferencia"] == nil {
		t.Fatalf("admin com observação = %d %v", st, d)
	}
}

// Cenário 14: conferir fora de Aguardando conferência é 422, em cada situação.
func TestConferirForaDaConferencia(t *testing.T) {
	m := novaMesa(t)
	for _, caminho := range [][]string{{}, {EmProducao}, {Arquivado}} {
		id := m.anotado(t, "ana", caminho...)
		if st, d := m.conferir(t, "bia", id, `{}`); st != http.StatusUnprocessableEntity || d["title"] != tituloForaDaConferencia {
			t.Errorf("conferir depois de %v = %d %v", caminho, st, d)
		}
	}
}

// Cenário 10: o B não lista, não edita e não confere o do A (404 igual ao inexistente).
func TestConteudosIsolamentoDeTenant(t *testing.T) {
	m := novaMesa(t)
	id := m.anotado(t, "ana", EmProducao, AguardandoRevisao)
	if _, l := m.pedir(t, "b", http.MethodGet, "/v1/conteudos-marketing", ""); l["total"].(float64) != 0 {
		t.Fatalf("B listou o do A: %v", l)
	}
	if st, _ := m.mover(t, "b", id, Arquivado); st != http.StatusNotFound {
		t.Fatalf("B editou o do A: %d", st)
	}
	if st, _ := m.conferir(t, "b", id, `{}`); st != http.StatusNotFound {
		t.Fatalf("B conferiu o do A: %d", st)
	}
	if _, l := m.pedir(t, "ana", http.MethodGet, "/v1/conteudos-marketing?situacao=aguardando_revisao", ""); l["total"].(float64) != 1 {
		t.Fatalf("A perdeu o próprio: %v", l)
	}
}

// Métrica de proteção da spec: o CHECK barra publicado sem conferência mesmo direto no banco.
func TestBancoBarraPublicadoSemConferencia(t *testing.T) {
	m := novaMesa(t)
	_, err := m.pool.Exec(t.Context(), `INSERT INTO conteudos_marketing (tenant_id, titulo, situacao) VALUES ($1, 'x', 'publicado')`,
		m.sessao["ana"].TenantID)
	if err == nil {
		t.Fatal("INSERT publicado sem conferência passou")
	}
	id := m.anotado(t, "ana")
	if _, err := m.pool.Exec(t.Context(), `UPDATE conteudos_marketing SET situacao = 'publicado' WHERE id = $1`, id); err == nil {
		t.Fatal("UPDATE publicado sem conferência passou")
	}
}

package tarefa

import (
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/servidor"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa/clickup"
	"github.com/Crud-Make/nm2/api/internal/tarefa/clickup/clickupteste"
)

// Quem vê o que foi importado, pelas rotas reais (spec 102, cenários 6 e 9): o NM nunca mostra mais que o ClickUp.
func TestQuemVeOQueFoiImportadoPelasRotas(t *testing.T) {
	it := novaImportacaoTeste(t)
	it.s.ComDoisEspacos()
	it.s.Privar(clickup.TipoTarefa, "t3")
	eq := equipeDoClickUp(t, it)
	gestor, convidado, fora := outroUsuario(t, it.pool, it.e.tenant), outroUsuario(t, it.pool, it.e.tenant), atendenteNovo(t, it.pool, it.e)
	it.executar(t, `UPDATE usuarios SET papel = 'gestor' WHERE tenant_id = $1 AND id = $2`, gestor)
	membroDo7001(t, it, gestor)
	membroDo7001(t, it, convidado) // convidado do workspace (papel 4) com acesso a este espaço
	it.rodarAteOFim(t)

	como := func(u pgtype.UUID, p sessao.Papel) sessao.Identidade {
		return sessao.Identidade{TenantID: it.e.tenant, UsuarioID: u, Papel: p}
	}
	s := sessoesFalsas{"admin": como(it.e.usuario, sessao.Admin), "gestor": como(gestor, sessao.Gestor), "membro": como(eq.bruno, sessao.Atendente),
		"convidado": como(convidado, sessao.Atendente), "convidada-sem-espaco": como(eq.carla, sessao.Atendente), "de-fora": fora,
		"outro-escritorio": gestorDe(novoEscritorio(t, it.pool))}
	h := servidor.New(it.pool, "teste", slices.Concat(RotasClickNM(s, it.pool), RotasClickNMTarefa(s, it.pool, equipeDoPool(it.pool)))...)
	lista1, lista2 := it.internoDe(t, "lista", clickupteste.ListaID), it.internoDe(t, "lista", clickupteste.ListaDoEspacoDois)
	t1, t5 := it.internoDe(t, "tarefa", "t1"), it.internoDe(t, "tarefa", "t5")
	for quem, ve := range map[string][2]bool{"admin": {true, true}, "gestor": {true, true}, "membro": {true, true}, "convidado": {true, false},
		"convidada-sem-espaco": {}, "de-fora": {}, "outro-escritorio": {}} {
		st, arvore := pedirComo(t, h, quem, "/v1/clicknm/arvore")
		if st != http.StatusOK || strings.Contains(arvore, "Jurídico") != ve[0] || strings.Contains(arvore, "Administrativo") != ve[1] {
			t.Errorf("árvore de %s = %d %s; quer Jurídico %v e Administrativo %v", quem, st, arvore, ve[0], ve[1])
		}
		for caminho, pode := range map[string]bool{"/v1/clicknm/listas/" + lista1 + "/tarefas": ve[0], "/v1/clicknm/listas/" + lista2 + "/tarefas": ve[1],
			"/v1/clicknm/tarefas/" + t1: ve[0], "/v1/clicknm/tarefas/" + t5: ve[1]} {
			st, corpo := pedirComo(t, h, quem, caminho)
			if quero := map[bool]int{true: http.StatusOK, false: http.StatusNotFound}[pode]; st != quero {
				t.Errorf("%s em %s = %d, quer %d", quem, caminho, st, quero)
			}
			if strings.Contains(corpo, nomeT3) || (!pode && strings.Contains(corpo, nomeT1)) {
				t.Errorf("%s em %s leu tarefa que não pode: %s", quem, caminho, corpo)
			}
		}
	}
}

// membroDo7001 põe a pessoa do escritório entre os membros do espaço 7001 no ClickUp.
func membroDo7001(t *testing.T, it *importacaoTeste, usuario pgtype.UUID) {
	t.Helper()
	var email string
	if err := it.pool.QueryRow(t.Context(), `SELECT email FROM usuarios WHERE id = $1`, usuario).Scan(&email); err != nil {
		t.Fatal(err)
	}
	it.s.Trocar("spaces_9001_dois_espacos.json", `"members":[`, `"members":[{"user":{"id":191,"username":"P","email":"`+email+`"}},`)
}

func (it *importacaoTeste) internoDe(t *testing.T, tipo, externo string) string {
	t.Helper()
	var id string
	if err := it.pool.QueryRow(t.Context(), `SELECT id_interno::text FROM importacoes_mapa WHERE tenant_id = $1 AND tipo = $2 AND id_externo = $3`,
		it.e.tenant, tipo, externo).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

func pedirComo(t *testing.T, h http.Handler, quem, caminho string) (int, string) {
	t.Helper()
	r := httptest.NewRequestWithContext(t.Context(), http.MethodGet, caminho, nil)
	r.Header.Set("Cookie", sessao.NomeCookie+"="+quem)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w.Code, w.Body.String()
}

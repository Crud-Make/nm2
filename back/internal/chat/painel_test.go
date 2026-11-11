package chat

import (
	"context"
	"net/http"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/back/internal/plataforma/temporeal"
)

// Spec 041-C pelas rotas, contra o Postgres: participantes, silenciar, arquivar, sair, pasta, digitando e online.

type presencaFalsa struct {
	mu      sync.Mutex
	avisos  []temporeal.Aviso
	ligados []pgtype.UUID
}

func (p *presencaFalsa) Publicar(a temporeal.Aviso) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.avisos = append(p.avisos, a)
}

func (p *presencaFalsa) Online(pgtype.UUID) []pgtype.UUID { return p.ligados }

func equipeDoBanco(pool *pgxpool.Pool) Equipe {
	return func(ctx context.Context, tenant pgtype.UUID) ([]pgtype.UUID, error) {
		linhas, err := pool.Query(ctx, `SELECT id FROM usuarios WHERE tenant_id = $1 AND ativo`, tenant)
		if err != nil {
			return nil, err
		}
		defer linhas.Close()
		var ids []pgtype.UUID
		for linhas.Next() {
			var id pgtype.UUID
			if err := linhas.Scan(&id); err != nil {
				return nil, err
			}
			ids = append(ids, id)
		}
		return ids, linhas.Err()
	}
}

func TestChatPainel_401(t *testing.T) {
	m := novaMesa(t)
	zero := "/v1/chat/conversas/00000000-0000-0000-0000-000000000000"
	for _, r := range [][2]string{{"GET", zero + "/participantes"}, {"POST", zero + "/participantes"}, {"DELETE", zero + "/participantes/eu"},
		{"PUT", zero + "/silenciado"}, {"POST", zero + "/arquivar"}, {"POST", zero + "/digitando"},
		{"GET", "/v1/chat/online"}, {"POST", "/v1/clientes/00000000-0000-0000-0000-000000000000/chat"}} {
		if st, _ := m.pedir(t, "", r[0], r[1], `{}`); st != http.StatusUnauthorized {
			t.Errorf("%s %s sem sessão = %d, quero 401", r[0], r[1], st)
		}
	}
}

// Quem não participa (caio, mesmo tenant) e o tenant B (beto) recebem 404 em toda rota do painel.
func TestChatPainel_SoParticipante(t *testing.T) {
	m := novaMesa(t)
	g := m.grupo(t, "ana", "bia")
	rotas := [][3]string{{"GET", "/participantes", ""}, {"POST", "/participantes", `{"usuarioIds":["` + m.usuario["caio"].String() + `"]}`},
		{"DELETE", "/participantes/eu", ""}, {"PUT", "/silenciado", `{"silenciado":true}`}, {"POST", "/arquivar", ""}, {"POST", "/digitando", ""}}
	for _, quem := range []string{"caio", "beto"} {
		for _, r := range rotas {
			if st, _ := m.pedir(t, quem, r[0], "/v1/chat/conversas/"+g+r[1], r[2]); st != http.StatusNotFound {
				t.Errorf("%s %s %s = %d, quero 404", quem, r[0], r[1], st)
			}
		}
	}
	if _, ok := m.conversas(t, "ana", "")[g]; !ok {
		t.Fatal("o grupo sumiu depois das tentativas de fora")
	}
	if len(m.presenca.avisos) != 0 {
		t.Errorf("digitando de fora virou aviso: %+v", m.presenca.avisos)
	}
	st, _ := m.pedir(t, "ana", http.MethodPost, "/v1/chat/conversas/"+g+"/participantes", `{"usuarioIds":["`+m.usuario["beto"].String()+`"]}`)
	if st != http.StatusNotFound {
		t.Errorf("incluir gente do B = %d, quero 404", st)
	}
}

// Itens 18 a 21: incluir, silenciar só para mim, arquivar para todos e sair.
func TestChatPainel_Acoes(t *testing.T) {
	m := novaMesa(t)
	g := m.grupo(t, "ana", "bia")
	base := "/v1/chat/conversas/" + g
	if st, d := m.pedir(t, "bia", "POST", base+"/participantes", `{"usuarioIds":["`+m.usuario["caio"].String()+`"]}`); st != http.StatusNoContent {
		t.Fatalf("bia inclui caio = %d %v", st, d)
	}
	if _, ok := m.conversas(t, "caio", "")[g]; !ok {
		t.Error("caio não vê o grupo depois de incluído")
	}
	if st, _ := m.pedir(t, "caio", "PUT", base+"/silenciado", `{"silenciado":true}`); st != http.StatusNoContent {
		t.Fatalf("silenciar = %d", st)
	}
	if m.conversas(t, "caio", "")[g]["silenciado"] != true || m.conversas(t, "ana", "")[g]["silenciado"] != false {
		t.Error("silenciar precisa valer só para quem pediu")
	}
	if st, _ := m.pedir(t, "caio", "DELETE", base+"/participantes/eu", ""); st != http.StatusNoContent {
		t.Fatalf("sair = %d", st)
	}
	if _, ok := m.conversas(t, "caio", "")[g]; ok {
		t.Error("caio ainda vê o grupo depois de sair")
	}
	if st, _ := m.pedir(t, "bia", "POST", base+"/arquivar", ""); st != http.StatusNoContent {
		t.Fatalf("arquivar = %d", st)
	}
	if _, ok := m.conversas(t, "ana", "")[g]; ok {
		t.Error("arquivar precisa tirar da lista de todos")
	}
	_, d := m.pedir(t, "ana", "POST", "/v1/chat/diretas", `{"usuarioId":"`+m.usuario["bia"].String()+`"}`)
	direta, _ := d["id"].(string)
	if st, _ := m.pedir(t, "ana", "POST", "/v1/chat/conversas/"+direta+"/participantes", `{"usuarioIds":["`+m.usuario["caio"].String()+`"]}`); st != http.StatusUnprocessableEntity {
		t.Errorf("incluir na direta = %d, quero 422", st)
	}
}

// Item 26: a mesma conversa por cliente, com a equipe toda; o tenant B não abre a pasta do A.
func TestChatPainel_ConversaDaPasta(t *testing.T) {
	m := novaMesa(t)
	var cliente pgtype.UUID
	err := m.pool.QueryRow(t.Context(), `INSERT INTO clientes (tenant_id, nome, area)
		SELECT tenant_id, 'Maria', 'civel' FROM usuarios WHERE id = $1 RETURNING id`, m.usuario["ana"]).Scan(&cliente)
	if err != nil {
		t.Fatal(err)
	}
	caminho := "/v1/clientes/" + cliente.String() + "/chat"
	st, primeira := m.pedir(t, "ana", "POST", caminho, "")
	if st != http.StatusCreated || primeira["nome"] != "Maria" || primeira["descricao"] != descricaoDaPasta {
		t.Fatalf("abrir pasta = %d %v", st, primeira)
	}
	st, segunda := m.pedir(t, "caio", "POST", caminho, "")
	if st != http.StatusOK || segunda["id"] != primeira["id"] {
		t.Errorf("segunda abertura = %d %v, quero 200 com a mesma conversa", st, segunda)
	}
	if _, ok := m.conversas(t, "bia", "")[primeira["id"].(string)]; !ok {
		t.Error("a equipe toda precisa estar na conversa da pasta")
	}
	if st, _ := m.pedir(t, "beto", "POST", caminho, ""); st != http.StatusNotFound {
		t.Errorf("pasta do A pelo B = %d, quero 404", st)
	}
}

// Itens 24 e 25: digitando vai ao hub com o usuário, no máximo 1 a cada 3 s; online devolve os ids do hub.
func TestChatPainel_DigitandoEOnline(t *testing.T) {
	m := novaMesa(t)
	g := m.grupo(t, "ana", "bia")
	if st, _ := m.pedir(t, "ana", "POST", "/v1/chat/conversas/"+g+"/digitando", ""); st != http.StatusNoContent {
		t.Fatalf("digitando = %d", st)
	}
	if st, _ := m.pedir(t, "ana", "POST", "/v1/chat/conversas/"+g+"/digitando", ""); st != http.StatusTooManyRequests {
		t.Errorf("segundo digitando em 3 s = %d, quero 429", st)
	}
	if st, _ := m.pedir(t, "bia", "POST", "/v1/chat/conversas/"+g+"/digitando", ""); st != http.StatusNoContent {
		t.Errorf("digitando de outra pessoa = %d, quero 204", st)
	}
	a := m.presenca.avisos[0]
	if len(m.presenca.avisos) != 2 || a.Tipo != "chat.digitando" || a.UsuarioID != m.usuario["ana"] || a.ConversaID.String() != g {
		t.Errorf("avisos = %+v", m.presenca.avisos)
	}
	m.presenca.ligados = []pgtype.UUID{m.usuario["bia"]}
	st, d := m.pedir(t, "ana", "GET", "/v1/chat/online", "")
	ids, _ := d["usuarioIds"].([]any)
	if st != http.StatusOK || len(ids) != 1 || ids[0] != m.usuario["bia"].String() {
		t.Errorf("online = %d %v", st, d)
	}
}

// Item 17: o painel lista quem está na conversa, com nome e quem é admin.
func TestChatPainel_VerParticipantes(t *testing.T) {
	m := novaMesa(t)
	g := m.grupo(t, "ana", "bia")
	st, d := m.pedir(t, "bia", http.MethodGet, "/v1/chat/conversas/"+g+"/participantes", "")
	itens, _ := d["itens"].([]any)
	if st != http.StatusOK || len(itens) != 2 {
		t.Fatalf("participantes = %d %v, quero ana e bia", st, d)
	}
	nomes := map[string]bool{}
	for _, i := range itens {
		p := i.(map[string]any)
		nomes[p["nome"].(string)] = p["admin"].(bool)
	}
	if admin, ok := nomes["Ana Paula"]; !ok || !admin {
		t.Errorf("ana deveria vir como admin: %v", nomes)
	}
	if admin, ok := nomes["Bia Souza"]; !ok || admin {
		t.Errorf("bia deveria vir sem admin: %v", nomes)
	}
}

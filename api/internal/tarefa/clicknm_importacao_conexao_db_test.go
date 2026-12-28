package tarefa

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"

	"github.com/Crud-Make/nm2/api/internal/plataforma/servidor"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/api/internal/tarefa/clickup"
	"github.com/Crud-Make/nm2/api/internal/tarefa/clickup/clickupteste"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// Spec 102, cenário 12: o administrador cadastra o token uma vez, o gestor usa sem ver e outro escritório não alcança.

const (
	rotaImportacoes = "/v1/clicknm/importacoes"
	rotaConexao     = rotaImportacoes + "/conexao"
	corpoToken      = `{"token": "` + clickupteste.Token + `"}`
)

type mesaConexao struct {
	rotasImportacao
	pool *pgxpool.Pool
	a, b escritorio
}

func novaMesaConexao(t *testing.T) mesaConexao {
	t.Helper()
	pool := testebanco.Pool(t)
	a, b := novoEscritorio(t, pool), novoEscritorio(t, pool)
	adminDe := func(e escritorio) sessao.Identidade {
		return sessao.Identidade{TenantID: e.tenant, UsuarioID: e.usuario, Papel: sessao.Admin}
	}
	s := sessoesFalsas{"admin": adminDe(a), "gestor": gestorDe(a), "atendente": atendenteNovo(t, pool, a),
		"adminB": adminDe(b), "gestorB": gestorDe(b)}
	return mesaConexao{rotasImportacao: novasRotasImportacao(t, s), pool: pool, a: a, b: b}
}

// quer pede, confere o status e o detail (vazio não confere) e devolve o corpo; pedir já recusa resposta com o token.
func (m mesaConexao) quer(t *testing.T, quem, metodo, caminho, corpo string, status int, detalhe string) string {
	t.Helper()
	st, c := m.pedir(t, quem, metodo, caminho, corpo)
	if st != status || (detalhe != "" && campoDoCorpo(t, c, "detail") != detalhe) {
		t.Fatalf("%s %s %s = %d %s, quer %d %s", quem, metodo, caminho, st, c, status, detalhe)
	}
	return c
}

// semVazar confere que o token não apareceu em log nem em evento.
func (m mesaConexao) semVazar(t *testing.T) {
	t.Helper()
	if strings.Contains(m.logs.String(), clickupteste.Token) {
		t.Error("o token apareceu no log")
	}
	var n int
	if err := m.pool.QueryRow(t.Context(), `SELECT count(*) FROM eventos WHERE dados::text LIKE '%' || $1 || '%'`, clickupteste.Token).Scan(&n); err != nil || n != 0 {
		t.Errorf("eventos com o token: %d (%v)", n, err)
	}
}

func (m mesaConexao) cifradoDe(t *testing.T, sql string, arg any) []byte {
	t.Helper()
	var c []byte
	if err := m.pool.QueryRow(t.Context(), sql, arg).Scan(&c); err != nil {
		t.Fatal(err)
	}
	return c
}

const sqlTokenDaConexao = `SELECT token_cifrado FROM clickup_conexoes WHERE tenant_id = $1`

func TestConexaoClickUpPapeis(t *testing.T) {
	m := novaMesaConexao(t)
	for _, c := range []struct {
		quem   string
		status map[string]int
	}{
		{"ninguem", map[string]int{http.MethodGet: 401, http.MethodPut: 401, http.MethodDelete: 401}},
		{"atendente", map[string]int{http.MethodGet: 403, http.MethodPut: 403, http.MethodDelete: 403}},
		{"gestor", map[string]int{http.MethodGet: 200, http.MethodPut: 403, http.MethodDelete: 403}},
		{"admin", map[string]int{http.MethodGet: 200, http.MethodPut: 200, http.MethodDelete: 204}},
	} {
		for _, metodo := range []string{http.MethodGet, http.MethodPut, http.MethodDelete} {
			m.quer(t, c.quem, metodo, rotaConexao, corpoToken, c.status[metodo], "")
		}
	}
	m.semVazar(t)
}

func TestConexaoClickUpCadastrarTrocarRemover(t *testing.T) {
	m := novaMesaConexao(t)
	if c := m.quer(t, "gestor", http.MethodGet, rotaConexao, "", 200, ""); strings.TrimSpace(c) != `{"cadastrada":false}` {
		t.Fatalf("sem cadastro = %s", c)
	}
	c := m.quer(t, "admin", http.MethodPut, rotaConexao, `{"token": "  `+clickupteste.Token+`  "}`, 200, "")
	final := clickupteste.Token[len(clickupteste.Token)-4:]
	if campoDoCorpo(t, c, "tokenFinal") != final || campoDoCorpo(t, c, "cadastradaPor") != "Dra. Ana" || campoDoCorpo(t, c, "cadastradaEm") == nil {
		t.Fatalf("cadastrar = %s", c)
	}
	if v := m.quer(t, "gestor", http.MethodGet, rotaConexao, "", 200, ""); v != c {
		t.Fatalf("o gestor vê %s, quer %s", v, c)
	}
	antes := m.soCifradoDoA(t)
	m.quer(t, "admin", http.MethodPut, rotaConexao, `{"token": "pk_recusado_9999"}`, 422, "token_invalido")
	if !bytes.Equal(m.cifradoDe(t, sqlTokenDaConexao, m.a.tenant), antes) {
		t.Fatal("o token recusado trocou o anterior")
	}
	m.quer(t, "admin", http.MethodPut, rotaConexao, corpoToken, 200, "")
	if bytes.Equal(m.cifradoDe(t, sqlTokenDaConexao, m.a.tenant), antes) {
		t.Fatal("trocar não gravou")
	}
	m.quer(t, "admin", http.MethodDelete, rotaConexao, "", 204, "")
	m.quer(t, "admin", http.MethodDelete, rotaConexao, "", 204, "")
	if v := m.quer(t, "gestor", http.MethodGet, rotaConexao, "", 200, ""); strings.TrimSpace(v) != `{"cadastrada":false}` {
		t.Fatalf("depois de remover = %s", v)
	}
	if l := m.logs.String(); strings.Count(l, "conexao.trocada.v1") != 2 || strings.Count(l, "conexao.removida.v1") != 1 || !strings.Contains(l, "usuario_id="+m.a.usuario.String()) {
		t.Fatalf("auditoria no log: %s", l)
	}
	m.semVazar(t)
}

// soCifradoDoA confere que o token do A está cifrado no banco, só abre com o próprio escritório, e devolve o cifrado.
func (m mesaConexao) soCifradoDoA(t *testing.T) []byte {
	t.Helper()
	cifrado := m.cifradoDe(t, sqlTokenDaConexao, m.a.tenant)
	if bytes.Contains(cifrado, []byte(clickupteste.Token)) || bytes.Contains(cifrado, []byte("pk_")) {
		t.Fatal("o token está às claras no banco")
	}
	if claro, err := cifraDeTeste(t).Decifrar(cifrado, m.a.tenant.Bytes[:]); err != nil || string(claro) != clickupteste.Token {
		t.Fatalf("decifrar com o próprio escritório: %v", err)
	}
	if _, err := cifraDeTeste(t).Decifrar(cifrado, m.b.tenant.Bytes[:]); err == nil {
		t.Fatal("decifrou com outro escritório")
	}
	return cifrado
}

func TestConexaoClickUpCorpoInvalido(t *testing.T) {
	m := novaMesaConexao(t)
	for nome, c := range map[string]struct {
		corpo  string
		status int
	}{
		"sem token":   {`{}`, 400},
		"vazio":       {`{"token": ""}`, 400},
		"7 letras":    {`{"token": "pk_1234"}`, 400},
		"corpo > 1 k": {`{"token": "` + strings.Repeat("a", 1100) + `"}`, 413},
	} {
		if st, r := m.pedir(t, "admin", http.MethodPut, rotaConexao, c.corpo); st != c.status {
			t.Errorf("%s = %d %s, quer %d", nome, st, r, c.status)
		}
	}
}

// O ClickUp fora do ar é 502 e não troca o que estava cadastrado.
func TestConexaoClickUpFora(t *testing.T) {
	m := novaMesaConexao(t)
	m.quer(t, "admin", http.MethodPut, rotaConexao, corpoToken, 200, "")
	antes := m.cifradoDe(t, sqlTokenDaConexao, m.a.tenant)
	fila, err := river.NewClient(riverpgxv5.New(nil), &river.Config{})
	if err != nil {
		t.Fatal(err)
	}
	s := sessoesFalsas{"admin": {TenantID: m.a.tenant, UsuarioID: m.a.usuario, Papel: sessao.Admin}}
	m.h = servidor.New(m.pool, "teste", RotasClickNMImportacoes(s, Importacoes{Banco: m.pool, Fila: fila, Cifra: cifraDeTeste(t),
		Cliente: func(token string) *clickup.Cliente { return clickup.Novo("http://127.0.0.1:9/api/v2", token) }})...)
	m.quer(t, "admin", http.MethodPut, rotaConexao, corpoToken, 502, "clickup_fora")
	if !bytes.Equal(m.cifradoDe(t, sqlTokenDaConexao, m.a.tenant), antes) {
		t.Fatal("o ClickUp fora do ar trocou o token")
	}
	m.semVazar(t)
}

const sqlTokenDaImportacao = `SELECT token_cifrado FROM importacoes WHERE id = $1`

func (m mesaConexao) parar(t *testing.T, id, estado string) {
	t.Helper()
	if _, err := m.pool.Exec(t.Context(), `UPDATE importacoes SET estado = $2, motivo = CASE WHEN $2 = 'falhou' THEN 'token_invalido' END WHERE id = $1`, id, estado); err != nil {
		t.Fatal(err)
	}
}

// Sem token no corpo vale o cadastrado: workspaces, espaços e criar; o outro escritório não o usa.
func TestImportarComTokenCadastrado(t *testing.T) {
	m := novaMesaConexao(t)
	criar := `{"workspaceId": "9001", "espacoIds": ["7001"]}`
	m.quer(t, "gestor", http.MethodPost, rotaImportacoes+"/workspaces", `{}`, 422, "sem_token")
	m.quer(t, "gestor", http.MethodPost, rotaImportacoes+"/espacos", `{"workspaceId": "9001"}`, 422, "sem_token")
	m.quer(t, "gestor", http.MethodPost, rotaImportacoes, criar, 422, "sem_token")
	m.quer(t, "admin", http.MethodPut, rotaConexao, corpoToken, 200, "")
	m.quer(t, "gestorB", http.MethodPost, rotaImportacoes+"/workspaces", `{}`, 422, "sem_token")
	m.quer(t, "gestorB", http.MethodPost, rotaImportacoes, criar, 422, "sem_token")
	if v := m.quer(t, "gestorB", http.MethodGet, rotaConexao, "", 200, ""); strings.TrimSpace(v) != `{"cadastrada":false}` {
		t.Fatalf("o B vê a conexão do A: %s", v)
	}
	m.quer(t, "adminB", http.MethodDelete, rotaConexao, "", 204, "")
	m.quer(t, "gestor", http.MethodPost, rotaImportacoes+"/workspaces", `{"token": ""}`, 400, "")
	if c := m.quer(t, "gestor", http.MethodPost, rotaImportacoes+"/workspaces", `{}`, 200, ""); !strings.Contains(c, `"id":"9001"`) {
		t.Fatalf("workspaces = %s", c)
	}
	if c := m.quer(t, "gestor", http.MethodPost, rotaImportacoes+"/espacos", `{"workspaceId": "9001"}`, 200, ""); !strings.Contains(c, `"id":"7001"`) {
		t.Fatalf("espaços = %s", c)
	}
	c := m.quer(t, "gestor", http.MethodPost, rotaImportacoes, criar, 202, "")
	id, _ := campoDoCorpo(t, c, "id").(string)
	guardado := m.cifradoDe(t, sqlTokenDaImportacao, id)
	if claro, err := cifraDeTeste(t).Decifrar(guardado, m.a.tenant.Bytes[:]); err != nil || string(claro) != clickupteste.Token {
		t.Fatalf("a importação não guardou o cadastrado: %v", err)
	}
	m.quer(t, "admin", http.MethodDelete, rotaConexao, "", 409, "")
	m.parar(t, id, "rodando")
	m.quer(t, "admin", http.MethodDelete, rotaConexao, "", 409, "")
	if m.cifradoDe(t, sqlTokenDaConexao, m.a.tenant) == nil || m.cifradoDe(t, sqlTokenDaImportacao, id) == nil {
		t.Fatal("o 409 apagou algum token")
	}
	m.semVazar(t)
}

// Remover apaga também os tokens das importações paradas, a que espera confirmação inclusive, e não toca os do B.
func TestRemoverConexaoApagaOsDasImportacoes(t *testing.T) {
	m := novaMesaConexao(t)
	ids := map[string]pgtype.UUID{}
	for nome, c := range map[string]struct {
		e      escritorio
		estado string
	}{"concluida": {m.a, "concluida"}, "falhou": {m.a, "falhou"}, "aguardando": {m.a, "aguardando"}, "do B": {m.b, "concluida"}} {
		var id pgtype.UUID
		if err := m.pool.QueryRow(t.Context(), `INSERT INTO importacoes (tenant_id, fonte, workspace_id, workspace_nome, estado,
			motivo, concluida_em, token_cifrado) VALUES ($1, 'clickup', '9001', 'W', $2, CASE WHEN $2 = 'falhou' THEN 'falha' END,
			CASE WHEN $2 = 'concluida' THEN now() END, '\x01') RETURNING id`,
			c.e.tenant, c.estado).Scan(&id); err != nil {
			t.Fatal(err)
		}
		ids[nome] = id
	}
	m.quer(t, "admin", http.MethodPut, rotaConexao, corpoToken, 200, "")
	m.quer(t, "admin", http.MethodDelete, rotaConexao, "", 204, "")
	for nome, id := range ids {
		if tem := m.cifradoDe(t, sqlTokenDaImportacao, id) != nil; tem != (nome == "do B") {
			t.Errorf("importação %s com token = %v", nome, tem)
		}
	}
}

// Retomar sem token: o guardado enquanto for mais novo que o cadastro, o cadastrado depois de trocado ou sem guardado.
func TestRetomarComTokenCadastrado(t *testing.T) {
	m := novaMesaConexao(t)
	c := m.quer(t, "gestor", http.MethodPost, rotaImportacoes, `{"workspaceId": "9001", "token": "`+clickupteste.Token+`"}`, 202, "")
	id, _ := campoDoCorpo(t, c, "id").(string)
	retomar := rotaImportacoes + "/" + id + "/retomar"
	velho, err := cifraDeTeste(t).Cifrar([]byte("pk_velho_revogado"), m.a.tenant.Bytes[:])
	if err != nil {
		t.Fatal(err)
	}
	if _, err := m.pool.Exec(t.Context(), `UPDATE importacoes SET token_cifrado = $2 WHERE id = $1`, id, velho); err != nil {
		t.Fatal(err)
	}
	m.parar(t, id, "falhou")
	m.quer(t, "gestor", http.MethodPost, retomar, "", 202, "")
	if !bytes.Equal(m.cifradoDe(t, sqlTokenDaImportacao, id), velho) {
		t.Fatal("sem cadastro devia seguir com o guardado")
	}
	m.parar(t, id, "falhou")
	m.quer(t, "admin", http.MethodPut, rotaConexao, corpoToken, 200, "")
	cadastrado := m.cifradoDe(t, sqlTokenDaConexao, m.a.tenant)
	if _, err := m.pool.Exec(t.Context(), `UPDATE clickup_conexoes SET cadastrada_em = now() - interval '1 day' WHERE tenant_id = $1`, m.a.tenant); err != nil {
		t.Fatal(err)
	}
	m.quer(t, "gestor", http.MethodPost, retomar, "", 202, "")
	if !bytes.Equal(m.cifradoDe(t, sqlTokenDaImportacao, id), velho) {
		t.Fatal("o cadastro mais velho que a importação não vale mais que o guardado")
	}
	if _, err := m.pool.Exec(t.Context(), `UPDATE clickup_conexoes SET cadastrada_em = now() WHERE tenant_id = $1`, m.a.tenant); err != nil {
		t.Fatal(err)
	}
	for _, guardado := range [][]byte{velho, nil} {
		m.parar(t, id, "falhou")
		if _, err := m.pool.Exec(t.Context(), `UPDATE importacoes SET token_cifrado = $2 WHERE id = $1`, id, guardado); err != nil {
			t.Fatal(err)
		}
		m.quer(t, "gestor", http.MethodPost, retomar, "", 202, "")
		if !bytes.Equal(m.cifradoDe(t, sqlTokenDaImportacao, id), cadastrado) {
			t.Fatal("retomar sem token devia usar o cadastrado")
		}
	}
	m.semVazar(t)
}

// Remover no meio de uma criação que já copiou o token espera por ela e dá 409: o token não sobra numa importação.
func TestRemoverConexaoEsperaQuemCopia(t *testing.T) {
	m := novaMesaConexao(t)
	m.quer(t, "admin", http.MethodPut, rotaConexao, corpoToken, 200, "")
	tx, err := m.pool.Begin(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(context.WithoutCancel(t.Context())) }() // depois do commit não faz nada
	cifrado, err := db.New(tx).TravarTokenDaConexaoClickUp(t.Context(), m.a.tenant)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.New(tx).CriarImportacao(t.Context(), db.CriarImportacaoParams{TenantID: m.a.tenant, Fonte: FonteClickUp,
		WorkspaceID: "9001", WorkspaceNome: "W", TokenCifrado: cifrado}); err != nil {
		t.Fatal(err)
	}
	status := make(chan int, 1)
	go func() {
		r := httptest.NewRequestWithContext(t.Context(), http.MethodDelete, rotaConexao, nil)
		r.Header.Set("Cookie", sessao.NomeCookie+"=admin")
		w := httptest.NewRecorder()
		m.h.ServeHTTP(w, r)
		status <- w.Code
	}()
	select {
	case st := <-status:
		t.Fatalf("remover não esperou a criação: %d", st)
	case <-time.After(300 * time.Millisecond):
	}
	if err := tx.Commit(t.Context()); err != nil {
		t.Fatal(err)
	}
	if st := <-status; st != http.StatusConflict {
		t.Fatalf("remover depois da criação = %d, quer 409", st)
	}
}

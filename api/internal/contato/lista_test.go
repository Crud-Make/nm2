package contato

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/plataforma/servidor"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

func TestNormalizarBusca(t *testing.T) {
	casos := []struct {
		texto   string
		digitos []string
		erro    bool
	}{
		{texto: "a", erro: true},
		{texto: "()", erro: true},
		{texto: " ( 3 ", erro: true},
		{texto: strings.Repeat("x", 81), erro: true},
		{texto: "joao"},
		{texto: "Maria 2"},
		{texto: "984793302", digitos: []string{"984793302"}},
		{texto: "(32) 98479-3302", digitos: []string{"32984793302", "5532984793302"}},
		{texto: "3298479330", digitos: []string{"3298479330", "553298479330"}},
	}
	for _, c := range casos {
		termo, err := NormalizarBusca(c.texto)
		if (err != nil) != c.erro || !slices.Equal(termo.Digitos, c.digitos) {
			t.Errorf("NormalizarBusca(%q) = %v, %v; quero dígitos %v, erro %v", c.texto, termo.Digitos, err, c.digitos, c.erro)
		}
	}
	if termo, _ := NormalizarBusca("50%_a"); termo.Nome != `50\%\_a` {
		t.Errorf("curinga do LIKE não escapado: %q", termo.Nome)
	}
}

type listaTeste struct {
	pool  *pgxpool.Pool
	h     http.Handler
	joao  string
	ordem []string // ids do tenant A, da atividade mais nova para a mais velha
}

func novaListaTeste(t *testing.T) listaTeste {
	pool := testebanco.Pool(t)
	ctx := t.Context()
	var a, b pgtype.UUID
	for _, tenant := range []*pgtype.UUID{&a, &b} {
		if err := pool.QueryRow(ctx, `INSERT INTO tenants (nome) VALUES ('Escritório') RETURNING id`).Scan(tenant); err != nil {
			t.Fatal(err)
		}
	}
	contato := func(tenant pgtype.UUID, canal, idExterno, nome, criado string) string {
		var id pgtype.UUID
		err := pool.QueryRow(ctx, `INSERT INTO contatos (tenant_id, canal, id_externo, nome, criado_em)
			VALUES ($1, $2, $3, $4, $5::timestamptz) RETURNING id`, tenant, canal, idExterno, nome, criado).Scan(&id)
		if err != nil {
			t.Fatal(err)
		}
		return id.String()
	}
	l := listaTeste{joao: contato(a, "whatsapp", "5532984793302", "João Silva", "2026-01-01T00:00:00Z")}
	if _, err := pool.Exec(ctx, `INSERT INTO conversas (tenant_id, contato_id, canal, ultima_mensagem_em)
		VALUES ($1, $2, 'whatsapp', '2026-06-01T00:00:00Z')`, a, l.joao); err != nil {
		t.Fatal(err)
	}
	velhos := []string{
		contato(a, "instagram", "178400001", "", "2026-05-01T00:00:00Z"),
		contato(a, "whatsapp", "5511900000001", "Ana", "2026-04-01T00:00:00Z"),
		contato(a, "whatsapp", "5511900000002", "Bia", "2026-04-01T00:00:00Z"), // empate: desempata pelo id
		contato(a, "whatsapp", "5511900000003", "Caio", "2026-03-01T00:00:00Z"),
	}
	if _, err := pool.Exec(ctx, `UPDATE contatos SET bloqueado_em = now(), bloqueio_motivo = 'pediu_para_parar' WHERE id = $1`,
		velhos[3]); err != nil {
		t.Fatal(err)
	}
	slices.SortFunc(velhos[1:3], func(x, y string) int { return strings.Compare(y, x) })
	l.ordem = append([]string{l.joao}, velhos...)
	contato(b, "whatsapp", "5532984793302", "João de fora", "2026-07-01T00:00:00Z")
	s := sessoesFalsas{"a": {TenantID: a, Papel: sessao.Atendente}}
	l.pool, l.h = pool, servidor.New(pool, "teste", Rotas(s, pool)...)
	return l
}

func (l listaTeste) get(t *testing.T, caminho string, q url.Values, token string) (int, paginaJSON) {
	t.Helper()
	r := httptest.NewRequestWithContext(t.Context(), http.MethodGet, caminho+"?"+q.Encode(), nil)
	if token != "" {
		r.Header.Set("Cookie", sessao.NomeCookie+"="+token)
	}
	w := httptest.NewRecorder()
	l.h.ServeHTTP(w, r)
	var p paginaJSON
	if w.Code == http.StatusOK {
		if err := json.Unmarshal(w.Body.Bytes(), &p); err != nil {
			t.Fatal(err)
		}
	}
	return w.Code, p
}

func ids(p paginaJSON) []string {
	out := make([]string, len(p.Itens))
	for i, it := range p.Itens {
		out[i] = it.ID
	}
	return out
}

func TestLista_CursorNaoRepeteNemPulaEIsolaTenant(t *testing.T) {
	l := novaListaTeste(t)
	var vistos []string
	q := url.Values{"limite": {"2"}}
	for range 10 {
		st, p := l.get(t, "/v1/contatos/lista", q, "a")
		if st != http.StatusOK {
			t.Fatalf("lista = %d", st)
		}
		vistos = append(vistos, ids(p)...)
		if p.Proximo == "" {
			break
		}
		q.Set("cursor", p.Proximo)
	}
	if !slices.Equal(vistos, l.ordem) {
		t.Errorf("páginas = %v, quero %v", vistos, l.ordem)
	}
	_, p := l.get(t, "/v1/contatos/lista", nil, "a")
	j := p.Itens[0]
	if j.Telefone != "5532984793302" || j.ConversaID == "" || j.Nome != "João Silva" || p.Itens[1].Telefone != "" {
		t.Errorf("linha do João = %+v; instagram = %+v", j, p.Itens[1])
	}
	if j.Bloqueado || !p.Itens[4].Bloqueado {
		t.Errorf("bloqueado: João = %v, Caio = %v; quero false e true", j.Bloqueado, p.Itens[4].Bloqueado)
	}
}

// Critério 2: quem recebe mensagem no meio sobe para antes do cursor; as páginas seguintes não o repetem (fica de fora, aceito).
func TestLista_MensagemNovaNoMeioNaoRepete(t *testing.T) {
	l := novaListaTeste(t)
	q := url.Values{"limite": {"2"}}
	_, p := l.get(t, "/v1/contatos/lista", q, "a")
	vistos := ids(p)
	subiu := l.ordem[3]
	if _, err := l.pool.Exec(t.Context(), `INSERT INTO conversas (tenant_id, contato_id, canal, ultima_mensagem_em)
		SELECT tenant_id, id, canal, now() FROM contatos WHERE id = $1`, subiu); err != nil {
		t.Fatal(err)
	}
	for p.Proximo != "" {
		q.Set("cursor", p.Proximo)
		_, p = l.get(t, "/v1/contatos/lista", q, "a")
		vistos = append(vistos, ids(p)...)
	}
	quero := slices.DeleteFunc(slices.Clone(l.ordem), func(id string) bool { return id == subiu })
	if !slices.Equal(vistos, quero) {
		t.Errorf("páginas = %v, quero %v (sem repetir; o que subiu fica de fora)", vistos, quero)
	}
}

func TestLista_BuscaPorNomeSemAcentoETelefone(t *testing.T) {
	l := novaListaTeste(t)
	for _, termo := range []string{"joao", "JOÃO", "984793302", "32984793302", "(32) 98479-3302"} {
		for _, caminho := range []string{"/v1/contatos/lista", "/v1/contatos"} {
			st, p := l.get(t, caminho, url.Values{"busca": {termo}}, "a")
			if st != http.StatusOK || !slices.Equal(ids(p), []string{l.joao}) {
				t.Errorf("%s busca %q = %d %v, quero só o João do tenant", caminho, termo, st, ids(p))
			}
		}
	}
}

func TestLista_Recusas(t *testing.T) {
	l := novaListaTeste(t)
	casos := []struct {
		q     url.Values
		token string
		quero int
	}{
		{url.Values{}, "", http.StatusUnauthorized},
		{url.Values{"busca": {"a"}}, "a", http.StatusBadRequest},
		{url.Values{"busca": {"()"}}, "a", http.StatusBadRequest},
		{url.Values{"cursor": {"lixo"}}, "a", http.StatusBadRequest},
		{url.Values{"cursor": {"MjAyNnxuYW8tZS11dWlk"}}, "a", http.StatusBadRequest},
		{url.Values{"limite": {"101"}}, "a", http.StatusBadRequest},
	}
	for _, c := range casos {
		if st, _ := l.get(t, "/v1/contatos/lista", c.q, c.token); st != c.quero {
			t.Errorf("lista %v (token %q) = %d, quero %d", c.q, c.token, st, c.quero)
		}
	}
}

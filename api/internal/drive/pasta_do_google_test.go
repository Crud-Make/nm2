package drive

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"

	"github.com/Crud-Make/nm2/api/internal/conhecimento"
	gdrive "github.com/Crud-Make/nm2/api/internal/plataforma/drive"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

// pastaDoGoogle responde à Drive API no lugar da rede: a pasta "casos" com os arquivos dados, e por id o conteúdo ou a recusa.
type pastaDoGoogle struct {
	arquivos []gdrive.Arquivo
	conteudo map[string]string
	recusa   map[string]string // id → "código reason"
	pedidos  []string          // ids baixados
}

func (g *pastaDoGoogle) RoundTrip(r *http.Request) (*http.Response, error) {
	status, corpo := http.StatusOK, ""
	id := strings.TrimPrefix(r.URL.Path, "/drive/v3/files/")
	switch {
	case r.URL.Path == "/drive/v3/files":
		b, _ := json.Marshal(map[string]any{"files": g.arquivos})
		corpo = string(b)
	case r.URL.Query().Get("alt") != "media": // files.get da pasta, para o caminho
		corpo = map[string]string{"casos": `{"name":"Casos","parents":["raiz"]}`, "raiz": `{"name":"Meu Drive"}`}[id]
	default:
		g.pedidos = append(g.pedidos, id)
		corpo = g.conteudo[id]
		if codigo, reason, recusado := strings.Cut(g.recusa[id], " "); recusado {
			status = map[string]int{"401": 401, "403": 403, "500": 500}[codigo]
			corpo = `{"error":{"errors":[{"reason":"` + reason + `"}]}}`
		}
	}
	return &http.Response{StatusCode: status, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(corpo)), Request: r}, nil
}

// por acrescenta (ou troca) um PDF da pasta, na versão dada.
func (g *pastaDoGoogle) por(id, nome, conteudo string, versao int) {
	a := gdrive.Arquivo{ID: id, Nome: nome, Mime: "application/pdf", Pais: []string{"casos"},
		ModificadoEm: time.Date(2026, 12, 1, versao, 0, 0, 0, time.UTC)}
	g.conteudo[id] = "%PDF-1.7 " + conteudo
	for i := range g.arquivos {
		if g.arquivos[i].ID == id {
			g.arquivos[i] = a
			return
		}
	}
	g.arquivos = append(g.arquivos, a)
}

// importacaoFalsa é o módulo com a base de verdade e o Google falso.
type importacaoFalsa struct {
	*pastaDoGoogle
	pool *pgxpool.Pool
	base *conhecimento.Servico
	quem sessao.Identidade
}

func novaImportacao(t *testing.T) importacaoFalsa {
	t.Helper()
	pool := testebanco.Pool(t)
	base, err := conhecimento.New(pool, nil, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	fila, err := river.NewClient(riverpgxv5.New(pool), &river.Config{})
	if err != nil {
		t.Fatal(err)
	}
	base.LigarFila(fila)
	g := &pastaDoGoogle{conteudo: map[string]string{}, recusa: map[string]string{}}
	transporte := http.DefaultTransport
	http.DefaultTransport = g
	t.Cleanup(func() { http.DefaultTransport = transporte })
	i := importacaoFalsa{pastaDoGoogle: g, pool: pool, base: base}
	i.quem.TenantID, i.quem.UsuarioID = novoEscritorioDrive(t, pool)
	return i
}

// rodar faz uma rodada da pasta inteira.
func (i importacaoFalsa) rodar(t *testing.T) (ResultadoPasta, error) {
	t.Helper()
	p, err := gdrive.Novo(gdrive.Config{}).Pasta(t.Context(), []byte(`{"access_token":"t","expiry":"2999-01-01T00:00:00Z"}`))
	if err != nil {
		t.Fatal(err)
	}
	r := ResultadoPasta{PorTipo: map[string]int{}}
	i.pedidos = nil
	err = New(i.pool, nil, nil, nil, i.base).percorrer(t.Context(), i.quem, p, "casos", &r)
	return r, err
}

// fonteDrive é a fonte de um arquivo do Drive; motivo vem do pulo.
type fonteDrive struct {
	id                         pgtype.UUID
	nome, estado, hash, motivo string
	restrita                   bool
}

// fonte lê o que a base tem do arquivo; achou falso é arquivo nunca tratado.
func (i importacaoFalsa) fonte(t *testing.T, arquivo string) (f fonteDrive, achou bool) {
	t.Helper()
	rows, err := i.pool.Query(t.Context(), `SELECT f.id, coalesce(f.nome, ''), coalesce(f.estado, ''), coalesce(f.hash_conteudo, ''),
		coalesce(a.motivo, ''), coalesce(f.restrita_direcao, false)
		FROM drive_arquivos a LEFT JOIN fontes_conhecimento f ON f.id = a.fonte_id WHERE a.tenant_id = $1 AND a.arquivo_id = $2`,
		i.quem.TenantID, arquivo)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	for rows.Next() {
		achou = true
		if err := rows.Scan(&f.id, &f.nome, &f.estado, &f.hash, &f.motivo, &f.restrita); err != nil {
			t.Fatal(err)
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return f, achou
}

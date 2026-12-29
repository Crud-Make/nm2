package drive

import (
	"bytes"
	"cmp"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"path"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"

	"github.com/Crud-Make/nm2/api/internal/conhecimento"
	"github.com/Crud-Make/nm2/api/internal/drive/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/cifra"
	gdrive "github.com/Crud-Make/nm2/api/internal/plataforma/drive"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

const (
	pastaP = "pastaPermitidaP"
	pastaQ = "pastaPermitidaQ"
	some   = "arquivoQueSome1"
	fica   = "arquivoQueFica1"
)

var versao1 = time.Date(2026, 12, 20, 10, 0, 0, 0, time.UTC)

// driveFalso responde no lugar do Google (nada sai da máquina): id fora de itens é 404, e falhas força o status.
type driveFalso struct {
	itens     map[string]gdrive.Arquivo
	falhas    map[string]int
	semListar map[string]bool // pasta que lista vazio em vez de 404
	aoListar  func(pasta string)
	pedidos   map[string]int
}

func (g *driveFalso) RoundTrip(r *http.Request) (*http.Response, error) {
	if err := r.Context().Err(); err != nil {
		return nil, err
	}
	id := path.Base(r.URL.Path)
	if id == "files" {
		id = strings.Split(r.URL.Query().Get("q"), "'")[1]
		if g.aoListar != nil {
			g.aoListar(id)
		}
		if g.semListar[id] {
			return responderJSON(http.StatusOK, map[string]any{"files": []gdrive.Arquivo{}}), nil
		}
	}
	g.pedidos[id]++
	item, ok := g.itens[id]
	switch {
	case g.falhas[id] != 0:
		return responderJSON(g.falhas[id], nil), nil
	case !ok:
		return responderJSON(http.StatusNotFound, nil), nil
	case r.URL.Query().Has("q"):
		return responderJSON(http.StatusOK, map[string]any{"files": g.filhos(id)}), nil
	case r.URL.Query().Get("alt") == "media":
		return responderJSON(http.StatusOK, "conteúdo de "+id+item.ModificadoEm.String()), nil
	}
	return responderJSON(http.StatusOK, item), nil
}

func (g *driveFalso) filhos(pasta string) []gdrive.Arquivo {
	out := []gdrive.Arquivo{}
	for _, a := range g.itens {
		if slices.Contains(a.Pais, pasta) && !a.Lixeira {
			out = append(out, a)
		}
	}
	slices.SortFunc(out, func(a, b gdrive.Arquivo) int { return cmp.Compare(a.ID, b.ID) })
	return out
}

func (g *driveFalso) mudar(id string, f func(*gdrive.Arquivo)) {
	a := g.itens[id]
	f(&a)
	g.itens[id] = a
}

func responderJSON(status int, corpo any) *http.Response {
	b, _ := json.Marshal(corpo)
	return &http.Response{StatusCode: status, Header: http.Header{}, Body: io.NopCloser(bytes.NewReader(b))}
}

func arquivoFalso(id, nome, pasta string) gdrive.Arquivo {
	return gdrive.Arquivo{ID: id, Nome: nome, Mime: "text/plain", ModificadoEm: versao1, Pais: []string{pasta}}
}

// driveDeTeste é o módulo com a base de verdade, o Google falso e uma rodada já feita: P tem "some" e "fica".
type driveDeTeste struct {
	m      *Modulo
	pool   *pgxpool.Pool
	google *driveFalso
	pasta  *gdrive.Pasta
	quem   sessao.Identidade
	pastas []PastaPermitida
}

func novoDriveDeTeste(t *testing.T) *driveDeTeste {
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
	d := &driveDeTeste{pool: pool, google: &driveFalso{falhas: map[string]int{}, pedidos: map[string]int{}, itens: map[string]gdrive.Arquivo{
		pastaP: {ID: pastaP, Nome: "ClickUp", Mime: "application/vnd.google-apps.folder", Pais: []string{"raiz"}},
		pastaQ: {ID: pastaQ, Nome: "Modelos", Mime: "application/vnd.google-apps.folder", Pais: []string{"raiz"}},
		some:   arquivoFalso(some, "some.txt", pastaP),
		fica:   arquivoFalso(fica, "fica.txt", pastaP),
	}}, pastas: []PastaPermitida{{ID: pastaP, Nome: "ClickUp"}, {ID: pastaQ, Nome: "Modelos"}}}
	antes := http.DefaultTransport // o cliente do Google usa o padrão do processo
	http.DefaultTransport = d.google
	t.Cleanup(func() { http.DefaultTransport = antes })
	google, token := gdrive.Novo(gdrive.Config{}), []byte(`{"access_token":"falso"}`)
	if d.pasta, err = google.Pasta(t.Context(), token); err != nil {
		t.Fatal(err)
	}
	c, err := cifra.New(base64.StdEncoding.EncodeToString(make([]byte, 32)))
	if err != nil {
		t.Fatal(err)
	}
	d.m = New(pool, c, google, nil, base)
	d.quem.TenantID, d.quem.UsuarioID = novoEscritorioDrive(t, pool)
	cifrado, err := c.Cifrar(token, d.quem.TenantID.Bytes[:])
	if err != nil {
		t.Fatal(err)
	}
	if err := db.New(pool).SalvarConta(t.Context(), db.SalvarContaParams{TenantID: d.quem.TenantID, Endereco: "c@x.com", TokenCifrado: cifrado}); err != nil {
		t.Fatal(err)
	}
	d.rodar(t)
	if a, b := d.estado(t, some), d.estado(t, fica); a != "indexando" || b != "indexando" {
		t.Fatalf("a primeira rodada não importou: some=%q fica=%q", a, b)
	}
	return d
}

func (d *driveDeTeste) rodar(t *testing.T) {
	t.Helper()
	if err := d.m.importarPermitidas(t.Context(), d.quem, d.pasta, d.pastas); err != nil {
		t.Fatal(err)
	}
}

// estado é o da fonte ligada ao arquivo; vazio sem fonte.
func (d *driveDeTeste) estado(t *testing.T, arquivo string) string {
	t.Helper()
	var estado string
	if err := d.pool.QueryRow(t.Context(), `SELECT coalesce(f.estado, '') FROM drive_arquivos a
		LEFT JOIN fontes_conhecimento f ON f.tenant_id = a.tenant_id AND f.id = a.fonte_id
		WHERE a.tenant_id = $1 AND a.arquivo_id = $2`, d.quem.TenantID, arquivo).Scan(&estado); err != nil {
		t.Fatal(err)
	}
	return estado
}

func naLixeira(a *gdrive.Arquivo) { a.Lixeira = true }
func paraFora(a *gdrive.Arquivo)  { a.Pais = []string{"outra"} }

// Rodada completa: só sai da base o que o Google diz estar na lixeira ou não existir.
func TestRodadaTiraDaBaseOApagadoDoDrive(t *testing.T) {
	const novo = "arquivoNovo0001" // mesmo nome e pasta de "some": os dois podem dividir a fonte (conhecimento/versionar.go)
	casos := map[string]struct {
		muda    func(*testing.T, *driveDeTeste)
		arquivo string
		quer    string // estado da fonte do arquivo
	}{
		"apagado de vez": {func(_ *testing.T, d *driveDeTeste) { delete(d.google.itens, some) }, some, "arquivada"},
		"na lixeira":     {func(_ *testing.T, d *driveDeTeste) { d.google.mudar(some, naLixeira) }, some, "arquivada"},
		"pasta esvaziada": {func(_ *testing.T, d *driveDeTeste) {
			d.google.mudar(some, naLixeira)
			d.google.mudar(fica, paraFora)
		}, some, "arquivada"},
		"mudou para fora das pastas": {func(_ *testing.T, d *driveDeTeste) { d.google.mudar(some, paraFora) }, some, "indexando"},
		"trocado por outro de mesmo nome": {func(_ *testing.T, d *driveDeTeste) {
			d.google.mudar(some, naLixeira)
			d.google.itens[novo] = arquivoFalso(novo, "some.txt", pastaP)
		}, novo, "indexando"},
		"mesmo nome de outro que só mudou de pasta": {func(t *testing.T, d *driveDeTeste) {
			d.google.itens[novo] = arquivoFalso(novo, "some.txt", pastaP)
			d.rodar(t)
			d.google.mudar(some, naLixeira)
			d.google.mudar(novo, paraFora)
		}, novo, "indexando"},
	}
	for nome, c := range casos {
		t.Run(nome, func(t *testing.T) {
			d := novoDriveDeTeste(t)
			outro, admin := novoEscritorioDrive(t, d.pool)
			arquivoNaBase(t, d.pool, outro, admin, some, "pronta", "", "", versao1)
			c.muda(t, d)
			d.rodar(t)
			if got := d.estado(t, c.arquivo); got != c.quer {
				t.Errorf("%s = %q, quer %q", c.arquivo, got, c.quer)
			}
			if got := d.estado(t, fica); got != "indexando" {
				t.Errorf("fica = %q: saiu quem ainda existe", got)
			}
			d.quem.TenantID = outro
			if got := d.estado(t, some); got != "pronta" {
				t.Errorf("mesmo arquivo em outro escritório = %q", got)
			}
		})
	}
}

// O arquivo que entrou por atalho é visto pelo id do alvo, o gravado em drive_arquivos: não vai à conferência.
func TestRodadaVeOAtalhoPeloAlvo(t *testing.T) {
	d := novoDriveDeTeste(t)
	const alvo = "alvoDeForaDasPastas"
	d.google.itens[alvo] = arquivoFalso(alvo, "alvo.txt", "outra")
	atalho := gdrive.Arquivo{ID: "atalho000001", Nome: "atalho", Mime: "application/vnd.google-apps.shortcut", Pais: []string{pastaP}}
	atalho.Atalho.Alvo, atalho.Atalho.AlvoMime = alvo, "text/plain"
	d.google.itens[atalho.ID] = atalho
	d.rodar(t)
	d.google.pedidos = map[string]int{}
	d.rodar(t)
	if n := d.google.pedidos[alvo]; n != 1 || d.estado(t, alvo) != "indexando" {
		t.Fatalf("alvo pedido %d vezes, quer 1 (só ao seguir o atalho); fonte %q", n, d.estado(t, alvo))
	}
}

// Na dúvida nada sai: conta sem acesso, erro do Google, rodada parada no meio ou no limite, com "some" já apagado.
func TestRodadaNaDuvidaNaoTiraNada(t *testing.T) {
	semAcesso := func(g *driveFalso) { delete(g.itens, pastaP); delete(g.itens, fica) }
	casos := map[string]func(*testing.T, *driveDeTeste) context.Context{
		"pasta permitida sem acesso": func(t *testing.T, d *driveDeTeste) context.Context {
			semAcesso(d.google)
			return t.Context()
		},
		"pasta sem acesso que lista vazio": func(t *testing.T, d *driveDeTeste) context.Context {
			semAcesso(d.google)
			d.google.semListar = map[string]bool{pastaP: true}
			return t.Context()
		},
		"ligado a outra conta do Google": func(t *testing.T, d *driveDeTeste) context.Context {
			if _, err := d.pool.Exec(t.Context(), `UPDATE drive_contas SET endereco = 'outra@x.com' WHERE tenant_id = $1`, d.quem.TenantID); err != nil {
				t.Fatal(err)
			}
			return t.Context()
		},
		"erro 500 ao conferir outro arquivo": func(t *testing.T, d *driveDeTeste) context.Context {
			d.google.mudar(fica, paraFora)
			d.google.falhas[fica] = http.StatusInternalServerError
			return t.Context()
		},
		"erro 500 ao conferir a pasta": func(t *testing.T, d *driveDeTeste) context.Context {
			d.google.aoListar = func(p string) {
				if p == pastaQ { // a última pasta já listou
					d.google.falhas[pastaP] = http.StatusInternalServerError
				}
			}
			return t.Context()
		},
		"erro 500 no meio do percurso": func(t *testing.T, d *driveDeTeste) context.Context {
			d.google.falhas[pastaQ] = http.StatusInternalServerError
			return t.Context()
		},
		"prazo vencido no meio": func(t *testing.T, d *driveDeTeste) context.Context {
			ctx, cancelar := context.WithCancel(t.Context())
			d.google.aoListar = func(p string) {
				if p == pastaQ {
					cancelar()
				}
			}
			return ctx
		},
		"limite de arquivos da pasta": func(t *testing.T, d *driveDeTeste) context.Context {
			for i := range pastaMaximo + 1 { // formulário: pulado sem baixar
				a := arquivoFalso("cheia"+strconv.Itoa(i), "formulário", pastaQ)
				a.Mime = "application/vnd.google-apps.form"
				d.google.itens[a.ID] = a
			}
			return t.Context()
		},
	}
	for nome, preparar := range casos {
		t.Run(nome, func(t *testing.T) {
			d := novoDriveDeTeste(t)
			ctx := preparar(t, d)
			delete(d.google.itens, some)
			err := d.m.importarPermitidas(ctx, d.quem, d.pasta, d.pastas)
			t.Logf("rodada: %v", err)
			if a, b := d.estado(t, some), d.estado(t, fica); a != "indexando" || b != "indexando" {
				t.Fatalf("saiu da base na dúvida: some=%q fica=%q", a, b)
			}
		})
	}
}

// O restaurado da lixeira tem a mesma data de antes e volta pela rodada ou pelo link, com as marcas de acesso, mesmo
// renomeado; enquanto está na lixeira, o link não o traz de volta.
func TestRestauradoDaLixeiraVoltaComAsMarcas(t *testing.T) {
	voltas := map[string]func(*testing.T, *driveDeTeste){
		"pela rodada": func(t *testing.T, d *driveDeTeste) { d.rodar(t) },
		"pelo link": func(t *testing.T, d *driveDeTeste) {
			ctx, cancelar := context.WithTimeout(t.Context(), time.Second) // não há worker: a espera da indexação acaba aqui
			defer cancelar()
			if _, err := d.m.fonteDoArquivo(ctx, d.quem.TenantID, some); err != nil {
				t.Fatal(err)
			}
		},
	}
	for nome, voltar := range voltas {
		t.Run(nome, func(t *testing.T) {
			d := novoDriveDeTeste(t)
			if _, err := d.pool.Exec(t.Context(), `UPDATE fontes_conhecimento f SET restrita_direcao = true FROM drive_arquivos a
				WHERE f.tenant_id = $1 AND a.tenant_id = f.tenant_id AND a.fonte_id = f.id AND a.arquivo_id = $2`, d.quem.TenantID, some); err != nil {
				t.Fatal(err)
			}
			d.google.mudar(some, naLixeira)
			d.rodar(t)
			if _, err := d.m.LerDocumento(t.Context(), d.quem, some, 1); !errors.Is(err, ErrDocumentoNaoAchado) {
				t.Fatalf("o link leu o que está na lixeira: %v", err)
			}
			if got := d.estado(t, some); got != "arquivada" {
				t.Fatalf("na lixeira = %q", got)
			}
			if s, err := d.m.VerSituacao(t.Context(), d.quem.TenantID); err != nil || s.Arquivos != 1 || s.Indexados != 1 {
				t.Fatalf("a situação ainda conta o apagado: %+v %v", s, err)
			}
			d.google.mudar(some, func(a *gdrive.Arquivo) { a.Lixeira, a.Nome = false, "outro nome.txt" })
			voltar(t, d)
			var restrita bool
			if err := d.pool.QueryRow(t.Context(), `SELECT f.restrita_direcao FROM drive_arquivos a
				JOIN fontes_conhecimento f ON f.tenant_id = a.tenant_id AND f.id = a.fonte_id WHERE a.tenant_id = $1 AND a.arquivo_id = $2
				AND f.estado <> 'arquivada' AND a.motivo IS NULL`, d.quem.TenantID, some).Scan(&restrita); err != nil || !restrita {
				t.Fatalf("restaurado não voltou com a marca da direção: %v %v", restrita, err)
			}
		})
	}
}

// A pessoa tira da base o que segue no Drive: a rodada, o link e a lista não trazem de volta; a versão nova, sim.
func TestArquivadoPelaPessoaSoVoltaSeMudarNoDrive(t *testing.T) {
	d := novoDriveDeTeste(t)
	ctx := conhecimento.ComDirecao(t.Context())
	var fonte pgtype.UUID
	if err := d.pool.QueryRow(ctx, `SELECT fonte_id FROM drive_arquivos WHERE tenant_id = $1 AND arquivo_id = $2`, d.quem.TenantID, some).Scan(&fonte); err != nil {
		t.Fatal(err)
	}
	if err := d.m.base.Arquivar(ctx, d.quem.TenantID, fonte); err != nil {
		t.Fatal(err)
	}
	d.rodar(t)
	d.quem.Papel = sessao.Admin
	for _, ref := range []string{some, "https://drive.google.com/file/d/" + some + "/view", fonte.String()} {
		if doc, err := d.m.LerDocumento(ctx, d.quem, ref, 1); !errors.Is(err, ErrDocumentoNaoAchado) {
			t.Errorf("%s: leu o arquivado: %+v %v", ref, doc, err)
		}
	}
	if as, err := d.m.ProcurarArquivos(ctx, d.quem.TenantID, ""); err != nil || len(as) != 1 || !strings.Contains(as[0].Nome, "fica") {
		t.Errorf("lista de arquivos na base: %+v %v", as, err)
	}
	if got := d.estado(t, some); got != "arquivada" {
		t.Fatalf("voltou sem mudar no Drive: %q", got)
	}
	d.google.mudar(some, func(a *gdrive.Arquivo) { a.ModificadoEm = versao1.Add(time.Hour) })
	d.rodar(t)
	if got := d.estado(t, some); got != "indexando" {
		t.Fatalf("a versão nova não entrou: %q", got)
	}
}

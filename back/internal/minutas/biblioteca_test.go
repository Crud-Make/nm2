package minutas

import (
	"bytes"
	"crypto/rand"
	"net/http"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/minutas/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/servidor"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
)

// Biblioteca (spec 056, item 21 e cenário 29) contra Postgres de verdade: dono, compartilhamento herdado, ver e
// editar, pasta só apaga vazia, 404 para quem não vê e para outro tenant.

// estante é a bancada da Biblioteca: o advogado "a", o colega "c" do mesmo escritório e o "b" de outro.
type estante struct {
	bancada
	colega pgtype.UUID
}

func novaEstante(t *testing.T) estante {
	t.Helper()
	pool := testebanco.Pool(t)
	arq, err := NovoArquivos(pool, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	e := estante{bancada: bancada{pool: pool, arq: arq, a: novoEscritorio(t, pool), b: novoEscritorio(t, pool)}}
	if err := pool.QueryRow(t.Context(), `INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
		VALUES ($1, uuidv7()::text || '@x.com', 'colega', 'atendente', 'h') RETURNING id`, e.a.tenant).Scan(&e.colega); err != nil {
		t.Fatal(err)
	}
	s := sessoesFalsas{
		"a": {TenantID: e.a.tenant, UsuarioID: e.a.usuario, Papel: sessao.Atendente},
		"c": {TenantID: e.a.tenant, UsuarioID: e.colega, Papel: sessao.Atendente},
		"b": {TenantID: e.b.tenant, UsuarioID: e.b.usuario, Papel: sessao.Atendente},
	}
	e.h = servidor.New(pool, "teste", arq.RotasBiblioteca(s, nil)...)
	return e
}

func (e estante) json(t *testing.T, token, metodo, caminho, corpo string) (int, map[string]any) {
	t.Helper()
	return e.pedir(t, token, metodo, caminho, bytes.NewBufferString(corpo), "application/json")
}

// pasta cria a pasta pelo token e devolve o id.
func (e estante) pasta(t *testing.T, token, nome, pai string) string {
	t.Helper()
	corpo := `{"nome":"` + nome + `","chaveIdempotencia":"` + novaChave(t) + `"`
	if pai != "" {
		corpo += `,"paiId":"` + pai + `"`
	}
	st, s := e.json(t, token, http.MethodPost, "/v1/biblioteca/pastas", corpo+"}")
	if st != http.StatusCreated {
		t.Fatalf("criar pasta = %d %v", st, s)
	}
	return s["id"].(string)
}

// artigo põe um artigo de lei na pasta e devolve o status e o item.
func (e estante) artigo(t *testing.T, token, pasta string) (int, map[string]any) {
	t.Helper()
	return e.json(t, token, http.MethodPost, "/v1/biblioteca/itens", `{"pastaId":"`+pasta+`","tipo":"legislacao",
		"nome":"Art. 186","artigo":{"norma":"CC","numero":"Art. 186"},"chaveIdempotencia":"`+novaChave(t)+`"}`)
}

func novaChave(t *testing.T) string {
	t.Helper()
	u := pgtype.UUID{Valid: true}
	_, _ = rand.Read(u.Bytes[:]) // crypto/rand.Read nunca falha (documentado)
	return u.String()
}

func (e estante) compartilhar(t *testing.T, token, alvo, lista string) int {
	t.Helper()
	st, _ := e.json(t, token, http.MethodPut, alvo+"/compartilhamentos", `{"compartilhamentos":[`+lista+`]}`)
	return st
}

// Dado uma pasta do advogado, quando ninguém a compartilhou, então o colega e o outro escritório não a veem (404) e
// sem sessão é 401.
func TestBibliotecaPastaSoDoDono(t *testing.T) {
	e := novaEstante(t)
	id := e.pasta(t, "a", "Contratos", "")
	if st, _ := e.json(t, "", http.MethodGet, "/v1/biblioteca/pastas", ""); st != http.StatusUnauthorized {
		t.Errorf("sem sessão = %d, quero 401", st)
	}
	for _, tk := range []string{"c", "b"} {
		if st, _ := e.json(t, tk, http.MethodPut, "/v1/biblioteca/pastas/"+id, `{"nome":"X"}`); st != http.StatusNotFound {
			t.Errorf("%s editar = %d, quero 404", tk, st)
		}
		if st, _ := e.json(t, tk, http.MethodGet, "/v1/biblioteca/itens?pastaId="+id, ""); st != http.StatusNotFound {
			t.Errorf("%s listar itens = %d, quero 404", tk, st)
		}
		if st := e.compartilhar(t, tk, "/v1/biblioteca/pastas/"+id, ""); st != http.StatusNotFound {
			t.Errorf("%s compartilhar = %d, quero 404", tk, st)
		}
	}
	_, s := e.json(t, "c", http.MethodGet, "/v1/biblioteca/pastas", "")
	if n := len(s["itens"].([]any)); n != 0 {
		t.Errorf("colega vê %d pastas, quero 0", n)
	}
}

// Dado a pasta compartilhada com a equipe para ver, quando o colega tenta editar, então 403; com editar, renomeia,
// põe item na subpasta (herdado), mas não apaga nem compartilha (só o dono).
func TestBibliotecaCompartilharVerEEditarHerdado(t *testing.T) {
	e := novaEstante(t)
	id := e.pasta(t, "a", "Contratos", "")
	sub := e.pasta(t, "a", "Locação", id)
	if st := e.compartilhar(t, "a", "/v1/biblioteca/pastas/"+id, `{"com":"equipe","permissao":"ver"}`); st != http.StatusOK {
		t.Fatalf("compartilhar = %d", st)
	}
	_, s := e.json(t, "c", http.MethodGet, "/v1/biblioteca/pastas", "")
	if n := len(s["itens"].([]any)); n != 2 {
		t.Errorf("colega vê %d pastas, quero a pasta e a subpasta", n)
	}
	if st, _ := e.json(t, "c", http.MethodPut, "/v1/biblioteca/pastas/"+id, `{"nome":"X"}`); st != http.StatusForbidden {
		t.Errorf("ver e editar = %d, quero 403", st)
	}
	lista := `{"com":"usuario","usuarioId":"` + e.colega.String() + `","permissao":"editar"}`
	if st := e.compartilhar(t, "a", "/v1/biblioteca/pastas/"+id, lista); st != http.StatusOK {
		t.Fatalf("compartilhar com o colega = %d", st)
	}
	if st, s := e.json(t, "c", http.MethodPut, "/v1/biblioteca/pastas/"+id, `{"nome":"Contratos 2026"}`); st != http.StatusOK || s["permissao"] != permEditar || s["meu"] != false {
		t.Errorf("colega renomear = %d %v", st, s)
	}
	if st, s := e.artigo(t, "c", sub); st != http.StatusCreated || s["permissao"] != permDono {
		t.Errorf("colega pôr item na subpasta = %d %v", st, s)
	}
	if st, _ := e.json(t, "c", http.MethodDelete, "/v1/biblioteca/pastas/"+sub, ""); st != http.StatusForbidden {
		t.Errorf("colega apagar = %d, quero 403", st)
	}
	e.soDonoCompartilha(t, id)
}

// soDonoCompartilha: o colega com editar não compartilha nem vê a lista; o dono vê só o colega.
func (e estante) soDonoCompartilha(t *testing.T, id string) {
	t.Helper()
	if st := e.compartilhar(t, "c", "/v1/biblioteca/pastas/"+id, ""); st != http.StatusForbidden {
		t.Errorf("colega compartilhar = %d, quero 403", st)
	}
}

// Dado a pasta compartilhada com o colega, quando o dono abre o compartilhar, então vê a lista de hoje; o colega, 403.
func TestBibliotecaVerCompartilhamentosSoDono(t *testing.T) {
	e := novaEstante(t)
	id := e.pasta(t, "a", "Contratos", "")
	lista := `{"com":"usuario","usuarioId":"` + e.colega.String() + `","permissao":"editar"}`
	if st := e.compartilhar(t, "a", "/v1/biblioteca/pastas/"+id, lista); st != http.StatusOK {
		t.Fatalf("compartilhar = %d", st)
	}
	if st, _ := e.json(t, "c", http.MethodGet, "/v1/biblioteca/pastas/"+id+"/compartilhamentos", ""); st != http.StatusForbidden {
		t.Errorf("colega ver compartilhamentos = %d, quero 403", st)
	}
	st, s := e.json(t, "a", http.MethodGet, "/v1/biblioteca/pastas/"+id+"/compartilhamentos", "")
	l, _ := s["compartilhamentos"].([]any)
	if st != http.StatusOK || len(l) != 1 || l[0].(map[string]any)["usuarioId"] != e.colega.String() {
		t.Errorf("dono ver compartilhamentos = %d %v, quero só o colega", st, s)
	}
}

// Dado uma pasta com item, quando o dono a apaga, então 409; vazia, 204. Nome repetido no mesmo lugar é 409 e a mesma
// chave devolve a mesma pasta.
func TestBibliotecaPastaSoApagaVaziaENomeUnico(t *testing.T) {
	e := novaEstante(t)
	id := e.pasta(t, "a", "Contratos", "")
	st, item := e.artigo(t, "a", id)
	if st != http.StatusCreated || item["tipo"] != itemLegislacao {
		t.Fatalf("criar item = %d %v", st, item)
	}
	if st, _ := e.json(t, "a", http.MethodDelete, "/v1/biblioteca/pastas/"+id, ""); st != http.StatusConflict {
		t.Errorf("apagar com item = %d, quero 409", st)
	}
	if st, _ := e.json(t, "a", http.MethodDelete, "/v1/biblioteca/itens/"+item["id"].(string), ""); st != http.StatusNoContent {
		t.Errorf("tirar item = %d", st)
	}
	chave := novaChave(t)
	corpo := `{"nome":"Peças","chaveIdempotencia":"` + chave + `"}`
	_, p1 := e.json(t, "a", http.MethodPost, "/v1/biblioteca/pastas", corpo)
	_, p2 := e.json(t, "a", http.MethodPost, "/v1/biblioteca/pastas", corpo)
	if p1["id"] != p2["id"] {
		t.Errorf("mesma chave criou duas pastas: %v %v", p1["id"], p2["id"])
	}
	if st, _ := e.json(t, "a", http.MethodPost, "/v1/biblioteca/pastas", `{"nome":"Peças","chaveIdempotencia":"`+novaChave(t)+`"}`); st != http.StatusConflict {
		t.Errorf("nome repetido = %d, quero 409", st)
	}
	if st, _ := e.json(t, "a", http.MethodDelete, "/v1/biblioteca/pastas/"+id, ""); st != http.StatusNoContent {
		t.Errorf("apagar vazia = %d, quero 204", st)
	}
}

// Dado o item, quando referencia arquivo do processo, compartilha com usuário de outro escritório ou move a pasta para
// dentro dela mesma, então recusa.
func TestBibliotecaReferenciasRecusadas(t *testing.T) {
	e := novaEstante(t)
	id := e.pasta(t, "a", "Contratos", "")
	sub := e.pasta(t, "a", "Locação", id)
	doc := (ambiente{pool: e.pool}).documento(t, e.a, arqPronto, "texto")
	st, _ := e.json(t, "a", http.MethodPost, "/v1/biblioteca/itens", `{"pastaId":"`+id+`","tipo":"documento","nome":"Doc",
		"arquivoId":"`+doc.String()+`","chaveIdempotencia":"`+novaChave(t)+`"}`)
	if st != http.StatusNotFound {
		t.Errorf("arquivo do processo na biblioteca = %d, quero 404", st)
	}
	lista := `{"com":"usuario","usuarioId":"` + e.b.usuario.String() + `","permissao":"ver"}`
	if st := e.compartilhar(t, "a", "/v1/biblioteca/pastas/"+id, lista); st != http.StatusUnprocessableEntity {
		t.Errorf("compartilhar com o B = %d, quero 422", st)
	}
	if st, _ := e.json(t, "a", http.MethodPut, "/v1/biblioteca/pastas/"+id, `{"nome":"Contratos","paiId":"`+sub+`"}`); st != http.StatusUnprocessableEntity {
		t.Errorf("mover para dentro de si = %d, quero 422", st)
	}
	if st, _ := e.json(t, "a", http.MethodPost, "/v1/biblioteca/itens", `{"pastaId":"`+id+`","tipo":"modelo","nome":"M",
		"artigo":{"norma":"CC","numero":"1"},"chaveIdempotencia":"`+novaChave(t)+`"}`); st != http.StatusUnprocessableEntity {
		t.Errorf("modelo com artigo = %d, quero 422", st)
	}
}

// Dado um modelo de peça novo (cenário 29), quando cadastrado, então aparece na pasta "Modelos de peça" do escritório,
// que a equipe vê.
func TestBibliotecaModeloNovoNaPastaDoEscritorio(t *testing.T) {
	e := novaEstante(t)
	q := db.New(e.pool)
	m := (ambiente{pool: e.pool, a: e.a}).modelo(t, "texto do modelo", "")
	mod, err := q.AcharModelo(t.Context(), db.AcharModeloParams{TenantID: e.a.tenant, ID: m})
	if err != nil {
		t.Fatal(err)
	}
	if err := modeloNaBiblioteca(t.Context(), q, db.ModelosPeca{ID: m, TenantID: e.a.tenant, Nome: mod.Nome}); err != nil {
		t.Fatal(err)
	}
	_, s := e.json(t, "c", http.MethodGet, "/v1/biblioteca/itens?tipo=modelo", "")
	itens := s["itens"].([]any)
	if len(itens) != 1 || itens[0].(map[string]any)["modeloId"] != m.String() || itens[0].(map[string]any)["permissao"] != permVer {
		t.Errorf("colega vê %v, quero o modelo para ver", itens)
	}
	if _, s := e.json(t, "b", http.MethodGet, "/v1/biblioteca/itens?tipo=modelo", ""); len(s["itens"].([]any)) != 0 {
		t.Errorf("outro escritório vê o modelo: %v", s)
	}
}

// Regressão: o colega que vê o item lê o arquivoId, mas não cria item próprio com ele (viraria dono e o descompartilhar
// não o tiraria); o dono cria.
func TestBibliotecaItemSoComArquivoQueEnviou(t *testing.T) {
	e := novaEstante(t)
	doA := (ambiente{pool: e.pool}).uuid(t, `INSERT INTO arquivos_minuta (tenant_id, tipo, nome_arquivo, mime, tamanho, sha256,
		estado, criado_por) VALUES ($1, 'biblioteca', 'peca.pdf', 'application/pdf', 1, uuidv7()::text, 'pronto', $2)
		RETURNING id`, e.a.tenant, e.a.usuario)
	item := func(token, pasta string) int {
		st, _ := e.json(t, token, http.MethodPost, "/v1/biblioteca/itens", `{"pastaId":"`+pasta+`","tipo":"documento",
			"nome":"Doc","arquivoId":"`+doA.String()+`","chaveIdempotencia":"`+novaChave(t)+`"}`)
		return st
	}
	if st := item("c", e.pasta(t, "c", "Minhas", "")); st != http.StatusNotFound {
		t.Errorf("colega com o arquivo do A = %d, quero 404", st)
	}
	if st := item("a", e.pasta(t, "a", "Contratos", "")); st != http.StatusCreated {
		t.Errorf("dono com o próprio arquivo = %d, quero 201", st)
	}
}

// Dado o mesmo arquivo enviado à Biblioteca por dois advogados, então cada um fica com o seu (e pode pô-lo num item);
// o mesmo advogado reenviando recebe o mesmo arquivo.
func TestBibliotecaArquivoDeduplicaPorQuemEnviou(t *testing.T) {
	e := novaEstante(t)
	q := db.New(e.pool)
	enviar := func(quem pgtype.UUID) pgtype.UUID {
		arq, err := criarArquivo(t.Context(), q, db.CriarArquivoParams{TenantID: e.a.tenant, Tipo: tipoBiblioteca,
			NomeArquivo: "peca.pdf", Mime: "application/pdf", Tamanho: 1, Sha256: "mesmo-conteudo", CriadoPor: quem})
		if err != nil {
			t.Fatalf("criarArquivo: %v", err)
		}
		return arq.ID
	}
	doA, doColega := enviar(e.a.usuario), enviar(e.colega)
	if doA == doColega {
		t.Errorf("o colega recebeu o arquivo do A")
	}
	if deNovo := enviar(e.a.usuario); deNovo != doA {
		t.Errorf("o A reenviando ganhou outro arquivo")
	}
}

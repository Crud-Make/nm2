package tarefa

import (
	"encoding/json"
	"errors"
	"net/http"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// Spec 055-C contra o Postgres: valor por tipo com o que o banco confere, histórico e evento, campo fora de vigor,
// calculados na ficha, voto, obrigatório na criação, tenant e espaço privado.

// tarefaNaEntrada cria a tarefa na lista Entrada do ClickNM pelo caso de uso.
func tarefaNaEntrada(t *testing.T, pool *pgxpool.Pool, c clicknm, n Nova) pgtype.UUID {
	t.Helper()
	n.ListaID, n.Descricao, n.Prioridade = c.lista, "Protocolar", "media"
	tf, err := Criar(t.Context(), pool, equipeDoPool(pool), c.quem(), n)
	if err != nil {
		t.Fatal(err)
	}
	return uuidDe(t, tf.ID)
}

// campoDoEspaco cria o campo no espaço do ClickNM (vale na Entrada).
func campoDoEspaco(t *testing.T, pool *pgxpool.Pool, c clicknm, nome, tipo, config string, obrigatorio bool) pgtype.UUID {
	t.Helper()
	return novoCampo(t, db.New(pool), c.escritorio, nome, db.CriarCampoParams{Tipo: tipo, Config: []byte(config),
		EspacoID: c.espaco, Obrigatorio: obrigatorio}).ID
}

func regraComCampo(t *testing.T, err error, campo pgtype.UUID) {
	t.Helper()
	e, ok := errors.AsType[*ErrRegraClickNM](err)
	if !ok || e.Status != http.StatusUnprocessableEntity || e.CampoID != campo.String() {
		t.Fatalf("quero 422 com o campoId %s, veio %v", campo, err)
	}
}

func historicoDoCampo(t *testing.T, pool *pgxpool.Pool, c clicknm, tarefa, campo pgtype.UUID) int {
	t.Helper()
	var n int
	if err := pool.QueryRow(t.Context(), `SELECT count(*) FROM tarefas_historico WHERE tenant_id = $1 AND tarefa_id = $2
		AND campo = 'campo:' || $3::uuid`, c.tenant, tarefa, campo).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestPreencherCampoComHistoricoEvento(t *testing.T) {
	pool := testebanco.Pool(t)
	c := novoClickNM(t, pool)
	d := equipeDoPool(pool)
	tarefa := tarefaNaEntrada(t, pool, c, Nova{})
	campo := campoDoEspaco(t, pool, c, "Valor da causa", tipoCampoMoeda, `{}`, false)
	eventosAntes := contarEventos(t, pool, c.tenant, EventoAtualizada)

	v, err := PreencherCampo(t.Context(), pool, d, c.quem(), tarefa, campo, []byte(`150000`))
	if err != nil || string(v.Valor) != "150000" || v.CampoID != campo.String() {
		t.Fatalf("preencher: %+v %v", v, err)
	}
	// O mesmo valor devolve sem histórico nem evento.
	if _, err := PreencherCampo(t.Context(), pool, d, c.quem(), tarefa, campo, []byte(` 150000 `)); err != nil {
		t.Fatal(err)
	}
	if n := historicoDoCampo(t, pool, c, tarefa, campo); n != 1 {
		t.Fatalf("histórico = %d, quero 1", n)
	}
	if n := contarEventos(t, pool, c.tenant, EventoAtualizada); n != eventosAntes+1 {
		t.Fatalf("tarefa.atualizada.v1 = %d, quero %d", n, eventosAntes+1)
	}
	_, err = PreencherCampo(t.Context(), pool, d, c.quem(), tarefa, campo, []byte(`1.5`))
	regraComCampo(t, err, campo)
	// Limpar grava o histórico; limpar de novo não grava.
	for range 2 {
		if _, err := PreencherCampo(t.Context(), pool, d, c.quem(), tarefa, campo, nil); err != nil {
			t.Fatal(err)
		}
	}
	if n := historicoDoCampo(t, pool, c, tarefa, campo); n != 2 {
		t.Fatalf("histórico depois de limpar = %d, quero 2", n)
	}
	f, err := VerTarefaCompleta(t.Context(), pool, c.quem(), tarefa)
	if err != nil || len(f.Campos) != 1 || f.Campos[0].Valor != nil {
		t.Fatalf("ficha depois de limpar: %+v %v", f.Campos, err)
	}
}

func TestCampoForaDaListaTenantEPrivadoSao404(t *testing.T) {
	pool := testebanco.Pool(t)
	c, b := novoClickNM(t, pool), novoClickNM(t, pool)
	d := equipeDoPool(pool)
	q := db.New(pool)
	tarefa := tarefaNaEntrada(t, pool, c, Nova{})
	arv := novaArvoreCampos(t, q, c.escritorio)
	deOutraLista := novoCampo(t, q, c.escritorio, "Fase", db.CriarCampoParams{ListaID: arv.lista1}).ID
	doB := campoDoEspaco(t, pool, b, "Fase", tipoCampoTexto, `{}`, false)
	tarefaB := tarefaNaEntrada(t, pool, b, Nova{})
	for nome, err := range map[string]error{
		"campo de outra lista": erroDe(PreencherCampo(t.Context(), pool, d, c.quem(), tarefa, deOutraLista, []byte(`"x"`))),
		"campo do tenant B":    erroDe(PreencherCampo(t.Context(), pool, d, c.quem(), tarefa, doB, []byte(`"x"`))),
		"voto no campo de B":   erroDe(VotarCampo(t.Context(), pool, c.quem(), tarefa, doB, true)),
	} {
		if v, ok := errors.AsType[*ErrVinculo](err); !ok || v.Titulo != tituloCampoNaoEncontrado {
			t.Errorf("%s: quero 404 do campo, veio %v", nome, err)
		}
	}
	if _, err := PreencherCampo(t.Context(), pool, d, c.quem(), tarefaB, doB, []byte(`"x"`)); !errors.Is(err, ErrNaoEncontrada) {
		t.Errorf("tarefa de B: quero 404, veio %v", err)
	}
	// Espaço privado: a atendente que não é membro recebe 404 em tudo.
	_, lista, _ := privado(t, pool, c)
	noPrivado := tarefaNaEntrada(t, pool, clicknm{escritorio: c.escritorio, espaco: c.espaco, lista: lista}, Nova{})
	sigilo := novoCampo(t, q, c.escritorio, "Sigilo", db.CriarCampoParams{Tipo: tipoCampoVotacao, ListaID: lista}).ID
	at := atendenteNovo(t, pool, c.escritorio)
	if _, err := PreencherCampo(t.Context(), pool, d, at, noPrivado, sigilo, nil); !errors.Is(err, ErrNaoEncontrada) {
		t.Errorf("privado, preencher: quero 404, veio %v", err)
	}
	if _, err := VotarCampo(t.Context(), pool, at, noPrivado, sigilo, true); !errors.Is(err, ErrNaoEncontrada) {
		t.Errorf("privado, votar: quero 404, veio %v", err)
	}
	if _, err := VerTarefaCompleta(t.Context(), pool, at, noPrivado); !errors.Is(err, ErrNaoEncontrada) {
		t.Errorf("privado, ficha: quero 404, veio %v", err)
	}
}

func erroDe[T any](_ T, err error) error { return err }

func TestValorConferidoNoBanco(t *testing.T) {
	pool := testebanco.Pool(t)
	c, b := novoClickNM(t, pool), novoClickNM(t, pool)
	d := equipeDoPool(pool)
	tarefa, outra := tarefaNaEntrada(t, pool, c, Nova{}), tarefaNaEntrada(t, pool, c, Nova{})
	anexo, deOutra := anexoDe(t, pool, c, tarefa), anexoDe(t, pool, c, outra)
	_, listaPrivada, _ := privado(t, pool, c)
	escondida := tarefaNaEntrada(t, pool, clicknm{escritorio: c.escritorio, espaco: c.espaco, lista: listaPrivada}, Nova{})
	at := atendenteNovo(t, pool, c.escritorio)
	pessoas := campoDoEspaco(t, pool, c, "Sócios", tipoCampoPessoas, `{"varias":true}`, false)
	arquivos := campoDoEspaco(t, pool, c, "Peças", tipoCampoArquivos, `{}`, false)
	relacao := campoDoEspaco(t, pool, c, "Ligadas", tipoCampoRelacao, `{}`, false)
	restrita := campoDoEspaco(t, pool, c, "Da lista privada", tipoCampoRelacao, `{"listaId":"`+listaPrivada.String()+`"}`, false)
	casos := []struct {
		nome         string
		quem         sessao.Identidade
		campo        pgtype.UUID
		valido, ruim string
	}{
		{"pessoas da equipe", c.quem(), pessoas, ids(c.usuario, at.UsuarioID), ids(c.usuario, b.usuario)},
		{"anexo da própria tarefa", c.quem(), arquivos, ids(anexo), ids(anexo, deOutra)},
		{"tarefa visível", at, relacao, ids(outra), ids(outra, escondida)},
		{"tarefa da listaId", c.quem(), restrita, ids(escondida), ids(outra)},
	}
	for _, cs := range casos {
		if _, err := PreencherCampo(t.Context(), pool, d, cs.quem, tarefa, cs.campo, []byte(cs.valido)); err != nil {
			t.Errorf("%s: o válido foi recusado: %v", cs.nome, err)
		}
		_, err := PreencherCampo(t.Context(), pool, d, cs.quem, tarefa, cs.campo, []byte(cs.ruim))
		if e, ok := errors.AsType[*ErrRegraClickNM](err); !ok || e.CampoID != cs.campo.String() {
			t.Errorf("%s: o inválido passou: %v", cs.nome, err)
		}
	}
}

func ids(us ...pgtype.UUID) string {
	j, _ := json.Marshal(us)
	return string(j)
}

func anexoDe(t *testing.T, pool *pgxpool.Pool, c clicknm, tarefa pgtype.UUID) pgtype.UUID {
	t.Helper()
	var midia pgtype.UUID
	if err := pool.QueryRow(t.Context(), `INSERT INTO midias (tenant_id, mime, tamanho, sha256, estado)
		VALUES ($1, 'text/plain', 1, 'x', 'disponivel') RETURNING id`, c.tenant).Scan(&midia); err != nil {
		t.Fatal(err)
	}
	a, err := db.New(pool).CriarAnexo(t.Context(), db.CriarAnexoParams{TenantID: c.tenant, TarefaID: tarefa, MidiaID: midia,
		Nome: "peca.txt", EnviadoPor: c.usuario})
	if err != nil {
		t.Fatal(err)
	}
	return a.ID
}

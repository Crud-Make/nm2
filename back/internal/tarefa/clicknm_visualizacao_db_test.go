package tarefa

import (
	"errors"
	"net/http"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

// Spec 055-D contra o Postgres: primeira leitura, privada, protegida, troca da padrão, config, limite e tenant.

func pessoa(t *testing.T, pool *pgxpool.Pool, tenant pgtype.UUID, papel sessao.Papel) sessao.Identidade {
	t.Helper()
	q := sessao.Identidade{TenantID: tenant, Papel: papel}
	if err := pool.QueryRow(t.Context(), `INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
		VALUES ($1, 'p' || uuidv7() || '@teste.br', 'Pessoa', $2, 'x') RETURNING id`, tenant, string(papel)).Scan(&q.UsuarioID); err != nil {
		t.Fatal(err)
	}
	return q
}

func donoLista(id pgtype.UUID) DonoVisualizacao {
	return DonoVisualizacao{Tipo: noLista, ID: id.String()}
}

func listar(t *testing.T, pool *pgxpool.Pool, quem sessao.Identidade, d DonoVisualizacao) []Visualizacao {
	t.Helper()
	vs, err := ListarVisualizacoes(t.Context(), pool, equipeDoPool(pool), quem, d)
	if err != nil {
		t.Fatal(err)
	}
	return vs
}

func criarVis(t *testing.T, pool *pgxpool.Pool, quem sessao.Identidade, n NovaVisualizacao) Visualizacao {
	t.Helper()
	v, err := CriarVisualizacao(t.Context(), pool, equipeDoPool(pool), quem, n, pgtype.UUID{})
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func statusDoErro(t *testing.T, err error, status int) {
	t.Helper()
	e, ok := errors.AsType[*ErrRegraClickNM](err)
	if !ok || e.Status != status {
		t.Fatalf("esperado %d, veio %v", status, err)
	}
}

func naoEncontrado(t *testing.T, err error) {
	t.Helper()
	if !errors.Is(err, ErrNoNaoEncontrado) {
		t.Fatalf("esperado 404, veio %v", err)
	}
}

func TestVisualizacoesPrimeiraLeituraIdempotente(t *testing.T) {
	pool := testebanco.Pool(t)
	c := novoClickNM(t, pool)
	ctx := t.Context()
	listar(t, pool, c.quem(), donoLista(c.lista))
	vs := listar(t, pool, c.quem(), donoLista(c.lista))
	if len(vs) != 2 || vs[0].Nome != "Lista" || !vs[0].Padrao || vs[1].Tipo != "quadro" || vs[1].Padrao {
		t.Fatalf("a lista nasce com Lista (padrão) e Quadro, uma vez só: %+v", vs)
	}
	regra(t, ApagarVisualizacao(ctx, pool, c.quem(), uuidDe(t, vs[0].ID)), tituloPadraoFica)
	if err := ApagarVisualizacao(ctx, pool, c.quem(), uuidDe(t, vs[1].ID)); err != nil {
		t.Fatal(err)
	}
	if vs = listar(t, pool, c.quem(), donoLista(c.lista)); len(vs) != 1 {
		t.Fatalf("o Quadro apagado de propósito não pode voltar: %+v", vs)
	}
}

func TestVisualizacoesPrimeiraLeituraEscritorio(t *testing.T) {
	pool := testebanco.Pool(t)
	c := novoClickNM(t, pool)
	esc := DonoVisualizacao{Tipo: donoEscritorio}
	listar(t, pool, c.quem(), esc)
	doEsc := listar(t, pool, c.quem(), esc)
	minhas, todas := soMinhas(doEsc)
	if len(doEsc) != 2 || len(minhas) != 1 || !minhas[0].Privada || minhas[0].Config.Filtros.Condicoes[0].Campo != "responsavel" ||
		len(todas) != 1 || todas[0].Nome != "Todas as tarefas" || !todas[0].Padrao || todas[0].Privada || todas[0].Tipo != "lista" {
		t.Fatalf("o escritório nasce com a Todas as tarefas (padrão) e a Minhas tarefas, uma vez só: %+v", doEsc)
	}
	regra(t, ApagarVisualizacao(t.Context(), pool, c.quem(), uuidDe(t, minhas[0].ID)), tituloMinhasFica)
	outra := pessoa(t, pool, c.tenant, sessao.Atendente)
	m, td := soMinhas(listar(t, pool, outra, esc))
	if len(m) != 1 || m[0].ID == minhas[0].ID || len(td) != 1 || td[0].ID != todas[0].ID {
		t.Fatalf("cada pessoa tem a sua Minhas tarefas, não vê a dos outros e vê a mesma Todas as tarefas: %+v %+v", m, td)
	}
}

// soMinhas separa a Minhas tarefas das outras do escritório.
func soMinhas(vs []Visualizacao) (minhas, outras []Visualizacao) {
	for _, v := range vs {
		if v.Minhas {
			minhas = append(minhas, v)
		} else {
			outras = append(outras, v)
		}
	}
	return minhas, outras
}

func TestVisualizacoesPrimeiraLeituraEspacoEPasta(t *testing.T) {
	pool := testebanco.Pool(t)
	c := novoClickNM(t, pool)
	pasta, err := db.New(pool).CriarPasta(t.Context(), db.CriarPastaParams{TenantID: c.tenant, EspacoID: c.espaco, Nome: "Casos", Ordem: "b"})
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range []DonoVisualizacao{{Tipo: noEspaco, ID: c.espaco.String()}, {Tipo: noPasta, ID: pasta.String()}} {
		var wg sync.WaitGroup
		for range 3 { // primeira leitura concorrente: a trava e a chave seguram uma só
			wg.Go(func() { listar(t, pool, c.quem(), d) })
		}
		wg.Wait()
		vs := listar(t, pool, c.quem(), d)
		if len(vs) != 1 || vs[0].Nome != "Lista" || vs[0].Tipo != "lista" || !vs[0].Padrao || vs[0].Minhas {
			t.Fatalf("%s nasce com a Lista padrão, uma vez só: %+v", d.Tipo, vs)
		}
		nova := criarVis(t, pool, c.quem(), NovaVisualizacao{Tipo: "quadro", Nome: "Quadro", Dono: &d})
		if err := ApagarVisualizacao(t.Context(), pool, c.quem(), uuidDe(t, nova.ID)); err != nil {
			t.Fatal(err)
		}
		if depois := listar(t, pool, c.quem(), d); len(depois) != 1 || depois[0].ID != vs[0].ID {
			t.Fatalf("%s não duplica a padrão: %+v", d.Tipo, depois)
		}
	}
	var lista int
	if err := pool.QueryRow(t.Context(), `SELECT count(*) FROM visualizacoes WHERE tenant_id = $1 AND lista_id IS NOT NULL`, c.tenant).Scan(&lista); err != nil || lista != 0 {
		t.Fatalf("ler o espaço não semeia as listas de baixo: %d, %v", lista, err)
	}
}

func TestVisualizacaoPrivadaSoParaQuemCriou(t *testing.T) {
	pool := testebanco.Pool(t)
	c := novoClickNM(t, pool)
	ctx := t.Context()
	ana := pessoa(t, pool, c.tenant, sessao.Atendente)
	dono := donoLista(c.lista)
	_, err := CriarVisualizacao(ctx, pool, equipeDoPool(pool), ana, NovaVisualizacao{Tipo: "lista", Nome: "Minha", Dono: &dono, Privada: true, Padrao: true}, pgtype.UUID{})
	regra(t, err, tituloPrivadaPadrao)
	v := criarVis(t, pool, ana, NovaVisualizacao{Tipo: "lista", Nome: "Minha", Dono: &dono, Privada: true})
	for _, x := range listar(t, pool, c.quem(), dono) {
		if x.ID == v.ID {
			t.Fatal("a privada de outra pessoa não pode aparecer, nem para o admin")
		}
	}
	id := uuidDe(t, v.ID)
	_, err = EditarVisualizacao(ctx, pool, equipeDoPool(pool), c.quem(), id, EdicaoVisualizacao{Nome: ptr("Minha agora")})
	naoEncontrado(t, err)
	naoEncontrado(t, ApagarVisualizacao(ctx, pool, c.quem(), id))
	_, err = EditarVisualizacao(ctx, pool, equipeDoPool(pool), ana, id, EdicaoVisualizacao{Padrao: ptr(true)})
	regra(t, err, tituloPrivadaPadrao)
	padrao := listar(t, pool, ana, dono)[0]
	_, err = EditarVisualizacao(ctx, pool, equipeDoPool(pool), c.quem(), uuidDe(t, padrao.ID), EdicaoVisualizacao{Privada: ptr(true)})
	statusDoErro(t, err, http.StatusForbidden) // a Lista de fábrica não tem criador: privada só quem criou
}

func TestVisualizacaoProtegidaDaEquipe(t *testing.T) {
	pool := testebanco.Pool(t)
	c := novoClickNM(t, pool)
	ctx := t.Context()
	ana := pessoa(t, pool, c.tenant, sessao.Atendente)
	bia := pessoa(t, pool, c.tenant, sessao.Atendente)
	dono := donoLista(c.lista)
	v := criarVis(t, pool, ana, NovaVisualizacao{Tipo: "quadro", Nome: "Da Ana", Dono: &dono, Protegida: true})
	id := uuidDe(t, v.ID)
	if v.CriadaPor == nil || v.CriadaPor.ID != ana.UsuarioID.String() || v.CriadaPor.Nome != "Pessoa" {
		t.Fatalf("o POST devolve quem criou: %+v", v.CriadaPor)
	}
	for _, x := range listar(t, pool, bia, dono) {
		if x.ID == v.ID && (x.PodeEditar || x.CriadaPor == nil || x.CriadaPor.ID != ana.UsuarioID.String()) {
			t.Fatalf("a listagem traz quem criou e podeEditar false para a atendente: %+v", x)
		}
		if x.ID != v.ID && x.CriadaPor != nil {
			t.Fatalf("a de fábrica não tem criador: %+v", x)
		}
	}
	_, err := EditarVisualizacao(ctx, pool, equipeDoPool(pool), bia, id, EdicaoVisualizacao{Nome: ptr("Da Bia")})
	statusDoErro(t, err, http.StatusForbidden)
	statusDoErro(t, ApagarVisualizacao(ctx, pool, bia, id), http.StatusForbidden)
	if _, err := EditarVisualizacao(ctx, pool, equipeDoPool(pool), c.quem(), id, EdicaoVisualizacao{Nome: ptr("Do admin"), Fixada: ptr(true)}); err != nil {
		t.Fatalf("o admin mexe na protegida da equipe: %v", err)
	}
	_, err = EditarVisualizacao(ctx, pool, equipeDoPool(pool), c.quem(), id, EdicaoVisualizacao{SalvarSozinho: ptr(true)})
	statusDoErro(t, err, http.StatusForbidden)
	if _, err := EditarVisualizacao(ctx, pool, equipeDoPool(pool), ana, id, EdicaoVisualizacao{Protegida: ptr(false), SalvarSozinho: ptr(true)}); err != nil {
		t.Fatalf("quem criou muda protegida e salvar sozinho: %v", err)
	}
	if err := ApagarVisualizacao(ctx, pool, bia, id); err != nil {
		t.Fatalf("sem proteção, a equipe apaga: %v", err)
	}
}

func TestVisualizacaoTrocaDaPadrao(t *testing.T) {
	pool := testebanco.Pool(t)
	c := novoClickNM(t, pool)
	ctx := t.Context()
	dono := donoLista(c.lista)
	antiga := listar(t, pool, c.quem(), dono)[0]
	nova := criarVis(t, pool, c.quem(), NovaVisualizacao{Tipo: "quadro", Nome: "Nova", Dono: &dono, Padrao: true})
	padroes := 0
	for _, x := range listar(t, pool, c.quem(), dono) {
		if x.Padrao {
			padroes++
			if x.ID != nova.ID {
				t.Fatalf("a padrão anterior (%s) tinha que sair", antiga.ID)
			}
		}
	}
	if padroes != 1 {
		t.Fatalf("uma padrão por nó, veio %d", padroes)
	}
	_, err := EditarVisualizacao(ctx, pool, equipeDoPool(pool), c.quem(), uuidDe(t, nova.ID), EdicaoVisualizacao{Padrao: ptr(false)})
	regra(t, err, tituloPadraoSemOutra)
	var wg sync.WaitGroup
	erros := make([]error, 2)
	for i, id := range []string{antiga.ID, nova.ID} {
		wg.Go(func() {
			_, erros[i] = EditarVisualizacao(ctx, pool, equipeDoPool(pool), c.quem(), uuidDe(t, id), EdicaoVisualizacao{Padrao: ptr(true)})
		})
	}
	wg.Wait()
	if erros[0] != nil || erros[1] != nil {
		t.Fatalf("duas trocas ao mesmo tempo não podem falhar: %v", erros)
	}
}

func TestVisualizacaoConfigInvalida(t *testing.T) {
	pool := testebanco.Pool(t)
	c := novoClickNM(t, pool)
	var texto, etiquetas string
	if err := pool.QueryRow(t.Context(), `INSERT INTO campos (tenant_id, nome, tipo) VALUES ($1, 'Obs', 'texto') RETURNING id`, c.tenant).Scan(&texto); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(t.Context(), `INSERT INTO campos (tenant_id, nome, tipo, config) VALUES ($1, 'Área', 'etiquetas', '{"opcoes":[]}') RETURNING id`, c.tenant).Scan(&etiquetas); err != nil {
		t.Fatal(err)
	}
	b := novoClickNM(t, pool)
	var doB string
	if err := pool.QueryRow(t.Context(), `INSERT INTO campos (tenant_id, nome, tipo) VALUES ($1, 'B', 'texto') RETURNING id`, b.tenant).Scan(&doB); err != nil {
		t.Fatal(err)
	}
	cond := func(k ...CondicaoFiltro) *FiltrosVisualizacao {
		return &FiltrosVisualizacao{Ligacao: "e", Condicoes: k}
	}
	vinte := make([]CondicaoFiltro, 21)
	for i := range vinte {
		vinte[i] = CondicaoFiltro{Campo: "status", Operador: "vazio"}
	}
	casos := map[string]ConfigVisualizacao{
		"subtarefas":                      {Subtarefas: "todas"},
		"agruparPor.campoId":              {AgruparPor: &AgrupamentoVisualizacao{Tipo: "campo", CampoID: texto}},
		"ordenarPor":                      {OrdenarPor: make([]OrdenacaoVisualizacao, 4)},
		"filtros.condicoes":               {Filtros: cond(vinte...)},
		"filtros.condicoes[0].operador":   {Filtros: cond(CondicaoFiltro{Campo: "prioridade", Operador: "maior", Valores: valores(`1`)})},
		"filtros.condicoes[1].operador":   {Filtros: cond(CondicaoFiltro{Campo: "grupo", Operador: "e", Valores: valores(`"ativo"`)}, CondicaoFiltro{Campo: "campo", CampoID: texto, Operador: "maior", Valores: valores(`1`)})},
		"filtros.condicoes[0].valores":    {Filtros: cond(CondicaoFiltro{Campo: "prazo", Operador: "entre", Valores: valores(`"2026-11-06T00:00:00Z"`)})},
		"filtros.condicoes[0].valores[0]": {Filtros: cond(CondicaoFiltro{Campo: "responsavel", Operador: "e", Valores: valores(`"voce"`)})},
		"filtros.condicoes[0].campo":      {Filtros: cond(CondicaoFiltro{Campo: "lista", Operador: "e", Valores: valores(`"` + c.lista.String() + `"`)})},
		"filtros.condicoes[0].campoId":    {Filtros: cond(CondicaoFiltro{Campo: "campo", CampoID: doB, Operador: "vazio"})},
		"colunas":                         {Colunas: make([]ColunaVisualizacao, 31)},
		"cartao.campos":                   {Cartao: &CartaoVisualizacao{Campos: make([]ColunaVisualizacao, 9)}},
		"cartao.campos[0].campoId":        {Cartao: &CartaoVisualizacao{Campos: []ColunaVisualizacao{{Campo: "campo", CampoID: "x"}}}},
	}
	dono := donoLista(c.lista)
	for caminho, cfg := range casos {
		_, err := CriarVisualizacao(t.Context(), pool, equipeDoPool(pool), c.quem(), NovaVisualizacao{Tipo: "lista", Nome: "X", Dono: &dono, Config: &cfg}, pgtype.UUID{})
		if e, ok := errors.AsType[*ErrRegraClickNM](err); !ok || e.Status != http.StatusUnprocessableEntity || e.Detalhe != caminho {
			t.Errorf("%s: esperado 422 com o caminho, veio %v", caminho, err)
		}
	}
	boa := ConfigVisualizacao{AgruparPor: &AgrupamentoVisualizacao{Tipo: "campo", CampoID: etiquetas},
		Filtros: cond(CondicaoFiltro{Campo: "responsavel", Operador: "e", Valores: valores(`"eu"`)},
			CondicaoFiltro{Campo: "campo", CampoID: texto, Operador: "contem", Valores: valores(`"urgente"`)})}
	cfg, err := validarConfig(t.Context(), dbDe(pool), c.quem(), dono, boa)
	if err != nil || cfg.Subtarefas != "recolhidas" || cfg.AgruparPor.TipoCampo != tipoCampoEtiquetas || cfg.Filtros.Condicoes[1].TipoCampo != tipoCampoTexto {
		t.Fatalf("config boa tem que passar com os padrões e o tipo dos campos: %+v %v", cfg, err)
	}
}

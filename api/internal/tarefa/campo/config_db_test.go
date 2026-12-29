package campo

import (
	"errors"
	"net/http"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// Spec 055-C, parte C1, pelos casos de uso: herança e adicionado, nome repetido, lixeira, opção removida e fórmula.

func campoEm(t *testing.T, b tarefa.Transacional, quem sessao.Identidade, nome, tipo string, dono tarefa.DonoCampo, cfg *tarefa.ConfigCampo) tarefa.CampoPersonalizado {
	t.Helper()
	c, err := CriarCampo(t.Context(), b, quem, corpoCriarCampo{Nome: &nome, Tipo: tipo, Dono: &dono, Config: cfg}, pgtype.UUID{})
	if err != nil {
		t.Fatalf("criar campo %s: %v", nome, err)
	}
	return c
}

func origensDaLista(t *testing.T, b tarefa.Banco, quem sessao.Identidade, lista pgtype.UUID) map[string]string {
	t.Helper()
	cs, err := tarefa.ListarCamposDaLista(t.Context(), b, quem, lista)
	if err != nil {
		t.Fatal(err)
	}
	saida := map[string]string{}
	for _, c := range cs {
		saida[c.Nome] = c.Origem
	}
	return saida
}

func TestCamposHerancaEAdicionado(t *testing.T) {
	pool := testebanco.Pool(t)
	e := novoEscritorio(t, pool)
	g := gestorDe(e)
	arv := novaArvoreCampos(t, db.New(pool), e)
	campoEm(t, pool, g, "Do espaço", tarefa.TipoCampoTexto, tarefa.DonoCampo{Tipo: tarefa.NoEspaco, ID: arv.espaco.String()}, nil)
	campoEm(t, pool, g, "Da pasta", tarefa.TipoCampoTexto, tarefa.DonoCampo{Tipo: tarefa.NoPasta, ID: arv.pasta.String()}, nil)
	campoEm(t, pool, g, "Da lista", tarefa.TipoCampoTexto, tarefa.DonoCampo{Tipo: tarefa.NoLista, ID: arv.lista1.String()}, nil)
	esc := campoEm(t, pool, g, "Do escritório", tarefa.TipoCampoCaixa, tarefa.DonoCampo{Tipo: tarefa.DonoEscritorio}, nil)
	if got := origensDaLista(t, pool, g, arv.lista1); len(got) != 3 || got["Do espaço"] != "espaco" || got["Da pasta"] != "pasta" || got["Da lista"] != "lista" {
		t.Fatalf("lista1 = %v", got)
	}
	if got := origensDaLista(t, pool, g, arv.lista2); len(got) != 1 || got["Do espaço"] != "espaco" {
		t.Fatalf("lista2 (fora da pasta) = %v", got)
	}
	escID := uuidDe(t, esc.ID)
	for range 2 { // o PUT repetido devolve o mesmo
		c, err := AcrescentarCampoNaLista(t.Context(), pool, g, arv.lista1, escID)
		if err != nil || c.Origem != origemAdicionado || c.Dono.Tipo != tarefa.DonoEscritorio {
			t.Fatalf("acrescentar = %+v %v", c, err)
		}
	}
	if got := origensDaLista(t, pool, g, arv.lista1); got["Do escritório"] != origemAdicionado {
		t.Fatalf("lista1 sem o adicionado: %v", got)
	}
	espacoID := uuidDe(t, origemID(t, pool, g, arv.lista1, "Do espaço"))
	if err := TirarCampoDaLista(t.Context(), pool, g, arv.lista1, espacoID); !ehRegra(err, http.StatusUnprocessableEntity) {
		t.Fatalf("tirar herdado = %v, quer 422", err)
	}
	if err := TirarCampoDaLista(t.Context(), pool, g, arv.lista1, escID); err != nil {
		t.Fatal(err)
	}
	if got := origensDaLista(t, pool, g, arv.lista1); got["Do escritório"] != "" {
		t.Fatalf("adicionado continua na lista: %v", got)
	}
}

func origemID(t *testing.T, b tarefa.Banco, quem sessao.Identidade, lista pgtype.UUID, nome string) string {
	t.Helper()
	cs, err := tarefa.ListarCamposDaLista(t.Context(), b, quem, lista)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range cs {
		if c.Nome == nome {
			return c.ID
		}
	}
	t.Fatalf("campo %s fora da lista", nome)
	return ""
}

func TestCampoNomeRepetidoNoMesmoDono(t *testing.T) {
	pool := testebanco.Pool(t)
	e := novoEscritorio(t, pool)
	g := gestorDe(e)
	arv := novaArvoreCampos(t, db.New(pool), e)
	espaco := tarefa.DonoCampo{Tipo: tarefa.NoEspaco, ID: arv.espaco.String()}
	campoEm(t, pool, g, "Fase", tarefa.TipoCampoTexto, espaco, nil)
	nome := "fase"
	_, err := CriarCampo(t.Context(), pool, g, corpoCriarCampo{Nome: &nome, Tipo: tarefa.TipoCampoNumero, Dono: &espaco}, pgtype.UUID{})
	if !ehRegra(err, http.StatusConflict) {
		t.Fatalf("nome repetido no espaço = %v, quer 409", err)
	}
	campoEm(t, pool, g, "Fase", tarefa.TipoCampoTexto, tarefa.DonoCampo{Tipo: tarefa.NoLista, ID: arv.lista1.String()}, nil)
	outro := campoEm(t, pool, g, "Outro", tarefa.TipoCampoTexto, espaco, nil)
	novo := "FASE"
	_, err = EditarCampo(t.Context(), pool, g, uuidDe(t, outro.ID), corpoEditarCampo{Nome: &novo})
	if !ehRegra(err, http.StatusConflict) {
		t.Fatalf("renomear para nome repetido = %v, quer 409", err)
	}
}

func TestApagarComValoresPedeConfirmarERestaurarDevolve(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	e := novoEscritorio(t, pool)
	g := gestorDe(e)
	arv := novaArvoreCampos(t, q, e)
	c := campoEm(t, pool, g, "Valor", tarefa.TipoCampoNumero, tarefa.DonoCampo{Tipo: tarefa.NoLista, ID: arv.lista1.String()}, nil)
	id := uuidDe(t, c.ID)
	tarefaID := criar(t, q, e, db.CriarTarefaParams{}).ID
	gravarValor(t, q, e, tarefaID, id, `10`)
	err := ApagarCampo(t.Context(), pool, g, id, false)
	if v, ok := errors.AsType[*ErrCampoComValores](err); !ok || v.Valores != 1 {
		t.Fatalf("apagar sem confirmar = %v, quer 409 com 1", err)
	}
	for range 2 { // apagar de novo o que está na lixeira também é 204
		if err := ApagarCampo(t.Context(), pool, g, id, true); err != nil {
			t.Fatal(err)
		}
	}
	if got := origensDaLista(t, pool, g, arv.lista1); got["Valor"] != "" {
		t.Fatalf("campo na lixeira continua na lista: %v", got)
	}
	lixeira, err := ListarCampos(t.Context(), pool, g, true)
	if err != nil || len(lixeira) != 1 || lixeira[0].ApagadoEm == nil || lixeira[0].Usos.Valores != 1 {
		t.Fatalf("lixeira = %+v %v", lixeira, err)
	}
	if _, err := EditarCampo(t.Context(), pool, g, id, corpoEditarCampo{Nome: ptr("x")}); !errors.Is(err, tarefa.ErrNoNaoEncontrado) {
		t.Fatalf("editar na lixeira = %v, quer 404", err)
	}
	r, err := RestaurarCampo(t.Context(), pool, g, id)
	if err != nil || r.ApagadoEm != nil {
		t.Fatalf("restaurar = %+v %v", r, err)
	}
	if v := valorDe(t, pool, e, tarefaID, id); v != "10" {
		t.Fatalf("valor depois de restaurar = %q", v)
	}
	if got := origensDaLista(t, pool, g, arv.lista1); got["Valor"] != "lista" {
		t.Fatalf("restaurado fora da lista: %v", got)
	}
}

func TestOpcaoRemovidaLimpaOsValores(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	e := novoEscritorio(t, pool)
	g := gestorDe(e)
	cfg := &tarefa.ConfigCampo{Opcoes: []tarefa.OpcaoCampo{{Nome: "Urgente", Cor: "#ff0000"}, {Nome: "Cliente", Cor: "#00ff00"}}}
	c := campoEm(t, pool, g, "Marcas", tarefa.TipoCampoEtiquetas, tarefa.DonoCampo{Tipo: tarefa.DonoEscritorio}, cfg)
	if len(c.Config.Opcoes) != 2 || c.Config.Opcoes[0].ID == "" || c.Config.Opcoes[0].ID == c.Config.Opcoes[1].ID {
		t.Fatalf("opções sem id gerado: %+v", c.Config.Opcoes)
	}
	o1, o2 := c.Config.Opcoes[0], c.Config.Opcoes[1]
	id := uuidDe(t, c.ID)
	t1, t2 := criar(t, q, e, db.CriarTarefaParams{}).ID, criar(t, q, e, db.CriarTarefaParams{}).ID
	gravarValor(t, q, e, t1, id, `["`+o1.ID+`", "`+o2.ID+`"]`)
	gravarValor(t, q, e, t2, id, `["`+o1.ID+`"]`)
	desconhecida := tarefa.OpcaoCampo{ID: novoID(), Nome: "X", Cor: "#000000"}
	_, err := EditarCampo(t.Context(), pool, g, id, corpoEditarCampo{Config: &tarefa.ConfigCampo{Opcoes: []tarefa.OpcaoCampo{o1, desconhecida}}})
	if !ehRegra(err, http.StatusUnprocessableEntity) {
		t.Fatalf("opção com id desconhecido = %v, quer 422", err)
	}
	o2.Nome = "Cliente VIP"
	nova := tarefa.OpcaoCampo{Nome: "Novo", Cor: "#0000ff"}
	ed, err := EditarCampo(t.Context(), pool, g, id, corpoEditarCampo{Config: &tarefa.ConfigCampo{Opcoes: []tarefa.OpcaoCampo{o2, nova}}})
	if err != nil || len(ed.Config.Opcoes) != 2 || ed.Config.Opcoes[0].ID != o2.ID || ed.Config.Opcoes[1].ID == "" {
		t.Fatalf("editar opções = %+v %v", ed.Config.Opcoes, err)
	}
	if v1, v2 := valorDe(t, pool, e, t1, id), valorDe(t, pool, e, t2, id); v1 != `["`+o2.ID+`"]` || v2 != "" {
		t.Fatalf("valores depois da opção removida: %q %q", v1, v2)
	}
	var historico, publicados int
	if err := pool.QueryRow(t.Context(), `SELECT count(*) FROM tarefas_historico WHERE tenant_id = $1 AND campo = 'campo:' || $2::uuid`,
		e.tenant, id).Scan(&historico); err != nil || historico != 2 {
		t.Fatalf("histórico da limpeza: %v %d", err, historico)
	}
	if publicados = contarEventos(t, pool, e.tenant, tarefa.EventoAtualizada); publicados != 2 {
		t.Fatalf("tarefa.atualizada.v1 = %d, quer 2", publicados)
	}
}

func TestConfigEFormulaInvalidas(t *testing.T) {
	pool := testebanco.Pool(t)
	e := novoEscritorio(t, pool)
	g := gestorDe(e)
	esc := tarefa.DonoCampo{Tipo: tarefa.DonoEscritorio}
	num := campoEm(t, pool, g, "Horas", tarefa.TipoCampoNumero, esc, &tarefa.ConfigCampo{Casas: ptr(2)})
	texto := campoEm(t, pool, g, "Nota", tarefa.TipoCampoTexto, esc, nil)
	ok := campoEm(t, pool, g, "Dobro", tarefa.TipoCampoFormula, esc, &tarefa.ConfigCampo{Expressao: "{" + num.ID + "} * 2"})
	if ok.Config.Expressao == "" {
		t.Fatal("fórmula válida sem expressão")
	}
	moeda := campoEm(t, pool, g, "Honorário", tarefa.TipoCampoMoeda, esc, nil)
	if moeda.Config.Moeda != "BRL" {
		t.Fatalf("moeda sem padrão: %+v", moeda.Config)
	}
	invalidas := map[string]corpoCriarCampo{
		"sintaxe":            {Tipo: tarefa.TipoCampoFormula, Config: &tarefa.ConfigCampo{Expressao: "{" + num.ID + "} *"}},
		"cita fórmula":       {Tipo: tarefa.TipoCampoFormula, Config: &tarefa.ConfigCampo{Expressao: "{" + ok.ID + "} + 1"}},
		"cita texto":         {Tipo: tarefa.TipoCampoFormula, Config: &tarefa.ConfigCampo{Expressao: "{" + texto.ID + "} + 1"}},
		"cita inexistente":   {Tipo: tarefa.TipoCampoFormula, Config: &tarefa.ConfigCampo{Expressao: "{" + novoID() + "} + 1"}},
		"sem expressão":      {Tipo: tarefa.TipoCampoFormula},
		"config fora":        {Tipo: tarefa.TipoCampoTexto, Config: &tarefa.ConfigCampo{Casas: ptr(1)}},
		"casas demais":       {Tipo: tarefa.TipoCampoNumero, Config: &tarefa.ConfigCampo{Casas: ptr(9)}},
		"máximo demais":      {Tipo: tarefa.TipoCampoAvaliacao, Config: &tarefa.ConfigCampo{Maximo: ptr(6)}},
		"modo inválido":      {Tipo: tarefa.TipoCampoProgresso, Config: &tarefa.ConfigCampo{Modo: "auto"}},
		"lista inexistente":  {Tipo: tarefa.TipoCampoRelacao, Config: &tarefa.ConfigCampo{ListaID: ptr(novoID())}},
		"cor da opção":       {Tipo: tarefa.TipoCampoListaSuspensa, Config: &tarefa.ConfigCampo{Opcoes: []tarefa.OpcaoCampo{{Nome: "a", Cor: "red"}}}},
		"opção sem nome":     {Tipo: tarefa.TipoCampoListaSuspensa, Config: &tarefa.ConfigCampo{Opcoes: []tarefa.OpcaoCampo{{Nome: " ", Cor: "#000000"}}}},
		"moeda fora do ISO":  {Tipo: tarefa.TipoCampoMoeda, Config: &tarefa.ConfigCampo{Moeda: "real"}},
		"opção em etiquetas": {Tipo: tarefa.TipoCampoEtiquetas, Config: &tarefa.ConfigCampo{Opcoes: []tarefa.OpcaoCampo{{ID: novoID(), Nome: "a", Cor: "#000000"}}}},
	}
	for nome, c := range invalidas {
		c.Nome, c.Dono = ptr("Campo "+nome), &esc
		if _, err := CriarCampo(t.Context(), pool, g, c, pgtype.UUID{}); !ehRegra(err, http.StatusUnprocessableEntity) {
			t.Errorf("%s = %v, quer 422", nome, err)
		}
	}
	_, err := EditarCampo(t.Context(), pool, g, uuidDe(t, ok.ID), corpoEditarCampo{Config: &tarefa.ConfigCampo{Expressao: "{" + texto.ID + "}"}})
	if !ehRegra(err, http.StatusUnprocessableEntity) {
		t.Fatalf("editar fórmula citando texto = %v, quer 422", err)
	}
}

func TestCriarCampoMesmaChaveDevolveOMesmo(t *testing.T) {
	pool := testebanco.Pool(t)
	e := novoEscritorio(t, pool)
	g := gestorDe(e)
	chave := uuidDe(t, novoID())
	c := corpoCriarCampo{Nome: ptr("Fase"), Tipo: tarefa.TipoCampoTexto, Dono: &tarefa.DonoCampo{Tipo: tarefa.DonoEscritorio}}
	a, err := CriarCampo(t.Context(), pool, g, c, chave)
	if err != nil {
		t.Fatal(err)
	}
	b, err := CriarCampo(t.Context(), pool, g, c, chave)
	if err != nil || a.ID != b.ID {
		t.Fatalf("repetição = %s %v, quer %s", b.ID, err, a.ID)
	}
}

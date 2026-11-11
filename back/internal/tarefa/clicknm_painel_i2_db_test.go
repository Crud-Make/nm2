package tarefa

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

// Spec 055-I2 contra o Postgres: os cards sprint, metas e discussao e a altura.

// cardI2 roda a consulta-card de um card em JSON (sem id e título, que entram aqui) no escritório.
func cardI2(t *testing.T, b Transacional, quem sessao.Identidade, resto string) (DadosCard, error) {
	t.Helper()
	var p PedidoCard
	if err := json.Unmarshal([]byte(`{"id":"`+idCardTeste+`","titulo":"Card","largura":2`+resto+`}`), &p.Card); err != nil {
		t.Fatal(err)
	}
	p.No = escritorioDono
	return ConsultarCardPainel(t.Context(), b, quem, p)
}

func detalheRegra(err error) string {
	if e, ok := errors.AsType[*ErrRegraClickNM](err); ok && e.Status == 422 {
		return e.Detalhe
	}
	return ""
}

func TestCardSprintBurndownEVelocidade(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	p := novaPastaSprints(t, pool, "pontos")
	s1 := p.sprint(t, q, 1, "2026-10-05", "2026-10-18", "fechada")
	s2 := p.sprint(t, q, 2, "2026-10-19", "2026-11-01", "atual")
	tarefaNaSprint(t, pool, p.escritorio, s1, 60, 3, true)
	tarefaNaSprint(t, pool, p.escritorio, s2, 60, 5, false)
	pasta := `,"tipo":"sprint","pastaId":"` + p.pasta.String() + `"`

	d, err := cardI2(t, pool, p.quem(), pasta+`,"modo":"burndown"`)
	if err != nil || d.Tipo != dadoSprint || len(d.Sprints) != 2 {
		t.Fatalf("burndown: %v %+v", err, d)
	}
	if s := d.Sprints[0]; s.Numero != 1 || s.Estado != "fechada" || s.Total != 3 || s.Concluido != 3 {
		t.Errorf("sprint 1 = %+v", s)
	}
	d, err = cardI2(t, pool, p.quem(), pasta+`,"modo":"velocidade"`)
	if err != nil || len(d.Sprints) != 0 || d.Sprints == nil || d.Velocidade == nil || *d.Velocidade != 3 {
		t.Fatalf("velocidade: %v %+v", err, d)
	}
	j, _ := json.Marshal(d)
	if string(j) != `{"tipo":"sprint","sprints":[],"velocidade":3}` {
		t.Errorf("json = %s", j)
	}
}

func TestCardSprintPastaQueNaoESprintsOuDeOutroTenant(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	p, b := novaPastaSprints(t, pool, "pontos"), novaPastaSprints(t, pool, "pontos")
	comum, err := q.CriarPasta(t.Context(), db.CriarPastaParams{TenantID: p.tenant, EspacoID: p.espaco, Nome: "Comum", Ordem: "c"})
	if err != nil {
		t.Fatal(err)
	}
	for nome, pasta := range map[string]pgtype.UUID{"pasta comum": comum, "pasta do B": b.pasta} {
		_, err := cardI2(t, pool, p.quem(), `,"tipo":"sprint","modo":"burndown","pastaId":"`+pasta.String()+`"`)
		if detalheRegra(err) != "card.pastaId" {
			t.Errorf("%s: %v, quero 422 card.pastaId", nome, err)
		}
	}
	if _, err := cardI2(t, pool, p.quem(), `,"tipo":"sprint","modo":"lista","pastaId":"`+p.pasta.String()+`"`); detalheRegra(err) != "card.modo" {
		t.Errorf("modo inválido: %v", err)
	}

	// pasta de espaço privado: quem não é membro recebe o mesmo 422 card.pastaId, nunca vê que ela existe.
	c := novoClickNM(t, pool)
	espacoPrivado, _, _ := privado(t, pool, c)
	pastaPrivada, err := q.CriarPasta(t.Context(), db.CriarPastaParams{TenantID: c.tenant, EspacoID: espacoPrivado, Nome: "Sprints", Ordem: "a"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := q.CriarSprintsConfig(t.Context(), db.CriarSprintsConfigParams{TenantID: c.tenant, PastaID: pastaPrivada,
		EspacoID: espacoPrivado, DuracaoSemanas: 2, DiaInicio: 1, ModeloNome: "Sprint {N}", Medida: "pontos", AoFechar: "perguntar"}); err != nil {
		t.Fatal(err)
	}
	fora := atendenteNovo(t, pool, c.escritorio)
	if _, err := cardI2(t, pool, fora, `,"tipo":"sprint","modo":"burndown","pastaId":"`+pastaPrivada.String()+`"`); detalheRegra(err) != "card.pastaId" {
		t.Errorf("pasta de espaço privado sem acesso: %v, quero 422 card.pastaId", err)
	}
}

func TestCardMetasTiraAPrivadaSemErroNaOrdemPedida(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	e := novoEscritorio(t, pool)
	bia := atendenteNovo(t, pool, e)
	publica1, privada, publica2 := novaMeta(t, q, e, false), novaMeta(t, q, e, true), novaMeta(t, q, e, false)
	doB := novaMeta(t, q, novoEscritorio(t, pool), false)
	ids := `["` + publica2.ID.String() + `","` + privada.ID.String() + `","` + doB.ID.String() + `","` + publica1.ID.String() + `"]`

	d, err := cardI2(t, pool, bia, `,"tipo":"metas","metaIds":`+ids)
	if err != nil || d.Tipo != dadoMetas || len(d.Metas) != 2 {
		t.Fatalf("metas da Bia: %v %+v", err, d)
	}
	if d.Metas[0].ID != publica2.ID.String() || d.Metas[1].ID != publica1.ID.String() || d.Metas[0].Numero != publica2.Numero {
		t.Errorf("ordem pedida = %+v", d.Metas)
	}
	d, err = cardI2(t, pool, sessao.Identidade{TenantID: e.tenant, UsuarioID: e.usuario, Papel: sessao.Admin}, `,"tipo":"metas","metaIds":`+ids)
	if err != nil || len(d.Metas) != 3 || d.Metas[1].ID != privada.ID.String() {
		t.Fatalf("o admin vê a privada: %v %+v", err, d)
	}
	if _, err := cardI2(t, pool, bia, `,"tipo":"metas","metaIds":[]`); detalheRegra(err) != "card.metaIds" {
		t.Errorf("sem meta: %v", err)
	}
}

func TestPainelUmaDiscussaoEAltura(t *testing.T) {
	pool := testebanco.Pool(t)
	c := novoClickNM(t, pool)
	dono := DonoVisualizacao{Tipo: noLista, ID: c.lista.String()}
	salvar := func(cards string) (Visualizacao, error) {
		var cfg ConfigVisualizacao
		if err := json.Unmarshal([]byte(`{"cards":[`+cards+`]}`), &cfg); err != nil {
			t.Fatal(err)
		}
		return CriarVisualizacao(t.Context(), pool, equipeDoPool(pool), c.quem(), NovaVisualizacao{Tipo: tipoPainel, Nome: "P",
			Dono: &dono, Config: &cfg}, pgtype.UUID{})
	}
	disc := func(n, resto string) string {
		return `{"id":"0198a0f0-0000-4000-8000-00000000000` + n + `","tipo":"discussao","titulo":"D","largura":2` + resto + `}`
	}
	if _, err := salvar(disc("1", "") + "," + disc("2", "")); detalheRegra(err) != "cards[1]" {
		t.Errorf("duas discussões: %v, quero 422 cards[1]", err)
	}
	if _, err := salvar(disc("1", `,"altura":4`)); detalheRegra(err) != "cards[0].altura" {
		t.Errorf("altura 4: %v", err)
	}
	v, err := salvar(disc("1", ""))
	if err != nil || len(v.Config.Cards) != 1 || v.Config.Cards[0].Altura == nil || *v.Config.Cards[0].Altura != 1 {
		t.Fatalf("sem altura vale 1: %v %+v", err, v.Config.Cards)
	}
	if _, err := cardI2(t, pool, c.quem(), `,"tipo":"discussao"`); detalheRegra(err) != "card.tipo" {
		t.Errorf("discussao na consulta-card: %v, quero 422", err)
	}
}

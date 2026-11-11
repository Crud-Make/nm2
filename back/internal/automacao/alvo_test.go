package automacao

import (
	"encoding/json"
	"errors"
	"slices"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/automacao/acao"
	"github.com/Crud-Make/nm2/back/internal/automacao/gatilho"
)

// A lista plana vale em E, como antes da spec 055; o grupo {ou} casa por uma das condições dele.
func TestGruposOuEListaPlana(t *testing.T) {
	al := alvo{Canal: "whatsapp", Etiquetas: []string{"VIP"}}
	whats, insta := Condicao{"canal", "e", "whatsapp"}, Condicao{"canal", "e", "instagram"}
	vip := Condicao{"etiquetas", "e", "VIP"}
	casos := []struct {
		nome  string
		itens []ItemCondicao
		quero bool
	}{
		{"plana, todas casam", []ItemCondicao{{Condicao: whats}, {Condicao: vip}}, true},
		{"plana, uma não casa", []ItemCondicao{{Condicao: whats}, {Condicao: insta}}, false},
		{"grupo, uma casa", []ItemCondicao{{Ou: []Condicao{insta, whats}}}, true},
		{"grupo, nenhuma casa", []ItemCondicao{{Ou: []Condicao{insta}}}, false},
		{"grupo E simples", []ItemCondicao{{Ou: []Condicao{insta, whats}}, {Condicao: vip}}, true},
		{"vazia", nil, true},
	}
	for _, c := range casos {
		if got := passa(ConfigGatilho{}, c.itens, al); got != c.quero {
			t.Errorf("%s = %v, quero %v", c.nome, got, c.quero)
		}
	}
	if !olhaTexto([]ItemCondicao{{Ou: []Condicao{insta, {"texto_mensagem", "contem", "oi"}}}}) {
		t.Error("o texto dentro de um grupo também tem de ser lido")
	}
}

// A regra sem OU volta ao jsonb exatamente como a lista plana de antes; o grupo grava só a chave ou.
func TestCondicoesSemOuGravamListaPlana(t *testing.T) {
	plana := []Condicao{{"canal", "e", "whatsapp"}, {"etiquetas", "contem", "vi"}}
	antes, err := json.Marshal(plana)
	if err != nil {
		t.Fatal(err)
	}
	var itens []ItemCondicao
	if err := json.Unmarshal(antes, &itens); err != nil {
		t.Fatal(err)
	}
	agora, err := json.Marshal(itens)
	if err != nil || string(agora) != string(antes) {
		t.Fatalf("lista plana regravada = %s (%v), quero %s", agora, err, antes)
	}
	grupo, err := json.Marshal([]ItemCondicao{{Ou: plana}})
	if quero := `[{"ou":` + string(antes) + `}]`; err != nil || string(grupo) != quero {
		t.Errorf("grupo = %s (%v), quero %s", grupo, err, quero)
	}
}

// Os cinco gatilhos de conversa seguem com os campos de antes da spec 055.
func TestCamposDosCincoGatilhosIntactos(t *testing.T) {
	conversa := []string{"canal", "origem", "etiquetas"}
	quero := map[gatilho.Gatilho][]string{
		gatilho.LeadRecebido: conversa, gatilho.MensagemRecebida: append(slices.Clone(conversa), "texto_mensagem"),
		gatilho.ReuniaoMarcada: conversa, gatilho.ReuniaoDesmarcada: conversa, gatilho.SemResposta: conversa,
	}
	if n := len(slices.DeleteFunc(slices.Clone(gatilho.Todos), func(g gatilho.Gatilho) bool { return gatilho.AlvoDe(g) != gatilho.AlvoConversa })); n != len(quero) {
		t.Fatalf("gatilhos = %v", gatilho.Todos)
	}
	for g, campos := range quero {
		if got := CamposDoGatilho(g); !slices.Equal(got, campos) || gatilho.AlvoDe(g) != gatilho.AlvoConversa {
			t.Errorf("%s: campos %v alvo %q", g, got, gatilho.AlvoDe(g))
		}
	}
	if gatilho.Valido("tarefa.inventada") || gatilho.AlvoDe("inventado") != "" {
		t.Error("gatilho sem motor aceito")
	}
}

// O fato sem o id do alvo é descartado antes de ler o banco (o módulo sem pool entraria em pânico).
func TestFatoSemAlvoDescartado(t *testing.T) {
	m, err := novo(nil, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range []gatilho.Fato{{Chave: "c"}, {Chave: "t", AlvoTipo: gatilho.AlvoTarefa}} {
		if err := m.disparar(t.Context(), gatilho.DispararArgs{Gatilho: gatilho.MensagemRecebida, Fato: f}); err != nil {
			t.Errorf("fato %+v: %v", f, err)
		}
	}
}

// Conversa soma até 10 condições, contando as dos grupos, e até 10 ações.
func TestLimitesDeConversaSomamOsGrupos(t *testing.T) {
	c := Condicao{"canal", "e", "whatsapp"}
	e := Entrada{Nome: "x", Gatilho: "lead.recebido", Acoes: make([]acao.Config, 1)}
	e.Condicoes = []ItemCondicao{{Ou: slices.Repeat([]Condicao{c}, 6)}, {Ou: slices.Repeat([]Condicao{c}, 4)}}
	if !formaValida(e) {
		t.Error("10 condições em dois grupos devia passar")
	}
	e.Condicoes = append(e.Condicoes, ItemCondicao{Condicao: c})
	if formaValida(e) {
		t.Error("11 condições somando os grupos devia ser 400")
	}
}

func TestEscopo(t *testing.T) {
	var no pgtype.UUID
	if err := no.Scan("019a0000-0000-7000-8000-000000000001"); err != nil {
		t.Fatal(err)
	}
	if _, err := escopoDe(gatilho.AlvoConversa, &Escopo{AplicaA: "ambas"}); !invalida(err) {
		t.Errorf("escopo em regra de conversa = %v", err)
	}
	padrao, err := escopoDe(gatilho.AlvoTarefa, nil)
	if err != nil || padrao.AplicaA != "tarefas" || !slices.Equal(padrao.Fontes, fontesPadrao) || slices.Contains(padrao.Fontes, "importacao") {
		t.Errorf("padrão = %+v (%v)", padrao, err)
	}
	recusados := []Escopo{
		{Fontes: []string{"pessoa", "automacao"}}, {Fontes: []string{"telepatia"}}, {Fontes: []string{}},
		{NoTipo: "lista"}, {NoID: no}, {NoTipo: "galaxia", NoID: no}, {AplicaA: "netas"},
	}
	for _, s := range recusados {
		if _, err := escopoDe(gatilho.AlvoTarefa, &s); !invalida(err) {
			t.Errorf("%+v aceito: %v", s, err)
		}
	}
	if s, err := escopoDe(gatilho.AlvoTarefa, &Escopo{NoTipo: "lista", NoID: no, AplicaA: "ambas", Fontes: []string{"importacao"}}); err != nil || s.NoID != no {
		t.Errorf("escopo completo = %+v (%v)", s, err)
	}
}

func invalida(err error) bool {
	_, ok := errors.AsType[*InvalidaError](err)
	return ok
}

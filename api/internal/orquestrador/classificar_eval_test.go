package orquestrador

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia/iateste"
)

// Eval do classificador da spec 094 (cenários 30 e 31), no padrão de legislacao_eval_test.go: as frases rotuladas
// rodam sempre com o modelo falso (harness); com o provedor de verdade, só com a chave em NM_EVAL_CLASSIFICADOR_CHAVE.
const envChaveEvalClassificador = "NM_EVAL_CLASSIFICADOR_CHAVE"

type fraseRotulada struct{ Frase, Dominio string }

func lerFrases(t *testing.T) []fraseRotulada {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", "classificador", "registros.json"))
	if err != nil {
		t.Fatal(err)
	}
	var fs []fraseRotulada
	if err := json.Unmarshal(b, &fs); err != nil || len(fs) < 16 {
		t.Fatalf("frases: %d, %v", len(fs), err)
	}
	return fs
}

// errosDoClassificador devolve as frases classificadas fora do rótulo.
func errosDoClassificador(t *testing.T, m ia.Modelo) []string {
	t.Helper()
	var erradas []string
	for _, f := range lerFrases(t) {
		e, _, err := classificar(t.Context(), m, []ia.Mensagem{{Papel: ia.PapelUsuario, Texto: f.Frase}}, true, true)
		if err != nil || e.dominio != f.Dominio {
			erradas = append(erradas, f.Frase+" -> "+e.dominio)
		}
	}
	return erradas
}

type chaveFixaClassificador string

func (c chaveFixaClassificador) Chave(context.Context) string { return string(c) }
func (chaveFixaClassificador) Resultado(int)                  {}

func TestEvalClassificadorComProvedor(t *testing.T) {
	chave := os.Getenv(envChaveEvalClassificador)
	if chave == "" {
		t.Skipf("eval do classificador só com %s (custo de IA, fora do CI comum)", envChaveEvalClassificador)
	}
	if erradas := errosDoClassificador(t, ia.NovoOpenAI(chaveFixaClassificador(chave), &http.Client{})); len(erradas) > 0 {
		t.Errorf("%d frases fora do rótulo: %v", len(erradas), erradas)
	}
}

// modeloRotulado responde o rótulo da frase (o "modelo perfeito") e confere que as regras da spec estão no prompt.
type modeloRotulado struct {
	rotulos map[string]string
	t       *testing.T
}

func (m modeloRotulado) Conversar(_ context.Context, p ia.Pedido) (ia.Resposta, error) {
	for _, regra := range []string{"- registros: contar, listar, filtrar, agrupar ou totalizar", "é acervo só quando pede o conteúdo",
		`"quantas tarefas da lista X falam de INSS") é registros`, "uma tarefa específica pelo ID", "acervo|registros|email"} {
		if !strings.Contains(p.Estavel, regra) {
			m.t.Fatalf("prompt do classificador sem %q", regra)
		}
	}
	return ia.Resposta{Texto: `{"dominio":"` + m.rotulos[p.Mensagens[len(p.Mensagens)-1].Texto] + `","confianca":0.9}`}, nil
}

func TestEvalClassificadorHarness(t *testing.T) {
	rotulos := map[string]string{}
	for _, f := range lerFrases(t) {
		rotulos[f.Frase] = f.Dominio
	}
	if e := errosDoClassificador(t, modeloRotulado{rotulos, t}); len(e) != 0 {
		t.Fatalf("registros não é domínio válido: %v", e)
	}
}

// Spec 094, cenário 33: registros só existe com a chave ligada e o agente montado; chave ilegível vale desligada.
func TestRegistrosLigado(t *testing.T) {
	com := Agentes{Registros: &agenteFixo{}}
	ilegivel := func(context.Context, pgtype.UUID) (bool, error) { return true, errors.New("banco fora") }
	casos := []struct {
		nome string
		n    *Interno
		quer bool
	}{
		{"sem chave", &Interno{agentes: com}, false},
		{"desligada", (&Interno{agentes: com}).ComConsultaEstruturada(ligadaFixa(false)), false},
		{"ilegível", (&Interno{agentes: com}).ComConsultaEstruturada(ilegivel), false},
		{"sem agente", (&Interno{}).ComConsultaEstruturada(ligadaFixa(true)), false},
		{"ligada", (&Interno{agentes: com}).ComConsultaEstruturada(ligadaFixa(true)), true},
	}
	for _, c := range casos {
		if l := c.n.registrosLigado(t.Context(), pgtype.UUID{}); l != c.quer {
			t.Errorf("%s: %v", c.nome, l)
		}
	}
}

// Desligada, o classificador não conhece registros: nem no prompt, nem se o modelo responder assim mesmo.
func TestClassificar_DesligadaNaoConheceRegistros(t *testing.T) {
	conversa := []ia.Mensagem{{Papel: ia.PapelUsuario, Texto: "quantas tarefas do ClickUp por status?"}}
	for _, ligada := range []bool{false, true} {
		m := iateste.Novo(iateste.Texto(`{"dominio":"registros","confianca":0.9}`))
		e, _, err := classificar(t.Context(), m, conversa, ligada, false)
		if err != nil {
			t.Fatal(err)
		}
		if no := strings.Contains(m.Pedidos()[0].Estavel, dominioRegistros); no != ligada || (e.dominio == dominioRegistros) != ligada {
			t.Errorf("ligada=%v: registros no prompt=%v, domínio %q", ligada, no, e.dominio)
		}
	}
}

type agenteFixo struct{}

func (agenteFixo) ResponderEquipe(context.Context, equipe.Pedido) (equipe.Resposta, error) {
	return equipe.Resposta{}, nil
}

func ligadaFixa(l bool) func(context.Context, pgtype.UUID) (bool, error) {
	return func(context.Context, pgtype.UUID) (bool, error) { return l, nil }
}

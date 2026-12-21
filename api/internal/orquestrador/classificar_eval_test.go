package orquestrador

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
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
		d, _, err := classificar(t.Context(), m, []ia.Mensagem{{Papel: ia.PapelUsuario, Texto: f.Frase}})
		if err != nil || d != f.Dominio {
			erradas = append(erradas, f.Frase+" -> "+d)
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
	if erradas := errosDoClassificador(t, ia.NovoAnthropic(chaveFixaClassificador(chave), &http.Client{})); len(erradas) > 0 {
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

// Spec 094, cenário 32: registros com a chave desligada (ou sem o agente) vai ao acervo, grava a recusa e a resposta
// sai com o aviso fixo no início; ligada, segue para registros sem recusa.
func TestEncaminhar_ChaveDesligadaVaiAoAcervoComAviso(t *testing.T) {
	agenteQualquer := &agenteFixo{}
	casos := []struct {
		nome         string
		n            *Interno
		quer         string
		indisponivel bool
	}{
		{"sem chave", &Interno{agentes: Agentes{Registros: agenteQualquer}}, dominioAcervo, true},
		{"desligada", (&Interno{agentes: Agentes{Registros: agenteQualquer}}).ComConsultaEstruturada(ligadaFixa(false)), dominioAcervo, true},
		{"sem agente", (&Interno{}).ComConsultaEstruturada(ligadaFixa(true)), dominioAcervo, true},
		{"ligada", (&Interno{agentes: Agentes{Registros: agenteQualquer}}).ComConsultaEstruturada(ligadaFixa(true)), dominioRegistros, false},
	}
	for _, c := range casos {
		var rs []equipe.Registro
		ctx := equipe.ComRegistro(t.Context(), func(_ context.Context, r equipe.Registro) { rs = append(rs, r) })
		d, ind := c.n.encaminhar(ctx, pgtype.UUID{}, dominioRegistros, "quantas tarefas?")
		if d != c.quer || ind != c.indisponivel || (ind && (len(rs) != 1 || rs[0].Resultado != equipe.ResultadoRecusada ||
			rs[0].Motivo != "consulta_estruturada_desligada")) || (!ind && len(rs) != 0) {
			t.Errorf("%s: %s %v %+v", c.nome, d, ind, rs)
		}
	}
	if d, ind := (&Interno{}).encaminhar(t.Context(), pgtype.UUID{}, dominioAcervo, "o que diz a tarefa c01?"); d != dominioAcervo || ind {
		t.Fatal("outro domínio não muda")
	}
	s := comAvisoSe(true, dominioAcervo, saida{resultado: resultadoRespondeu, texto: "Nos trechos encontrados há 3 tarefas."})
	if !strings.HasPrefix(s.texto, TextoContagemIndisponivel) || comAvisoSe(true, dominioAcervo, s).texto != s.texto {
		t.Fatalf("aviso fixo no início, uma vez só: %q", s.texto)
	}
	if !strings.HasPrefix(TextoContagemIndisponivel, "A consulta estruturada está desativada: não posso dar contagem exata.") {
		t.Fatal("texto fixo da spec mudou")
	}
}

type agenteFixo struct{}

func (agenteFixo) ResponderEquipe(context.Context, equipe.Pedido) (equipe.Resposta, error) {
	return equipe.Resposta{}, nil
}

func ligadaFixa(l bool) func(context.Context, pgtype.UUID) (bool, error) {
	return func(context.Context, pgtype.UUID) (bool, error) { return l, nil }
}

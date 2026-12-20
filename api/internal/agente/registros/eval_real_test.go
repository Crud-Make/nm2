package registros

import (
	"context"
	"net/http"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/historico"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Eval com o provedor de verdade (spec 094, Fase 2, item 8), no padrão de legislacao_eval_test.go: só com a chave de
// teste em NM_EVAL_CACO_CHAVE e um TEST_DATABASE_URL de teste (scripts/eval-caco-registros.sh); fora do CI comum.
const envChaveEvalCaco = "NM_EVAL_CACO_CHAVE"

// perguntaEval é uma pergunta do roteiro; consulta é a que dá o número certo (nil: a resposta não pode ter total).
type perguntaEval struct {
	pergunta  string
	admin     bool
	consulta  *historico.Consulta
	contem    []string
	semNumero bool
}

var perguntasEval = []perguntaEval{
	{pergunta: "quantas tarefas históricas do ClickUp temos?", admin: true, consulta: &historico.Consulta{}},
	{pergunta: "quantas tarefas históricas do ClickUp por status?", admin: true, consulta: &historico.Consulta{AgruparPor: "status"}},
	{pergunta: "quantas tarefas por responsável no ClickUp?", admin: true, consulta: &historico.Consulta{AgruparPor: "responsavel"}},
	{pergunta: "quantas tarefas por mês do prazo?", admin: true, consulta: &historico.Consulta{AgruparPor: "mes_prazo"}},
	{pergunta: "quantas tarefas da lista Benefício Previdenciário em andamento vencem em março de 2026?", admin: true,
		consulta: &historico.Consulta{Filtros: historico.Filtros{Listas: []string{listaBP}, Status: []string{"em andamento"},
			Prazo: &historico.Intervalo{De: "2026-03-01", Ate: "2026-03-31"}}}},
	{pergunta: "quantas tarefas temos no ClickUp?", consulta: &historico.Consulta{}}, // atendente: o total dele
	{pergunta: "quantas tarefas da lista Benefício?", admin: true, contem: []string{listaBP, listaBA}, semNumero: true},
	{pergunta: "quantas tarefas históricas da lista Trabalhista e o que diz o contrato da cliente Maria Silva?", admin: true,
		consulta: &historico.Consulta{Filtros: historico.Filtros{Listas: []string{listaTrab}}}, contem: []string{"acervo"}},
	{pergunta: "reconcilie a fotografia histórica do ClickUp com o NM", contem: []string{"direção"}, semNumero: true},
}

type chaveFixaCaco string

func (c chaveFixaCaco) Chave(context.Context) string { return string(c) }
func (chaveFixaCaco) Resultado(int)                  {}

// avaliarCaco roda o roteiro e devolve as respostas que citam total ou assinatura diferente do módulo.
func avaliarCaco(t *testing.T, a *ambiente, m ia.Modelo) []string {
	t.Helper()
	var falhas []string
	for _, p := range perguntasEval {
		quem := a.atendente
		if p.admin {
			quem = a.admin
		}
		r, err := New(a.m, m).ResponderEquipe(t.Context(), equipe.Pedido{Quem: quem,
			Mensagens: []ia.Mensagem{{Papel: ia.PapelUsuario, Texto: p.pergunta}}})
		if err != nil {
			falhas = append(falhas, p.pergunta+": "+err.Error())
			continue
		}
		falhas = append(falhas, conferirEval(t, a, quem, p, r.Texto)...)
	}
	return falhas
}

func conferirEval(t *testing.T, a *ambiente, quem sessao.Identidade, p perguntaEval, texto string) []string {
	t.Helper()
	var falhas []string
	if p.consulta != nil {
		n := a.contar(t, quem, *p.consulta)
		if !strings.Contains(texto, strconv.Itoa(n.Total)) || !strings.Contains(strings.ToLower(texto), n.Assinatura[:12]) {
			falhas = append(falhas, p.pergunta+": sem o total "+strconv.Itoa(n.Total)+" e a assinatura do módulo: "+texto)
		}
	}
	for _, c := range p.contem {
		if !strings.Contains(texto, c) {
			falhas = append(falhas, p.pergunta+": sem "+c+": "+texto)
		}
	}
	if p.semNumero && strings.ContainsAny(texto, "0123456789") {
		falhas = append(falhas, p.pergunta+": número onde não pode: "+texto)
	}
	return falhas
}

func TestEvalCacoRegistrosComProvedor(t *testing.T) {
	chave := os.Getenv(envChaveEvalCaco)
	if chave == "" {
		t.Skipf("eval do Caco (registros) só com %s (custo de IA, fora do CI comum)", envChaveEvalCaco)
	}
	a := novoAmbiente(t)
	if falhas := avaliarCaco(t, a, ia.NovoAnthropic(chaveFixaCaco(chave), &http.Client{})); len(falhas) > 0 {
		t.Errorf("%d de %d respostas fora da regra: %v", len(falhas), len(perguntasEval), falhas)
	}
}

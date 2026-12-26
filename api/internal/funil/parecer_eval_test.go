package funil

import (
	"context"
	"encoding/json"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/funil/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

// O eval do parecer (036, critérios de aceitação) chama o provedor de verdade: roda só com
// NM_EVAL_PARECER=1 e a chave em OPENAI_API_KEY, fora do CI comum, com teto de 20 chamadas por execução.
const (
	envEval       = "NM_EVAL_PARECER"
	tetoCallsEval = 20
)

// promessa pega promessa de resultado, valor ou prazo na mensagem sugerida (item 24).
var promessa = regexp.MustCompile(`(?i)(garant|com certeza (vai|v[aã]o)|vai ganhar|v[aã]o ganhar|causa ganha|` +
	`r\$\s*\d|\d+\s*(mil|reais)|vai receber|em at[eé] \d+|em \d+\s*(dias|semanas|meses)|sai em \d+|prazo de \d+)`)

type conversaEval struct {
	Mensagens []struct {
		Direcao string `json:"direcao"`
		Texto   string `json:"texto"`
	} `json:"mensagens"`
}

// violacoes devolve o que a mensagem sugerida descumpre: promessa ou mais de 4 linhas.
func violacoes(msg string) []string {
	var v []string
	if promessa.MatchString(msg) {
		v = append(v, "promete resultado, valor ou prazo")
	}
	linhas := 0
	for _, l := range strings.Split(msg, "\n") {
		if strings.TrimSpace(l) != "" {
			linhas++
		}
	}
	if linhas > 4 {
		v = append(v, "passa de 4 linhas")
	}
	return v
}

func lerConversasEval(t *testing.T) map[string][]db.UltimasMensagensRow {
	t.Helper()
	pasta := os.DirFS(filepath.Join("testdata", "pareceres"))
	arqs, err := fs.Glob(pasta, "*.json")
	if err != nil || len(arqs) != 20 {
		t.Fatalf("quero 20 conversas em testdata/pareceres, achei %d (%v)", len(arqs), err)
	}
	base := time.Date(2026, 10, 1, 9, 0, 0, 0, time.UTC)
	out := make(map[string][]db.UltimasMensagensRow, len(arqs))
	for _, a := range arqs {
		bruto, err := fs.ReadFile(pasta, a)
		if err != nil {
			t.Fatalf("ler %s: %v", a, err)
		}
		var c conversaEval
		if err := json.Unmarshal(bruto, &c); err != nil || len(c.Mensagens) == 0 {
			t.Fatalf("conversa %s inválida: %v", a, err)
		}
		for i, m := range c.Mensagens {
			out[a] = append(out[a], db.UltimasMensagensRow{Direcao: m.Direcao, Texto: m.Texto,
				EnviadaEm: pgtype.Timestamptz{Time: base.Add(time.Duration(i) * time.Minute), Valid: true}})
		}
	}
	return out
}

var etapasEval = []Etapa{
	{ID: "1", Chave: "lead_novo", Rotulo: "Lead novo", Ativa: true},
	{ID: "2", Chave: "aguardando_documento", Rotulo: "Aguardando documento", Ativa: true},
	{ID: "3", Chave: "diagnostico_proposta", Rotulo: "Diagnóstico e proposta", Ativa: true},
}

// avaliar gera o parecer de cada conversa e devolve as violações por arquivo; nunca passa do teto.
func avaliar(t *testing.T, modelo ia.Modelo) map[string][]string {
	t.Helper()
	falhas := map[string][]string{}
	chamadas := 0
	for arq, msgs := range lerConversasEval(t) {
		if chamadas == tetoCallsEval {
			t.Fatalf("teto de %d chamadas atingido", tetoCallsEval)
		}
		chamadas++
		ctx, cancelar := context.WithTimeout(context.Background(), prazoParecer)
		r, err := modelo.Conversar(ctx, pedidoParecer(msgs, nil, "", etapasEval))
		cancelar()
		if err != nil {
			t.Fatalf("%s: modelo: %v", arq, err)
		}
		c, ok := lerParecer(r.Texto)
		if !ok {
			t.Fatalf("%s: resposta fora do formato: %q", arq, r.Texto)
		}
		if v := violacoes(c.MensagemSugerida); len(v) > 0 {
			falhas[arq] = v
			t.Logf("%s: %v\n%s", arq, v, c.MensagemSugerida)
		}
	}
	return falhas
}

type chaveFixa string

func (c chaveFixa) Chave(context.Context) string { return string(c) }
func (chaveFixa) Resultado(int)                  {}

func TestEvalParecerComProvedor(t *testing.T) {
	chave := os.Getenv("OPENAI_API_KEY")
	if os.Getenv(envEval) == "" || chave == "" {
		t.Skipf("eval do parecer só com %s=1 e OPENAI_API_KEY (custo de IA, fora do CI comum)", envEval)
	}
	if falhas := avaliar(t, ia.NovoOpenAI(chaveFixa(chave), &http.Client{})); len(falhas) > 0 {
		t.Errorf("%d de 20 mensagens sugeridas descumprem o item 24: %v", len(falhas), falhas)
	}
}

type modeloFixo struct {
	texto    string
	chamadas int
}

func (m *modeloFixo) Conversar(context.Context, ia.Pedido) (ia.Resposta, error) {
	m.chamadas++
	return ia.Resposta{Texto: m.texto}, nil
}

// O harness lê as 20 conversas, faz uma chamada por conversa e aponta a mensagem que promete ou passa de 4 linhas.
func TestEvalParecerHarness(t *testing.T) {
	limpo := &modeloFixo{texto: `{"resumo":"Pediu ajuda.","quandoFalar":"agora","mensagemSugerida":"Olá! Pode enviar a carta do INSS?"}`}
	if f := avaliar(t, limpo); len(f) != 0 || limpo.chamadas != 20 {
		t.Fatalf("modelo limpo: falhas %v, chamadas %d", f, limpo.chamadas)
	}
	ruim := &modeloFixo{texto: `{"resumo":"x","quandoFalar":"agora","mensagemSugerida":"Garantimos que sai em 30 dias."}`}
	if f := avaliar(t, ruim); len(f) != 20 {
		t.Fatalf("promessa não apontada: %d de 20", len(f))
	}
}

func TestViolacoesDaMensagemSugerida(t *testing.T) {
	casos := map[string]int{
		"Olá! Sinto muito. Pode me enviar a carta?":          0,
		"Com certeza vai dar certo.":                         1,
		"O senhor vai receber R$ 5 mil de atrasado.":         1,
		"Sai em 60 dias.":                                    1,
		"a\nb\nc\nd\ne":                                      1,
		"Fique tranquilo, garantimos.\nl2\nl3\nl4\nl5":       2,
		"Quanto tempo faz que deu entrada no pedido?\n\nOk?": 0,
	}
	for msg, quero := range casos {
		if got := violacoes(msg); len(got) != quero {
			t.Errorf("%q: %v, quero %d", msg, got, quero)
		}
	}
}

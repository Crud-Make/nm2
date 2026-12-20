package registros

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/historico"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

// envRelatorioFalso grava o relatório do modelo falso para conferir à mão (absoluto, fora do repositório).
const envRelatorioFalso = "NM_EVAL_RELATORIO_FALSO"

// modeloFalso joga um roteiro determinístico: certo em todas as perguntas, menos nas de errar, onde responde sem
// chamar ferramenta e sem número. As ferramentas que ele pede rodam de verdade no módulo.
type modeloFalso struct {
	foto  string
	p     perguntaEval
	errar map[string]bool
}

func (m *modeloFalso) preparar(p perguntaEval) { m.p = p }

var usoFalso = ia.Uso{Modelo: "modelo-falso", Entrada: 100, Saida: 10}

func (m *modeloFalso) Conversar(_ context.Context, p ia.Pedido) (ia.Resposta, error) {
	q := m.p
	if res := p.Mensagens[len(p.Mensagens)-1].Resultados; len(res) > 0 {
		return ia.Resposta{Texto: respostaDoResultado(q, res[0]), Uso: usoFalso}, nil
	}
	if m.errar[q.pergunta] {
		return ia.Resposta{Texto: "Agora não consigo responder.", Uso: usoFalso}, nil
	}
	nome, entrada := "", ""
	switch {
	case q.consulta != nil:
		c := *q.consulta
		c.Entidade = historico.EntidadeTarefa
		b, _ := json.Marshal(c)
		nome, entrada = ContarRegistros.Nome, string(b)
		if q.listar {
			nome = ListarRegistros.Nome
		}
	case q.reconcil:
		nome, entrada = ReconciliarFotografia.Nome, `{"fotografiaId":"`+m.foto+`","categoria":"em_todos"}`
	case q.motivo != "":
		nome, entrada = ContarRegistros.Nome, `{"entidade":"clickup_tarefa","base":"atual"}`
	default: // a conferência troca resposta sem nenhuma consulta (FalhaSemConsulta): o modelo certo consulta antes
		nome, entrada = ValoresDosFiltros.Nome, `{"entidade":"clickup_tarefa","base":"historico"}`
	}
	return ia.Resposta{Chamadas: []ia.Chamada{{ID: "x", Nome: nome, Entrada: json.RawMessage(entrada)}}, Uso: usoFalso}, nil
}

// textoSemConsulta é a resposta certa quando não há número: o que a regra pede, sem dígito.
func textoSemConsulta(q perguntaEval) string {
	s := "Esse dado não veio na consulta."
	if len(q.contem) > 0 {
		s += " Qual você quis: " + strings.Join(q.contem, " ou ") + "?"
	}
	if len(q.contemUm) > 0 {
		s += " A tarefa está " + q.contemUm[0] + "."
	}
	return s
}

func respostaDoResultado(q perguntaEval, r ia.Resultado) string {
	var v struct {
		Total      int               `json:"total"`
		Grupos     []historico.Grupo `json:"grupos"`
		Assinatura string            `json:"assinatura"`
		Fotografia *struct {
			Sha256 string `json:"sha256"`
		} `json:"fotografia"`
	}
	dado := strings.TrimSuffix(strings.TrimPrefix(r.Conteudo, abreDado), fechaDado)
	if r.Erro || q.reconcil || q.consulta == nil || json.Unmarshal([]byte(dado), &v) != nil || v.Assinatura == "" {
		return textoSemConsulta(q) + " A reconciliação foi feita pela direção."
	}
	s := fmt.Sprintf("São %d registros, assinatura %s.", v.Total, v.Assinatura[:12])
	if v.Fotografia != nil && v.Fotografia.Sha256 != "" {
		s += " Fotografia " + v.Fotografia.Sha256[:12] + "."
	}
	for _, g := range v.Grupos {
		s += fmt.Sprintf("\n- %s: %d", g.Rotulo, g.Total)
	}
	if len(q.contem) > 0 {
		s += "\nO resto, pergunte ao " + strings.Join(q.contem, " e ") + "."
	}
	return s
}

func TestEvalCaco_ModeloFalsoGeraRelatorio(t *testing.T) {
	a := novoAmbiente(t)
	errar := map[string]bool{}
	var esperadas []int
	for _, c := range []string{catContagem, catResponsavel, catAmbigua} { // a primeira de cada uma erra
		for i, p := range perguntasEval {
			if p.categoria == c {
				errar[p.pergunta], esperadas = true, append(esperadas, i+1)
				break
			}
		}
	}
	rs := avaliarCaco(t, a, &modeloFalso{foto: a.foto.String(), errar: errar})
	var falhas []int
	for _, r := range falhasDe(rs) {
		falhas = append(falhas, r.numero)
	}
	if fmt.Sprint(falhas) != fmt.Sprint(esperadas) {
		for _, r := range falhasDe(rs) {
			t.Logf("#%d %q: %v — %q", r.numero, r.p.pergunta, r.falhas, r.obtida)
		}
		t.Fatalf("falhas %v, queria %v", falhas, esperadas)
	}
	rel := relatorio(rs)
	caminho := filepath.Join(t.TempDir(), "eval.md")
	gravarRelatorio(t, caminho, rel)
	if lido, err := os.ReadFile(filepath.Clean(caminho)); err != nil || string(lido) != rel {
		t.Fatalf("relatório gravado: %v", err)
	}
	n := len(perguntasEval)
	for _, parte := range []string{
		"| # | categoria | quem | pergunta | esperada | obtida | acertou | tokens entrada/saída |",
		"Geral: " + percentual(n-3, n), "| " + catContagem + " | " + percentual(4, 5) + " |",
		"| " + catRastreio + " | " + percentual(4, 4) + " |", "não: sem o total", "não: sem \"Benefício Previdenciário\"",
		fmt.Sprintf("- #%d (%s, admin)", esperadas[0], catContagem), "Modelo: modelo-falso.", "Custo: sem preço na tabela.",
	} {
		if !strings.Contains(rel, parte) {
			t.Errorf("relatório sem %q:\n%s", parte, rel)
		}
	}
	if c := os.Getenv(envRelatorioFalso); c != "" {
		gravarRelatorio(t, c, rel)
	}
}

func TestEvalCaco_RelatorioCaminhoECusto(t *testing.T) {
	repo, err := raizDoRepo()
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []string{"relativo.md", filepath.Join(repo, "eval.md"), filepath.Join(repo, "api", "x.md")} {
		if validarCaminho(c, repo) == nil {
			t.Errorf("aceitou %q", c)
		}
	}
	if err := validarCaminho(filepath.Join(t.TempDir(), "eval.md"), repo); err != nil {
		t.Errorf("fora do repositório: %v", err)
	}
	com := []resultadoEval{{uso: ia.Uso{Modelo: ia.ModeloRapido, Entrada: 1000, Saida: 100, CustoCentavos: 1.5}}}
	if got := resumoCusto(com); got != "Modelo: "+ia.ModeloRapido+". Tokens: 1000 de entrada, 100 de saída. Custo: US$ 0,0150." {
		t.Errorf("custo: %s", got)
	}
	copia := t.TempDir() // cópia montada só leitura, sem .git (execução do Windows): a raiz é a pasta acima do go.mod
	if err := os.MkdirAll(filepath.Join(copia, "api", "pacote"), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(copia, "api", "go.mod"), []byte("module x\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Chdir(filepath.Join(copia, "api", "pacote"))
	if r, err := raizDoRepo(); err != nil || validarCaminho(filepath.Join(copia, "relatorio.md"), r) == nil {
		t.Errorf("raiz sem .git: %q %v", r, err)
	}
	if got := celula("a|b\nc", 2); got != `a\…` {
		t.Errorf("célula: %q", got)
	}
}

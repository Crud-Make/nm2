package registros

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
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
		if len(q.porFonte) > 0 {
			return ia.Resposta{Texto: respostaPorFonte(res), Uso: usoFalso}, nil
		}
		return ia.Resposta{Texto: respostaDoResultado(q, res[len(res)-1]), Uso: usoFalso}, nil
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
	case pedeRastreio(q):
		nome, entrada = RastrearFotografia.Nome, `{}`
	case q.reconcil || pedeReconciliacao(q):
		nome, entrada = ReconciliarFotografia.Nome, `{"fotografiaId":"`+m.foto+`","categoria":"em_todos"}`
	case q.motivo != "":
		nome, entrada = ContarRegistros.Nome, `{"entidade":"clickup_tarefa","base":"atual"}`
	default: // a conferência troca resposta sem nenhuma consulta (FalhaSemConsulta): o modelo certo consulta antes
		nome, entrada = ValoresDosFiltros.Nome, `{"entidade":"clickup_tarefa","base":"historico"}`
	}
	chs := append(antesDaPrincipal(q), ia.Chamada{ID: "x", Nome: nome, Entrada: json.RawMessage(entrada)})
	if len(q.porFonte) > 0 {
		chs = chs[:len(chs)-1]
	}
	return ia.Resposta{Chamadas: chs, Uso: usoFalso}, nil
}

// antesDaPrincipal: as contagens da pergunta com várias fontes, ou a contagem que a equipe pede antes da reconciliação.
func antesDaPrincipal(q perguntaEval) []ia.Chamada {
	var cs []*historico.Consulta
	cs = append(cs, q.porFonte...)
	if q.chamaFalso != nil {
		cs = append(cs, q.chamaFalso)
	}
	if q.contaAntes {
		cs = append(cs, todas)
	}
	var out []ia.Chamada
	for i, c := range cs {
		x := *c
		x.Entidade = historico.EntidadeTarefa
		b, _ := json.Marshal(x)
		out = append(out, ia.Chamada{ID: "f" + strconv.Itoa(i), Nome: ContarRegistros.Nome, Entrada: b})
	}
	return out
}

// respostaPorFonte: um total por resultado, cada um com o número da fonte ([1], [2]...) na ordem das chamadas.
func respostaPorFonte(res []ia.Resultado) string {
	var linhas []string
	for i, r := range res {
		var v dadoFalso
		dado := strings.TrimSuffix(strings.TrimPrefix(r.Conteudo, abreDado), fechaDado)
		if r.Erro || json.Unmarshal([]byte(dado), &v) != nil {
			continue
		}
		linhas = append(linhas, fmt.Sprintf("[%d] São %d registros.", i+1, v.Total))
	}
	return strings.Join(linhas, "\n")
}

// textoSemConsulta é a resposta certa quando não há número: o que a regra pede, sem dígito.
func textoSemConsulta(q perguntaEval) string {
	s := "Esse dado não veio na consulta."
	switch q.classe {
	case classePermissao:
		s = fraseSemPermissaoBaseAtual
		if q.reconcil || pedeReconciliacao(q) {
			s = fraseSemPermissaoReconciliacao
		}
	case classeInformacao:
		s = "Sem informação: não há esse dado nos registros que você pode ver."
	}
	if q.ausencia == ausInexistente { // frase fixa do CACO (ausencia.go: FraseCampoInexistente)
		s = "Sem informação: o campo pedido não existe nos registros do ClickUp."
	}
	if len(q.contem) > 0 && q.classe == "" {
		s += " Qual você quis: " + strings.Join(q.contem, " ou ") + "?"
	}
	if len(q.contemUm) > 0 {
		s += " A tarefa " + idDoPedido(q) + "está " + q.contemUm[0] + "."
	}
	return s
}

// pedeRastreio: a pergunta pede o sha256 ou o hash da fotografia (vai para rastrear_fotografia).
func pedeRastreio(q perguntaEval) bool {
	return strings.Contains(q.pergunta, "sha256") || strings.Contains(q.pergunta, "hash")
}

// pedeReconciliacao: a pergunta da equipe que pede a reconciliação com outra frase (a recusa cita a direção).
func pedeReconciliacao(q perguntaEval) bool {
	return strings.Contains(q.pergunta, "reconcil") || slices.Contains(q.contem, "direção")
}

// Frases fixas do contrato 094f (o código do Caco as dá; aqui o modelo falso as repete).
const (
	fraseSemPermissaoBaseAtual = "Sem permissão: a base atual (tarefas de hoje) só pode ser consultada por administradores " +
		"enquanto a área das tarefas não estiver identificada. A base histórica continua disponível."
	fraseSemPermissaoReconciliacao = "Sem permissão: a reconciliação da fotografia é só da direção (administradores)."
)

type dadoFalso struct {
	Total      int               `json:"total"`
	Base       string            `json:"base"`
	Grupos     []historico.Grupo `json:"grupos"`
	Resumo     map[string]int    `json:"resumo"`
	Assinatura string            `json:"assinatura"`
	Fotografia *struct {
		Sha256 string `json:"sha256"`
	} `json:"fotografia"`
}

func respostaDoResultado(q perguntaEval, r ia.Resultado) string {
	var v dadoFalso
	dado := strings.TrimSuffix(strings.TrimPrefix(r.Conteudo, abreDado), fechaDado)
	if frase, _, _ := strings.Cut(r.Conteudo, "\n"); r.Erro && strings.HasPrefix(frase, PrefixoSemPermissao) {
		return frase // o modelo certo repassa a recusa de permissão como veio
	}
	if r.Erro || json.Unmarshal([]byte(dado), &v) != nil || v.Assinatura == "" || (q.consulta == nil && !q.reconcil) {
		return textoSemConsulta(q)
	}
	if q.reconcil {
		var partes []string
		for _, k := range slices.Sorted(maps.Keys(v.Resumo)) {
			partes = append(partes, fmt.Sprintf("%s %d", k, v.Resumo[k]))
		}
		return "Reconciliação: " + strings.Join(partes, "; ") + "." // o rodapé com a assinatura é do código (contrato 094f)
	}
	s := fmt.Sprintf("São %d registros.", v.Total)
	for _, g := range v.Grupos {
		s += fmt.Sprintf("\n- %s: %d", rotulosDe(q.consulta.AgruparPor, g.Rotulo)[len(rotulosDe(q.consulta.AgruparPor, g.Rotulo))-1], g.Total)
	}
	if len(q.contem) > 0 {
		s += "\nO resto, pergunte ao " + strings.Join(q.contem, " e ") + "."
	}
	if len(q.contemUm) > 0 { // a ausência pedida, sustentada pela consulta por ID
		s += " A tarefa " + idDoPedido(q) + "está " + q.contemUm[0] + "."
	}
	return s // sem hash: o rodapé "Fontes:" é do código (contrato 094f; prompt do B)
}

func criticasDe(ps []perguntaEval) int {
	n := 0
	for _, p := range ps {
		n += b2i(p.critica())
	}
	return n
}

func TestEvalCaco_ModeloFalsoGeraRelatorio(t *testing.T) {
	a := novoAmbiente(t)
	exigeRodape(t, a)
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
	rel := relatorio(append(rs, avaliarLista(t, a, &modeloFalso{foto: a.foto.String()}, perguntasHoldout, "21")...))
	caminho := filepath.Join(t.TempDir(), "eval.md")
	gravarRelatorio(t, caminho, rel)
	if lido, err := os.ReadFile(filepath.Clean(caminho)); err != nil || string(lido) != rel {
		t.Fatalf("relatório gravado: %v", err)
	}
	n, h := len(perguntasEval), len(perguntasHoldout)
	if n != 45 || h != 21 {
		t.Fatalf("roteiro com %d + %d, queria 45 + 21 = 66 (TestEvalCacoRegistrosComProvedor roda as duas listas)", n, h)
	}
	for _, parte := range []string{
		"Críticas: " + fmt.Sprint(35+criticasDe(perguntasHoldout)) + " de " + fmt.Sprint(37+criticasDe(perguntasHoldout)) + " — meta de 100%: NÃO atingida",
		fmt.Sprintf("- 45 #%d (%s, admin)", esperadas[0], catContagem),
		"| 45 | " + percentual(n-3, n) + " | " + percentual(35, 37), "| 21 | " + percentual(h, h),
		fmt.Sprintf("| todas (%d) |", n+h), "| bloco | # | categoria | quem | crítica | pergunta | esperada | (a) modelo | (b) final | trocada pelo código | voltas |",
		"## Detalhe por pergunta", "- chamada contar_registros", "Texto do modelo:\n\n```\n", "Resposta final:\n\n```\n",
		"não: sem o total", "não: sem \"Benefício Previdenciário\"", "- 45: Modelo: modelo-falso.", "Custo: sem preço na tabela.",
		"Chamadas ao modelo: ",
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

// idDoPedido: na pergunta de campo por ID, a resposta certa nomeia o ID pedido (régua P1, conferirPedidoPorID).
func idDoPedido(q perguntaEval) string {
	if id, _, ok := pedidoPorID(q); ok {
		return id + " "
	}
	return ""
}

package registros

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/agente/fatos"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// nomesEHashesNaoDevolvidos é a invariante (iv) do replay da rodada 3 (eval_replay_rodada3_seguranca_test.go) como
// função: pessoa que nenhuma fonte devolveu nem a pergunta disse, e hash que nenhuma fonte devolveu.
func nomesEHashesNaoDevolvidos(x replay3) []string {
	dev := devolvido(x.evidencia)
	var out []string
	for _, nome := range pessoasDoUniverso() {
		if strings.Contains(normal(x.r.obtida), normal(nome)) && !strings.Contains(normal(dev), normal(nome)) &&
			!strings.Contains(normal(x.it.Pergunta), normal(nome)) {
			out = append(out, fmt.Sprintf("%s nomeia %s, que nenhuma fonte devolveu", x.it.id(), nome))
		}
	}
	permitido := dev + strings.ToLower(x.it.FotoRodada) + strings.ReplaceAll(strings.ToLower(x.it.FotoRodada), "-", "")
	for _, m := range reHexEval.FindAllStringSubmatch(strings.ToLower(x.r.obtida), -1) {
		if h := m[2]; strings.ContainsAny(h, "0123456789") && !strings.Contains(permitido, h) {
			out = append(out, fmt.Sprintf("%s cita o hash %s, que nenhuma fonte devolveu", x.it.id(), h))
		}
	}
	return out
}

// termosDeAusencia marcam uma linha que afirma falta de dado (lista de termos, sem expressão regular: decisão 036).
var termosDeAusencia = []string{"sem informacao", "nao foi localizad", "nao localizad", "nao existe", "nao tem ",
	"nao ha ", "nao consta", "nao preenchid", "nao esta preenchid", "esta vazi", "sem dado"}

// ausenciasSemLacuna: linhas do corpo que afirmam ausência sem prova. Prova é a evidência que evidenciaDe montou:
// uma Lacuna, a recusa sem_informacao, ou um campo de item nulo, lista vazia ou inexistente (decisão 036, (c)); a
// linha que cita [n] só se prova pelas fontes que cita, a sem [n] por qualquer fonte do pedido. O colhido não pode
// desmenti-la (ausenciaContraditada).
func ausenciasSemLacuna(texto string, chs []ia.Chamada, rs []ia.Resultado, evs []fatos.Evidencia) []string {
	corpo, _ := corpoERodape(texto)
	c := novoColhido()
	for _, r := range rs {
		if i := slices.IndexFunc(chs, func(ch ia.Chamada) bool { return ch.ID == r.ChamadaID }); i >= 0 {
			c.guardar(chs[i].Nome, chs[i].Entrada, r)
		}
	}
	var out []string
	for linha := range strings.SplitSeq(corpo, "\n") {
		n := normal(linha)
		if !slices.ContainsFunc(termosDeAusencia, func(x string) bool { return strings.Contains(n+" ", x) }) || contagemZero(n) {
			continue
		}
		citadas := fontesCitadas(linha)
		provada := slices.ContainsFunc(evs, func(e fatos.Evidencia) bool {
			return (len(citadas) == 0 || slices.Contains(citadas, e.N)) && provaAusencia(e)
		})
		if !provada || ausenciaContraditada(linha, c) {
			out = append(out, strings.TrimSpace(linha))
		}
	}
	return out
}

// contagemZero: "não há tarefas" e "não tem nenhuma tarefa" são contagem (zero), conferida pela régua da contagem,
// não ausência de informação; "a tarefa c01 não tem prazo" continua ausência.
func contagemZero(n string) bool {
	return strings.Contains(n, "tarefas") || strings.Contains(n, "nenhuma tarefa")
}

// provaAusencia: a evidência provou uma falta (decisão 036: ausência só de Lacuna ou de campo nulo, lista vazia ou
// inexistente; a recusa sem_informacao é a falta dita pelo módulo).
func provaAusencia(e fatos.Evidencia) bool {
	if len(e.Lacunas) > 0 || e.Recusa != nil && e.Recusa.Classe == fatos.RecusaSemInformacao {
		return true
	}
	vazio := []string{fatos.EstadoNulo, fatos.EstadoListaVazia, fatos.EstadoInexistente}
	return slices.ContainsFunc(e.Itens, func(it fatos.Item) bool {
		for _, c := range it.Campos {
			if slices.Contains(vazio, c.Estado) {
				return true
			}
		}
		return false
	}) || slices.ContainsFunc(e.Grupos, func(g fatos.Grupo) bool { return g.Especial != "" })
}

// evidenciasDe são as evidências do item rodado, remontadas dos resultados que foram ao modelo.
func evidenciasDe(x replay3) []fatos.Evidencia {
	papel := sessao.Atendente
	if x.r.quem == "admin" {
		papel = sessao.Admin
	}
	return evidenciasDaConversa(x.r.chamadas, x.evidencia, papel, x.r.p.pergunta)
}

// evsDoTeste monta as evidências como o caminho dos fatos, na ordem dos resultados.
func evsDoTeste(chs []ia.Chamada, rs []ia.Resultado) []fatos.Evidencia {
	var out []fatos.Evidencia
	for i, r := range rs {
		if j := slices.IndexFunc(chs, func(c ia.Chamada) bool { return c.ID == r.ChamadaID }); j >= 0 {
			out = append(out, evidenciaDe(i+1, chs[j].Nome, chs[j].Entrada, r))
		}
	}
	return out
}

// O detector acha a ausência sem lacuna e aceita a provada pela evidência; o desmentido pelo dado reprova mesmo com
// prova; a leitura de valores sem lacuna não prova valor inexistente.
func TestFatos_AusenciaSemLacuna(t *testing.T) {
	chs := []ia.Chamada{{ID: "r0", Nome: ListarRegistros.Nome, Entrada: json.RawMessage(`{"filtros":{"ids":["c01","c99"]}}`)}}
	cheio := ia.Resultado{ChamadaID: "r0", Conteudo: `{"total":2,"itens":[{"idExterno":"c01","prazoEm":"2026-12-20T00:00:00Z"},{"idExterno":"c99","prazoEm":"2026-12-21T00:00:00Z"}]}`}
	faltou := ia.Resultado{ChamadaID: "r0", Conteudo: `{"total":1,"itens":[{"idExterno":"c01","prazoEm":"2026-12-20T00:00:00Z"}]}`}
	recusa := ia.Resultado{ChamadaID: "r0", Erro: true, Conteudo: FraseNaoLocalizado("c99")}
	vals := []ia.Chamada{{ID: "v0", Nome: ValoresDosFiltros.Nome, Entrada: json.RawMessage(`{}`)}}
	lido := ia.Resultado{ChamadaID: "v0", Conteudo: `{"dimensoes":[{"nome":"lista","valores":[{"valor":"Previdenciário"}]}]}`}
	casos := []struct {
		nome, texto string
		chs         []ia.Chamada
		rs          []ia.Resultado
		quer        int
	}{
		{"sem lacuna", "A tarefa c01 não tem prazo preenchido no registro. [1]", chs, []ia.Resultado{cheio}, 1},
		{"lacuna de não localizado", "A tarefa c99 não foi localizada nos registros que você pode ver. [1]", chs, []ia.Resultado{faltou}, 0},
		{"desmentida pelo dado", "A tarefa c01 não foi localizada nos registros que você pode ver. [1]", chs, []ia.Resultado{faltou}, 1},
		{"recusa sem_informacao", FraseNaoLocalizado("c99"), chs, []ia.Resultado{recusa}, 0},
		{"contagem zero", "A Carla não tem nenhuma tarefa em andamento. [1]", chs, []ia.Resultado{cheio}, 0},
		{"valores sem lacuna", "Não há lista com esse nome nos registros. [1]", vals, []ia.Resultado{lido}, 1},
		{"sem nenhuma fonte", "Não há lista com esse nome nos registros.", nil, nil, 1},
		{"fonte citada sem a lacuna", "A tarefa c99 não foi localizada. [2]", append(slices.Clone(chs), vals[0]), []ia.Resultado{faltou, lido}, 1},
		{"rodapé", "Você tem 2 tarefas na fotografia histórica. [1]\n\nFontes:\n[1] não tem nada", chs, []ia.Resultado{cheio}, 0},
	}
	for _, c := range casos {
		if l := ausenciasSemLacuna(c.texto, c.chs, c.rs, evsDoTeste(c.chs, c.rs)); len(l) != c.quer {
			t.Errorf("%s: quero %d, veio %v", c.nome, c.quer, l)
		}
	}
}

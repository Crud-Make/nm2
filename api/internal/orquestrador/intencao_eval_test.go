package orquestrador

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"unicode"

	"golang.org/x/text/unicode/norm"

	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

// Eval da spec 104, no molde do classificar_eval_test.go: as perguntas rodam sempre com o modelo falso, que devolve a
// resposta perfeita e por isso só prova o harness e as regras do código; a qualidade só se mede com o modelo real, com a
// chave em NM_EVAL_CLASSIFICADOR_CHAVE.
type casoDeIntencao struct {
	Conversa []string        // a pessoa começa e termina, alternando com o Caco
	Dominios []string        // os aceitos
	Contem   []string        // cada um tem de estar em alguma busca; "a|b" aceita qualquer dos dois
	Vazia    bool            // não pode haver busca
	Perfeita json.RawMessage // o que o modelo falso devolve
}

func (c casoDeIntencao) mensagens() []ia.Mensagem {
	var ms []ia.Mensagem
	for i, f := range c.Conversa {
		papel := ia.PapelUsuario
		if i%2 == 1 {
			papel = ia.PapelAssistente
		}
		ms = append(ms, ia.Mensagem{Papel: papel, Texto: f})
	}
	return ms
}

func (c casoDeIntencao) erro(e escolha) string {
	buscas := strings.ToLower(strings.Join(e.buscas, "\n"))
	switch {
	case !slices.Contains(c.Dominios, e.dominio):
		return "domínio " + e.dominio
	case c.Vazia && len(e.buscas) > 0:
		return "buscou sem precisar: " + buscas
	case !c.Vazia && len(e.buscas) == 0:
		return "sem busca"
	}
	for _, termo := range c.Contem {
		if !slices.ContainsFunc(strings.Split(termo, "|"), func(t string) bool { return strings.Contains(buscas, t) }) {
			return fmt.Sprintf("sem %q em %q", termo, buscas)
		}
	}
	return ""
}

// errosDeIntencao classifica cada pergunta e devolve as que saíram do esperado.
func errosDeIntencao(t *testing.T, modelo func(casoDeIntencao) ia.Modelo) []string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", "classificador", "intencao.json"))
	if err != nil {
		t.Fatal(err)
	}
	var casos []casoDeIntencao
	if err := json.Unmarshal(b, &casos); err != nil || len(casos) < 20 {
		t.Fatalf("casos: %d, %v", len(casos), err)
	}
	var erradas []string
	for _, c := range casos {
		e, _, err := classificar(t.Context(), modelo(c), c.mensagens(), false, true)
		if motivo := c.erro(e); err != nil || motivo != "" {
			erradas = append(erradas, fmt.Sprintf("%s: %s %v", c.Conversa[len(c.Conversa)-1], motivo, err))
		}
	}
	return erradas
}

func TestEvalIntencaoComProvedor(t *testing.T) {
	chave := os.Getenv(envChaveEvalClassificador)
	if chave == "" {
		t.Skipf("eval da intenção só com %s (custo de IA, fora do CI comum)", envChaveEvalClassificador)
	}
	provedor := ia.NovoOpenAI(chaveFixaClassificador(chave), &http.Client{})
	if erradas := errosDeIntencao(t, func(casoDeIntencao) ia.Modelo { return provedor }); len(erradas) > 0 {
		t.Errorf("%d perguntas fora do esperado:\n%s", len(erradas), strings.Join(erradas, "\n"))
	}
}

type modeloPerfeito struct{ caso casoDeIntencao }

func (m modeloPerfeito) Conversar(_ context.Context, p ia.Pedido) (ia.Resposta, error) {
	for _, regra := range []string{`Em "buscas" ponha até 2 textos`, "Não acrescente nome, número, valor nem fato", "passageiro ou sobre um cliente não é ensino: é nenhum",
		"também quando o que ela manda guardar tem dia marcado ou é algo que ela tem de fazer", "É tarefas só quando ela pede uma tarefa",
		"pendências abertas nas pastas da controladoria, documentos que faltam (nas pastas e nos checklists das tarefas), próximas audiências", "pendente ou faltando nas pastas é analise",
		"quais e quantos clientes, processos ou tarefas, e com quem estão",
		"tarefas atrasadas, urgentes, paradas ou que vencem num período (hoje, esta semana, este mês), processos que pedem atenção",
		"Só saber quais estão atrasadas, urgentes, paradas ou para vencer é analise."} {
		if !strings.Contains(p.Estavel, regra) {
			return ia.Resposta{}, fmt.Errorf("prompt do classificador sem %q", regra)
		}
	}
	return ia.Resposta{Texto: `{"dominio":"` + m.caso.Dominios[0] + `","confianca":0.9,` + strings.TrimPrefix(string(m.caso.Perfeita), "{")}, nil
}

func TestEvalIntencaoHarness(t *testing.T) {
	if e := errosDeIntencao(t, func(c casoDeIntencao) ia.Modelo { return modeloPerfeito{c} }); len(e) != 0 {
		t.Fatalf("o harness recusa a resposta perfeita:\n%s", strings.Join(e, "\n"))
	}
}

// casoDaBateria junta os campos dos quatro arquivos: o que não está aqui é erro de digitação, que o json.Unmarshal calaria.
type casoDaBateria struct {
	Conversa, Dominios, Principal, Contem, SemDado, Cadastro []string
	Frase, Dominio, Porque                                   string
	Vazia, Pesquisa, Juridico, Acao                          bool
	Perfeita                                                 json.RawMessage
}

func lerBateria(t *testing.T, arquivo string) []casoDaBateria {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", "classificador", arquivo+".json"))
	if err != nil {
		t.Fatal(err)
	}
	d := json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields()
	var casos []casoDaBateria
	if err := d.Decode(&casos); err != nil {
		t.Fatalf("%s: %v", arquivo, err)
	}
	for i, c := range casos {
		if c.Frase != "" {
			casos[i].Conversa, casos[i].Dominios = []string{c.Frase}, []string{c.Dominio}
		}
	}
	return casos
}

// defeito diz o que está mal escrito no caso: conversa que não acaba na pessoa, área que não existe ou nome que ninguém citou.
func (c casoDaBateria) defeito(t *testing.T, registros bool) string {
	mensagens := casoDeIntencao{Conversa: c.Conversa}.mensagens()
	if len(mensagens)%2 == 0 {
		return "a conversa não termina na pessoa"
	}
	for _, d := range c.Dominios {
		e, _, err := classificar(t.Context(), modeloFixo(`{"dominio":"`+d+`","confianca":0.9}`), mensagens, registros, true)
		if err != nil || e.dominio != d {
			return "o classificador não aceita a área " + d
		}
	}
	for _, p := range c.Principal {
		if !slices.ContainsFunc(areasConsultaveis, func(a areaConsultavel) bool { return a.dominio == p }) {
			return "o coordenador não consulta a área " + p
		}
	}
	for _, n := range c.Cadastro {
		if !strings.Contains(strings.Join(c.Conversa, "\n"), n) {
			return "a conversa não cita " + n
		}
	}
	return ""
}

// soLetras iguala a mesma pergunta escrita com outra caixa, acento ou pontuação.
func soLetras(s string) string {
	return strings.Map(func(r rune) rune {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) {
			return -1
		}
		return unicode.ToLower(r)
	}, norm.NFD.String(s))
}

// O que dá para provar sem o modelo: todo caso é lido inteiro, espera uma área que existe e não repete outro da bateria.
func TestBateriaDoClassificador_CasosBemEscritos(t *testing.T) {
	vistas := map[string]string{}
	for _, arquivo := range []string{"intencao", "internet", "coordenador", "registros"} {
		for _, c := range lerBateria(t, arquivo) {
			if d := c.defeito(t, arquivo == "registros"); d != "" {
				t.Errorf("%s: %q: %s", arquivo, c.Conversa, d)
			}
			chave := soLetras(strings.Join(c.Conversa, " "))
			if outro, tem := vistas[chave]; tem {
				t.Errorf("%s: %q já está em %s", arquivo, c.Conversa, outro)
			}
			vistas[chave] = arquivo
		}
	}
}

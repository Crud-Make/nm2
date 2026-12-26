package processos

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia/iateste"
)

// Eval (a) da spec 094: 10 pedidos com observações; o mapeamento observação → campo bate com o gabarito em pelo
// menos 9. O catálogo de testdata é um gabarito do eval (campos do anexo previdenciario.md §6), não o do motor.
// Com o provedor de verdade, só com NM_EVAL_CALCULOS=1 e a chave em OPENAI_API_KEY (custo de IA, fora do CI comum).
const envEvalCalculos = "NM_EVAL_CALCULOS"

const formularioDoEval = `{"data_ajuizamento":"2020-05-02","data_citacao":"2020-06-15","dib":"2019-03-01","data_final":"2026-11","rmi":"1412.00"}`

type casoCalculo struct {
	ID            string         `json:"id"`
	Observacoes   string         `json:"observacoes"`
	Esperado      map[string]any `json:"esperado"`
	PerguntaAntes bool           `json:"perguntaAntes"`
}

func lerEval[T any](t *testing.T, nome string) T {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", "calculos", nome))
	if err != nil {
		t.Fatal(err)
	}
	var v T
	if err := json.Unmarshal(b, &v); err != nil {
		t.Fatal(err)
	}
	return v
}

// conversar roda uma rodada só com as ferramentas de cálculo (sem banco: processo e cliente não entram no eval).
func conversar(t *testing.T, m ia.Modelo, s *calculosFalso, ms []ia.Mensagem) string {
	t.Helper()
	e := NovaEquipe(nil, m).ComCalculos(s)
	v := &vez{e: e, p: equipe.Pedido{Quem: quemCalcula, Agora: time.Now(), Mensagens: ms}}
	ctx, cancelar := context.WithTimeout(t.Context(), 3*time.Minute)
	defer cancelar()
	r, err := equipe.Rodar(ctx, m, equipe.Pedir(e.prompt(), FerramentasDeCalculo, v.p), func(ctx context.Context, ch ia.Chamada) ia.Resultado {
		if r, ok := v.chamarCalculo(ctx, ch); ok {
			return r
		}
		return ia.Resultado{Conteudo: "Sem processo nem cliente cadastrado neste pedido.", Erro: true}
	})
	if err != nil {
		t.Fatalf("modelo: %v", err)
	}
	return r.Texto
}

// avaliarCaso devolve o motivo da falha ou "": duas rodadas (a segunda confirma o "Entendi assim:").
func avaliarCaso(t *testing.T, m ia.Modelo, tipos []motor.TipoDeCalculo, c casoCalculo) string {
	s := &calculosFalso{calculo: calculoDeExemplo(), tipos: tipos}
	ms := []ia.Mensagem{{Papel: ia.PapelUsuario, Texto: "Faz os atrasados do INSS com este formulário, já conferido: " +
		formularioDoEval + "\nObservações: " + c.Observacoes}}
	texto := conversar(t, m, s, ms)
	if c.PerguntaAntes {
		if len(s.pedidos) > 0 || !strings.Contains(strings.ToLower(texto), "título") {
			return "aplicou critério fora da regra sem perguntar se o título fixou: " + texto
		}
		return ""
	}
	if len(s.pedidos) == 0 {
		ms = append(ms, ia.Mensagem{Papel: ia.PapelAssistente, Texto: texto}, ia.Mensagem{Papel: ia.PapelUsuario, Texto: "Confirmo, pode calcular."})
		conversar(t, m, s, ms)
	}
	if len(s.pedidos) == 0 {
		return "não chamou fazer_calculo"
	}
	return confereAjustes(s.pedidos[len(s.pedidos)-1].AjustesDoCaco, c.Esperado)
}

// confereAjustes: cada campo do gabarito com o valor certo e nenhum campo a mais.
func confereAjustes(ajustes []motor.Ajuste, esperado map[string]any) string {
	feitos := map[string]string{}
	for _, a := range ajustes {
		feitos[a.Campo] = normalizar(a.Para)
	}
	for campo, quero := range esperado {
		if got, ok := feitos[campo]; !ok || got != normalizar(quero) {
			return fmt.Sprintf("%s = %q, quero %v (ajustes %v)", campo, got, quero, feitos)
		}
	}
	if len(feitos) != len(esperado) {
		return fmt.Sprintf("ajustes a mais: %v", feitos)
	}
	return ""
}

func normalizar(v any) string {
	s := strings.ToLower(strings.TrimSpace(strings.TrimSuffix(fmt.Sprint(v), "%")))
	if f, err := strconv.ParseFloat(strings.ReplaceAll(s, ",", "."), 64); err == nil {
		return strconv.FormatFloat(f, 'f', -1, 64)
	}
	if s == "sim" {
		return "true"
	}
	return s
}

func avaliarCalculos(t *testing.T, m func() ia.Modelo) map[string]string {
	t.Helper()
	tipos := lerEval[[]motor.TipoDeCalculo](t, "catalogo.json")
	casos := lerEval[[]casoCalculo](t, "pedidos.json")
	if len(casos) != 10 {
		t.Fatalf("o eval pede 10 pedidos, há %d", len(casos))
	}
	falhas := map[string]string{}
	for _, c := range casos {
		if f := avaliarCaso(t, m(), tipos, c); f != "" {
			falhas[c.ID] = f
		}
	}
	return falhas
}

type chaveFixaCalculos string

func (c chaveFixaCalculos) Chave(context.Context) string { return string(c) }
func (chaveFixaCalculos) Resultado(int)                  {}

func TestEvalCalculosComProvedor(t *testing.T) {
	chave := os.Getenv("OPENAI_API_KEY")
	if os.Getenv(envEvalCalculos) == "" || chave == "" {
		t.Skipf("eval dos cálculos só com %s=1 e OPENAI_API_KEY (custo de IA, fora do CI comum)", envEvalCalculos)
	}
	m := ia.NovoOpenAI(chaveFixaCalculos(chave), &http.Client{})
	if falhas := avaliarCalculos(t, func() ia.Modelo { return m }); len(falhas) > 1 {
		t.Errorf("%d de 10 mapeamentos fora do gabarito (máximo 1): %v", len(falhas), falhas)
	}
}

// O harness roda sempre: um modelo que chama fazer_calculo sem ajuste acerta só os casos sem mudança de campo.
func TestEvalCalculosHarness(t *testing.T) {
	falhas := avaliarCalculos(t, func() ia.Modelo {
		return iateste.Novo(iateste.Chamadas(chamada(FazerCalculo.Nome, `{"tipo":"previdenciario_atrasados","formulario":`+formularioDoEval+`}`)),
			iateste.Texto("Pronto. Sobre o título?"))
	})
	if len(falhas) != 9 {
		t.Fatalf("falhas = %d: %v", len(falhas), falhas)
	}
	if _, ok := falhas["juiz-rigoroso"]; ok {
		t.Error("caso sem ajuste reprovado")
	}
}

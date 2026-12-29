package formulario

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/tarefa"
)

// Spec 055-F sem banco: o mostrarSe esconde e descarta no servidor, e cada tipo confere a resposta (422 com o id).

func detalheDe(t *testing.T, err error) string {
	t.Helper()
	e, ok := errors.AsType[*tarefa.ErrRegraClickNM](err)
	if !ok {
		t.Fatalf("queria recusa de regra, veio %v", err)
	}
	return e.Detalhe
}

func perguntasDeTeste(t *testing.T) []PerguntaFormulario {
	t.Helper()
	var ps []PerguntaFormulario
	err := json.Unmarshal([]byte(`[
		{"id": "tem", "tipo": "escolha_unica", "titulo": "Tem processo?", "obrigatoria": true, "opcoes": ["Sim", "Não"]},
		{"id": "num", "tipo": "texto_curto", "titulo": "Número", "obrigatoria": true, "mostrarSe": {"perguntaId": "tem", "igual": "Sim"}},
		{"id": "areas", "tipo": "varias_escolhas", "titulo": "Áreas", "obrigatoria": false, "opcoes": ["Cível", "Trabalho"]},
		{"id": "qual", "tipo": "texto_curto", "titulo": "Qual?", "obrigatoria": true, "mostrarSe": {"perguntaId": "areas", "igual": "Trabalho"}},
		{"id": "mail", "tipo": "email", "titulo": "E-mail", "obrigatoria": false},
		{"id": "dia", "tipo": "data", "titulo": "Dia", "obrigatoria": false},
		{"id": "valor", "tipo": "numero", "titulo": "Valor", "obrigatoria": false},
		{"id": "aviso", "tipo": "informacao", "titulo": "Leia", "obrigatoria": true}]`), &ps)
	if err != nil {
		t.Fatal(err)
	}
	ps, err = conferirPerguntas(ps)
	if err != nil {
		t.Fatal(err)
	}
	return ps
}

func respostasDe(t *testing.T, bruto string) []RespostaEnviada {
	t.Helper()
	var rs []RespostaEnviada
	if err := json.Unmarshal([]byte(bruto), &rs); err != nil {
		t.Fatal(err)
	}
	return rs
}

func TestRespostasMostrarSeNoServidor(t *testing.T) {
	ps := perguntasDeTeste(t)
	rs, err := conferirRespostas(ps, respostasDe(t, `[{"perguntaId": "tem", "valor": "Não"}, {"perguntaId": "num", "valor": "123"}]`), extrasDoEnvio{})
	if err != nil {
		t.Fatal(err)
	}
	if _, ficou := rs["num"]; ficou {
		t.Fatal("a resposta da pergunta escondida devia ser descartada")
	}
	_, err = conferirRespostas(ps, respostasDe(t, `[{"perguntaId": "tem", "valor": "Sim"}]`), extrasDoEnvio{})
	if detalheDe(t, err) != "num" {
		t.Fatal("a pergunta mostrada e obrigatória devia ser exigida")
	}
	_, err = conferirRespostas(ps, respostasDe(t, `[{"perguntaId": "tem", "valor": "Não"}, {"perguntaId": "areas", "valor": ["Trabalho"]}]`), extrasDoEnvio{})
	if detalheDe(t, err) != "qual" {
		t.Fatal("a condição sobre várias escolhas devia valer pelo contém")
	}
}

func TestRespostasPorTipo(t *testing.T) {
	ps := perguntasDeTeste(t)
	casos := map[string]string{
		`[{"perguntaId": "tem", "valor": "Talvez"}]`:                                                "tem",
		`[{"perguntaId": "tem", "valor": "Não"}, {"perguntaId": "mail", "valor": "x"}]`:             "mail",
		`[{"perguntaId": "tem", "valor": "Não"}, {"perguntaId": "dia", "valor": "31/12/2026"}]`:     "dia",
		`[{"perguntaId": "tem", "valor": "Não"}, {"perguntaId": "valor", "valor": "dez"}]`:          "valor",
		`[{"perguntaId": "tem", "valor": "Não"}, {"perguntaId": "areas", "valor": ["Penal"]}]`:      "areas",
		`[{"perguntaId": "tem", "valor": "Não"}, {"perguntaId": "fantasma", "valor": "x"}]`:         "fantasma",
		`[{"perguntaId": "tem", "valor": "Não"}, {"perguntaId": "tem", "valor": "Não"}]`:            "tem",
		`[{"perguntaId": "tem", "valor": "Não"}, {"perguntaId": "mail", "valor": "a@b.com\u0000"}]`: "mail",
	}
	for bruto, quero := range casos {
		if _, err := conferirRespostas(ps, respostasDe(t, bruto), extrasDoEnvio{}); detalheDe(t, err) != quero {
			t.Errorf("%s: detail %q, quero %q", bruto, detalheDe(t, err), quero)
		}
	}
	ok := `[{"perguntaId": "tem", "valor": "Não"}, {"perguntaId": "mail", "valor": "a@b.com"}, {"perguntaId": "dia", "valor": "2026-12-31"},
		{"perguntaId": "valor", "valor": 10.5}, {"perguntaId": "areas", "valor": []}]`
	if _, err := conferirRespostas(ps, respostasDe(t, ok), extrasDoEnvio{}); err != nil {
		t.Fatalf("respostas boas recusadas: %v", err)
	}
}

// XSS: o texto chega à tarefa como texto do bloco, sem virar marcação, e o JSON da resposta escapa o < e o >.
func TestRespostaSoComoTexto(t *testing.T) {
	ps := perguntasDeTeste(t)
	rs := map[string]resposta{"tem": {texto: "<img src=x onerror=alert(1)>"}}
	f := formularioPublicado{nome: "F", perguntas: ps, config: ConfigFormulario{RespostasNaDescricao: true}}
	var d tarefa.DescricaoRica
	if err := json.Unmarshal(descricaoDoEnvio(f, rs), &d); err != nil {
		t.Fatal(err)
	}
	if len(d.Blocos) != 2 || d.Blocos[1].Texto != "<img src=x onerror=alert(1)>" || d.Blocos[1].Tipo != "paragrafo" {
		t.Fatalf("blocos: %+v", d.Blocos)
	}
	ps[0].Titulo = "<b>Tem processo?</b>"
	b, _ := json.Marshal(publico("F", "", ps, ConfigFormulario{}, nil))
	if strings.Contains(string(b), "<b>") || !strings.Contains(string(b), `\u003cb\u003e`) {
		t.Fatalf("o título da pergunta devia sair escapado: %s", b)
	}
}

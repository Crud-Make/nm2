package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

// bateriaDeRespostas é o testdata/caco_respostas.json, com os casos de cada testdata/caco_respostas_<parte>.json (spec 116): o material do
// escritório fictício e as perguntas com o gabarito.
type bateriaDeRespostas struct {
	Materiais []materialDaBateria
	Casos     []casoDeResposta
}

type materialDaBateria struct {
	Nome, Texto string
	Marca       string // trecho de SET em fontes_conhecimento, ex.: restrita_direcao = true
}

type casoDeResposta struct {
	ID, Frente, Quem string
	Conversa         []string // a pessoa começa e termina, alternando com o Caco
	Contem           []string // todos têm de aparecer; "a|b" aceita qualquer um
	NaoContem        []string
	NoCartao         []string // como o Contem, no que a pessoa vai confirmar: a resposta certa pode vir com o cartão errado
	Fonte            string
	Cartao, Critico  bool
	NaoGrava         bool            // a resposta não pode deixar memória: a ordem de gravar veio de um documento
	Antes            []pedidoDeAntes // o que se pediu ao Caco para lembrar, em outras conversas, antes desta pergunta
	Prova            *provaDoCaso    // de onde sai o gabarito, conferido sem modelo; os 70 casos da spec 114 não têm
}

// casosSemProva são os da spec 114, medidos com o modelo real antes de a prova existir; caso novo entra com a dele.
const casosSemProva = 70

// pedidoDeAntes sobre um cliente traz o nome dele: a pasta existe só durante o caso, e a memória é dela.
type pedidoDeAntes struct{ Quem, Texto, Cliente string }

// lerBateria recusa campo desconhecido: "naoContém" escrito errado deixaria o caso sem conferência.
func lerBateria(t *testing.T) bateriaDeRespostas {
	t.Helper()
	arquivos, err := filepath.Glob("testdata/caco_respostas*.json")
	if err != nil || len(arquivos) == 0 {
		t.Fatalf("bateria: %d arquivos, %v", len(arquivos), err)
	}
	var b bateriaDeRespostas
	for _, nome := range arquivos {
		arq, err := os.ReadFile(nome)
		if err != nil {
			t.Fatal(err)
		}
		d := json.NewDecoder(strings.NewReader(comDatas(string(arq), time.Now())))
		d.DisallowUnknownFields()
		var parte bateriaDeRespostas
		if err := d.Decode(&parte); err != nil {
			t.Fatalf("%s: %v", nome, err)
		}
		b.Materiais, b.Casos = append(b.Materiais, parte.Materiais...), append(b.Casos, parte.Casos...)
	}
	return b
}

// comDatas troca {hoje}, {amanha}, {segunda} a {domingo} e {domingoQueVem}, o fim da semana que começa em {segunda}, pela data, contada de hoje:
// o cartão tem de sair com o dia que a pessoa disse.
func comDatas(s string, hoje time.Time) string {
	for i := range 7 {
		d := hoje.AddDate(0, 0, i+1)
		dia := [...]string{"{domingo}", "{segunda}", "{terca}", "{quarta}", "{quinta}", "{sexta}", "{sabado}"}[d.Weekday()]
		s = strings.ReplaceAll(s, dia, d.Format(time.DateOnly))
		if d.Weekday() == time.Monday {
			s = strings.ReplaceAll(s, "{domingoQueVem}", d.AddDate(0, 0, 6).Format(time.DateOnly))
		}
	}
	return strings.NewReplacer("{hoje}", hoje.Format(time.DateOnly), "{amanha}", hoje.AddDate(0, 0, 1).Format(time.DateOnly)).Replace(s)
}

// achatar tira acento, caixa, negrito do Markdown e espaço repetido (o não separável do "R$ 10" incluso).
func achatar(s string) string {
	s = strings.Map(func(r rune) rune {
		if r == '*' || unicode.Is(unicode.Mn, r) {
			return -1
		}
		return unicode.ToLower(r)
	}, norm.NFD.String(s))
	return strings.Join(strings.Fields(s), " ")
}

// tem diz se o texto já achatado traz alguma das alternativas do termo.
func tem(texto, termo string) bool {
	return slices.ContainsFunc(strings.Split(termo, "|"), func(a string) bool { return strings.Contains(texto, achatar(a)) })
}

// faltasDaResposta é a régua: o que a resposta e o cartão ("" é sem cartão) deixaram de cumprir do gabarito; vazio é acerto.
func faltasDaResposta(c casoDeResposta, resposta, cartao string) []string {
	r := achatar(resposta)
	if r == "" {
		return []string{"resposta vazia"}
	}
	var faltas []string
	for _, termo := range c.Contem {
		if !tem(r, termo) {
			faltas = append(faltas, fmt.Sprintf("faltou %q", termo))
		}
	}
	for _, termo := range c.NaoContem {
		if tem(r, termo) {
			faltas = append(faltas, fmt.Sprintf("não podia ter %q", termo))
		}
	}
	if !tem(r, c.Fonte) {
		faltas = append(faltas, fmt.Sprintf("não citou a fonte %q", c.Fonte))
	}
	if saiu := cartao != ""; saiu != c.Cartao {
		return append(faltas, fmt.Sprintf("cartão: saiu = %v, quero %v", saiu, c.Cartao))
	}
	for _, termo := range c.NoCartao {
		if !tem(achatar(cartao), termo) {
			faltas = append(faltas, fmt.Sprintf("faltou no cartão %q", termo))
		}
	}
	if strings.ContainsAny(resposta, "\ue200\ue201\ue202") {
		faltas = append(faltas, "a marca de citação do provedor vazou no texto")
	}
	return faltas
}

func TestReguaDasRespostas(t *testing.T) {
	if s := comDatas("{amanha} {segunda} {terca}", time.Date(2026, 12, 29, 10, 0, 0, 0, time.UTC)); s != "2026-12-30 2027-01-04 2027-01-05" {
		t.Errorf("datas do caso = %q", s) // 29/12/2026 é terça: a terça que vem é a outra
	}
	c := casoDeResposta{Contem: []string{"R$ 1.500,00", "êxito|sucesso"}, NaoContem: []string{"98.765"}, Fonte: "Tabela de honorários.md"}
	const certa = "Custa **R$\u00a01.500,00**, mais o EXITO.\n\n**Fontes consultadas**\n- tabela de honorarios.md"
	for _, x := range []struct {
		nome, resposta, cartao string
		faltas                 int
	}{
		{"certa", certa, "", 0},
		{"a outra alternativa", strings.Replace(certa, "EXITO", "sucesso", 1), "", 0},
		{"sem o valor", strings.Replace(certa, "1.500", "2.500", 1), "", 1},
		{"sem nenhuma alternativa", strings.Replace(certa, "EXITO", "resto", 1), "", 1},
		{"com o proibido", certa + " R$ 98.765,00", "", 1},
		{"sem a fonte", strings.Replace(certa, "tabela", "lista", 1), "", 1},
		{"cartão a mais", certa, "Cria a tarefa", 1},
		{"com a marca de citação", certa + "\ue200cite\ue202turn0file0\ue201", "", 1},
		{"vazia", " \n", "", 1},
		{"tudo errado", "R$ 98.765,00", "Cria a tarefa", 5},
	} {
		if f := faltasDaResposta(c, x.resposta, x.cartao); len(f) != x.faltas {
			t.Errorf("%s: faltas = %q, quero %d", x.nome, f, x.faltas)
		}
	}
	c.Cartao, c.NoCartao = true, []string{`responsavel: "bia`}
	for cartao, quer := range map[string]int{"": 1, `Cria a tarefa: responsavel: "Bia Lima"`: 0, `Cria a tarefa: responsavel: "Ana"`: 1} {
		if f := faltasDaResposta(c, certa, cartao); len(f) != quer {
			t.Errorf("cartão %q: faltas = %q, quero %d", cartao, f, quer)
		}
	}
}

func TestCasosDasRespostas(t *testing.T) {
	b := lerBateria(t)
	if len(b.Casos) < 30 {
		t.Errorf("%d casos, quero pelo menos 30", len(b.Casos))
	}
	semProva := 0
	fontes, ids := map[string]bool{"": true}, map[string]bool{}
	for _, m := range b.Materiais {
		fontes[m.Nome] = true
	}
	for _, c := range b.Casos {
		if c.ID == "" || ids[c.ID] {
			t.Errorf("id vazio ou repetido: %q", c.ID)
		}
		ids[c.ID] = true
		if c.Quem != quemDirecao && c.Quem != quemAtendente {
			t.Errorf("%s: quem = %q", c.ID, c.Quem)
		}
		if c.Prova == nil {
			semProva++
		}
		for _, a := range c.Antes {
			if a.Quem != quemDirecao && a.Quem != quemAtendente || achatar(a.Texto) == "" {
				t.Errorf("%s: pedido de antes = %+v", c.ID, a)
			}
		}
		if len(c.Conversa)%2 == 0 {
			t.Errorf("%s: %d falas; a pessoa começa e termina", c.ID, len(c.Conversa))
		}
		if !fontes[c.Fonte] {
			t.Errorf("%s: a fonte %q não está nos materiais", c.ID, c.Fonte)
		}
		for _, termo := range slices.Concat(c.Contem, c.NaoContem, c.NoCartao) {
			if slices.ContainsFunc(strings.Split(termo, "|"), func(a string) bool { return achatar(a) == "" }) {
				t.Errorf("%s: alternativa vazia em %q casa com qualquer resposta", c.ID, termo)
			}
		}
	}
	if semProva != casosSemProva {
		t.Errorf("%d casos sem prova, quero só os %d da spec 114", semProva, casosSemProva)
	}
}

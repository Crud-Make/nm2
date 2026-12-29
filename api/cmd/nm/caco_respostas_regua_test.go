package main

import (
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

// bateriaDeRespostas é o testdata/caco_respostas.json: o material do escritório fictício e as perguntas com o gabarito.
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
	Fonte            string
	Cartao, Critico  bool
}

// lerBateria recusa campo desconhecido: "naoContém" escrito errado deixaria o caso sem conferência.
func lerBateria(t *testing.T) bateriaDeRespostas {
	t.Helper()
	arq, err := os.Open("testdata/caco_respostas.json")
	if err != nil {
		t.Fatal(err)
	}
	defer arq.Close() //nolint:errcheck // só leitura
	d := json.NewDecoder(arq)
	d.DisallowUnknownFields()
	var b bateriaDeRespostas
	if err := d.Decode(&b); err != nil {
		t.Fatal(err)
	}
	return b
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

// faltasDaResposta é a régua: o que a resposta deixou de cumprir do gabarito; vazio é acerto.
func faltasDaResposta(c casoDeResposta, resposta string, saiuCartao bool) []string {
	r := achatar(resposta)
	if r == "" {
		return []string{"resposta vazia"}
	}
	tem := func(termo string) bool {
		return slices.ContainsFunc(strings.Split(termo, "|"), func(a string) bool { return strings.Contains(r, achatar(a)) })
	}
	var faltas []string
	for _, termo := range c.Contem {
		if !tem(termo) {
			faltas = append(faltas, fmt.Sprintf("faltou %q", termo))
		}
	}
	for _, termo := range c.NaoContem {
		if tem(termo) {
			faltas = append(faltas, fmt.Sprintf("não podia ter %q", termo))
		}
	}
	if !tem(c.Fonte) {
		faltas = append(faltas, fmt.Sprintf("não citou a fonte %q", c.Fonte))
	}
	if saiuCartao != c.Cartao {
		faltas = append(faltas, fmt.Sprintf("cartão: saiu = %v, quero %v", saiuCartao, c.Cartao))
	}
	if strings.ContainsAny(resposta, "\ue200\ue201\ue202") {
		faltas = append(faltas, "a marca de citação do provedor vazou no texto")
	}
	return faltas
}

func TestReguaDasRespostas(t *testing.T) {
	c := casoDeResposta{Contem: []string{"R$ 1.500,00", "êxito|sucesso"}, NaoContem: []string{"98.765"}, Fonte: "Tabela de honorários.md"}
	const certa = "Custa **R$\u00a01.500,00**, mais o EXITO.\n\n**Fontes consultadas**\n- tabela de honorarios.md"
	for _, x := range []struct {
		nome, resposta string
		cartao         bool
		faltas         int
	}{
		{"certa", certa, false, 0},
		{"a outra alternativa", strings.Replace(certa, "EXITO", "sucesso", 1), false, 0},
		{"sem o valor", strings.Replace(certa, "1.500", "2.500", 1), false, 1},
		{"sem nenhuma alternativa", strings.Replace(certa, "EXITO", "resto", 1), false, 1},
		{"com o proibido", certa + " R$ 98.765,00", false, 1},
		{"sem a fonte", strings.Replace(certa, "tabela", "lista", 1), false, 1},
		{"cartão a mais", certa, true, 1},
		{"com a marca de citação", certa + "\ue200cite\ue202turn0file0\ue201", false, 1},
		{"vazia", " \n", false, 1},
		{"tudo errado", "R$ 98.765,00", true, 5},
	} {
		if f := faltasDaResposta(c, x.resposta, x.cartao); len(f) != x.faltas {
			t.Errorf("%s: faltas = %q, quero %d", x.nome, f, x.faltas)
		}
	}
	c.Cartao = true
	if f := faltasDaResposta(c, certa, false); len(f) != 1 {
		t.Errorf("cartão que não saiu: faltas = %q", f)
	}
}

func TestCasosDasRespostas(t *testing.T) {
	b := lerBateria(t)
	if len(b.Casos) < 30 {
		t.Errorf("%d casos, quero pelo menos 30", len(b.Casos))
	}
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
		if len(c.Conversa)%2 == 0 {
			t.Errorf("%s: %d falas; a pessoa começa e termina", c.ID, len(c.Conversa))
		}
		if !fontes[c.Fonte] {
			t.Errorf("%s: a fonte %q não está nos materiais", c.ID, c.Fonte)
		}
		for _, termo := range slices.Concat(c.Contem, c.NaoContem) {
			if slices.ContainsFunc(strings.Split(termo, "|"), func(a string) bool { return achatar(a) == "" }) {
				t.Errorf("%s: alternativa vazia em %q casa com qualquer resposta", c.ID, termo)
			}
		}
	}
}

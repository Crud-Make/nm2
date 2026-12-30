package minutas

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"slices"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia/iateste"
)

// cadastroDoTeste são clientes, contatos, partes e equipe fictícios.
var cadastroDoTeste = []string{"Maria Aparecida Souza", "Quitéria Quixaba", "Maria da Penha", "João Pessoa Filho", "Adeilton Prado INSS", "João Aposentadoria",
	"INSS", "Banco do Brasil", "Justiça", "Vida", "Hospital Aristides Maltez", "Varejo Azul Ltda", "São Paulo", "Porto Seguro"}

func lendo(nomes []string, err error) NomesComPalavra {
	return func(context.Context, pgtype.UUID, []string) ([]string, error) { return nomes, err }
}

// Spec 115, item 12b: o nome cadastrado sai da pergunta em qualquer caixa, e o que não é nome de gente fica.
func TestTarjaDaPergunta_NomeCadastradoEmQualquerCaixa(t *testing.T) {
	for _, c := range []struct{ pergunta, sai string }{
		{"maria aparecida souza quer bpc", "[NOME_0001] quer bpc"},
		{"MARIA APARECIDA SOUZA quer BPC", "[NOME_0001] quer BPC"},
		{"bpc da quiteria quixaba, prazo", "bpc da [NOME_0001], prazo"},
		{"maria souza quer bpc", "[NOME_0001] quer bpc"},
		{"adeilton prado inss negou", "[NOME_0001] inss negou"},
		{"maria da penha apanhou, cabe a lei maria da penha?", "[NOME_0001] apanhou, cabe a lei maria da penha?"},

		{"lei maria da penha", "lei maria da penha"},
		{"lei 11.340/2006 (maria da penha) medida protetiva", "lei 11.340/2006 (maria da penha) medida protetiva"},
		{"inss e banco do brasil na justiça, revisão da vida toda", "inss e banco do brasil na justiça, revisão da vida toda"},
		{"concurso da prefeitura de joão pessoa", "concurso da prefeitura de joão pessoa"},
		{"aposentadoria do joão", "aposentadoria do joão"},
		{"hospital aristides maltez cirurgia", "hospital aristides maltez cirurgia"},
		{"salário mínimo de são paulo e porto seguro", "salário mínimo de são paulo e porto seguro"},
		{"execução contra varejo azul", "execução contra varejo azul"},
	} {
		tarja := TarjaDaPergunta(t.Context(), lendo(cadastroDoTeste, nil), pgtype.UUID{}, c.pergunta)
		saiu := tarja.Tarjar(c.pergunta)
		if saiu != c.sai {
			t.Errorf("%q saiu %q, quer %q", c.pergunta, saiu, c.sai)
		}
		if volta := tarja.Devolver(saiu); volta != c.pergunta {
			t.Errorf("%q voltou %q", c.pergunta, volta)
		}
	}
}

// Sem ler os nomes, a pergunta segue com a tarja de sempre, e o log não traz o texto.
func TestTarjaDaPergunta_FalhaAoLerOsNomesNaoParaAPergunta(t *testing.T) {
	var log bytes.Buffer
	antes := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(&log, nil)))
	t.Cleanup(func() { slog.SetDefault(antes) })
	pergunta := "quiteria quixaba, CPF 529.982.247-25"
	saiu := TarjaDaPergunta(t.Context(), lendo(nil, errors.New("banco fora do ar")), pgtype.UUID{}, pergunta).Tarjar(pergunta)
	if saiu != "quiteria quixaba, CPF [CPF_0001]" {
		t.Errorf("saiu %q", saiu)
	}
	if s := log.String(); !strings.Contains(s, "nomes do escritório não lidos") || strings.Contains(s, "quixaba") {
		t.Errorf("log = %s", s)
	}
}

func TestTermoDoRegistro(t *testing.T) {
	for _, c := range []struct{ termo, fica string }{
		{"maria aparecida souza aposentadoria rural prazo", "[nome] aposentadoria rural prazo"},
		{"aposentadoria rural da QUITERIA QUIXABA prazo", "aposentadoria rural da [nome] prazo"},
		{"aposentadoria rural do adeilton", "aposentadoria rural do [nome]"},
		{"prazo do recurso de Ana Lima, CPF 529.982.247-25", "prazo do recurso de [nome], CPF [CPF_0001]"},
		{"andamento julgamento 1234567-89.2024.8.05.0001", "andamento julgamento [número]"},
		{`site:stj.jus.br "prescrição intercorrente" REsp 1.340.553`, `site:stj.jus.br "prescrição intercorrente" REsp 1.340.553`},
		{"resumo da notícia https://exemplo.com/quiteria/caso?nome=quixaba", "resumo da notícia exemplo.com"},
		{"lei maria da penha", "lei maria da penha"},
		{"lei 11.340 maria da penha medida protetiva", "lei 11.340 maria da penha medida protetiva"},
		{"banco do brasil consignado fraude INSS", "banco do brasil consignado fraude INSS"},
		{"revisão da vida toda na justiça federal", "revisão da vida toda na justiça federal"},

		{"maria aparecida souza processo", TermoComDado},
		{"quiteria quixaba", TermoComDado},
		{"Quitéria Quixaba CPF 529.982.247-25", TermoComDado},
	} {
		if fica := TermoDoRegistro(c.termo, cadastroDoTeste); fica != c.fica {
			t.Errorf("%q ficou %q, quer %q", c.termo, fica, c.fica)
		}
	}
	longo := strings.Repeat("a cliente quiteria quixaba trabalhou na roça e pede aposentadoria rural ", 4)
	if fica := TermoDoRegistro(longo, cadastroDoTeste); strings.Contains(fica, "quixaba") || len([]rune(fica)) > maxRunasTema {
		t.Errorf("termo longo ficou %q", fica)
	}
}

// As três buscas do MinutoNM em que se digita: o nome em minúscula não chega ao modelo e volta na resposta.
func TestBuscasDoMinutoNM_NomeEmMinusculaNaoSai(t *testing.T) {
	const pergunta = "quiteria quixaba precisa de dupilumabe"
	julgado := `[{"tribunal":"STJ","numero":"REsp 1","ementa":"Caso de [NOME_0001].","link":"https://www.stj.jus.br/1"}]`
	for nome, nomes := range map[string]NomesComPalavra{"com os nomes": lendo(cadastroDoTeste, nil), "outro escritório": lendo(nil, nil), "falhou": lendo(nil, errors.New("banco"))} {
		falso := iateste.Novo(iateste.Texto("Nota sobre [NOME_0001]."), iateste.Texto(julgado))
		m := &Modulo{modelo: falso, buscas: BuscasPesquisa{Nomes: nomes}}
		nota, err := m.BuscarNatJus(t.Context(), Quem{}, pergunta)
		if err != nil {
			t.Fatal(nome, err)
		}
		js, err := m.BuscarJurisprudencia(t.Context(), Quem{}, BuscaJuris{Tema: pergunta}, Gasto{})
		if err != nil || len(js) != 1 {
			t.Fatal(nome, js, err)
		}
		tarjou := nome == "com os nomes"
		if saiu := falso.Pedidos(); slices.ContainsFunc(saiu, func(p ia.Pedido) bool {
			return strings.Contains(p.Mensagens[0].Texto, "quixaba") == tarjou || !strings.Contains(p.Mensagens[0].Texto, "precisa de dupilumabe")
		}) {
			t.Errorf("%s: o modelo recebeu %+v", nome, saiu)
		}
		if voltou := strings.Contains(nota.Resumo, "quiteria quixaba") && strings.Contains(js[0].Ementa, "quiteria quixaba"); voltou != tarjou {
			t.Errorf("%s: a resposta trouxe %q e %q", nome, nota.Resumo, js[0].Ementa)
		}
	}
}

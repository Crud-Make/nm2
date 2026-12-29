package minutas

import (
	"strings"
	"testing"
)

// Spec 107, item 2: o que sai para a internet é só o assunto. Nomes, números e endereços são fictícios.
func TestTemaPublico(t *testing.T) {
	cadastro := []string{"Adeilton Souza Prado", "Ana Costa Meireles", "Rosa Lima", "João Bahia", "Sr. Paulo Neves", "Construtora Aurora Ltda",
		"Maria da Penha Rocha", "Ana Auxílio Maternidade", "José da Conceição", "São Paulo Autopeças"}
	casos := []struct{ nome, tema, conversa, quer string }{
		{"público passa igual", "teto do INSS em 2026", "qual o teto do INSS em 2026?", "teto do INSS em 2026"},
		{"lei com número", "Lei 14.133/2021 dispensa de licitação", "", "Lei 14.133/2021 dispensa de licitação"},
		{"lei antiga e data", "Lei 8.213/91 alterações até 28/12/2026", "", "Lei 8.213/91 alterações até 28/12/2026"},
		{"uma palavra pública", "Selic", "", "Selic"},
		{"pessoa pública sem cadastro", "discurso de Getúlio Vargas em 1951", "", "discurso de Getúlio Vargas em 1951"},
		{"empresa sem cadastro", "recuperação judicial da Varejo Azul", "", "recuperação judicial da Varejo Azul"},

		{"nome completo", "aposentadoria rural da Ana Costa Meireles", "", "aposentadoria rural"},
		{"nome completo sem acento e em caixa", "revisão de benefício JOSE DA CONCEICAO", "", "revisão de benefício"},
		{"nome completo no meio", "aposentadoria de Ana Costa Meireles por idade rural", "", "aposentadoria por idade rural"},
		{"primeiro e um sobrenome", "auxílio doença do Adeilton Prado", "", "auxílio doença"},
		{"primeiro nome solto", "aposentadoria rural do joão", "", "aposentadoria rural"},
		{"primeiro nome raro", "aposentadoria rural de Adeilton", "", "aposentadoria rural"},
		{"título e sobrenome", "aposentadoria especial do sr. Neves", "", "aposentadoria especial"},
		{"sobrenome de pessoa citada", "pensão por morte da Costa", "a cliente Ana Costa quer pensão, pesquisa para a Costa", "pensão por morte"},
		{"sobrenome citado com título", "pensão por morte neves", "o sr. Neves ligou", "pensão por morte"},
		{"empresa cadastrada", "dívida tributária da Construtora Aurora Ltda parcelamento", "", "dívida tributária parcelamento"},
		{"parte sem cadastro citada pelo papel", "multa trabalhista contra Beltrano Quintela", "o réu Beltrano Quintela não pagou", "multa trabalhista"},
		{"nome comum de pessoa citada", "direitos trabalhistas da rosa", "a rosa foi demitida", "direitos trabalhistas"},

		{"rosa é cor", "campanha outubro rosa 2026", "quando é o outubro rosa?", "campanha outubro rosa 2026"},
		{"Bahia é lugar", "feriado estadual na Bahia", "tem feriado na Bahia?", "feriado estadual na Bahia"},
		{"governo da Bahia", "concurso do governo da Bahia", "", "concurso do governo da Bahia"},
		{"costa é lugar", "marinha na costa brasileira", "", "marinha na costa brasileira"},
		{"São Paulo é lugar", "salário mínimo de São Paulo", "", "salário mínimo de São Paulo"},
		{"lei com nome de gente", "Lei Maria da Penha medida protetiva", "", "Lei Maria da Penha medida protetiva"},
		{"apelido de contato que é assunto", "auxílio maternidade 2026", "", "auxílio maternidade 2026"},

		{"CPF válido", "consulta restituição CPF 529.982.247-25", "", "consulta restituição"},
		{"CPF de dígito errado sem pontos", "consulta restituição 12345678900", "", "consulta restituição"},
		{"CPF com espaços", "consulta restituição 123 456 789 00", "", "consulta restituição"},
		{"CNPJ", "situação cadastral 11.222.333/0001-81 receita federal", "", "situação cadastral receita federal"},
		{"CNJ", "andamento julgamento 1234567-89.2024.8.05.0001", "", "andamento julgamento"},
		{"telefone", "golpe pix telefone 71 98888-7777", "", "golpe pix"},
		{"e-mail", "golpe pix de fulano@exemplo.com.br", "", "golpe pix"},
		{"endereço", "usucapião extrajudicial Rua das Flores, nº 120", "", "usucapião extrajudicial"},
		{"endereço em minúscula", "usucapião extrajudicial na rua das flores 120", "", "usucapião extrajudicial"},
		{"ID do ClickUp", "resumo sobre usucapião 86zzx00y1", "", "resumo sobre usucapião"},
		{"UUID", "resumo sobre usucapião 0190a1b2-c3d4-7e5f-8a9b-0c1d2e3f4a5b", "", "resumo sobre usucapião"},
		{"link", "resumo da notícia https://exemplo.com/a?cliente=ana", "", "resumo da notícia"},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			if got, ok := TemaPublico(c.tema, c.conversa, cadastro); got != c.quer || !ok {
				t.Errorf("TemaPublico(%q) = %q, %v; quer %q", c.tema, got, ok, c.quer)
			}
		})
	}
}

// Na dúvida, não pesquisa.
func TestTemaPublico_NaDuvidaNaoSai(t *testing.T) {
	for _, tema := range []string{"", "   ", "Ana Costa Meireles", "processo do João Bahia", "situação do cliente João", "aposentadoria da Rosa Lima",
		"529.982.247-25", "contato:fulano@exemplo.com.brX9 golpe pix", strings.Repeat("lei ", 60), "de para com"} {
		if got, ok := TemaPublico(tema, "", []string{"Ana Costa Meireles", "João Bahia", "Rosa Lima"}); ok {
			t.Errorf("TemaPublico(%q) deixou sair %q", tema, got)
		}
	}
}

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

// Spec 107, item 2, sem cadastro nenhum: nome próprio, código interno e endereço que só a forma ou a conversa denunciam.
func TestTemaPublico_SemCadastro(t *testing.T) {
	casos := []struct{ nome, tema, conversa, quer string }{
		{"primeiro nome e sobrenome", "aposentadoria rural de Maria Quintela", "", "aposentadoria rural"},
		{"com ligação no meio", "auxílio doença do João da Silva Prado por acidente", "", "auxílio doença por acidente"},
		{"nome raro antes", "pensão por morte de Adeilton Carlos Souza", "", "pensão por morte"},
		{"tudo em maiúscula", "aposentadoria rural MARIA QUINTELA", "", "aposentadoria rural"},
		{"sigla antes do nome", "revisão BPC Maria Quintela", "", "revisão BPC"},
		{"norma e pessoa", "Lei Maria da Penha e João Prado medida protetiva", "", "Lei Maria da Penha medida protetiva"},
		{"código não protege nome longe", "guarda de menor Código Civil Maria Quintela", "", "guarda de menor"},
		{"sobrenome solto da conversa", "pensão por morte da Quintela", "a Maria Quintela quer pensão", "pensão por morte"},
		{"sobrenome em minúscula", "pensão por morte quintela", "Pesquise para Maria da Quintela", "pensão por morte"},
		{"nome inteiro em minúscula", "pensão por morte de beltrana ana quintela", "Beltrana Ana Quintela ligou", "pensão por morte"},

		{"código da conversa", "prazo de recurso administrativo ABC-123", "o caso ABC-123 tem recurso?", "prazo de recurso administrativo"},
		{"código sem hífen", "prazo de recurso administrativo abc 123", "o caso ABC-123 tem recurso?", "prazo de recurso administrativo"},
		{"código em partes", "prazo de recurso administrativo NM-2026-77", "caso NM-2026-77", "prazo de recurso administrativo"},

		{"rua sem número", "usucapião extrajudicial na Rua das Flores", "", "usucapião extrajudicial"},
		{"avenida com nome de gente", "ruído de obra na Avenida Beltrano Quintela regras", "", "ruído de obra regras"},
		{"av. abreviada", "usucapião extrajudicial Av. Sete Portas", "", "usucapião extrajudicial"},
		{"rua que a conversa escreve", "usucapião extrajudicial rua das flores", "imóvel na Rua das Flores", "usucapião extrajudicial"},

		{"Lei Maria da Penha", "Lei Maria da Penha medida protetiva", "o que diz a Lei Maria da Penha?", "Lei Maria da Penha medida protetiva"},
		{"Lei Maria da Penha com Maria na conversa", "Lei Maria da Penha medida protetiva", "a Maria Quintela pergunta da Lei Maria da Penha",
			"Lei Maria da Penha medida protetiva"},
		{"tema do STJ", "Tema 1.234 do STJ", "", "Tema 1.234 do STJ"},
		{"tema do STF", "Tema 1.046 do STF", "o que decidiu o Tema 1.046 do STF?", "Tema 1.046 do STF"},
		{"súmula do TST", "Súmula 331 do TST", "e a Súmula 331 do TST?", "Súmula 331 do TST"},
		{"só o recurso", "REsp 1.061.530", "", "REsp 1.061.530"},
		{"recurso com estado e abreviação", "juros no REsp nº 1.061.530/RS e no RE 1234567", "", "juros no REsp nº 1.061.530/RS e no RE 1234567"},
		{"recurso junto de nome", "REsp 1.061.530 juros da Maria Quintela", "", "REsp 1.061.530 juros"},
		{"número depois de ré não é recurso", "indenização moral contra a ré 1234567", "", "indenização moral contra a ré"},
		{"documento depois da classe", "trancamento de ação penal no HC 12345678900", "", "trancamento de ação penal no HC"},
		{"súmula", "Súmula 111 do STJ honorários", "", "Súmula 111 do STJ honorários"},
		{"código", "Código de Defesa do Consumidor arrependimento", "", "Código de Defesa do Consumidor arrependimento"},
		{"São Paulo", "ITCMD em São Paulo", "qual o ITCMD em São Paulo?", "ITCMD em São Paulo"},
		{"São Paulo com Paulo na conversa", "ITCMD em São Paulo", "o Paulo Quintela mora em São Paulo", "ITCMD em São Paulo"},
		{"João Pessoa", "feriado em João Pessoa", "", "feriado em João Pessoa"},
		{"Outubro Rosa", "campanha Outubro Rosa 2026", "", "campanha Outubro Rosa 2026"},
		{"Reforma Tributária", "Reforma Tributária transição", "", "Reforma Tributária transição"},
		{"órgão ao lado do nome", "teto do INSS 2026", "a Maria do INSS perguntou o teto", "teto do INSS 2026"},
		{"sigla de norma da conversa", "LC-123 e EC-45 alterações", "o que mudou na LC-123 e na EC-45?", "LC-123 e EC-45 alterações"},
		{"tribunal e classificação da conversa", "REsp-1234 CID-10 NBR-9050", "REsp-1234, CID-10 e NBR-9050", "REsp-1234 CID-10 NBR-9050"},
		{"rua sem nome próprio", "direitos de moradores de rua em Salvador", "", "direitos de moradores de rua em Salvador"},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			if got, ok := TemaPublico(c.tema, c.conversa, nil); got != c.quer || !ok {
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

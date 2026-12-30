package minutas

import (
	"maps"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"
)

// Conversas de escritório com nome de gente e palavra comum em maiúscula (spec 115, item 7). Tudo fictício.
var conversasLongas = []string{
	"Crie uma tarefa para a Ana Pedir Prazo de Horas Extras no Trabalho\nPronto. Criei a tarefa \"Ana Pedir Prazo de Horas Extras no Trabalho\".",
	"crie a tarefa Revisar Contrato de Aposentadoria Rural da Rosa Lima\nTarefa criada: Revisar Contrato de Aposentadoria Rural da Rosa Lima.",
	"ligar para a cliente Horas Extras\nQual o benefício do segurado Especial Rural?",
	"crie uma tarefa para o cliente\nEmpregado Demitido sem Justa Causa tem Direito a quê?",
	"a Ana Auxílio Maternidade ligou, e a Trabalho Rural Sementes também\n**Responsável:** Carla Prazo Recurso",
}

// Item 7: a mesma pergunta pública dá o mesmo tema em conversa nova ou longa, com e sem cadastro.
func TestLimparTema_NaoDependeDoQueJaFoiDito(t *testing.T) {
	cadastros := [][]string{nil, {"Ana Auxílio Maternidade", "Trabalho Rural Sementes", "Rosa Lima", "Justiça Direito Seguros"}}
	for _, tema := range []string{"prazo para pedir horas extras na Justiça do Trabalho", "aposentadoria do segurado especial rural", "horas extras",
		"auxílio maternidade 2026", "direito do empregado demitido", "prazo de recurso no contrato de trabalho"} {
		for _, cadastro := range cadastros {
			for _, antes := range append(conversasLongas, "") {
				if got, recusa := LimparTema(tema, antes+"\n"+tema+"?", cadastro); got != tema || recusa != "" {
					t.Errorf("LimparTema(%q) = %q, %q depois de %q com %v", tema, got, recusa, antes, cadastro)
				}
			}
		}
	}
}

// Item 9: o nome dito só na conversa não sai, e a palavra comum ao lado dele fica.
func TestLimparTema_NomeDitoNaConversaNaoSai(t *testing.T) {
	cadastro := []string{"Joana Prado Quixaba", "Quixaba Prazo Seguros Ltda"}
	for _, c := range []struct {
		nome, tema, conversa string
		cadastro             []string
		quer                 string
	}{
		{"primeiro nome solto com cadastro", "pensão por morte da Joana", "a Joana ligou", cadastro, "pensão por morte"},
		{"primeiro nome solto sem cadastro", "pensão por morte da Joana", "a Joana ligou", nil, "pensão por morte"},
		{"sobrenome com cadastro", "pensão por morte da quixaba", "a Joana Quixaba ligou", cadastro, "pensão por morte"},
		{"sobrenome sem cadastro", "pensão por morte da quixaba", "a Joana Quixaba ligou", nil, "pensão por morte"},
		{"papel e nome raro", "pensão por morte da quitéria", "a cliente Quitéria ligou", nil, "pensão por morte"},
		{"papel com dois-pontos", "pensão por morte da Quitéria", "cliente: Quitéria", nil, "pensão por morte"},
		{"parte contrária sem cadastro", "cobrança de dívida contra Quixaba", "a parte contrária é Beltrano Quixaba", nil, "cobrança de dívida"},
		{"réu sem cadastro", "cobrança de dívida contra Beltrano", "o réu Beltrano Quixaba não pagou", nil, "cobrança de dívida"},
		{"nome dentro do título da tarefa", "prazo de recurso da Quixaba", "criei a tarefa Joana Quixaba Prazo de Recurso", nil, "prazo de recurso"},
		{"empresa com palavra comum", "multa contratual da Quixaba", "a Quixaba Prazo Seguros pediu", cadastro, "multa contratual"},
		{"empresa inteira", "multa contratual da Quixaba Prazo Seguros Ltda", "", cadastro, "multa contratual"},
		{"tema com iniciais maiúsculas", "Aposentadoria Rural de Maria Quixaba", "", nil, "Aposentadoria Rural"},
		{"avenida com nome de gente", "ruído de obra na avenida Maria Quixaba", "", nil, "ruído de obra"},
	} {
		if got, recusa := LimparTema(c.tema, c.conversa, c.cadastro); got != c.quer || recusa != "" {
			t.Errorf("%s: LimparTema(%q) = %q, %q; quer %q", c.nome, c.tema, got, recusa, c.quer)
		}
	}
}

// Item 8: do tema acima do teto saem só as palavras de assunto público, sem repetir; a pergunta inteira acima do teto não sai.
func TestLimparTema_LongoSoComPalavraPublica(t *testing.T) {
	publico := strings.Repeat("prazo para o empregado pedir horas extras depois da demissão, ", 5)
	for _, c := range []struct{ nome, tema, conversa, quer string }{
		{"só assunto", publico, "", "prazo empregado pedir horas extras demissão"},
		{"nome no corte", strings.Repeat("lei ", 47) + "prazo Beltrano Quixaba recurso trabalhista", "o réu Beltrano Quixaba", "prazo recurso trabalhista"},
		{"nome no fim", publico + "da Maria Quixaba", "", "prazo empregado pedir horas extras demissão"},
		{"o caso contado em minúscula", "indenização por acidente de trabalho de josenildo quixaba, pedreiro da obra mandacaru em serra talhada, que caiu " +
			"do andaime em 2024 e perdeu o movimento da mão direita, com base na Lei 8.213/91, na Súmula nº 331 do TST, no REsp 1.061.530/RS e na LC-123, matrícula 48291", "",
			"indenização acidente trabalho pedreiro Lei 8.213/91 Súmula nº 331 TST REsp 1.061.530/RS LC-123"},
		{"código do sistema não é norma", publico + "código 48291 e a ré 48291", "", "prazo empregado pedir horas extras demissão"},
	} {
		if got, recusa := LimparTema(c.tema, c.conversa, nil); got != c.quer || recusa != "" {
			t.Errorf("%s: LimparTema = %q, %q; quer %q", c.nome, got, recusa, c.quer)
		}
		if _, ok := TemaPublico(c.tema, c.conversa, nil); ok {
			t.Errorf("a pergunta inteira acima do teto saiu: %q", c.tema)
		}
	}
	for tema, quer := range map[string]string{
		strings.Repeat("josenildo quixaba caiu do andaime ", 8) + "trabalho": TemaSemAssunto,
		strings.Repeat("a Maria Quixaba caiu do andaime ", 8) + "trabalho":   TemaComDado,
		publico + "CPF 529.982.247-25 e contato:fulano@exemplo.com.brX9":     TemaComDado,
	} {
		if got, recusa := LimparTema(tema, "", nil); got != "" || recusa != quer {
			t.Errorf("LimparTema(%q) = %q, %q; quer %q", tema, got, recusa, quer)
		}
	}
	if got, _ := LimparTema(strings.Join(slices.Sorted(maps.Keys(comuns)), " "), "", nil); utf8.RuneCountInString(got) > MaxRunasTema || got == "" {
		t.Errorf("passou do teto: %q", got)
	}
}

// Item 10: a recusa diz a causa e não devolve o texto.
func TestLimparTema_DizPorQueNaoSai(t *testing.T) {
	for tema, quer := range map[string]string{
		"situação do cliente João": TemaComDado, "aposentadoria da Rosa Lima": TemaComDado, "529.982.247-25": TemaComDado,
		"golpe pix contato:fulano@exemplo.com.brX9 (71) 98888-7777x": TemaComDado,
		"": TemaSemAssunto, "de para com": TemaSemAssunto, "o processo": TemaSemAssunto, strings.Repeat("lei ", 60): TemaSemAssunto,
	} {
		if got, recusa := LimparTema(tema, "", []string{"João Bahia", "Rosa Lima"}); recusa != quer || got != "" {
			t.Errorf("LimparTema(%q) = %q, %q; quer %q", tema, got, recusa, quer)
		}
	}
}

// Palavra comum nunca pode ser nome nem sobrenome: ela passa mesmo quando a conversa a cita junto de alguém.
func TestComuns_NaoTemNomeDeGente(t *testing.T) {
	for n := range primeirosNomes {
		if comum(semAcento(n)) {
			t.Errorf("%q é primeiro nome", n)
		}
	}
	for _, n := range strings.Fields(`silva santos oliveira souza sousa rodrigues ferreira alves pereira lima gomes costa ribeiro martins carvalho
		almeida lopes soares fernandes vieira barbosa rocha dias nascimento andrade moreira nunes marques machado mendes freitas cardoso ramos
		goncalves santana teixeira araujo pinto moura campos leite barros cunha guerra paz leal pessoa morais moraes justo reis bento franco pena
		penna vale valle terra prado fonte fontes guarda saude seguro filho junior neto novo nova borges correia castro cruz luz flor`) {
		if comum(n) {
			t.Errorf("%q é sobrenome", n)
		}
	}
}

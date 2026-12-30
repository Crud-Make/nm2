package minutas

import (
	"slices"
	"strings"
	"testing"
)

// A palavra do assunto não some porque a tarefa a trouxe em maiúscula ao lado do nome (spec 115, item 7). Nomes fictícios.
func TestLimparTema_AssuntoAoLadoDoNomeCitado(t *testing.T) {
	assuntos := []string{"Auxílio-Reclusão", "Pensão Alimentícia", "Seguro-Desemprego", "Plano de Saúde", "Guarda Compartilhada", "Alvará Judicial",
		"Aviso Prévio", "Décimo Terceiro", "Medida Protetiva", "Habeas Corpus", "Busca e Apreensão", "Alienação Fiduciária", "Mandado de Segurança",
		"Embargos de Declaração", "Retificação de Registro", "Vale-Transporte", "Tutela de Urgência", "Escritura de Imóvel", "Cadastro Único",
		"Execução Fiscal", "Dano Estético", "Salário-Família", "Abono Salarial", "Aposentadoria por Tempo de Contribuição", "Auxílio-Acidente",
		"União Estável", "Usucapião Extrajudicial", "Revisional de Juros", "Superendividamento", "Reforma Tributária", "Nome Social",
		"Morte Presumida", "Bem de Família", "Cota-Parte", "Pensão por Morte", "Banco de Horas", "Horas Extras", "Boa-Fé", "Direito Autoral", "Renovatória", "Vazamento de Dados"}
	conversas := map[string]string{
		"tarefa":         "cria a tarefa Caio Mandacaru %\nPreparei o cartão da tarefa Caio Mandacaru %.",
		"primeiro nome":  "cria a tarefa Renata %",
		"assunto antes":  "cria a tarefa % da Tereza Juazeiro",
		"pelo papel":     "a cliente Jandira Umbuzeiro % ligou",
		"papel e título": "cliente: Dona Tereza Juazeiro %",
	}
	for _, a := range assuntos {
		tema := "regra atual sobre " + strings.ToLower(a) + " no Brasil"
		for nome, conversa := range conversas {
			for _, cadastro := range [][]string{nil, {"Caio Mandacaru", "Renata Umbuzeiro", "Tereza Juazeiro", "Jandira Umbuzeiro"}} {
				if got, recusa := LimparTema(tema, strings.ReplaceAll(conversa, "%", a), cadastro); got != tema || recusa != "" {
					t.Errorf("%s: LimparTema(%q) = %q, %q com o cadastro %v", nome, tema, got, recusa, cadastro)
				}
			}
		}
	}
}

// O contrário: o sobrenome que é palavra comum segue sendo nome, em maiúscula na conversa e em minúscula no tema.
func TestLimparTema_SobrenomeQueEPalavraNaoSai(t *testing.T) {
	pessoas := []string{"Caio Luz", "Renata Costa Terra", "Marcos Campos Leite", "Luciana Justo", "Tereza Machado Guerra", "Sandra Ramos Porto",
		"Paulo Reis Prado", "Helena Franco", "Vitória Rosa Luz", "Caio Vale", "Renata Guarda", "Marcos Seguro", "Luciana Fonte", "Tereza Serra Pena",
		"Sandra Lobo Coelho", "Paulo Ferro", "Helena Leal Bravo", "Caio Barreira", "Renata Rico", "Marcos Saúde", "Luciana Vida", "Tereza Vista",
		"Sandra Terceiro", "Paulo Décimo", "Helena Passos", "Caio Alvará", "Renata Justo Porto", "Marcos Pedras Fogo", "Luciana Portas",
		"Tereza Caldeira", "Sandra Moeda", "Paulo Ouro Fino", "Helena Festa", "Caio Correia Neto", "Renata Terra Filho", "Marcos Boa Sorte",
		"Tereza Cota", "Marcos Urbano", "Renata Bem", "Caio Morte", "Luciana da Hora"}
	doPapel := []string{"a cliente % ligou", "CLIENTE: %"}
	for _, pessoa := range pessoas {
		nadaDoNomeSai(t, pessoa, append([]string{"cria a tarefa % Guarda Compartilhada\nPreparei o cartão da tarefa % Guarda Compartilhada.", "Fala com % amanhã"}, doPapel...))
	}
	for _, pessoa := range []string{"Jandira Cota", "Nilza Urbano Costa", "Edvaldo Bem"} { // o primeiro nome fora da lista vem do papel
		nadaDoNomeSai(t, pessoa, doPapel)
	}
}

func nadaDoNomeSai(t *testing.T, pessoa string, conversas []string) {
	t.Helper()
	nome := strings.ToLower(pessoa)
	_, sobrenome, _ := strings.Cut(nome, " ")
	for _, conversa := range conversas {
		for _, tema := range []string{"prazo do recurso de " + nome + " no INSS", "prazo do recurso no INSS para " + sobrenome, nome + " guarda compartilhada e prazo do recurso"} {
			limpo, _ := LimparTema(tema, strings.ReplaceAll(conversa, "%", pessoa), nil)
			for _, p := range palavrasDe(strings.Replace(semAcento(strings.ToLower(limpo)), "guarda compartilhada", "", 1)) {
				if !ligacoes[p.base] && slices.Contains(strings.Fields(semAcento(nome)), p.base) {
					t.Errorf("LimparTema(%q) com a conversa %q deixou sair %q: %q", tema, conversa, p.base, limpo)
				}
			}
		}
	}
}

// A lista das leis não traz nome de gente e só serve ao nome citado: o cadastrado sai mesmo sendo palavra dela, e o tema
// longo segue pela lista fechada.
func TestDaLei_SoServeAoNomeCitado(t *testing.T) {
	if len(daLei) < 10000 || !daLei["reclusao"] || !daLei["guarda compartilhada"] {
		t.Fatalf("palavras_da_lei.txt tem %d linhas; rode scripts/gera-palavras-da-lei.py", len(daLei))
	}
	sobrenomes := strings.Fields("luz costa terra campos leite justo machado guerra ramos porto reis prado rosa franco silva santos pena vale guarda filho neto")
	for linha := range daLei {
		if primeirosNomes[linha] || slices.Contains(sobrenomes, linha) {
			t.Errorf("%q é nome de gente", linha)
		}
		if n := len(strings.Fields(linha)); n != 1 && n != 2 {
			t.Errorf("a linha %q tem %d palavras", linha, n)
		}
	}
	if got, _ := LimparTema("prazo do recurso sobre estoque no INSS", "a tarefa do Edvaldo Estoque", []string{"Edvaldo Estoque"}); strings.Contains(got, "estoque") {
		t.Errorf("o nome cadastrado saiu: %q", got)
	}
	longo := strings.Repeat("prazo do recurso ordinário na aposentadoria ", 6) + "com estoque reclusão"
	if got, _ := LimparTema(longo, "", nil); strings.Contains(got, "estoque") || strings.Contains(got, "reclusão") {
		t.Errorf("o tema longo saiu com palavra fora da lista fechada: %q", got)
	}
}

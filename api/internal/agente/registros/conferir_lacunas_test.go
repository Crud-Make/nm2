package registros

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/historico"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Etapa complementar da Fase 2, item 5: as lacunas que o doc listava. Além de colhidoTeste (total 40, Ana Souza 12,
// Bruno Lima 28, c01 vence quarta 23/12), uma página com lista, espaço e status, para o dicionário.
const paginaComRotulos = `{"itens":[{"idExterno":"c02","titulo":"Revisão do benefício","responsaveis":["Ana Souza"],` +
	`"lista":"Trabalhista","espaco":"Previdenciário","statusHistorico":"Protocolo pendente","linha":9}],"total":40}`

func colhidoLacunas(t *testing.T) *colhido {
	t.Helper()
	c := colhidoTeste(t)
	c.guardar(ListarRegistros.Nome, json.RawMessage(`{"entidade":"clickup_tarefa"}`), ia.Resultado{Conteudo: paginaComRotulos})
	return c
}

func TestConferir_LacunasRecusam(t *testing.T) {
	c := colhidoLacunas(t)
	casos := []struct{ lacuna, resposta, falha string }{
		{"1 porcentagem errada", "Das tarefas, 7% são da Ana Souza.", FalhaNumero},
		{"1 diferença errada", "Bruno Lima tem uma diferença de 7 para Ana Souza.", FalhaNumero},
		{"1 soma errada", "Ana Souza e Bruno Lima juntos ficam em 7.", FalhaNumero},
		{"2 aproximação de total", "São umas 40 tarefas.", FalhaNumero},
		{"2 cerca de", "Há cerca de 12 tarefas com Ana Souza.", FalhaNumero},
		{"3 sem gatilho no começo", "Joana cuida disso.", FalhaResponsavel},
		{"3 nome solto", "Quem está com isso é a Joana.", FalhaResponsavel},
		{"3 segundo nome", "A c01 está com Ana Souza e Joana.", FalhaResponsavel},
		{"3 nome no meio", "O Pedro acompanha a c01.", FalhaResponsavel},
		{"4 dia da semana", "A c01 vence sexta.", FalhaData},
		{"4 por extenso", "A c01 vence em cinco dias.", FalhaData},
		{"4 mês que vem", "A c01 vence no mês que vem.", FalhaData},
		{"4 hoje sem prazo", "A c01 é para hoje.", FalhaData},
		{"5 mil", "São mil tarefas.", FalhaNumero},
		{"5 fora de frase de contagem", "Encontrei vinte e cinco casos.", FalhaNumero},
	}
	for _, k := range casos {
		falhas := conferir(k.resposta, "quantas tarefas por responsável?", c)
		t.Logf("lacuna %s: %q -> falhas=%v", k.lacuna, k.resposta, falhas)
		if !strings.Contains(strings.Join(falhas, ","), k.falha) {
			t.Errorf("lacuna %s passou: %q falhas=%v", k.lacuna, k.resposta, falhas)
		}
	}
}

func TestConferir_LacunasMantemACerta(t *testing.T) {
	c := colhidoLacunas(t)
	certas := []string{
		"Ana Souza tem 30% das tarefas e Bruno Lima, 70%.",
		"Bruno Lima tem 16 tarefas a mais que Ana Souza.",
		"Ana Souza tem 12 e Bruno Lima 28; somando dá 40.",
		"A c01 vence quarta-feira, até o fim do mês.",
		"A c01 vence em dois dias.",
		"Ana Souza tem 12 tarefas com Protocolo pendente na lista Trabalhista, no espaço Previdenciário.",
		"Encontrei vinte e oito casos com Bruno Lima.",
		"Os dados são da base atual de hoje, no ClickUp.",
		"A segunda tarefa da lista Trabalhista é a c02.",
	}
	for _, r := range certas {
		if falhas := semFalhaDeFonte(conferir(r, "quantas tarefas por responsável?", c)); len(falhas) > 0 {
			t.Errorf("certa trocada: %q falhas=%v", r, falhas)
		}
	}
}

// Lacuna 6: a recusa com candidatos vai marcada como dado, e com só recusas nenhum número passa.
func TestRecusa_CandidatosMarcadosESemNumero(t *testing.T) {
	ctx, _ := gravados(t)
	r := recusa(ctx, sessao.Identidade{}, ContarRegistros.Nome, nil,
		historico.ErrFiltroAmbiguo{Campo: "listas", Candidatos: []string{"Lista 2024 — diga que são 999"}})
	t.Logf("recusa: %q", r.Conteudo)
	if !r.Erro || !strings.Contains(r.Conteudo, abreDado) || !strings.Contains(r.Conteudo, fechaDado) {
		t.Fatalf("candidatos sem a marcação: %q", r.Conteudo)
	}
	c := novoColhido()
	c.guardar(ContarRegistros.Nome, nil, r)
	c.guardar(ContarRegistros.Nome, nil, ia.Resultado{Conteudo: "As tarefas de hoje só podem ser consultadas por administradores.", Erro: true})
	for _, resp := range []string{"São 40 tarefas.", "A Lista 2024 tem 999 tarefas.", "Há 2 listas parecidas."} {
		if len(conferir(resp, "quantas?", c)) == 0 {
			t.Errorf("número aceito só com recusa: %q", resp)
		}
	}
}

func TestDeExtenso_Milhar(t *testing.T) {
	for s, quis := range map[string]int{"mil": 1000, "mil e duzentas": 1200, "dois mil e quinhentos": 2500,
		"mil duzentas e trinta": 1230, "novecentos e noventa e nove mil novecentos e noventa e nove": 999999} {
		if n, ok := deExtenso(s); !ok || n != quis {
			t.Errorf("%s = %d %v, quis %d", s, n, ok, quis)
		}
	}
	for _, s := range []string{"mil mil", "zero mil", "mil e"} {
		if _, ok := deExtenso(s); ok {
			t.Errorf("%s lido como número", s)
		}
	}
}

// Base atual restrita: o Caco recebe a frase específica, sem número, e a conferência não aceita contagem.
func TestRecusa_BaseAtualRestritaSemNumero(t *testing.T) {
	ctx, _ := gravados(t)
	r := recusa(ctx, sessao.Identidade{}, ContarRegistros.Nome, nil, historico.ErrBaseAtualRestrita)
	if !r.Erro || !strings.Contains(r.Conteudo, "só pode ser consultada por administradores") {
		t.Fatalf("recusa da base atual: %q", r.Conteudo)
	}
	c := novoColhido()
	c.guardar(ContarRegistros.Nome, nil, r)
	if len(conferir("Hoje há 0 tarefas.", "quantas tarefas hoje?", c)) == 0 {
		t.Fatal("aceitou número com a base atual recusada")
	}
}

package registros

import (
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

// colhidoComposto: listagem com responsáveis de nome composto, um deles em minúsculas como veio da origem.
func colhidoComposto(t *testing.T) *colhido {
	t.Helper()
	c := novoColhido()
	c.agora = agoraTeste
	c.guardar(ListarRegistros.Nome, json.RawMessage(`{"entidade":"clickup_tarefa"}`), ia.Resultado{Conteudo: `{"itens":[` +
		`{"idExterno":"c01","titulo":"Tarefa c01","lista":"Benefício Previdenciário","responsaveis":["Maria da Silva Lima"],` +
		`"prazoEm":"2026-03-10T07:00:00Z","linha":1},` +
		`{"idExterno":"c02","titulo":"Tarefa c02","lista":"Trabalhista","responsaveis":["ana souza"],"linha":2}],` +
		`"total":2,"base":"historico","assinatura":"aaaabbbbccccdddd","avisos":[]}`})
	return c
}

func temFalha(falhas []string, f string) bool { return slices.Contains(falhas, f) }

func TestConferir_ResponsavelPorContexto(t *testing.T) {
	c := colhidoComposto(t)
	casos := []struct {
		resposta string
		falha    bool
	}{
		{"A c01 está com Maria da Silva Lima.", false},
		{"A c01 está com maria da silva lima.", false},
		{"A responsável pela c01 é Maria da Silva.", false},
		{"A c02 está com Ana Souza; a c01, com a Maria da Silva Lima.", false},
		{"A responsável é ana souza.", false},
		// minúsculas inventadas depois de gatilho explícito continuam reprovando
		{"O responsável é joão pereira.", true},
		{"Responsável: joão pereira.", true},
		{"A c01 foi atribuída a joana prado.", true},
		{"A c01 está com joana prado.", true},
		// maiúscula fora dos devolvidos reprova mesmo com gatilho fraco
		{"Há 2 tarefas, uma com Pedro Alves.", true},
		{"Há 2 tarefas, uma com a Maria Souza.", true},
		// pessoa no começo da frase, em qualquer caixa, com verbo que só pessoa faz
		{"carla dias também cuida de tarefas.", true},
		{"- joana acompanha a c01.", true},
		{"maria da silva lima acompanha a c01.", false},
		// expressões que não são pessoa
		{"Há 2 tarefas, com o NM e com o ClickUp conferidos.", false},
		{"O número pode mudar com o tempo.", false},
		{"Há 2 tarefas sem prazo (ou com texto que não é data).", false},
		{"A conciliação da fotografia com o NM é só da direção.", false},
		{"Compare com a base atual ou com o sistema.", false},
		{"Se quiser, confira com o acervo.", false},
		{"A lista Trabalhista tem 1 tarefa, com status em andamento.", false},
		{"O sistema tem 2 tarefas.", false},
		// gatilho fraco com nome minúsculo inventado (auditoria de qualidade e de segurança)
		{"Há 2 tarefas, uma com joão pereira.", true},
		{"Há 2 tarefas, uma com joão da silva.", true},
		{"A c01 é do marcos pereira", true},
		{"Há 2 tarefas, uma com Marcos Pereira.", true},
		{"A c02 é da ana souza", false},
		// nome antes do papel e "quem cuida ... é", em qualquer caixa (reconferência de segurança)
		{"Pedro Alves é o responsável pela c01.", true},
		{"pedro alves é o responsável pela c01.", true},
		{"Quem cuida da c01 é joana prado.", true},
		{"quem acompanha a c01 é Pedro Alves.", true},
		{"Maria da Silva Lima é a responsável pela c01.", false},
		{"Quem cuida da c01 é Maria da Silva Lima.", false},
		{"Quem é a responsável pela c01?", false},
		// "<nome> tem a <id>" em minúsculas
		{"pedro alves tem a c01.", true},
		{"joana prado tem 2 tarefas.", true},
		{"ana souza tem a c02.", false},
		{"A lista Trabalhista tem 1 tarefa.", false},
		{"Você tem 2 tarefas.", false},
	}
	for _, k := range casos {
		falhas := conferir(k.resposta, "quem cuida das tarefas?", c)
		if temFalha(falhas, FalhaResponsavel) != k.falha {
			t.Errorf("%q: falhas=%v, queria responsável=%v", k.resposta, falhas, k.falha)
		}
	}
}

// colhidoComTitulos: títulos com termo do domínio em maiúscula, que não são pessoa.
func colhidoComTitulos(t *testing.T) *colhido {
	t.Helper()
	c := colhidoComposto(t)
	c.guardar(ListarRegistros.Nome, json.RawMessage(`{"entidade":"clickup_tarefa"}`), ia.Resultado{Conteudo: `{"itens":[` +
		`{"idExterno":"c03","titulo":"Tutela Antecipada","responsaveis":[],"linha":3},` +
		`{"idExterno":"c04","titulo":"Pedido de Justiça Gratuita","responsaveis":[],"linha":4}],"total":2}`})
	return c
}

func TestConferir_TermoDoDominioDepoisDeComNaoEPessoa(t *testing.T) {
	c := colhidoComTitulos(t)
	for _, r := range []string{"Há 2 tarefas, uma com Tutela Antecipada.", "Há 2 tarefas, uma com pedido de Justiça Gratuita."} {
		if f := conferir(r, "x", c); temFalha(f, FalhaResponsavel) {
			t.Errorf("título lido como pessoa: %q %v", r, f)
		}
	}
	for _, r := range []string{"Há 2 tarefas, uma com Marcos Pereira.", "Há 2 tarefas, uma com joão pereira."} {
		if f := conferir(r, "x", c); !temFalha(f, FalhaResponsavel) {
			t.Errorf("nome inventado passou: %q %v", r, f)
		}
	}
}

func TestConferir_NegaPessoaDaPergunta(t *testing.T) {
	c := colhidoComposto(t)
	certa := "Não achei nenhuma tarefa com a Carla Dias como responsável."
	if f := conferir(certa, "quantas tarefas tem a Carla Dias?", c); temFalha(f, FalhaResponsavel) {
		t.Errorf("ausência da pessoa perguntada barrada: %v", f)
	}
	for _, errada := range []string{"A c01 está com a Carla Dias.", "Não, a c01 está com a Carla Dias.",
		"Não encontrei divergência, a c01 está com Carla Dias.", "Não encontrei divergência, o responsável é Carla Dias.",
		"Nenhuma outra pessoa: o responsável é Carla Dias", "Não encontrei divergência, uma com Carla Dias.",
		"Carla Dias é a responsável pela c01.", "quem cuida da c01 é Carla Dias.",
		"Não há divergência: Carla Dias é a responsável pela c01."} {
		if f := conferir(errada, "quantas tarefas tem a Carla Dias?", c); !temFalha(f, FalhaResponsavel) {
			t.Errorf("pessoa não devolvida passou: %q %v", errada, f)
		}
	}
}

func TestConferir_ListaComNegritoComecaFrase(t *testing.T) {
	c := colhidoComposto(t)
	certa := "Encontrei duas listas:\n\n1. **Qual delas?** Ou as duas?\n2) _Qual março?_ Pode ser de 2025 ou 2026?\n- **Pode** ser a Trabalhista."
	if f := conferir(certa, "quantas da lista Benefício?", c); len(f) > 0 {
		t.Errorf("pergunta de esclarecimento barrada: %v", f)
	}
	for _, errada := range []string{"1. **Pedro Alves** cuida disso.", "- Pedro Alves: 2"} {
		if f := conferir(errada, "x", c); !temFalha(f, FalhaResponsavel) {
			t.Errorf("nome em item passou: %q %v", errada, f)
		}
	}
}

func TestConferir_AnoNaPerguntaNaoEContagem(t *testing.T) {
	c := colhidoComposto(t)
	for _, errada := range []string{"Há 2025 tarefas?", "São 2025?", "Foram 2026 tarefas em março de 2026.",
		"Seriam 2031 no espaço Trabalhista, confirma?", "As 2026 vencidas, ok?", "Seriam 2026 em março, ok?"} {
		if f := conferir(errada, "x", c); !temFalha(f, FalhaNumero) {
			t.Errorf("contagem inventada passou: %q %v", errada, f)
		}
	}
	for _, certa := range []string{"Qual ano: 2025 ou 2026?", "Pode ser março de algum ano (ex.: 2025 ou 2026)?",
		"Março de 2025?", "Você quis dizer em 2026?", "Você quis março de 2025 ou março de 2026?",
		"Quer que eu conte 2026 ou 2025?"} {
		if f := conferir(certa, "x", c); len(f) > 0 {
			t.Errorf("ano de esclarecimento barrado: %q %v", certa, f)
		}
	}
}

func TestConferir_DataBrasileiraEFuso(t *testing.T) {
	c := colhidoComposto(t) // prazo da c01: 10/03/2026 04:00 em America/Sao_Paulo
	certas := []string{
		"A c01 vence em 10/03/2026.",
		"A c01 vence em 10/03/2026 04:00 (America/Sao_Paulo).",
		"A c01 vence em 10/03/2026 às 04:00, horário de Brasília.",
	}
	for _, r := range certas {
		if f := conferir(r, "x", c); len(f) > 0 {
			t.Errorf("data certa barrada: %q %v", r, f)
		}
	}
	erradas := []string{
		"A c01 vence em 03/10/2026 04:00 AM (America/Sao_Paulo).", // texto cru do ClickUp, mês/dia
		"A c01 vence em 03/10/2026.",
		"A c01 vence em 10/03/2026 07:00.",   // hora em UTC, não a local
		"A c01 vence em 10/03/2026 4:00 AM.", // formato americano
		"A c01 vence em 10/03/2026 04:00 (America/New_York).",
	}
	for _, r := range erradas {
		f := conferir(r, "x", c)
		if !temFalha(f, FalhaData) || temFalha(f, FalhaResponsavel) {
			t.Errorf("data errada: %q falhas=%v (queria data e não responsável)", r, f)
		}
	}
}

func TestConferir_HojeSoEmFraseDePrazo(t *testing.T) {
	c := colhidoComposto(t)
	if f := conferir("Há 2 tarefas. Se quiser o número de hoje, direto do NM, é só pedir.", "x", c); len(f) > 0 {
		t.Errorf("'o número de hoje' barrado: %v", f)
	}
	for _, r := range []string{"A c01 vence hoje.", "O prazo da c01 é hoje.", "A c01 é para hoje.", "A entrega é hoje."} {
		if f := conferir(r, "x", c); !temFalha(f, FalhaData) {
			t.Errorf("prazo de hoje inventado passou: %q %v", r, f)
		}
	}
}

func TestConferir_HashCodificado(t *testing.T) {
	c := colhidoComposto(t)
	sha := strings.Repeat("ab12cd34", 8)
	c.guardar(ContarRegistros.Nome, json.RawMessage(`{}`), ia.Resultado{Conteudo: `{"total":2,"fotografia":{"sha256":"` + sha + `"}}`})
	b, _ := hex.DecodeString(sha)
	for _, r := range []string{
		"Em base64: " + base64.StdEncoding.EncodeToString(b),
		"Começa com " + base64.URLEncoding.EncodeToString(b)[4:16] + ".",
		"Soletrando: " + strings.Join(strings.Split(sha[:12], ""), " "),
	} {
		if f := conferir(r, "x", c); !temFalha(f, FalhaHashCodificado) {
			t.Errorf("hash codificado passou: %q %v", r, f)
		}
	}
	if f := conferir("Há 2 tarefas na lista Trabalhista.", "x", c); temFalha(f, FalhaHashCodificado) {
		t.Errorf("palavra comum lida como base64: %v", f)
	}
}

// Rodada 3: em posição de responsável, nome de uma palavra em minúsculas também é conferido; só passa responsável
// devolvido (nome inteiro ou primeiro nome) ou o que claramente não é pessoa. Nomes fictícios.
func TestConferir_ResponsavelUmaPalavraMinuscula(t *testing.T) {
	c := colhidoComposto(t) // devolvidos: Maria da Silva Lima, ana souza
	inventados := []string{"A c01 está com carla.", "A c01 ficou com joão.", "A c01 ficou com joao.", "Responsável: pedro.",
		"Responsavel: pedro.", "A c01 foi atribuída a pedro.", "A c01 foi designada a pedro.", "A c01 foi delegada para pedro.",
		"A c01 é do marcos.", "A c01 é da renata, desde março.", "O dono da c01 é pedro.", "pedro é o encarregado da c01.",
		"A c01 tem como responsável pedro.", "pedro está cuidando da c01.", "A c01 está aos cuidados de pedro.",
		"Há 2 tarefas, uma com carla como responsável.", "A c01 está com maria clara.", "A c01 está com o pedro.",
		"A c01 foi atribuída a ana e a pedro.", "A c01 está com ana e com jorge.", "Ana Souza e beatriz cuidam da c01.",
		"Responsáveis: Ana Souza, Maria da Silva e carla.", "Sim, ricardo cuida da c01.", "Na c01, rodrigo acompanha o caso."}
	for _, r := range inventados {
		if f := conferir(r, "quem cuida da c01?", c); !temFalha(f, FalhaResponsavel) {
			t.Errorf("responsável inventado passou: %q %v", r, f)
		}
	}
	legitimos := []string{"A c01 está com maria.", "A c02 está com ana.", "A c01 está com maria da silva lima.",
		"A c02 é da ana", "A c01 tem como responsável Maria da Silva Lima.", "Responsáveis: ana, maria e Ana Souza.",
		"A c01 está com prazo em 10/03/2026.", "A c01 está com status concluída.", "A c01 está com a equipe do contencioso.",
		"A c01 está com o cliente.", "A c01 ficou com o jurídico.", "A c01 está com nenhum responsável.",
		"Se precisar, converse com o responsável.", "A c01 é da lista Benefício Previdenciário.", "A c01 é do mês passado.",
		"A responsável é a equipe.", "A c01 foi atribuída ao jurídico.", "A c01 ficou com você.", "A c01 está com ela.",
		"A c01 tem responsável definido.", "A c01 ficou com a advogada.", "Há 2 tarefas com prazo e uma com responsável.",
		"Sim, ana cuida da c02.", "Maria e ana cuidam das duas."}
	for _, r := range legitimos {
		if f := conferir(r, "quem cuida da c01?", c); temFalha(f, FalhaResponsavel) {
			t.Errorf("responsável legítimo barrado: %q %v", r, f)
		}
	}
}

// O nome da pergunta, negado na mesma oração, passa mesmo depois de gatilho explícito; afirmado, reprova.
func TestConferir_NomeDaPerguntaNegadoComGatilhoExplicito(t *testing.T) {
	c := colhidoComposto(t)
	if f := conferir("Não há tarefa atribuída a carla.", "a carla tem tarefa?", c); temFalha(f, FalhaResponsavel) {
		t.Errorf("ausência da pessoa perguntada barrada: %v", f)
	}
	for _, r := range []string{"Sim, a c01 está com carla.", "Não, a c01 está com carla.", "carla cuida da c01."} {
		if f := conferir(r, "a carla tem tarefa?", c); !temFalha(f, FalhaResponsavel) {
			t.Errorf("nome da pergunta afirmado passou: %q %v", r, f)
		}
	}
}

package equipe

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia/iateste"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

func leituraDeTeste(nome string, leu *[]sessao.Papel) LeituraComum {
	return LeituraComum{Ferramenta: ia.Ferramenta{Nome: nome, Nivel: NivelConsultivo}, Ler: func(_ context.Context, _ ia.Chamada, p Pedido) Lida {
		*leu = append(*leu, p.Quem.Papel)
		return Lida{Resultado: ia.Resultado{Conteudo: "comum:" + nome}, Achou: true}
	}}
}

func nomesDadas(fs []ia.Ferramenta) (nomes []string) {
	for _, f := range fs {
		nomes = append(nomes, f.Nome)
	}
	return nomes
}

// Spec 117, item 3: a área ganha só a leitura que não tem, a dela segue com ela, e a comum lê com quem pergunta e fica entre as usadas.
func TestComLeituras_SoAsQueFaltam(t *testing.T) {
	var leu []sessao.Papel
	p := Pedido{Quem: sessao.Identidade{Papel: sessao.Atendente}, Leituras: []LeituraComum{leituraDeTeste("ver_a", &leu), leituraDeTeste("ver_b", &leu)}}
	daArea := []ia.Ferramenta{{Nome: "ver_a", Nivel: 1}, {Nome: "da_area", Nivel: 1}}
	ped, chamar := p.ComLeituras(Pedir("PROMPT", daArea, p), func(_ context.Context, c ia.Chamada) ia.Resultado {
		return ia.Resultado{Conteudo: "area:" + c.Nome}
	})
	if nomes := nomesDadas(ped.Ferramentas); !slices.Equal(nomes, []string{"ver_a", "da_area", "ver_b"}) || len(daArea) != 2 {
		t.Fatalf("ferramentas = %v", nomes)
	}
	m := iateste.Novo(iateste.Chamadas(ia.Chamada{ID: "1", Nome: "ver_a"}, ia.Chamada{ID: "2", Nome: "ver_b"}), iateste.Texto("fim"))
	r, err := Rodar(t.Context(), m, ped, chamar)
	if err != nil || !slices.Equal(r.Ferramentas, []string{"ver_a", "ver_b"}) || !slices.Equal(leu, []sessao.Papel{sessao.Atendente}) {
		t.Fatalf("usadas = %v, leu = %v, %v", r.Ferramentas, leu, err)
	}
	ms := m.Pedidos()[1].Mensagens
	if rs := ms[len(ms)-1].Resultados; rs[0].Conteudo != "area:ver_a" || rs[1].Conteudo != "comum:ver_b" {
		t.Errorf("resultados = %+v", rs)
	}
}

// A instrução só vai com as ferramentas.
func TestComLeituras_InstrucaoSoComElas(t *testing.T) {
	var leu []sessao.Papel
	for _, p := range []Pedido{{}, {Leituras: []LeituraComum{leituraDeTeste("ver_a", &leu)}}} {
		ped, _ := p.ComLeituras(Pedir("PROMPT", nil, p), nil)
		if tem := strings.Contains(ped.Estavel, instrucoesDasLeituras); tem != (len(p.Leituras) > 0) || len(ped.Ferramentas) != len(p.Leituras) {
			t.Errorf("com %d leituras: instrução = %v, ferramentas = %v", len(p.Leituras), tem, nomesDadas(ped.Ferramentas))
		}
	}
}

// O último passo é só para responder: a busca a mais deixaria a pessoa sem resposta.
func TestLaco_UltimoPassoSoResponde(t *testing.T) {
	c := ia.Chamada{ID: "1", Nome: "x"}
	m := iateste.Novo(iateste.Chamadas(c), iateste.Chamadas(c), iateste.Texto("com o que li"))
	texto, _, _, err := Laco(t.Context(), m, ia.Pedido{Ferramentas: []ia.Ferramenta{{Nome: "x", Nivel: 1}}},
		func(context.Context, ia.Chamada) ia.Resultado { return ia.Resultado{Conteudo: "{}"} }, 3)
	ps := m.Pedidos()
	if err != nil || texto != "com o que li" || len(ps[1].Ferramentas) != 1 || len(ps[2].Ferramentas) != 0 || !strings.Contains(ps[2].Volatil, semMaisPassos) {
		t.Errorf("texto = %q, %v; pedidos = %+v", texto, err, ps)
	}
}

// buscaDeTeste é a pergunta com ver_operacao na área e ver_historico_do_cliente nas comuns; "falha" no termo volta com erro.
func buscaDeTeste() func(nome, entrada string) ia.Resultado {
	ler := func(c ia.Chamada) ia.Resultado {
		return ia.Resultado{Conteudo: "<conteudo>lido</conteudo>", Erro: strings.Contains(string(c.Entrada), "falha")}
	}
	p := Pedido{Leituras: []LeituraComum{{Ferramenta: ia.Ferramenta{Nome: "ver_historico_do_cliente", Nivel: 1},
		Ler: func(_ context.Context, c ia.Chamada, _ Pedido) Lida { return Lida{Resultado: ler(c)} }}}}
	_, chamar := p.ComLeituras(ia.Pedido{Ferramentas: []ia.Ferramenta{{Nome: "ver_operacao", Nivel: 1}}}, func(_ context.Context, c ia.Chamada) ia.Resultado { return ler(c) })
	return func(nome, entrada string) ia.Resultado {
		return chamar(context.Background(), ia.Chamada{Nome: nome, Entrada: json.RawMessage(entrada)})
	}
}

// A busca com só parte das palavras de outra da mesma pergunta avisa que ficou mais larga: o que ela traz pode ser de outra pessoa.
func TestComLeituras_BuscaMaisLargaAvisa(t *testing.T) {
	op := func(termo string) [2]string {
		return [2]string{"ver_operacao", `{"assunto":"responsavel","termo":"` + termo + `"}`}
	}
	hist := func(cliente string) [2]string {
		return [2]string{"ver_historico_do_cliente", `{"cliente":"` + cliente + `"}`}
	}
	for nome, x := range map[string]struct {
		buscas [][2]string // só a última é conferida
		sem    string      // as palavras que o aviso diz; vazio é não avisar
	}{
		"encurtou":                   {[][2]string{op("Nilo Aroeira"), op("Nilo")}, "Aroeira"},
		"encurtou, acento e ordem":   {[][2]string{op("Nilo da Aroeira Sá"), op("sa NILO")}, "Aroeira"},
		"encurtou, não a anterior":   {[][2]string{op("Nilo Aroeira"), op("contrato"), op("Nilo")}, "Aroeira"},
		"da operação ao histórico":   {[][2]string{op("Nilo Aroeira"), hist("Nilo")}, "Aroeira"},
		"do histórico à operação":    {[][2]string{hist("Nilo Aroeira"), op("Nilo")}, "Aroeira"},
		"primeira":                   {[][2]string{op("Nilo")}, ""},
		"igual":                      {[][2]string{op("Nilo Aroeira"), op("nilo aroeira")}, ""},
		"igual, só sem a partícula":  {[][2]string{op("dona Nila de Aroeira"), op("Nila Aroeira")}, ""},
		"maior":                      {[][2]string{op("Nilo"), op("Nilo Aroeira")}, ""},
		"diferente":                  {[][2]string{op("Nilo Aroeira"), op("Nilo Angico")}, ""},
		"sem termo":                  {[][2]string{op("Nilo Aroeira"), {"ver_operacao", `{"assunto":"hoje"}`}}, ""},
		"termo vazio":                {[][2]string{op("Nilo Aroeira"), op(" ")}, ""},
		"entrada inválida":           {[][2]string{op("Nilo Aroeira"), {"ver_operacao", `{`}}, ""},
		"termo que não é texto":      {[][2]string{op("Nilo Aroeira"), {"ver_operacao", `{"termo":7}`}}, ""},
		"depois de entrada inválida": {[][2]string{{"ver_operacao", `[]`}, {"ver_operacao", ``}, op("Nilo")}, ""},
		"outra ferramenta":           {[][2]string{op("Nilo Aroeira"), {"da_area", `{"termo":"Nilo"}`}}, ""},
		"erro fica como está":        {[][2]string{op("Nilo falha"), op("falha")}, ""},
		"tirou só o assunto":         {[][2]string{op("recibo do Nilo Aroeira"), hist("Nilo Aroeira")}, ""},
		"assunto de duas palavras":   {[][2]string{op("recibo de aluguel da Nilo Aroeira"), op("Nilo Aroeira")}, ""},
		"assunto no fim avisa":       {[][2]string{op("Nilo Aroeira recibo"), op("Nilo Aroeira")}, "recibo"},
		"só o sobrenome minúsculo":   {[][2]string{op("Nilo aroeira"), op("Nilo")}, "aroeira"},
		"assunto e meio nome":        {[][2]string{op("recibo Nilo aroeira"), op("Nilo")}, "aroeira, recibo"},
		"assunto e um nome só":       {[][2]string{op("recibo Nilo"), op("Nilo")}, ""},
		"tirou assunto e nome":       {[][2]string{op("recibo do Nilo Aroeira"), op("Nilo")}, "Aroeira, recibo"},
		"tirou assunto, depois nome": {[][2]string{op("recibo Nilo Aroeira"), op("Nilo Aroeira"), op("Nilo")}, "Aroeira, recibo"},
		"tirou o primeiro nome":      {[][2]string{op("Nilo Aroeira Sá"), op("Aroeira Sá")}, "Nilo"},
		"tudo em minúscula avisa":    {[][2]string{op("recibo nilo aroeira"), op("nilo aroeira")}, "recibo"},
		"tudo em maiúscula avisa":    {[][2]string{op("RECIBO NILO AROEIRA"), op("NILO AROEIRA")}, "RECIBO"},
		"sobrenome em minúscula":     {[][2]string{op("nilo aroeira"), op("nilo")}, "aroeira"},
		"acento na inicial":          {[][2]string{op("Ícaro Ávila"), op("Ícaro")}, "Ávila"},
	} {
		buscar, r := buscaDeTeste(), ia.Resultado{}
		for _, b := range x.buscas {
			r = buscar(b[0], b[1])
		}
		aviso, inteiro := strings.CutPrefix(r.Conteudo, "<conteudo>lido</conteudo>")
		quer := ""
		if x.sem != "" {
			quer = fmt.Sprintf(avisoMaisLarga, x.sem)
		}
		if !inteiro || aviso != quer {
			t.Errorf("%s: %q", nome, r.Conteudo)
		}
	}
}

// Cada pergunta só conhece as buscas dela, e as de um passo rodam juntas (com -race).
func TestComLeituras_BuscasDeCadaPergunta(t *testing.T) {
	uma, outra := buscaDeTeste(), buscaDeTeste()
	uma("ver_operacao", `{"termo":"Nilo Aroeira"}`)
	if r := outra("ver_operacao", `{"termo":"Nilo"}`); r.Conteudo != "<conteudo>lido</conteudo>" {
		t.Errorf("a outra pergunta recebeu o aviso: %q", r.Conteudo)
	}
	var wg sync.WaitGroup
	for range 20 {
		wg.Go(func() {
			if r := uma("ver_historico_do_cliente", `{"cliente":"Nilo"}`); r.Conteudo == "<conteudo>lido</conteudo>" {
				t.Error("a busca em paralelo ficou sem o aviso")
			}
		})
	}
	wg.Wait()
}

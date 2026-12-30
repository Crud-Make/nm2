package producao

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/minutas"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia/iateste"
)

// Spec 093-B com o modelo falso: busca só nos sites oficiais, pergunta tarjada, fontes sem repetir e o refazer sem busca.

func TestDominiosOficiais_TemPlanaltoTribunaisEOrgaos(t *testing.T) {
	for _, d := range []string{"planalto.gov.br", "stf.jus.br", "trf6.jus.br", "tjdft.jus.br", "tjsp.jus.br", "trt24.jus.br",
		"cnj.jus.br", "senado.leg.br", "camara.leg.br", "lexml.gov.br"} {
		if !slices.Contains(ia.DominiosOficiais, d) {
			t.Errorf("falta %s", d)
		}
	}
	if n := len(ia.DominiosOficiais); n != 1+11+27+24+4 {
		t.Fatalf("%d domínios", n)
	}
	if slices.Contains(ia.DominiosTribunais, "planalto.gov.br") {
		t.Fatal("tribunais com o planalto")
	}
}

func TestIAJuridica_PedidoBuscaNosOficiaisComPerguntaTarjada(t *testing.T) {
	c := novoCenarioIA(t, false, iateste.Texto("ok"))
	if st, m := c.perguntar(t, "a", `{"pergunta":"Maria Souza Lima, CPF 529.982.247-25, tem direito a quê?"}`); st != http.StatusOK {
		t.Fatalf("status %d, %v", st, m)
	}
	p := c.modelo.Pedidos()[0]
	if !p.PesquisaWeb || !slices.Equal(p.DominiosWeb, ia.DominiosOficiais) {
		t.Fatalf("busca %v, domínios %d", p.PesquisaWeb, len(p.DominiosWeb))
	}
	if txt := p.Mensagens[len(p.Mensagens)-1].Texto; strings.Contains(txt, "529.982.247-25") || !strings.Contains(txt, "[CPF_0001]") {
		t.Fatalf("pergunta saiu sem tarja: %q", txt)
	}
	if !strings.Contains(p.Estavel, "nunca busque por nome") || strings.Contains(p.Estavel, "Nunca cite jurisprudência") {
		t.Fatal("regras da 093 fora da instrução")
	}
}

func TestIAJuridica_CitacoesViramFontesSemRepetir(t *testing.T) {
	longo := strings.Repeat("a", 200)
	r := ia.Resposta{Texto: "Art. 5º (CF).", Citacoes: []ia.Citacao{
		{URL: "https://www.planalto.gov.br/cf", Titulo: "Constituição", Trecho: longo},
		{URL: "https://www.stj.jus.br/s", Titulo: "Súmula"},
		{URL: "https://www.planalto.gov.br/cf", Titulo: "Constituição de novo"},
	}}
	c := novoCenarioIA(t, false, iateste.Passo{Resposta: r})
	st, m := c.perguntar(t, "a", `{"pergunta":"direitos fundamentais"}`)
	fontes, _ := m["fontes"].([]any)
	if st != http.StatusOK || len(fontes) != 2 || m["pesquisaWebIndisponivel"] != nil {
		t.Fatalf("status %d, %v", st, m)
	}
	f0 := fontes[0].(map[string]any)
	if f0["url"] != "https://www.planalto.gov.br/cf" || len([]rune(f0["trecho"].(string))) != 150 || f0["titulo"] != "Constituição" {
		t.Fatalf("fonte %v", f0)
	}
}

func TestIAJuridica_SemCitacaoFontesVaziaNaoNula(t *testing.T) {
	c := novoCenarioIA(t, false, iateste.Texto("ok"))
	_, m := c.perguntar(t, "a", `{"pergunta":"oi"}`)
	if f, ok := m["fontes"].([]any); !ok || len(f) != 0 {
		t.Fatalf("fontes %#v", m["fontes"])
	}
}

func TestIAJuridica_PesquisaDesligadaRefazSemBusca(t *testing.T) {
	desligada := iateste.Passo{Resposta: ia.Resposta{Uso: ia.Uso{CustoCentavos: 1}}, Erro: fmt.Errorf("%w: 400", ia.ErrPesquisaWebDesligada)}
	refeita := iateste.Passo{Resposta: ia.Resposta{Texto: "sem consulta", Uso: ia.Uso{CustoCentavos: 2}}}
	c := novoCenarioIA(t, false, desligada, refeita)
	st, m := c.perguntar(t, "a", `{"pergunta":"prazo de contestação"}`)
	if st != http.StatusOK || m["resposta"] != "sem consulta" || m["pesquisaWebIndisponivel"] != true || len(m["fontes"].([]any)) != 0 {
		t.Fatalf("status %d, %v", st, m)
	}
	p := c.modelo.Pedidos()
	if len(p) != 2 || !p[0].PesquisaWeb || p[1].PesquisaWeb || p[1].DominiosWeb != nil {
		t.Fatalf("pedidos %d", len(p))
	}
	if g := c.gastos[c.tenants["a"]]; g != 3 {
		t.Fatalf("gasto %v, quero a soma das duas chamadas", g)
	}
}

func TestIAJuridica_BuscaFalhouSemCitacaoMarcaIndisponivel(t *testing.T) {
	c := novoCenarioIA(t, false, iateste.Passo{Resposta: ia.Resposta{Texto: "ok", BuscaFalhou: true}})
	if _, m := c.perguntar(t, "a", `{"pergunta":"oi"}`); m["pesquisaWebIndisponivel"] != true {
		t.Fatalf("%v", m)
	}
	cs := fontesOficiais(nil)
	if cs == nil {
		t.Fatal("fontes nulas")
	}
}

func TestFontesOficiais_AteVinte(t *testing.T) {
	cs := make([]ia.Citacao, 30)
	for i := range cs {
		cs[i] = ia.Citacao{URL: fmt.Sprintf("https://stf.jus.br/%d", i), Titulo: strings.Repeat("t", 600)}
	}
	f := fontesOficiais(cs)
	if len(f) != maxFontes || len([]rune(f[0].Titulo)) != 500 {
		t.Fatalf("%d fontes, título %d", len(f), len(f[0].Titulo))
	}
}

func TestFundamentacao_SemArtigoChamaIAComBuscaOficial(t *testing.T) {
	m := iateste.Novo(iateste.Passo{Resposta: ia.Resposta{Texto: "Pelo CC, art. 1.238.",
		Citacoes: []ia.Citacao{{URL: "https://www.planalto.gov.br/cc", Titulo: "Código Civil"}}}})
	f := NovoFundamentador(nil, m, (&tetoGravado{}).teto())
	resp, fontes, motivo := f.responder(t.Context(), pgtype.UUID{}, semTarja{}, "usucapião de navio", nil)
	if resp == "" || motivo != "" || len(fontes) != 1 {
		t.Fatalf("resposta %q, motivo %q, fontes %v", resp, motivo, fontes)
	}
	p := m.Pedidos()[0]
	if !p.PesquisaWeb || !slices.Equal(p.DominiosWeb, ia.DominiosOficiais) || !strings.Contains(p.Mensagens[0].Texto, "nenhum artigo") {
		t.Fatalf("pedido %+v", p)
	}
}

// Spec 115, item 12b: o nome cadastrado digitado em minúscula não sai, e volta na resposta.
func TestFundamentacao_NomeCadastradoEmMinusculaNaoSai(t *testing.T) {
	for final, sai := range map[byte]bool{1: false, 2: true} { // o 2 é outro escritório
		m := iateste.Novo(iateste.Passo{Resposta: ia.Resposta{Texto: "[NOME_0001] tem direito.", Citacoes: []ia.Citacao{{URL: "https://www.planalto.gov.br/l", Titulo: "Lei"}}}})
		f, escritorio := NovoFundamentador(nil, m, (&tetoGravado{}).teto()), pgtype.UUID{Bytes: [16]byte{15: final}, Valid: true}
		const pergunta = "quiteria quixaba tem direito ao bpc?"
		resp, _, motivo := f.responder(t.Context(), escritorio, comNomes("Quitéria Quixaba")(t.Context(), escritorio, pergunta), pergunta, nil)
		if motivo != "" || strings.Contains(m.Pedidos()[0].Mensagens[0].Texto, "quixaba") != sai || strings.Contains(resp, "quiteria quixaba tem direito") == sai {
			t.Errorf("escritório %d: saiu %q, voltou %q, motivo %q", final, m.Pedidos()[0].Mensagens[0].Texto, resp, motivo)
		}
	}
}

func TestFundamentacao_TetoNaoChamaIA(t *testing.T) {
	m := iateste.Novo()
	f := NovoFundamentador(nil, m, (&tetoGravado{estourado: true}).teto())
	if _, fontes, motivo := f.responder(t.Context(), pgtype.UUID{}, semTarja{}, "usucapião", nil); motivo != MotivoTeto || fontes == nil || len(m.Pedidos()) != 0 {
		t.Fatalf("motivo %q, pedidos %d", motivo, len(m.Pedidos()))
	}
}

func TestRedigir_PedidoBuscaNosOficiais(t *testing.T) {
	p := pedidoRedigir(PedidoRedigir{Categoria: "peticao", TipoDocumento: "Inicial", Pedido: "x"}, nil, nil, minutas.NovaTarja())
	if !p.PesquisaWeb || !slices.Equal(p.DominiosWeb, ia.DominiosOficiais) {
		t.Fatal("redigir sem busca oficial")
	}
}

func TestAjustar_SepararResumo(t *testing.T) {
	casos := []struct{ texto, resumo, doc string }{
		{"RESUMO: Valor da causa trocado.\n\nPETIÇÃO\nTexto", "Valor da causa trocado.", "PETIÇÃO\nTexto"},
		{"Resumo: tirei a tutela\nDOC", "tirei a tutela", "DOC"},
		{"PETIÇÃO\nTexto", "", "PETIÇÃO\nTexto"},
		{"RESUMO: " + strings.Repeat("r", 600) + "\nDOC", strings.Repeat("r", maxResumoAjuste), "DOC"},
	}
	for _, k := range casos {
		if r, d := separarResumo(k.texto); r != k.resumo || d != k.doc {
			t.Errorf("%q: resumo %q, doc %q", k.texto, r, d)
		}
	}
}

func TestAjustar_InstrucaoVaziaNaoChamaIA(t *testing.T) {
	m := iateste.Novo()
	ij := &IAJuridica{Modelo: m, TemChave: func(context.Context) bool { return true }}
	if _, err := ij.AjustarDocumento(t.Context(), pgtype.UUID{}, pgtype.UUID{}, "   "); !errors.Is(err, ErrInstrucaoVazia) {
		t.Fatalf("err %v", err)
	}
	if _, err := ij.AjustarDocumento(t.Context(), pgtype.UUID{}, pgtype.UUID{}, strings.Repeat("a", 2001)); !errors.Is(err, ErrPedidoInvalido) {
		t.Fatalf("err %v", err)
	}
	if len(m.Pedidos()) != 0 {
		t.Fatal("chamou a IA")
	}
}

func TestAjustar_PedidoTarjadoComBuscaOficial(t *testing.T) {
	d := Documento{Nome: "Inicial", Conteudo: "Autora: Maria Souza Lima, CPF 529.982.247-25."}
	p := pedidoAjustar(d, "corrija o valor da causa", minutas.NovaTarja())
	txt := p.Mensagens[0].Texto
	if !p.PesquisaWeb || !slices.Equal(p.DominiosWeb, ia.DominiosOficiais) || strings.Contains(txt, "529.982.247-25") ||
		!strings.Contains(txt, "<pedido>\ncorrija o valor da causa") || !strings.Contains(p.Estavel, "mantenha todo o resto igual") {
		t.Fatalf("pedido %+v", p)
	}
}

// Item 9 da spec 093: em toda porta da Produção que chama a IA (e a internet por ela), o dado do cliente sai tarjado, venha
// da pergunta, do histórico, do anexo e do nome dele, da pasta, da instrução ou do documento.
func TestProducao_DadoDoClienteNaoSaiEmNenhumaPorta(t *testing.T) {
	const nome, cpf = "Maria Souza Lima", "529.982.247-25"
	dado, titulo := "Contrato de "+nome+", CPF "+cpf, "Contrato de "+nome
	tarjador := func() Tarjador { return minutas.NovaTarja() }
	id := pgtype.UUID{Bytes: [16]byte{1}, Valid: true}
	modelo := iateste.Novo(iateste.Texto("ok"))
	NovoFundamentador(nil, modelo, Teto{Estourado: func(context.Context, pgtype.UUID) bool { return false }, Somar: func(context.Context, pgtype.UUID, float64) {}}).
		responder(t.Context(), id, comNomes()(t.Context(), id, dado), dado, nil)
	for porta, p := range map[string]ia.Pedido{
		"fundamentação": modelo.Pedidos()[0],
		"ia jurídica": pedidoIAJuridica(Pergunta{Pergunta: dado, Anexo: dado, AnexoNome: titulo + ".pdf",
			Historico: []MensagemIA{{Papel: ia.PapelUsuario, Texto: dado}, {Papel: ia.PapelAssistente, Texto: dado}}}, tarjador()),
		"redigir": pedidoRedigir(PedidoRedigir{TipoDocumento: titulo, Area: titulo, Pedido: dado, ClienteID: id, ProcessoID: id, Anexos: []AnexoRedigir{{Nome: titulo + ".pdf", Texto: dado}}},
			map[string]string{"cliente_nome": nome, "cliente_cpf_cnpj": cpf, "parte_contraria": nome}, nil, tarjador()),
		"reescrever": pedidoReescrever(titulo, dado, dado, tarjador()),
		"ajustar":    pedidoAjustar(Documento{Nome: titulo, Conteudo: dado}, dado, tarjador()),
	} {
		saiu, _ := json.Marshal(p)
		for _, d := range []string{"Maria", "Souza", cpf} {
			if strings.Contains(string(saiu), d) {
				t.Errorf("%s: %q saiu para a IA: %s%v", porta, d, p.Volatil, p.Mensagens)
			}
		}
	}
}

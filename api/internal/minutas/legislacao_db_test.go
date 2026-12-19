package minutas

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia/iateste"
)

// Spec 056-C3: a legislação escolhida entra na redação, a pesquisa web só na redação, as fontes sem url repetida, o
// custo das buscas somado e a busca desligada refeita sem a ferramenta.

const textoArt186 = "Aquele que, por ação ou omissão voluntária, violar direito e causar dano a outrem comete ato ilícito."

func acervoFalso(context.Context, []ArtigoEscolhido) ([]ArtigoLido, error) {
	return []ArtigoLido{{Norma: "CC", Numero: "Art. 186", Texto: textoArt186}}, nil
}

func (e ambiente) pedirLegislacao(t *testing.T, chave string, extra map[string]any) (int, Minuta) {
	t.Helper()
	corpo := map[string]any{"contatoId": e.a.contato.String(), "titulo": "Petição inicial",
		"instrucao": "Ação de cobrança de aluguel", "documentoIds": []string{}, "chaveIdempotencia": chave}
	for k, v := range extra {
		corpo[k] = v
	}
	bruto, _ := json.Marshal(corpo)
	resp := e.chamar(t, http.MethodPost, "/v1/minutas", "sessao-a", string(bruto))
	var m Minuta
	if resp.Code == http.StatusAccepted {
		if err := json.Unmarshal(resp.Body.Bytes(), &m); err != nil {
			t.Fatal(err)
		}
	} else if !strings.Contains(resp.Body.String(), "title") {
		t.Errorf("erro sem title: %s", resp.Body)
	}
	return resp.Code, m
}

func TestLegislacaoEPesquisaWebNaRedacao(t *testing.T) {
	cit := []ia.Citacao{{URL: "https://stj.jus.br/a", Titulo: "STJ", Trecho: "prazo"}, {URL: "https://stj.jus.br/a", Titulo: "STJ"},
		{URL: "https://tjsp.jus.br/b", Titulo: "TJSP"}}
	e := novoAmbiente(t, etapasAte(ia.Resposta{Texto: "# PETIÇÃO", Citacoes: cit, Uso: ia.Uso{BuscasWeb: 2, CustoCentavos: 2.5}})...)
	e.m.LigarLegislacao(acervoFalso)
	code, m := e.pedirLegislacao(t, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c71",
		map[string]any{"artigos": []map[string]string{{"norma": "CC", "numero": "Art. 186"}}, "pesquisaWeb": true})
	if code != http.StatusAccepted || !m.PesquisaWeb || len(m.Artigos) != 1 {
		t.Fatalf("pedir = %d %+v", code, m)
	}
	e.gerar(t, m.ID)
	ps := e.falso.Pedidos()
	if len(ps) != 3 || ps[0].PesquisaWeb || ps[1].PesquisaWeb || !ps[2].PesquisaWeb {
		t.Fatalf("pedidos = %d; quero a ferramenta só na redação", len(ps))
	}
	conferirSecaoLegislacao(t, ps[2].Mensagens[0].Texto)
	pronta := e.ver(t, m.ID)
	if pronta.Estado != EstadoPronta || pronta.PesquisaWebIndisponivel || len(pronta.Fontes) != 2 || pronta.Fontes[0].Trecho != "prazo" {
		t.Errorf("pronta = %+v; quero 2 fontes sem repetir url", pronta)
	}
	if pronta.CustoCentavos != 3 {
		t.Errorf("custo = %v, quero 0,25 + 0,25 + 2,5 (com as buscas)", pronta.CustoCentavos)
	}
}

func conferirSecaoLegislacao(t *testing.T, red string) {
	t.Helper()
	if !strings.Contains(red, "Legislação e jurisprudência escolhidas") || !strings.Contains(red, textoArt186) || !strings.Contains(red, "[CONFERIR") {
		t.Errorf("redação sem a seção da legislação: %s", red)
	}
}

func TestPesquisaWebDesligadaRefazSemAFerramenta(t *testing.T) {
	passos := redacao("# PETIÇÃO") // a análise usa fatos e o parecer: a estrutura fica de fora
	desligada := iateste.Passo{Erro: fmt.Errorf("chamar: %w", ia.ErrPesquisaWebDesligada)}
	e := novoAmbiente(t, passos[0], desligada, passos[2])
	_, m := e.pedirLegislacao(t, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c72", map[string]any{"pesquisaWeb": true, "modo": "analise"})
	e.gerar(t, m.ID)
	ps := e.falso.Pedidos()
	if len(ps) != 3 || !ps[1].PesquisaWeb || ps[2].PesquisaWeb {
		t.Fatalf("pedidos = %d; quero o parecer refeito sem a ferramenta", len(ps))
	}
	if pronta := e.ver(t, m.ID); pronta.Estado != EstadoPronta || !pronta.PesquisaWebIndisponivel || len(pronta.Fontes) != 0 {
		t.Errorf("pronta = %+v; quero indisponível e sem fontes", pronta)
	}
}

func TestErroDaBuscaMarcaIndisponivel(t *testing.T) {
	e := novoAmbiente(t, etapasAte(ia.Resposta{Texto: "# PETIÇÃO", BuscaFalhou: true})...)
	_, m := e.pedirLegislacao(t, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c73", map[string]any{"pesquisaWeb": true})
	e.gerar(t, m.ID)
	if pronta := e.ver(t, m.ID); pronta.Estado != EstadoPronta || !pronta.PesquisaWebIndisponivel {
		t.Errorf("pronta = %+v; quero pronta e indisponível", pronta)
	}
}

func TestPedidoComLegislacao422(t *testing.T) {
	e := novoAmbiente(t)
	e.m.LigarLegislacao(acervoFalso)
	casos := []struct {
		chave string
		extra map[string]any
		title string
	}{
		{"0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c74", map[string]any{"artigos": []map[string]string{{"norma": "CC", "numero": "Art. 999"}}}, "artigo fora do acervo: CC Art. 999"},
		{"0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c75", map[string]any{"pesquisaWeb": true, "modo": "chat"}, "pesquisa web não se aplica"},
	}
	for _, c := range casos {
		if code, _ := e.pedirLegislacao(t, c.chave, c.extra); code != http.StatusUnprocessableEntity {
			t.Errorf("%v = %d, quero 422 (%s)", c.extra, code, c.title)
		}
	}
	if n := e.contar(t, "SELECT count(*) FROM minutas WHERE tenant_id = $1", e.a.tenant); n != 0 {
		t.Errorf("gravou %d minutas recusadas", n)
	}
}

func TestRedacaoCortadaFalhaSemConcluir(t *testing.T) {
	e := novoAmbiente(t, etapasAte(ia.Resposta{Texto: "# PETIÇÃO pela met", Parada: "max_tokens"})...)
	_, m := e.pedirLegislacao(t, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c76", map[string]any{"pesquisaWeb": true})
	e.gerar(t, m.ID)
	if f := e.ver(t, m.ID); f.Estado != EstadoFalhou || !strings.Contains(f.MotivoFalha, "parou antes de terminar") || f.VersaoAtual != 0 {
		t.Errorf("minuta = %+v; quero falhou com o motivo e sem versão", f)
	}
}

func TestMesmaChaveComOutrosArtigosDevolveAAntiga(t *testing.T) {
	e := novoAmbiente(t)
	e.m.LigarLegislacao(acervoFalso)
	chave := "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c77"
	_, primeira := e.pedirLegislacao(t, chave, map[string]any{"artigos": []map[string]string{{"norma": "CC", "numero": "Art. 186"}}})
	code, segunda := e.pedirLegislacao(t, chave, map[string]any{"artigos": []map[string]string{{"norma": "CC", "numero": "Art. 999"}}})
	if code != http.StatusAccepted || segunda.ID != primeira.ID || len(segunda.Artigos) != 1 || segunda.Artigos[0].Numero != "Art. 186" {
		t.Errorf("repetição = %d %+v; quero a minuta antiga com os artigos dela", code, segunda)
	}
}

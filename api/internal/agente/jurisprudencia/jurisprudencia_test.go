package jurisprudencia

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/minutas"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	mcp "github.com/Crud-Make/nm2/api/internal/plataforma/leis"
)

type chamada struct {
	nome string
	args map[string]any
}

// falso é o servidor do mcp-brasil que guarda o que recebeu, atrás da limpeza de verdade com uma cliente cadastrada.
func falso(t *testing.T, chamadas *[]chamada) *Consulta {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var m struct {
			Method string
			Params struct {
				Name      string
				Arguments map[string]any
			}
		}
		_ = json.NewDecoder(r.Body).Decode(&m)
		switch m.Method {
		case "initialize":
			w.Header().Set("Mcp-Session-Id", "s1")
			_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":1,"result":{}}`))
		case "tools/call":
			*chamadas = append(*chamadas, chamada{m.Params.Name, m.Params.Arguments})
			texto := "REsp 1 - ementa"
			if q, _ := m.Params.Arguments["query"].(string); strings.Contains(q, "tema vazio") {
				texto = "Nenhum acórdão do STJ encontrado para '" + q + "'."
			}
			_, _ = fmt.Fprintf(w, `{"jsonrpc":"2.0","id":1,"result":{"content":[{"type":"text","text":%q}]}}`, texto)
		default:
			w.WriteHeader(http.StatusAccepted)
		}
	}))
	t.Cleanup(s.Close)
	return NovaConsulta(mcp.Novo(s.URL, s.Client()), func(_ context.Context, _ pgtype.UUID, texto, conversa string) (string, bool, error) {
		tema, ok := minutas.TemaPublico(texto, conversa, []string{"Marta Quixabeira Teles"})
		return tema, ok, nil
	})
}

func TestTrechosPedePrecedente(t *testing.T) {
	var ch []chamada
	c := falso(t, &ch)
	ts, err := c.Trechos(t.Context(), pgtype.UUID{}, "qual o entendimento do TST sobre horas in itinere?", "")
	if err != nil || len(ts) != 1 || len(ch) != 1 || ch[0].nome != "jurisprudencia_buscar_jurisprudencia_tst" {
		t.Fatalf("ts=%v err=%v ch=%v", ts, err, ch)
	}
	if ts, _ := c.Trechos(t.Context(), pgtype.UUID{}, "quem cuida do cliente João?", ""); ts != nil || len(ch) != 1 {
		t.Fatalf("pergunta sem precedente foi ao servidor: %v", ch)
	}
}

// Spec 113, item 1: pela busca e pela ferramenta só sai o tema; o que não dá para limpar não chama o servidor.
func TestConsulta_SoOTemaSai(t *testing.T) {
	for _, caso := range []struct{ texto, conversa, quer string }{
		{"jurisprudência sobre aposentadoria rural da Marta Quixabeira Teles", "", "aposentadoria rural"},
		{"julgado de pensão por morte para Quintela", "a cliente Beltrana Quintela quer pensão", "pensão por morte"},
		{"jurisprudência do Tema 1.046 do STF", "", "Tema 1.046"},
		{"precedente da Súmula 331 do TST", "", "Súmula 331"},
		{"precedente REsp 1.061.530", "", "REsp 1.061.530"},
		{"precedente da Marta Quixabeira Teles", "", ""},
		{"jurisprudência " + strings.Repeat("sobre atraso de voo ", 12), "", ""},
	} {
		var ch []chamada
		c := falso(t, &ch)
		_, err := c.Trechos(t.Context(), pgtype.UUID{}, caso.texto, caso.conversa)
		if recusou := errors.Is(err, ErrTemaRecusado); recusou != (caso.quer == "") {
			t.Errorf("%q: erro = %v", caso.texto, err)
		}
		entrada, _ := json.Marshal(map[string]any{"tribunal": "stj", "query": caso.texto, "cliente": "Marta Quixabeira Teles", "tema": 52998224725, "tamanho": 3})
		r := c.executar(t.Context(), equipe.Pedido{Mensagens: []ia.Mensagem{{Papel: ia.PapelUsuario, Texto: caso.conversa}}}, ia.Chamada{Nome: buscarJuris.Nome, Entrada: entrada})
		if caso.quer == "" {
			if len(ch) != 0 || !r.Erro || r.Conteudo != soOTema {
				t.Errorf("%q saiu: %v, resultado %+v", caso.texto, ch, r)
			}
			continue
		}
		if len(ch) != 2 || ch[0].args["query"] != caso.quer || !maps.Equal(ch[1].args, map[string]any{"query": caso.quer, "tamanho": 3.0}) {
			t.Errorf("%q: chamadas = %v, quer %q", caso.texto, ch, caso.quer)
		}
	}
}

// Spec 115, item 12a: o registro guarda o que saiu, igual ao que o servidor recebeu, uma linha por consulta; na recusa, nenhum texto.
func TestConsulta_RegistraOQueSaiu(t *testing.T) {
	var ch []chamada
	var regs []equipe.Registro
	c := falso(t, &ch)
	ctx := equipe.ComRegistro(t.Context(), func(_ context.Context, r equipe.Registro) { regs = append(regs, r) })
	ferramenta := func(texto string) {
		entrada, _ := json.Marshal(map[string]any{"tribunal": "tst", "query": texto, "tamanho": 3})
		c.executar(ctx, equipe.Pedido{}, ia.Chamada{Nome: buscarJuris.Nome, Entrada: entrada})
	}
	_, _ = c.Trechos(ctx, pgtype.UUID{}, "julgado do STF sobre atraso de voo da Marta Quixabeira Teles", "")
	ferramenta("o que o TST decide sobre horas extras?")
	_, _ = c.Trechos(ctx, pgtype.UUID{}, "jurisprudência sobre tema vazio", "")
	if len(regs) != 3 || len(ch) != 3 {
		t.Fatalf("registros = %+v, chamadas = %v", regs, ch)
	}
	for i, r := range regs {
		var saiu struct {
			Ferramenta string
			Argumentos map[string]any
		}
		if err := json.Unmarshal(r.Parametros, &saiu); err != nil || saiu.Ferramenta != ch[i].nome || !maps.Equal(saiu.Argumentos, ch[i].args) {
			t.Errorf("registro %d = %s (%v), o servidor recebeu %v", i, r.Parametros, err, ch[i])
		}
	}
	if regs[0].Resultado != equipe.ResultadoOk || regs[0].Itens != 1 || regs[2].Resultado != equipe.ResultadoErro || ch[1].args["query"] != "horas extras" {
		t.Errorf("registros = %+v, chamadas = %v", regs, ch)
	}

	regs = nil
	_, _ = c.Trechos(ctx, pgtype.UUID{}, "precedente da Marta Quixabeira Teles", "")
	ferramenta("Marta Quixabeira Teles")
	if len(regs) != 2 || len(ch) != 3 {
		t.Fatalf("recusas = %+v, chamadas = %v", regs, ch)
	}
	for _, r := range regs {
		if r.Resultado != equipe.ResultadoRecusada || r.Parametros != nil || r.Itens != 0 || strings.Contains(fmt.Sprintf("%+v", r), "Quixabeira") {
			t.Errorf("recusa registrada = %+v", r)
		}
	}
}

// Servidor fora do ar é erro com o tema, que pode ter saído; a consulta que a resposta de outra área encerrou não é erro.
func TestConsulta_RegistraAFalhaEAEncerrada(t *testing.T) {
	var ch []chamada
	var regs []equipe.Registro
	c := falso(t, &ch)
	c.cli = mcp.Novo("http://127.0.0.1:1", nil)
	ctx, cancelar := context.WithCancel(equipe.ComRegistro(t.Context(), func(_ context.Context, r equipe.Registro) { regs = append(regs, r) }))
	_, _ = c.Trechos(ctx, pgtype.UUID{}, "jurisprudência sobre atraso de voo", "")
	cancelar()
	_, _ = c.Trechos(ctx, pgtype.UUID{}, "jurisprudência sobre atraso de voo", "")
	c.limpar = func(ctx context.Context, _ pgtype.UUID, _, _ string) (string, bool, error) {
		return "", false, ctx.Err()
	}
	_, _ = c.Trechos(ctx, pgtype.UUID{}, "jurisprudência sobre atraso de voo", "") // encerrada antes de sair: nada a registrar
	if len(regs) != 2 || regs[0].Resultado != equipe.ResultadoErro || regs[1].Resultado != equipe.ResultadoOk || regs[1].Itens != 0 {
		t.Fatalf("registros = %+v", regs)
	}
	for _, r := range regs {
		if !strings.Contains(string(r.Parametros), `"query":"atraso voo"`) {
			t.Errorf("registro sem o tema: %+v", r)
		}
	}
}

// Sem conseguir ler os nomes, nada sai, e o modelo é avisado.
func TestConsulta_SemOsNomesNaoSai(t *testing.T) {
	var ch []chamada
	c := falso(t, &ch)
	c.limpar = func(context.Context, pgtype.UUID, string, string) (string, bool, error) {
		return "", false, errors.New("fora")
	}
	_, err := c.Trechos(t.Context(), pgtype.UUID{}, "jurisprudência sobre atraso de voo", "")
	r := c.executar(t.Context(), equipe.Pedido{}, ia.Chamada{Nome: buscarSumulas.Nome, Entrada: json.RawMessage(`{"query":"atraso de voo"}`)})
	if err == nil || !r.Erro || r.Conteudo != naoConsultou || len(ch) != 0 {
		t.Fatalf("err=%v r=%+v ch=%v", err, r, ch)
	}
}

// Nada com essas palavras não pode virar "não existe".
func TestConsulta_BuscaVaziaNaoProvaQueNaoExiste(t *testing.T) {
	var ch []chamada
	c := falso(t, &ch)
	if ts, err := c.Trechos(t.Context(), pgtype.UUID{}, "jurisprudência sobre tema vazio", ""); ts != nil || !errors.Is(err, ErrVoltouVazia) {
		t.Errorf("trechos = %v, %v", ts, err)
	}
	r := c.executar(t.Context(), equipe.Pedido{}, ia.Chamada{Nome: buscarSumulas.Nome, Entrada: json.RawMessage(`{"query":"tema vazio"}`)})
	if len(ch) != 2 || !r.Erro || r.Conteudo != naoProva {
		t.Errorf("ferramenta = %+v, chamadas = %v", r, ch)
	}
}

// O tribunal exige todas as palavras: a pergunta escrita inteira voltava vazia no STF e no STJ (medido em 29/12/2026).
func TestSoOsTermos(t *testing.T) {
	for texto, quer := range map[string]string{
		"qual o entendimento do STF sobre direito ao esquecimento?": "direito esquecimento",
		"Como o STJ decide dano moral em atraso de voo?":            "dano moral atraso voo",
		"o que o STJ entende: tem súmula vinculante?":               "súmula vinculante",
		`"horas in itinere"`:    `"horas in itinere"`,
		"jurisprudência do STJ": "jurisprudência do STJ",
	} {
		if veio := soOsTermos(texto); veio != quer {
			t.Errorf("%q = %q, quer %q", texto, veio, quer)
		}
	}
}

func TestNoServidor(t *testing.T) {
	a := map[string]any{"tribunal": "stj", "query": "x"}
	if n, ok := noServidor("buscar_jurisprudencia", a); !ok || n != "jurisprudencia_buscar_jurisprudencia_stj" || a["tribunal"] != nil {
		t.Fatalf("n=%s a=%v", n, a)
	}
	if _, ok := noServidor("buscar_jurisprudencia", map[string]any{"tribunal": "trf1"}); ok {
		t.Fatal("tribunal fora da lista passou")
	}
	if n, _ := noServidor("buscar_sumulas", map[string]any{}); n != "jurisprudencia_buscar_sumulas" {
		t.Fatal(n)
	}
}

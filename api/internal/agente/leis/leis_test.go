package leis

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	mcp "github.com/Crud-Make/nm2/api/internal/plataforma/leis"
)

// servidor MCP falso: initialize devolve sessão; tools/call responde por SSE e confere a sessão.
func falso(t *testing.T, chamadas *[]string) *mcp.Cliente {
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
			if r.Header.Get("Mcp-Session-Id") != "s1" {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			*chamadas = append(*chamadas, m.Params.Name+":"+m.Params.Arguments["norma"].(string)+":"+m.Params.Arguments["artigo"].(string))
			w.Header().Set("Content-Type", "text/event-stream")
			_, _ = w.Write([]byte("event: message\ndata: {\"jsonrpc\":\"2.0\",\"id\":1,\"result\":{\"content\":[{\"type\":\"text\",\"text\":\"Art. 482 ... fonte https://normas.leg.br/x\"}]}}\n\n"))
		default:
			w.WriteHeader(http.StatusAccepted)
		}
	}))
	t.Cleanup(s.Close)
	return mcp.Novo(s.URL, s.Client())
}

func TestTrechosLeArtigoCitado(t *testing.T) {
	var chamadas []string
	ts, err := Trechos(t.Context(), falso(t, &chamadas), "o que diz o art. 482 da CLT?")
	if err != nil || len(ts) != 1 || !strings.Contains(ts[0], "normas.leg.br") || !strings.Contains(ts[0], AvisoVigencia) {
		t.Fatalf("trechos = %v, %v", ts, err)
	}
	if len(chamadas) != 1 || chamadas[0] != "ler_artigo:CLT:482" {
		t.Fatalf("chamadas = %v", chamadas)
	}
}

// Spec 092, regra 4: a lei lida para a busca do acervo fica registrada no nome da ferramenta; a que outra área encerrou não é erro.
func TestTrechos_ConsultaFicaRegistrada(t *testing.T) {
	encerrado, encerrar := context.WithCancel(t.Context())
	encerrar()
	for _, c := range []struct {
		ctx                             context.Context
		pergunta, ferramenta, resultado string
	}{
		{t.Context(), "o que diz o art. 482 da CLT?", lerArtigo.Nome, equipe.ResultadoOk},
		{t.Context(), "o que a CLT diz de férias?", buscarLei.Nome, equipe.ResultadoOk},
		{encerrado, "o que diz o art. 482 da CLT?", lerArtigo.Nome, equipe.ResultadoOk},
	} {
		var regs []equipe.Registro
		ctx := equipe.ComRegistro(c.ctx, func(_ context.Context, r equipe.Registro) { regs = append(regs, r) })
		_, _ = Trechos(ctx, queEntende(t, new([]string), "CLT"), c.pergunta)
		if len(regs) != 1 || regs[0].Ferramenta != c.ferramenta || regs[0].Resultado != c.resultado {
			t.Errorf("%q: registro = %+v, quer %s %s", c.pergunta, regs, c.ferramenta, c.resultado)
		}
	}
}

func TestTrechosSemLeiOuDesligado(t *testing.T) {
	var chamadas []string
	if ts, _ := Trechos(t.Context(), falso(t, &chamadas), "quem cuida do cliente João?"); ts != nil || len(chamadas) != 0 {
		t.Fatalf("pergunta sem lei foi ao leis-mcp: %v", chamadas)
	}
	if ts, err := Trechos(t.Context(), mcp.Novo("", nil), "art. 1 da CLT"); ts != nil || err != nil {
		t.Fatal("desligado deveria devolver nada")
	}
}

// queEntende é um leis-mcp que só entende as normas dadas, como o de verdade: a forma composta ele recusa.
func queEntende(t *testing.T, chamadas *[]string, normas ...string) *mcp.Cliente {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var m struct {
			Method string
			Params struct {
				Arguments struct{ Norma, Referencia, Artigo string }
			}
		}
		_ = json.NewDecoder(r.Body).Decode(&m)
		if m.Method != "tools/call" {
			_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":1,"result":{}}`))
			return
		}
		a := m.Params.Arguments
		norma := a.Norma + a.Referencia
		*chamadas = append(*chamadas, norma)
		texto, erro := "Texto de "+norma, false
		if !slices.Contains(normas, norma) {
			texto, erro = "Não entendi a referência '"+norma+"'.", true
		} else if a.Artigo == "9999" {
			texto, erro = "Art. 9999 não encontrado. Sugestões: Art. 999.", true
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"jsonrpc": "2.0", "id": 1, "result": map[string]any{
			"isError": erro, "content": []map[string]string{{"type": "text", "text": texto}}}})
	}))
	t.Cleanup(s.Close)
	return mcp.Novo(s.URL, s.Client())
}

func TestExecutar_NormaCompostaETentadaMaisUmaVez(t *testing.T) {
	aceitas := []string{"CPC", "Lei nº 13.105/2015", "Lei 13.105/2015", "Lei 3.071/1916", "Código de Processo Penal", "CC", "Código Civil", "LC 123/2006"}
	casos := []struct {
		ferramenta, campo, enviada string
		chamadas                   []string
		erro                       bool
	}{
		{"buscar_lei", "referencia", "CPC", []string{"CPC"}, false},
		{"buscar_lei", "referencia", "CPC (Lei nº 13.105/2015)", []string{"CPC (Lei nº 13.105/2015)", "Lei nº 13.105/2015"}, false},
		{"ler_artigo", "norma", "Código de Processo Civil Lei 13.105/2015", []string{"Código de Processo Civil Lei 13.105/2015", "Lei 13.105/2015"}, false},
		{"buscar_no_texto_da_lei", "norma", "Código de Processo Penal (CPP)", []string{"Código de Processo Penal (CPP)", "Código de Processo Penal"}, false},
		{"ler_artigo", "norma", "CC de 2002", []string{"CC de 2002", "CC"}, false},
		{"buscar_lei", "referencia", "LC 123/2006 (Simples Nacional)", []string{"LC 123/2006 (Simples Nacional)", "LC 123/2006"}, false},
		// O nome sozinho levaria ao código de hoje; o número é o da norma pedida.
		{"ler_artigo", "norma", "Código Civil de 1916 (Lei 3.071/1916)", []string{"Código Civil de 1916 (Lei 3.071/1916)", "Lei 3.071/1916"}, false},
		// Sem outra norma dentro do texto, a recusa segue; a segunda recusa não vira terceira chamada.
		{"buscar_lei", "referencia", "lei do bem viver", []string{"lei do bem viver"}, true},
		{"buscar_lei", "referencia", "Lei 1/1900", []string{"Lei 1/1900"}, true},
		{"buscar_lei", "referencia", "Código Penal Militar (CPM)", []string{"Código Penal Militar (CPM)", "Código Penal Militar"}, true},
	}
	for _, c := range casos {
		t.Run(c.enviada, func(t *testing.T) {
			var chamadas []string
			r := New(queEntende(t, &chamadas, aceitas...), nil).executar(t.Context(), equipe.Pedido{},
				ia.Chamada{Nome: c.ferramenta, Entrada: json.RawMessage(fmt.Sprintf(`{%q:%q}`, c.campo, c.enviada))})
			if r.Erro != c.erro || !slices.Equal(chamadas, c.chamadas) {
				t.Errorf("resultado = %+v, chamadas = %q, quero %q", r, chamadas, c.chamadas)
			}
			if c.erro && !strings.Contains(r.Conteudo, "Não entendi a referência") {
				t.Errorf("o motivo não chegou ao modelo: %q", r.Conteudo)
			}
		})
	}
}

func TestExecutar_MotivoDoServidorChegaAoModeloERedeNao(t *testing.T) {
	var chamadas []string
	artigo := ia.Chamada{Nome: "ler_artigo", Entrada: json.RawMessage(`{"norma":"CPC","artigo":"9999"}`)}
	r := New(queEntende(t, &chamadas, "CPC"), nil).executar(t.Context(), equipe.Pedido{}, artigo)
	if !r.Erro || !strings.Contains(r.Conteudo, "Art. 9999 não encontrado. Sugestões: Art. 999.") || len(chamadas) != 1 {
		t.Errorf("artigo que não existe = %+v, chamadas = %q", r, chamadas)
	}
	fora := httptest.NewServer(http.NotFoundHandler())
	fora.Close()
	if r = New(mcp.Novo(fora.URL, nil), nil).executar(t.Context(), equipe.Pedido{}, artigo); !r.Erro || r.Conteudo != "Não consegui consultar a legislação agora; diga isso à pessoa." {
		t.Errorf("servidor fora = %+v", r)
	}
}

// A recusa do servidor repete o que foi consultado: o modelo recebe o motivo e o log fica só com o tipo do erro.
func TestExecutar_ConsultadoNaoVaiAoLog(t *testing.T) {
	var log bytes.Buffer
	antes := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&log, nil)))
	t.Cleanup(func() { slog.SetDefault(antes) })
	r := New(queEntende(t, new([]string)), nil).executar(t.Context(), equipe.Pedido{},
		ia.Chamada{Nome: "buscar_lei", Entrada: json.RawMessage(`{"referencia":"pensão de Fulana Fictícia"}`)})
	if !r.Erro || !strings.Contains(r.Conteudo, "Não entendi a referência 'pensão de Fulana Fictícia'") {
		t.Errorf("o motivo não chegou ao modelo: %+v", r)
	}
	if !strings.Contains(log.String(), mcp.ErrFerramenta.Error()) || strings.Contains(log.String(), "Fulana") {
		t.Errorf("log = %s", log.String())
	}
}

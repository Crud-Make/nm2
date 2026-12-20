package registros

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/Crud-Make/nm2/api/internal/historico"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

func TestDataExibida(t *testing.T) {
	quatro := time.Date(2026, 3, 10, 7, 0, 0, 0, time.UTC)    // 04:00 em São Paulo
	meiaNoite := time.Date(2026, 3, 25, 3, 0, 0, 0, time.UTC) // 00:00 em São Paulo
	viraDia := time.Date(2026, 4, 1, 1, 30, 0, 0, time.UTC)   // 31/03 22:30 em São Paulo
	casos := map[string]*time.Time{
		"10/03/2026 04:00 (America/Sao_Paulo)": &quatro,
		"25/03/2026":                           &meiaNoite,
		"31/03/2026 22:30 (America/Sao_Paulo)": &viraDia,
		"":                                     nil,
	}
	for quis, t0 := range casos {
		if got := DataExibida(t0); got != quis {
			t.Errorf("%v: %q, quis %q", t0, got, quis)
		}
	}
}

func TestParaModelo_TextoCruSaiQuandoHaInstante(t *testing.T) {
	cru, ruim := "03/10/2026 04:00 AM (America/Sao_Paulo)", "amanhã cedo"
	em := time.Date(2026, 3, 10, 7, 0, 0, 0, time.UTC)
	p := historico.Pagina{Itens: []historico.ItemRegistro{
		{IDExterno: "a1", PrazoTexto: &cru, PrazoEm: &em, InicioTexto: &ruim},
		{IDExterno: "a2"},
	}}
	b, err := json.Marshal(paraModelo(p))
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	for _, quer := range []string{`"prazoExibido":"10/03/2026 04:00 (America/Sao_Paulo)"`, `"prazoEm":"2026-03-10T07:00:00Z"`,
		`"inicioTextoNaoData":"amanhã cedo"`, `"idExterno":"a2"`} {
		if !strings.Contains(s, quer) {
			t.Errorf("falta %s em %s", quer, s)
		}
	}
	for _, nao := range []string{"AM", `"prazoTexto"`, `"inicioTexto"`, "03/10/2026"} {
		if strings.Contains(s, nao) {
			t.Errorf("%s não vai ao modelo: %s", nao, s)
		}
	}
	if got := paraModelo(historico.Contagem{Total: 1}); got.(historico.Contagem).Total != 1 {
		t.Fatal("contagem muda")
	}
}

// Com o módulo real: o c01 do fixture tem o texto americano "03/10/2026 04:00 AM" e o módulo lê 10 de março.
func TestIntegrado_PrazoExibidoSemInversao(t *testing.T) {
	a := novoAmbiente(t)
	ctx, _ := gravados(t)
	r, _ := New(a.m, nil).Chamar(ctx, a.admin, ia.Chamada{Nome: ListarRegistros.Nome,
		Entrada: json.RawMessage(`{"entidade":"clickup_tarefa","filtros":{"ids":["c01"]}}`)})
	var p struct {
		Itens []map[string]any `json:"itens"`
	}
	if r.Erro || json.Unmarshal([]byte(r.Conteudo), &p) != nil || len(p.Itens) != 1 {
		t.Fatalf("listar c01: %+v", r)
	}
	it := p.Itens[0]
	if it["prazoExibido"] != "10/03/2026 04:00 (America/Sao_Paulo)" || it["prazoTexto"] != nil || it["prazoEm"] == nil {
		t.Fatalf("c01: %v", it)
	}
}

// O prompt manda copiar a data exibida, dá as frases fixas de ausência e manda o rastreio à ferramenta.
func TestPrompt_DatasAusenciaERastreio(t *testing.T) {
	for _, quer := range []string{"DD/MM/AAAA", "prazoExibido", "nunca AM/PM nem mês/dia", "rastrear_fotografia",
		"Sem informação: o campo <campo> não existe nos registros do ClickUp.",
		"Sem informação: a tarefa <id> não tem <campo> preenchido no registro.",
		"Sem informação: a tarefa <id> não foi localizada nos registros que você pode ver.",
		"Se esse dado estiver em algum documento, você pode perguntar ao acervo; não sei se ele está lá.",
		"Nunca cite total que não foi pedido"} {
		if !strings.Contains(prompt, quer) {
			t.Errorf("prompt sem %q", quer)
		}
	}
}

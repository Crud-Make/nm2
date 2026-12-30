package tarefa

import (
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

func TestTitulosPrivados_Citado(t *testing.T) {
	longo := "Elaborar a contestação do processo trabalhista movido pela ex-secretária contra a sociedade"
	ts := indexarTitulos([]string{"Separação do sócio", "Contrato", "RH", "Caso Eva", "!!!", longo})
	for texto, quer := range map[string]bool{
		"":                                     false,
		"A SEPARACAO  do\nsócio é sexta":       true,
		"separac\u0327a\u0303o do so\u0301cio": true, // acento separado da letra
		"(separação/do-sócio)":                 true,
		"separação do sócios":                  false, // palavra inteira
		"preseparação do sócio":                false,
		"o contrato vence":                     false, // palavra comum
		"a tarefa Contrato vence":              true,
		"as tarefas do RH":                     false, // curto demais
		"caso Eva":                             true,
		"todo caso, eva":                       true, // pontuação não separa: na dúvida, esconde
		"fazer: " + longo:                      true,
		"fazer: " + longo[:70] + "…":           true,
		`Errei em "e a separação do s…" hoje`:  true,
		`Errei em "e a separação do s..." ok`:  true,
		`Errei em "e a separação…" hoje`:       false,
	} {
		if ts.Citado("nada", texto) != quer {
			t.Errorf("%q: quer %v", texto, quer)
		}
	}
	var nulo *TitulosPrivados
	if nulo.Citado("Separação do sócio") {
		t.Error("nulo achou")
	}
}

// O título que o índice não guarda ainda é tarefa privada, e o espaço sem tarefa ainda é espaço privado.
func TestTitulosPrivados_OQueHa(t *testing.T) {
	for _, c := range []struct {
		titulos         []string
		espaco, tarefas bool
	}{{nil, false, false}, {[]string{""}, true, false}, {[]string{"", "RH"}, true, true}} {
		if ts := indexarTitulos(c.titulos); ts.TemEspaco != c.espaco || ts.TemTarefa != c.tarefas {
			t.Errorf("%q: espaço = %v, tarefa = %v", c.titulos, ts.TemEspaco, ts.TemTarefa)
		}
	}
}

// Custo de uma leitura com 20 mil tarefas privadas e 500 memórias: MEDIR_MEMORIAS=1.
func TestTitulosPrivados_Custo(t *testing.T) {
	if os.Getenv("MEDIR_MEMORIAS") == "" {
		t.Skip("medição sob demanda")
	}
	pool := testebanco.Pool(t)
	c := novoClickNM(t, pool)
	_, lista, _ := privado(t, pool, c)
	if _, err := pool.Exec(t.Context(), `INSERT INTO tarefas (tenant_id, descricao, origem, lista_id)
		SELECT $1, 'Elaborar petição inicial do cliente número ' || g || ' contra a seguradora', 'pessoa', $2 FROM generate_series(1, 20000) g`,
		c.tenant, lista); err != nil {
		t.Fatal(err)
	}
	memoria := strings.Repeat("Elaborar petição inicial do cliente número novo com a equipe… ", 8)[:480]
	quem := atendenteNovo(t, pool, c.escritorio)
	for range 5 {
		ini := time.Now()
		ts, err := TitulosOcultosDe(t.Context(), pool, quem)
		if err != nil || len(ts.frases) != 20000 {
			t.Fatal(len(ts.frases), err)
		}
		leu := time.Since(ini)
		ini = time.Now()
		for i := range 500 {
			ts.Citado(fmt.Sprint(memoria, i))
		}
		t.Logf("ler e indexar 20 mil títulos: %v; conferir 500 memórias de ~480 letras: %v", leu, time.Since(ini))
	}
}

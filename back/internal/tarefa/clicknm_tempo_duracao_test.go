package tarefa

import "testing"

// Spec 055-G, item 48: a duração em texto livre; número sozinho são minutos; de 1 min a 24 h.
func TestLerDuracao(t *testing.T) {
	casos := []struct {
		texto string
		seg   int32
		ok    bool
	}{
		{"1h 15m", 4500, true}, {"1h15", 4500, true}, {"90m", 5400, true}, {"90", 5400, true},
		{"1,5h", 5400, true}, {"1.5h", 5400, true}, {"2h", 7200, true}, {"45min", 2700, true},
		{" 2H 30MIN ", 9000, true}, {"1", 60, true}, {"24h", 86400, true},
		{"", 0, false}, {"0", 0, false}, {"24h 1m", 0, false}, {"abc", 0, false}, {"1,5", 0, false},
		{"h", 0, false}, {"-5m", 0, false}, {"1h 15m 3s", 0, false}, {"=1h", 0, false},
	}
	for _, c := range casos {
		seg, ok := lerDuracao(c.texto)
		if ok != c.ok || seg != c.seg {
			t.Errorf("lerDuracao(%q) = %d, %v; quer %d, %v", c.texto, seg, ok, c.seg, c.ok)
		}
	}
}

// Decisão 024: o CSV da folha sai com BOM, ';' e a célula que começa com =, +, -, @ protegida.
func TestFolhaCSVComBOMESeparadorEProtecao(t *testing.T) {
	f := FolhaDeHoras{Dias: []string{"2026-11-02", "2026-11-03", "2026-11-04", "2026-11-05", "2026-11-06", "2026-11-07", "2026-11-08"},
		Linhas:       []LinhaDaFolha{{Tarefa: tarefaResumida{Descricao: "=HYPERLINK(\"x\")"}, SegundosPorDia: []int64{3600, 0, 0, 0, 0, 0, 90}, TotalSeg: 3690}},
		TotaisPorDia: []int64{3600, 0, 0, 0, 0, 0, 90}, TotalSeg: 3690, TotalFaturavelSeg: 1800}
	b, err := folhaCSV(f)
	if err != nil {
		t.Fatal(err)
	}
	quer := "\ufeffTarefa;02/11/2026;03/11/2026;04/11/2026;05/11/2026;06/11/2026;07/11/2026;08/11/2026;Total\r\n" +
		"\"'=HYPERLINK(\"\"x\"\")\";1:00;0:00;0:00;0:00;0:00;0:00;0:01;1:01\r\n" +
		"Total;1:00;0:00;0:00;0:00;0:00;0:00;0:01;1:01\r\n" +
		"Faturável;;;;;;;;0:30\r\n"
	if string(b) != quer {
		t.Fatalf("CSV =\n%q\nquer\n%q", b, quer)
	}
}

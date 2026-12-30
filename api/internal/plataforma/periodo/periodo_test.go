package periodo

import (
	"strings"
	"testing"
	"time"
)

// Spec 116, item 2: os dois dias entram inteiros no fuso de São Paulo, também para a data guardada em 00:00 UTC.
func TestLer_Bordas(t *testing.T) {
	d, recusa := Ler("2027-01-04", " 2027-01-10 ")
	if recusa != "" || d.String() != "de 04/01/2027 a 10/01/2027, os dois dias incluídos" {
		t.Fatalf("período = %s, %q", d, recusa)
	}
	for instante, quero := range map[string]bool{
		"2027-01-04T02:59:59Z": false, "2027-01-04T03:00:00Z": true, // 23:59 da véspera e 00:00 do primeiro dia
		"2027-01-11T02:59:59Z": true, "2027-01-11T03:00:00Z": false,
	} {
		em, err := time.Parse(time.RFC3339, instante)
		if err != nil {
			t.Fatal(err)
		}
		if d.Tem(em) != quero {
			t.Errorf("Tem(%s) = %v", instante, !quero)
		}
	}
	for dia, quero := range map[int]bool{3: false, 4: true, 10: true, 11: false} {
		if em := time.Date(2027, 1, dia, 0, 0, 0, 0, time.UTC); d.TemDia(em) != quero {
			t.Errorf("TemDia(%d) = %v", dia, !quero)
		}
	}
}

func TestLer_UmLadoSo(t *testing.T) {
	antigo, distante := time.Date(2001, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(2090, 1, 1, 0, 0, 0, 0, time.UTC)
	for _, c := range []struct {
		de, ate, texto     string
		doPassado, doLonge bool
	}{
		{"", "", "sem limite de dias", true, true},
		{"2027-01-04", "", "de 04/01/2027 em diante", false, true},
		{"", "2027-01-04", "até 04/01/2027", true, false},
		{"2027-01-04", "2027-01-04", "de 04/01/2027 a 04/01/2027, os dois dias incluídos", false, false},
	} {
		d, recusa := Ler(c.de, c.ate)
		if recusa != "" || d.String() != c.texto || d.Vazio() != (c.de+c.ate == "") || d.Tem(antigo) != c.doPassado || d.Tem(distante) != c.doLonge {
			t.Errorf("Ler(%q, %q) = %s, %q", c.de, c.ate, d, recusa)
		}
	}
}

func TestLer_Recusa(t *testing.T) {
	for _, c := range [][3]string{
		{"04/01/2027", "", "AAAA-MM-DD"}, {"", "2027-02-30", "AAAA-MM-DD"}, {"amanhã", "2027-01-04", "AAAA-MM-DD"},
		{"2027-01-05", "2027-01-04", "Período invertido"},
	} {
		if d, recusa := Ler(c[0], c[1]); !strings.Contains(recusa, c[2]) || !d.Vazio() {
			t.Errorf("Ler(%q, %q) = %s, %q", c[0], c[1], d, recusa)
		}
	}
}

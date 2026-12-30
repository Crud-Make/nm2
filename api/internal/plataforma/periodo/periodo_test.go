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

// Só o período que para na sexta ou no sábado deixa dia de fora da semana.
func TestFimDeSemanaDepois(t *testing.T) {
	for ate, quero := range map[string][2]bool{"2027-01-07": {}, "2027-01-08": {true, true}, "2027-01-09": {false, true}, "2027-01-10": {}, "": {}} {
		d, _ := Ler("", ate)
		resto := d.FimDeSemanaDepois()
		for i, dia := range []int{9, 10} {
			if em := time.Date(2027, 1, dia, 0, 0, 0, 0, time.UTC); resto.TemDia(em) != quero[i] {
				t.Errorf("até %q: dia %d = %v", ate, dia, !quero[i])
			}
		}
		if resto.TemDia(time.Date(2027, 1, 11, 0, 0, 0, 0, time.UTC)) || resto.TemDia(time.Date(2027, 1, 8, 0, 0, 0, 0, time.UTC)) {
			t.Errorf("até %q: passou do fim de semana", ate)
		}
	}
}

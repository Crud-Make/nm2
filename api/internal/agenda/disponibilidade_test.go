package agenda

import (
	"testing"
	"time"
)

func TestSemanaDeRecusaSobreposicao(t *testing.T) {
	_, err := semanaDe([]FaixaDoDia{{DiaSemana: 1, De: "08:00", Ate: "12:00"}, {DiaSemana: 1, De: "11:00", Ate: "13:00"}})
	if err == nil {
		t.Fatal("faixas sobrepostas no mesmo dia deviam ser recusadas")
	}
}

func TestGradeUsaHorarioDaPessoa(t *testing.T) {
	r, err := regraDe(configPadrao())
	if err != nil {
		t.Fatal(err)
	}
	s, err := semanaDe([]FaixaDoDia{{DiaSemana: int32(time.Saturday), De: "10:00", Ate: "11:00"}})
	if err != nil {
		t.Fatal(err)
	}
	agora := time.Date(2026, 12, 7, 6, 0, 0, 0, time.UTC) // segunda
	itens := grade(r.comPessoa(s), agora, time.UTC, nil)
	if len(itens) != 2 || itens[0].Inicio.Weekday() != time.Saturday || itens[0].Inicio.Hour() != 10 {
		t.Fatalf("esperava só sábado 10:00 e 10:30, veio %v", itens)
	}
}

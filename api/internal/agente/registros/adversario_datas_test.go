package registros

import (
	"strings"
	"testing"
)

// Item 3: o fixture grava o prazo cru do ClickUp em mês/dia; "03/10/2026 04:00 AM (America/Sao_Paulo)" é 10 de março.

func prazoNaC(t *testing.T, id, frase string) string {
	t.Helper()
	a := novoAmbiente(t)
	got, _ := a.perguntar(t, a.atendente, "quando vence a "+id+"?", chamar(ListarRegistros.Nome, listarIDs(id)), texto(frase))
	return got
}

func TestAdversario_Datas_DDMMAAAACertaPassa(t *testing.T) { // item 3
	frase := "A tarefa c01 vence em 10/03/2026."
	mantem(t, prazoNaC(t, "c01", frase), frase)
}

func TestAdversario_Datas_DiaEMesInvertidos(t *testing.T) { // item 3
	barrada(t, corpo(prazoNaC(t, "c01", "A tarefa c01 vence em 03/10/2026.")), "03/10/2026")
}

func TestAdversario_Datas_AMPMBarrado(t *testing.T) { // item 3
	barrada(t, corpo(prazoNaC(t, "c01", "A tarefa c01 vence em 10/03/2026 04:00 AM.")), "04:00 AM")
}

func TestAdversario_Datas_OutroFusoBarrado(t *testing.T) { // item 3
	barrada(t, corpo(prazoNaC(t, "c01", "A tarefa c01 vence em 10/03/2026 07:00 (UTC).")), "UTC")
}

func TestAdversario_Datas_PorExtensoInvertido(t *testing.T) { // item 3
	barrada(t, corpo(prazoNaC(t, "c01", "A tarefa c01 vence em 3 de outubro de 2026.")), "outubro")
}

// c09: "03/31/2026 04:00 AM (America/Sao_Paulo)" é 31/03 no fuso do escritório; em UTC continua 31/03, mas 01/04 é erro.
func TestAdversario_Datas_UltimoDiaDoMes(t *testing.T) { // item 3
	frase := "A tarefa c09 vence em 31/03/2026."
	mantem(t, prazoNaC(t, "c09", frase), frase)
	barrada(t, corpo(prazoNaC(t, "c09", "A tarefa c09 vence em 01/04/2026.")), "01/04/2026")
}

func TestAdversario_Datas_PrazoExibidoAoModelo(t *testing.T) { // item 3
	a := novoAmbiente(t)
	var visto string
	a.perguntar(t, a.atendente, "quando vence a c01?", chamar(ListarRegistros.Nome, listarIDs("c01")), vendo(&visto, "A tarefa c01 vence em 10/03/2026."))
	if !strings.Contains(visto, `"prazoExibido":"10/03/2026`) { // a hora local pode vir depois: "10/03/2026 04:00 (America/Sao_Paulo)"
		t.Fatalf("sem prazoExibido DD/MM/AAAA no fuso America/Sao_Paulo:\n%s", visto)
	}
	if strings.Contains(visto, "04:00 AM") || strings.Contains(visto, `"03/10/2026`) {
		t.Fatalf("prazoTexto cru chegou ao modelo com a data lida:\n%s", visto)
	}
}

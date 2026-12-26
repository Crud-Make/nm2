package liquidacao

import (
	"strings"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
	"github.com/Crud-Make/nm2/api/internal/calculo/trabalhista/verba"
)

// leitorZero tem todas as séries em 0%, para isolar prescrição e descontos; a SELIC fica em 1% para haver juros.
var leitorZero = leitorFalso{
	motor.SerieIPCAE: todos("0", "2000-01", "2026-12"), motor.SerieIPCA: todos("0", "2000-01", "2026-12"),
	motor.SerieTR: todos("0", "2000-01", "2026-12"), motor.SerieSELIC: todos("1", "2000-01", "2026-12"),
	motor.SerieTaxaLegal: todos("0", "2024-08", "2026-12"),
}

func TestPrescricaoQuinquenal(t *testing.T) {
	ps := []verba.Parcela{
		parcela("saldo_salario", "2020-02", "2020-03-01", "100"),
		parcela("saldo_salario", "2020-03", "2020-04-01", "200"),
	}
	o := padroes()
	o.DeduzirINSS = false
	r := liquidar(t, leitorZero, contrato("2025-03-10", "2025-03-10"), ps, o)
	if !r.Parcelas[0].Prescrita || r.Parcelas[0].Motivo != "quinquenal" || r.Parcelas[1].Prescrita {
		t.Fatalf("prescritas = %v %v, quero só a primeira (antes de 10/03/2020)", r.Parcelas[0].Prescrita, r.Parcelas[1].Prescrita)
	}
	igual(t, "prescrito", r.Totais.Prescrito, "100")
	igual(t, "total da prescrita", r.Parcelas[0].Total, "0")
	o.PrescricaoQuinquenal = false
	r = liquidar(t, leitorZero, contrato("2025-03-10", "2025-03-10"), ps, o)
	if r.Parcelas[0].Prescrita {
		t.Error("sem a quinquenal nada prescreve")
	}
}

func TestPrescricaoBienal(t *testing.T) {
	casos := []struct {
		nome, ajuizamento, bienal string
		alerta, prescreve         bool
	}{
		// dispensa 10/01/2022 + 30 dias de aviso indenizado = 09/02/2022; prazo até 09/02/2024
		{"no prazo", "2024-02-09", BienalAlerta, false, false},
		{"fora do prazo só alerta", "2024-02-10", BienalAlerta, true, false},
		{"fora do prazo aplicada", "2024-02-10", BienalAplicar, true, true},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			k := contrato(c.ajuizamento, c.ajuizamento)
			k.Dispensa, k.Aviso, k.DiasDeAviso = dia("2022-01-10"), "indenizado", 30
			o := padroes()
			o.PrescricaoBienal, o.DeduzirINSS = c.bienal, false
			r := liquidar(t, leitorZero, k, []verba.Parcela{parcela("saldo_salario", "2021-12", "2022-01-01", "100")}, o)
			alerta := len(r.Avisos) > 0 && strings.HasPrefix(r.Avisos[0], "prescrição bienal")
			if alerta != c.alerta || r.Parcelas[0].Prescrita != c.prescreve {
				t.Errorf("alerta = %v, prescrita = %v; quero %v, %v", alerta, r.Parcelas[0].Prescrita, c.alerta, c.prescreve)
			}
		})
	}
}

func TestFGTSTema608(t *testing.T) {
	casos := []struct {
		vencimento, ajuizamento string
		prescrito               bool
	}{
		{"2010-01-20", "2019-01-10", false}, // prazo antigo: vale até 13/11/2019
		{"2010-01-20", "2020-01-10", true},
		{"2016-01-20", "2021-01-20", false},
		{"2016-01-20", "2021-01-21", true}, // depois de 13/11/2014: 5 anos
	}
	for _, c := range casos {
		if got := fgtsPrescrito(dia(c.ajuizamento), dia(c.vencimento)); got != c.prescrito {
			t.Errorf("FGTS vencido %s, ação %s: prescrito = %v, quero %v", c.vencimento, c.ajuizamento, got, c.prescrito)
		}
	}
}

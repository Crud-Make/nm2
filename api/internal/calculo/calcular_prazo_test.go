package calculo

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/Crud-Make/nm2/api/internal/plataforma/calendario"
)

func diaISO(s string) time.Time {
	d, err := time.Parse(time.DateOnly, s)
	if err != nil {
		panic(err)
	}
	return d
}

func prazo(data, forma string, dias int) EntradaPrazo {
	return EntradaPrazo{Data: diaISO(data), Forma: forma, Dias: dias, EmDiasUteis: true, Beneficio: "nenhum",
		ProcessoEletronico: true, Calendario: calendario.Opcoes{Forenses: true, Suspensao: true}}
}

// Uma linha por regra B1-B11 da spec 035, com o calendário de 2026 conferido à mão.
func TestCalcularPrazo(t *testing.T) {
	semForenses := prazo("2026-02-12", "correio", 3)
	semForenses.Calendario.Forenses = false
	semSuspensao := prazo("2026-12-18", "correio", 1)
	semSuspensao.Calendario.Suspensao = false
	local := prazo("2026-03-18", "correio", 1)
	local.Calendario.Locais = map[time.Time]string{diaISO("2026-03-19"): "São José"}
	corridos := prazo("2026-03-05", "correio", 10)
	corridos.EmDiasUteis = false
	corridosNaSexta := prazo("2026-03-06", "correio", 30)
	corridosNaSexta.EmDiasUteis = false
	mandado := prazo("2026-08-28", "correio", 120)
	mandado.EmDiasUteis = false
	fazenda := prazo("2026-03-05", "correio", 5)
	fazenda.Beneficio = "fazenda"
	litisEletronico := prazo("2026-03-05", "correio", 5)
	litisEletronico.Beneficio = "litisconsortes"
	litisFisico := litisEletronico
	litisFisico.ProcessoEletronico = false
	casos := []struct {
		nome                   string
		e                      EntradaPrazo
		termo, primeiro, vence string
		dias                   int
	}{
		{"B1 DJEN: publicação no próximo útil", prazo("2026-03-05", "djen_disponibilizacao", 15), "2026-03-06", "2026-03-09", "2026-03-27", 15},
		{"B1 outra forma: a data é o termo", prazo("2026-03-05", "correio", 15), "2026-03-05", "2026-03-06", "2026-03-26", 15},
		{"B2 início protrai na Sexta Santa", prazo("2026-04-02", "correio", 1), "2026-04-02", "2026-04-06", "2026-04-06", 1},
		{"B3 dobro da Fazenda", fazenda, "2026-03-05", "2026-03-06", "2026-03-19", 10},
		{"B3 litisconsortes eletrônico simples", litisEletronico, "2026-03-05", "2026-03-06", "2026-03-12", 5},
		{"B3 litisconsortes físico em dobro", litisFisico, "2026-03-05", "2026-03-06", "2026-03-19", 10},
		{"B4/B5 corrido vence domingo e protrai", corridos, "2026-03-05", "2026-03-06", "2026-03-16", 10},
		{"B4 corrido começa no sábado", corridosNaSexta, "2026-03-06", "2026-03-07", "2026-04-06", 30},
		{"B4/B10 corrido não para no recesso", mandado, "2026-08-28", "2026-08-29", "2026-12-28", 120},
		{"B7/B9 Carnaval e Cinzas pulados", prazo("2026-02-12", "correio", 3), "2026-02-12", "2026-02-13", "2026-02-20", 3},
		{"B9 sem forenses a Cinzas conta", semForenses, "2026-02-12", "2026-02-13", "2026-02-19", 3},
		{"B10 suspensão até 20/01", prazo("2026-12-18", "correio", 1), "2026-12-18", "2027-01-21", "2027-01-21", 1},
		{"B1/B10 DJEN publica no recesso, conta de 21/01", prazo("2027-01-08", "djen_disponibilizacao", 5), "2027-01-11", "2027-01-21", "2027-01-27", 5},
		{"B1/B10 DJEN de 18/12", prazo("2026-12-18", "djen_disponibilizacao", 15), "2026-12-21", "2027-01-21", "2027-02-15", 15},
		{"B10 sem suspensão", semSuspensao, "2026-12-18", "2026-12-21", "2026-12-21", 1},
		{"B11 feriado local", local, "2026-03-18", "2026-03-20", "2026-03-20", 1},
	}
	for _, c := range casos {
		r, err := CalcularPrazo(c.e)
		if err != nil {
			t.Fatalf("%s: %v", c.nome, err)
		}
		if r.TermoInicial != c.termo || r.PrimeiroDiaContado != c.primeiro || r.Vencimento != c.vence || r.DiasAplicados != c.dias {
			t.Errorf("%s: termo %s, primeiro %s, vence %s, dias %d; quero %s %s %s %d", c.nome, r.TermoInicial,
				r.PrimeiroDiaContado, r.Vencimento, r.DiasAplicados, c.termo, c.primeiro, c.vence, c.dias)
		}
	}
}

func TestCalcularPrazo_DiasPuladosEAvisos(t *testing.T) {
	r, err := CalcularPrazo(prazo("2026-02-12", "correio", 3))
	if err != nil {
		t.Fatal(err)
	}
	quero := []DiaPulado{{"2026-02-14", "Fim de semana"}, {"2026-02-15", "Fim de semana"}, {"2026-02-16", "Carnaval (segunda)"},
		{"2026-02-17", "Carnaval (terça)"}, {"2026-02-18", "Quarta-feira de Cinzas"}}
	if !slices.Equal(r.DiasPulados, quero) {
		t.Errorf("diasPulados = %v", r.DiasPulados)
	}
	if !slices.Contains(r.Avisos, avisoCalendario) || slices.Contains(r.Avisos, avisoCorridos) {
		t.Errorf("avisos = %v", r.Avisos)
	}
	if r.Passos[1].Rotulo != "Termo inicial" {
		t.Errorf("forma sem regra própria precisa dizer que a data é o termo inicial: %v", r.Passos)
	}
	lit := prazo("2026-03-05", "correio", 5)
	lit.Beneficio = "litisconsortes"
	if r, _ := CalcularPrazo(lit); !slices.Contains(r.Avisos, avisoLitisconsortes) {
		t.Errorf("litisconsortes no eletrônico sem aviso: %v", r.Avisos)
	}
}

func TestCalcularPrazo_Invalido(t *testing.T) {
	for campo, e := range map[string]EntradaPrazo{
		"dias":      prazo("2026-03-05", "correio", 0),
		"forma":     prazo("2026-03-05", "telegrama", 5),
		"beneficio": func() EntradaPrazo { e := prazo("2026-03-05", "correio", 5); e.Beneficio = "x"; return e }(),
	} {
		_, err := CalcularPrazo(e)
		if campoErr, ok := errors.AsType[*ErroDeCampo](err); !ok || campoErr.Campo != campo {
			t.Errorf("%s: erro %v", campo, err)
		}
	}
}

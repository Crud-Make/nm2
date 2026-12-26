package prescricaopenal

import (
	"fmt"
	"time"
)

// conferirSuspensoes: as do CP art. 116, I a IV, só antes do trânsito final; a do preso por outro motivo, só depois
// do trânsito da condenação (CP art. 116, caput e par. ún.).
func conferirSuspensoes(p pedido) error {
	for i, s := range p.suspensoes {
		campo := fmt.Sprintf("suspensoes[%d].de", i)
		switch s.motivo {
		case suspPreso:
			if p.transitoAcus.IsZero() || s.de.Before(p.transitoAcus) {
				return erro(campo, "preso por outro motivo só suspende depois do trânsito em julgado")
			}
		case suspPrejudicial, suspExterior, suspRecursos, suspANPP:
			if !p.transitoAmb.IsZero() && !s.de.Before(p.transitoAmb) {
				return erro(campo, "o CP art. 116, I a IV, só suspende antes do trânsito em julgado da sentença final")
			}
		}
	}
	return nil
}

// limitar366 corta a suspensão do art. 366 do CPP no prazo da prescrição pela pena máxima (Súmula 415 STJ; Tema
// 438 STF): passado esse tempo, o prazo volta a correr mesmo com o processo parado.
func limitar366(p *pedido) {
	meses := calcularPrazo(*p, p.maxima.emMeses(), false).meses
	for i, s := range p.suspensoes {
		if s.motivo != susp366 {
			continue
		}
		if limite := fimDoPrazo(s.de, meses); s.ate.After(limite) {
			p.suspensoes[i].ate, p.suspensoes[i].aberta = limite, false
			p.limitadas366 = true
		}
	}
}

// vigencia14344 é o início da redação atual do CP art. 111, V (Lei 14.344/2022, DOU 25/05/2022, 45 dias).
var vigencia14344 = time.Date(2022, 7, 9, 0, 0, 0, 0, time.UTC)

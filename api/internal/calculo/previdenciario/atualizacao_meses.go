package previdenciario

import (
	"fmt"
	"strconv"
)

// Meses são contados como ano×12 + (mês−1), para somar e comparar direto.
var (
	mSet2006 = mesNum(2006, 9)
	mJun2009 = mesNum(2009, 6)
	mAbr2012 = mesNum(2012, 4)
	mNov2021 = mesNum(2021, 11)
	mDez2021 = mesNum(2021, 12)
	mAgo2025 = mesNum(2025, 8)
	mSet2025 = mesNum(2025, 9)
)

// semCitacaoMes fica depois de qualquer mês: sem citação não há SELIC nem taxa legal.
const semCitacaoMes = 1 << 30

func mesNum(ano, m int) int { return ano*12 + m - 1 }

// lerMesConta lê "AAAA-MM"; com treze, aceita "AAAA-13" (13º salário), que corrige como dezembro.
func lerMesConta(s string, treze bool) (int, error) {
	if len(s) != 7 || s[4] != '-' {
		return 0, fmt.Errorf("use AAAA-MM")
	}
	ano, err1 := strconv.Atoi(s[:4])
	m, err2 := strconv.Atoi(s[5:])
	limite := 12
	if treze {
		limite = 13
	}
	if err1 != nil || err2 != nil || ano < 1900 || m < 1 || m > limite {
		return 0, fmt.Errorf("mês inválido: %q", s)
	}
	if m == 13 {
		m = 12
	}
	return mesNum(ano, m), nil
}

func mesTexto(m int) string { return fmt.Sprintf("%04d-%02d", m/12, m%12+1) }

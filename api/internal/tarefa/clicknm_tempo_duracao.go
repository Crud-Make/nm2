package tarefa

import (
	"math"
	"regexp"
	"strconv"
	"strings"
)

// Limites da duração de um lançamento (o CHECK da 0139).
const (
	duracaoMinSeg = 60
	duracaoMaxSeg = 86400
)

// reDuracao aceita horas (com vírgula ou ponto) seguidas ou não de minutos: 1h 15m, 1h15, 90m, 90, 1,5h, 2h, 45min.
var reDuracao = regexp.MustCompile(`^(?:(\d{1,3}(?:[.,]\d{1,3})?)\s*h)?\s*(?:(\d{1,5})\s*(?:min|m)?)?$`)

// lerDuracao interpreta o texto livre da duração em segundos; número sozinho são minutos. Fora de 1 min a 24 h, ou
// texto que não se entende, é false (422 duracao).
func lerDuracao(texto string) (int32, bool) {
	s := strings.ToLower(strings.TrimSpace(texto))
	m := reDuracao.FindStringSubmatch(s)
	if s == "" || m == nil || (m[1] == "" && m[2] == "") {
		return 0, false
	}
	var seg float64
	if m[1] != "" {
		h, err := strconv.ParseFloat(strings.Replace(m[1], ",", ".", 1), 64)
		if err != nil {
			return 0, false
		}
		seg += math.Round(h*60) * 60
	}
	if m[2] != "" {
		n, err := strconv.Atoi(m[2])
		if err != nil {
			return 0, false
		}
		seg += float64(n) * 60
	}
	if seg < duracaoMinSeg || seg > duracaoMaxSeg {
		return 0, false
	}
	return int32(seg), true
}

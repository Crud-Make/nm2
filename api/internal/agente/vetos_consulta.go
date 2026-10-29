package agente

import "slices"

// VetoConsulta barra a promessa de verificar com a equipe sem consulta aberta (spec 021, cenário 4).
const VetoConsulta = "promessa_sem_consulta"

// Palavras já normalizadas (minúscula, sem acento) da promessa: "vou verificar com o advogado", "a equipe vai analisar".
var (
	primeiraPessoa    = []string{"vou", "vamos", "irei", "iremos"}
	futuroDeTerceira  = []string{"vai", "ira", "vao"}
	verbosDeVerificar = []string{
		"verificar", "confirmar", "checar", "ver", "consultar", "perguntar", "falar", "conversar", "analisar",
		"avaliar", "levar", "repassar", "encaminhar",
	}
	quemDaEquipe = []string{"advogado", "advogada", "advogados", "advogadas", "equipe", "doutor", "doutora", "escritorio"}
)

// janelaDaPromessa é quantas palavras podem ficar entre as partes ("vou verificar isso com o advogado").
const janelaDaPromessa = 4

// promessaSemConsulta devolve o veto quando o texto promete verificar com a equipe e não há consulta aberta.
func promessaSemConsulta(r Rascunho) *Veto {
	if r.TemConsulta || !prometeVerificar(palavras(r.Texto)) {
		return nil
	}
	return &Veto{VetoConsulta, "Você prometeu verificar com a equipe sem consultá-la: " +
		"abra a consulta com consultar_equipe ou não prometa."}
}

// prometeVerificar acha "vou <verbo> ... <equipe>" ou "<equipe> vai <verbo>".
func prometeVerificar(ps []string) bool {
	for i, p := range ps {
		switch {
		case slices.Contains(primeiraPessoa, p) && verboLogoDepois(ps, i) >= 0:
			if contemNaJanela(ps[verboLogoDepois(ps, i)+1:], quemDaEquipe) {
				return true
			}
		case slices.Contains(quemDaEquipe, p) && i+2 < len(ps) && slices.Contains(futuroDeTerceira, ps[i+1]) &&
			slices.Contains(verbosDeVerificar, ps[i+2]):
			return true
		}
	}
	return false
}

// verboLogoDepois devolve o índice do verbo de verificar logo depois de i (até 2 palavras), ou -1.
func verboLogoDepois(ps []string, i int) int {
	for j := i + 1; j < len(ps) && j <= i+2; j++ {
		if slices.Contains(verbosDeVerificar, ps[j]) {
			return j
		}
	}
	return -1
}

func contemNaJanela(ps, alvos []string) bool {
	for _, p := range ps[:min(len(ps), janelaDaPromessa+1)] {
		if slices.Contains(alvos, p) {
			return true
		}
	}
	return false
}

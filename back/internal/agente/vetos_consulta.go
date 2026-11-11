package agente

import "slices"

// VetoConsulta barra a promessa de verificar com a equipe sem consulta aberta (spec 021, cenário 4).
const VetoConsulta = "promessa_sem_consulta"

// Palavras já normalizadas (minúscula, sem acento) de "vou verificar com o advogado" e "a equipe vai analisar".
var (
	primeiraPessoa   = []string{"vou", "vamos", "irei", "iremos"}
	futuroDeTerceira = []string{"vai", "ira", "vao"}
	quemDaEquipe     = []string{"advogado", "advogada", "advogados", "advogadas", "equipe", "doutor", "doutora"}
	artigos          = []string{"o", "a", "os", "as", "um", "uma", "nosso", "nossa", "nossos", "nossas"}
	paraAlguem       = []string{"a", "ao", "aos", "as", "para", "pra"}
	// ligacoes diz o que liga o verbo a quem da equipe; "" é objeto direto ("consultar o advogado").
	ligacoes = map[string][]string{
		"verificar": {"com"}, "confirmar": {"com"}, "checar": {"com"}, "conversar": {"com"}, "falar": {"com"},
		"perguntar": paraAlguem, "repassar": paraAlguem, "consultar": {""},
	}
	verbosDaEquipe = []string{"verificar", "confirmar", "checar", "analisar", "avaliar"}
)

// janelaDaPromessa é quantas palavras podem ficar entre o verbo e a ligação ("vou verificar isso com o advogado").
const janelaDaPromessa = 3

// promessaSemConsulta devolve o veto quando o texto promete verificar com a equipe e não há consulta aberta.
func promessaSemConsulta(r Rascunho) *Veto {
	if r.TemConsulta || !prometeVerificar(palavras(r.Texto)) {
		return nil
	}
	return &Veto{VetoConsulta, "Você prometeu verificar com a equipe sem consultá-la: " +
		"abra a consulta com consultar_equipe ou não prometa."}
}

// prometeVerificar acha "vou <verbo> ... <ligação> <equipe>" ou "<equipe> vai <verbo>".
func prometeVerificar(ps []string) bool {
	for i, p := range ps {
		if slices.Contains(primeiraPessoa, p) && verboComEquipe(ps, i) {
			return true
		}
		if slices.Contains(quemDaEquipe, p) && i+2 < len(ps) && slices.Contains(futuroDeTerceira, ps[i+1]) &&
			slices.Contains(verbosDaEquipe, ps[i+2]) {
			return true
		}
	}
	return false
}

// verboComEquipe: até 2 palavras depois de "vou" vem um verbo cuja ligação leva a quem da equipe.
func verboComEquipe(ps []string, i int) bool {
	for j := i + 1; j < len(ps) && j <= i+2; j++ {
		if liga, ok := ligacoes[ps[j]]; ok && ligaAEquipe(ps[j+1:], liga) {
			return true
		}
	}
	return false
}

// ligaAEquipe procura a ligação na janela e, logo depois dela (pulando artigos), alguém da equipe.
func ligaAEquipe(ps, liga []string) bool {
	if slices.Contains(liga, "") {
		return equipeLogoAqui(ps)
	}
	for k := 0; k < len(ps) && k <= janelaDaPromessa; k++ {
		if slices.Contains(liga, ps[k]) && equipeLogoAqui(ps[k+1:]) {
			return true
		}
	}
	return false
}

func equipeLogoAqui(ps []string) bool {
	for _, p := range ps {
		if !slices.Contains(artigos, p) {
			return slices.Contains(quemDaEquipe, p)
		}
	}
	return false
}

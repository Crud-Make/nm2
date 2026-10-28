package agente

import (
	"regexp"
	"slices"
	"testing"
)

func TestAvisoDaPassagemNaoRepeteOUltimo(t *testing.T) {
	casos := []struct {
		motivo string
		avisos []string
	}{
		{MotivoPediuPessoa, avisosPessoa},
		{MotivoAssuntoAdvogado, avisosAssunto},
		{"Caso novo com prazo", avisosAssunto},
		{"", avisosAssunto},
		{motivoFalhou, avisosFalha},
		{motivoChaveRecusou, avisosFalha},
		{motivoLimite, avisosLimite},
	}
	for _, c := range casos {
		t.Run(c.motivo, func(t *testing.T) {
			if len(c.avisos) != 3 {
				t.Fatalf("quer 3 variantes, tem %d", len(c.avisos))
			}
			vistos := map[string]bool{}
			ultimo := "texto qualquer que não é aviso"
			for range 3 {
				aviso := AvisoDaPassagem(c.motivo, ultimo)
				if aviso == ultimo {
					t.Fatalf("repetiu o último aviso: %q", aviso)
				}
				if !slices.Contains(c.avisos, aviso) {
					t.Fatalf("aviso %q fora do grupo do motivo", aviso)
				}
				vistos[aviso] = true
				ultimo = aviso
			}
			if len(vistos) != 3 {
				t.Errorf("em 3 passagens seguidas quer as 3 variantes, viu %d", len(vistos))
			}
		})
	}
}

func TestAvisoDaPassagemNaoPrometePrazo(t *testing.T) {
	prazo := regexp.MustCompile(`(?i)\d|minuto|hora|hoje|amanh|logo|breve|instante|rapidinho|já já`)
	for _, aviso := range slices.Concat(avisosPessoa, avisosAssunto, avisosFalha, avisosLimite) {
		if prazo.MatchString(aviso) {
			t.Errorf("aviso promete prazo: %q", aviso)
		}
	}
}

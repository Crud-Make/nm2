package registros

import (
	"context"
	"errors"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

// modeloQueFalha é o provedor fora do ar (ou a chave recusada): nenhuma resposta.
type modeloQueFalha struct{}

func (modeloQueFalha) Conversar(_ context.Context, _ ia.Pedido) (ia.Resposta, error) {
	return ia.Resposta{}, errors.New("chave recusada pelo provedor")
}

// Bug da simulação de 20/12/2026: com o provedor recusando, o (a) modelo original saía "acertou" em todas as 66.
func TestEvalCaco_OriginalSemRespostaNuncaAcerta(t *testing.T) {
	a := novoAmbiente(t)
	for _, r := range avaliarLista(t, a, modeloQueFalha{}, perguntasEval[:3], "45") {
		if len(r.falhasOriginal) == 0 {
			t.Errorf("#%d: o modelo não respondeu e o original contou como certo", r.numero)
		}
	}
}

package controladoria

import (
	"testing"

	"context"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

func (f *portaFalsa) EditarCampo(context.Context, sessao.Identidade, pgtype.UUID, string, string, string, bool) (string, error) {
	return "editado", nil
}

func (f *portaFalsa) BuscarAcervo(context.Context, sessao.Identidade, pgtype.UUID, string) ([]FonteAcervo, error) {
	return []FonteAcervo{{ID: "f"}}, nil
}

func (f *portaFalsa) VincularAcervo(_ context.Context, _ sessao.Identidade, c, _, _ pgtype.UUID, _ bool) error {
	f.vinculou = append(f.vinculou, c)
	return nil
}

// Vincular do acervo só em pasta achada nesta rodada; pasta nunca vista e fonte inválida são recusadas.
func TestLancar_VinculaAcervoSoNaPastaAchada(t *testing.T) {
	p := &portaFalsa{achadas: []Pasta{{ID: uuid(1)}}}
	pasta := `"pastaId":"` + uuid(1).String() + `"`
	rodar(t, p, chamada("1", BuscarPasta.Nome, `{"termo":"Maria"}`),
		chamada("2", BuscarAcervoParaPasta.Nome, `{`+pasta+`,"q":"rg"}`),
		chamada("3", VincularAcervoAPasta.Nome, `{`+pasta+`,"fonteId":"`+uuid(5).String()+`"}`),
		chamada("4", VincularAcervoAPasta.Nome, `{"pastaId":"`+uuid(7).String()+`","fonteId":"`+uuid(5).String()+`"}`),
		chamada("5", VincularAcervoAPasta.Nome, `{`+pasta+`,"fonteId":"x"}`))
	if len(p.vinculou) != 1 || p.vinculou[0] != uuid(1) {
		t.Errorf("vinculou = %v", p.vinculou)
	}
}

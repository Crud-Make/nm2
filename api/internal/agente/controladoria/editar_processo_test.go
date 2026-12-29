package controladoria

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia/iateste"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

func (f *portaFalsa) EditarCampo(context.Context, sessao.Identidade, pgtype.UUID, string, string, string, bool) (string, error) {
	return "editado", nil
}

func (f *portaFalsa) BuscarAcervo(context.Context, sessao.Identidade, pgtype.UUID, string) ([]FonteAcervo, bool, error) {
	return []FonteAcervo{{ID: "f"}}, true, nil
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

// A busca cortada chega ao modelo como cortada.
func TestLancar_AcervoDizQuandoCortou(t *testing.T) {
	f := iateste.Novo(iateste.Chamadas(chamada("1", BuscarAcervoParaPasta.Nome, `{"pastaId":"`+uuid(3).String()+`","q":"rg"}`)), iateste.Texto("ok"))
	if _, err := New(&portaFalsa{}, f).ResponderEquipe(t.Context(), equipe.Pedido{Agora: time.Now(), ClienteID: uuid(3)}); err != nil {
		t.Fatal(err)
	}
	ms := f.Pedidos()[1].Mensagens
	if r := ms[len(ms)-1].Resultados[0].Conteudo; !strings.Contains(r, `"temMais":true`) {
		t.Errorf("resultado = %s", r)
	}
}

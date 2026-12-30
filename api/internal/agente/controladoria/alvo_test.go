package controladoria

import (
	"context"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia/iateste"
)

// Spec 116, item 13: o registro diz de qual cliente é a pasta lida, só pelo ID; entre homônimos, com a pasta arquivada e sem achar nada,
// a consulta não é de um só.
func TestRegistro_DizDeQuemEAPasta(t *testing.T) {
	maria, outra := Pasta{ID: uuid(1), Nome: "Maria Quixaba"}, Pasta{ID: uuid(2), Nome: "Maria Quixaba"}
	buscar := chamada("1", BuscarPasta.Nome, `{"termo":"Maria Quixaba"}`)
	for nome, c := range map[string]struct {
		porta   portaFalsa
		chamada ia.Chamada
		quer    string
	}{
		"uma pasta": {portaFalsa{achadas: []Pasta{maria}}, buscar, `{"alvo":{"tipo":"cliente","id":"` + uuid(1).String() + `"}}`},
		"homônimos": {portaFalsa{achadas: []Pasta{maria, outra}}, buscar, ""},
		"parecida":  {portaFalsa{parecidas: []Pasta{maria}}, buscar, ""},
		"arquivada": {portaFalsa{arquivadas: []Pasta{{Nome: "Maria Quixaba"}}}, buscar, ""},
		"não achou": {portaFalsa{}, buscar, ""},
		"acervo dela": {portaFalsa{}, chamada("1", BuscarAcervoParaPasta.Nome, `{"pastaId":"`+uuid(3).String()+`","q":"rg da Maria Quixaba"}`),
			`{"alvo":{"tipo":"cliente","id":"` + uuid(3).String() + `"}}`},
	} {
		var regs []equipe.Registro
		ctx := equipe.ComRegistro(t.Context(), func(_ context.Context, r equipe.Registro) { regs = append(regs, r) })
		f := iateste.Novo(iateste.Chamadas(c.chamada), iateste.Texto("ok"))
		_, err := New(&c.porta, f).ResponderEquipe(equipe.ComPortao(ctx, &equipe.Portao{Teto: equipe.NivelExecutivo}), equipe.Pedido{ClienteID: uuid(3)})
		if err != nil || len(regs) != 1 || regs[0].Resultado != equipe.ResultadoOk || string(regs[0].Parametros) != c.quer {
			t.Errorf("%s: registros = %+v, %v; quer %s", nome, regs, err, c.quer)
		}
	}
}

package acervo

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

// modeloQueLe guarda o prompt volátil que o modelo recebeu.
type modeloQueLe struct{ volatil string }

func (m *modeloQueLe) Conversar(_ context.Context, p ia.Pedido) (ia.Resposta, error) {
	m.volatil = p.Volatil
	return ia.Resposta{Texto: "Pelo acervo."}, nil
}

// Spec 091, 2ª rodada: o trecho que só cita o ID chega ao modelo com o aviso de menção, ainda lido como da tarefa
// dele; o trecho da própria tarefa chega sem aviso.
func TestMencaoChegaAoModeloComAviso(t *testing.T) {
	buscar := func(context.Context, pgtype.UUID, pgtype.UUID, string, string) ([]Trecho, error) {
		return []Trecho{
			{Conteudo: "[Tarefa 86adx58y4] Da tarefa\nCNIS pedido.", Nota: 1, Fonte: "a.md"},
			{Conteudo: "[Tarefa 17tkhj545cb] Vizinha\nVer 86adx58y4.", Nota: 1, Fonte: "b.md", Mencao: true},
		}, nil
	}
	m := &modeloQueLe{}
	if _, err := New(buscar, m).ResponderEquipe(context.Background(),
		equipe.Pedido{Mensagens: []ia.Mensagem{{Papel: ia.PapelUsuario, Texto: "e a 86adx58y4?"}}}); err != nil {
		t.Fatal(err)
	}
	_, js, ok := strings.Cut(m.volatil, "## Trechos já achados no acervo para a última pergunta\n")
	js = strings.TrimSuffix(strings.TrimPrefix(js, "<conteudo origem=\"acervo\">\n"), "\n</conteudo>")
	var previa []struct{ Conteudo, Tarefa string }
	if !ok || json.Unmarshal([]byte(js), &previa) != nil || len(previa) != 2 {
		t.Fatalf("prévia no prompt: %q", m.volatil)
	}
	if strings.Contains(previa[0].Conteudo, avisoDeMencao) || previa[0].Tarefa != "86adx58y4" {
		t.Errorf("trecho da tarefa: %+v", previa[0])
	}
	if previa[1].Conteudo != avisoDeMencao+"\n[Tarefa 17tkhj545cb] Vizinha\nVer 86adx58y4." || previa[1].Tarefa != "17tkhj545cb" {
		t.Errorf("menção: %+v", previa[1])
	}
}

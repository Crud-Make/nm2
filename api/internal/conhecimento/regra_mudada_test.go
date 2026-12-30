package conhecimento

import (
	"testing"

	"github.com/Crud-Make/nm2/api/internal/conhecimento/internal/db"
)

// Spec 116, item 28: a correção do 👎 só troca sozinha o ensinamento de que a resposta saiu sem dúvida.
func TestSaiuDe_SoSemDuvida(t *testing.T) {
	prazo := db.EnsinamentosVigentesRow{Pergunta: "Qual o prazo?", Resposta: "Retornamos em 48 horas."}
	socio := db.EnsinamentosVigentesRow{Pergunta: "Quem assina?", Resposta: "O sócio."}
	curta := db.EnsinamentosVigentesRow{Pergunta: "Aceita cartão?", Resposta: "Sim."}
	const rodape = "\n\n**Fontes consultadas**\n- Correções do Caco"
	for nome, c := range map[string]struct {
		disse    string
		vigentes []db.EnsinamentosVigentesRow
		quero    string
	}{
		"a regra inteira":               {"Sim! RETORNAMOS em 48 horas, visse?" + rodape, []db.EnsinamentosVigentesRow{socio, prazo, curta}, prazo.Pergunta},
		"não cita a FAQ":                {"Retornamos em 48 horas.", []db.EnsinamentosVigentesRow{prazo}, ""},
		"cita sem trazer a regra":       {"Não encontrei." + rodape, []db.EnsinamentosVigentesRow{prazo}, ""},
		"outro número":                  {"Retornamos em 24 horas." + rodape, []db.EnsinamentosVigentesRow{prazo}, ""},
		"duas regras na mesma resposta": {"Retornamos em 48 horas, e quem assina é o sócio." + rodape, []db.EnsinamentosVigentesRow{prazo, socio}, ""},
		"uma palavra sozinha não prova": {"Fale com o sócio." + rodape, []db.EnsinamentosVigentesRow{socio}, ""},
		"a mesma regra ensinada duas vezes": {"Retornamos em 48 horas." + rodape,
			[]db.EnsinamentosVigentesRow{prazo, {Pergunta: "Quando respondemos?", Resposta: "Em até 48 horas."}}, ""},
	} {
		if g := saiuDe(c.disse, c.vigentes); g != c.quero {
			t.Errorf("%s: saiu de %q, quero %q", nome, g, c.quero)
		}
	}
}

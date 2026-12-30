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
	const nova = "Respondemos em 24 horas."
	for nome, c := range map[string]struct {
		disse, certa string
		vigentes     []db.EnsinamentosVigentesRow
		quero        string
	}{
		"a regra inteira":               {"Sim! RETORNAMOS em 48 horas, visse?" + rodape, nova, []db.EnsinamentosVigentesRow{socio, prazo, curta}, prazo.Pergunta},
		"não cita a FAQ":                {"Retornamos em 48 horas.", nova, []db.EnsinamentosVigentesRow{prazo}, ""},
		"cita sem trazer a regra":       {"Não encontrei." + rodape, nova, []db.EnsinamentosVigentesRow{prazo}, ""},
		"outro número":                  {"Retornamos em 24 horas." + rodape, nova, []db.EnsinamentosVigentesRow{prazo}, ""},
		"duas regras na mesma resposta": {"Retornamos em 48 horas, e quem assina é o sócio." + rodape, nova, []db.EnsinamentosVigentesRow{prazo, socio}, ""},
		"uma palavra sozinha não prova": {"Fale com o sócio." + rodape, nova, []db.EnsinamentosVigentesRow{socio}, ""},
		"a mesma regra ensinada duas vezes": {"Retornamos em 48 horas." + rodape, nova,
			[]db.EnsinamentosVigentesRow{prazo, {Pergunta: "Quando respondemos?", Resposta: "Em até 48 horas."}}, ""},
		"o erro é em outra frase": {"Retornamos em 48 horas. A reunião geral é na sexta." + rodape, "A reunião geral é na segunda.", []db.EnsinamentosVigentesRow{prazo}, ""},
		"a outra frase divide uma palavra com a regra": {"Retornamos em 48 horas. A audiência dura 2 horas." + rodape, "A audiência dura 3 horas.",
			[]db.EnsinamentosVigentesRow{prazo}, ""},
		"correção curta":                      {"Retornamos em 48 horas. Quer que eu avise a cliente?" + rodape, "24h", []db.EnsinamentosVigentesRow{prazo}, prazo.Pergunta},
		"correção curta, com cortesia no fim": {"Retornamos em 48 horas. Qualquer dúvida, estou à disposição." + rodape, "24h", []db.EnsinamentosVigentesRow{prazo}, prazo.Pergunta},
		"correção curta, com outro número":    {"Retornamos em 48 horas. A recepção abre às 8h." + rodape, "24h", []db.EnsinamentosVigentesRow{prazo}, ""},
		"número para regra sem número": {"Atendemos pelo telefone fixo, e a audiência é em 10/02." + rodape, "não, é 12/03",
			[]db.EnsinamentosVigentesRow{{Pergunta: "Como atendemos?", Resposta: "Atendemos pelo telefone fixo."}}, ""},
		"só acrescenta":               {"Retornamos em 48 horas." + rodape, "Faltou dizer que aceitamos pix.", []db.EnsinamentosVigentesRow{prazo}, ""},
		"acrescenta com número":       {"Retornamos em 48 horas." + rodape, "Faltou dizer que parcelamos em 3 vezes.", []db.EnsinamentosVigentesRow{prazo}, ""},
		"correção curta, com o resto": {"Retornamos em 48 horas. A reunião geral é na sexta." + rodape, "Na segunda.", []db.EnsinamentosVigentesRow{prazo}, ""},
		"a regra dita com outras palavras em volta": {"Segundo a direção, a cliente recebe nossa resposta em até 48 horas; retornamos sempre. A recepção abre às 8h." + rodape,
			"São 24 horas.", []db.EnsinamentosVigentesRow{prazo}, prazo.Pergunta},
	} {
		if g := saiuDe(c.disse, c.certa, c.vigentes); g != c.quero {
			t.Errorf("%s: saiu de %q, quero %q", nome, g, c.quero)
		}
	}
}

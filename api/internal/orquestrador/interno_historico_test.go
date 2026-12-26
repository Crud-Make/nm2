package orquestrador

import (
	"strings"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/chat"
)

// A resposta longa do Caco volta cortada ao modelo, mas com as fontes; a da pessoa é só cortada.
func TestMensagensDe_RespostaLongaMantemAsFontes(t *testing.T) {
	rodape := equipe.RodapeFontes + "\n- Equipe.md"
	longa := strings.Repeat("a", maxRunasFala+500)
	ms := mensagensDe([]chat.Fala{{Texto: longa + rodape}, {DoAgente: true, Texto: longa + "\n\n" + rodape}, {Texto: "tem certeza?"}})
	if len(ms) != 3 || !strings.HasSuffix(ms[1].Texto, "…\n\n"+rodape) || len([]rune(ms[1].Texto)) > maxRunasFala+100 {
		t.Fatalf("mensagens = %+v", ms)
	}
	if strings.Contains(ms[0].Texto, rodape) || ms[2].Texto != "tem certeza?" {
		t.Errorf("fala da pessoa = %q", ms[0].Texto[maxRunasFala-5:])
	}
	curta := "Resposta.\n\n" + rodape
	if ms = mensagensDe([]chat.Fala{{Texto: "oi"}, {DoAgente: true, Texto: curta}}); ms[1].Texto != curta {
		t.Errorf("curta mudou: %q", ms[1].Texto)
	}
}

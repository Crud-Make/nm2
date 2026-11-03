package agente

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/captacao"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia/iateste"
)

// Spec 047-B1, "Agente integrado": o agente cria o link de campanha e depois o lê na lista, só do próprio escritório.
func TestTurno_CriaELista_LinksUtm(t *testing.T) {
	c := novoCenario(t,
		iateste.Chamadas(ia.Chamada{ID: "1", Nome: ferramentaCriarLinkUtm, Entrada: json.RawMessage(
			`{"utmSource":"instagram","utmMedium":"cpc","utmCampaign":"nov","whatsapp":"(75) 99876-5432"}`)}),
		iateste.Chamadas(ia.Chamada{ID: "2", Nome: ferramentaListarLinksUtm, Entrada: json.RawMessage(`{}`)}),
		iateste.Chamadas(enviarTexto("3", "Link de campanha criado.")),
		iateste.Texto(""),
	)
	c.turno.Captacao = captacao.New(c.pool, nil, "https://nm.invalid", nil)

	conv := c.receber(t, "5511900000248", "cria um link de campanha do instagram")
	if err := c.rodar(t, conv, 1); err != nil {
		t.Fatal(err)
	}
	if n := c.contar(t, `SELECT count(*) FROM links_utm WHERE tenant_id = $1 AND criado_por = 'ia' AND whatsapp_e164 = '+5575998765432'`, c.tenant); n != 1 {
		t.Fatalf("links do agente = %d, quero 1", n)
	}
	var criado, listado bool
	for _, p := range c.modelo.Pedidos() {
		for _, m := range p.Mensagens {
			for _, r := range m.Resultados {
				criado = criado || strings.Contains(r.Conteudo, `"url":"https://nm.invalid/track?l=`)
				listado = listado || strings.Contains(r.Conteudo, `"utmCampaign":"nov"`)
			}
		}
	}
	if !criado || !listado {
		t.Fatalf("resultados ao modelo: criado=%v listado=%v", criado, listado)
	}
}

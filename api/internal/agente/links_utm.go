package agente

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"

	"github.com/Crud-Make/nm2/api/internal/captacao"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

// Ferramentas do POST e do GET /v1/links-utm (spec 047-B1, x-agente).
const (
	ferramentaCriarLinkUtm   = "criar_link_utm"
	ferramentaListarLinksUtm = "listar_links_utm"
)

var criarLinkUtm = ia.Ferramenta{
	Nome:      ferramentaCriarLinkUtm,
	Descricao: "Gera um link de campanha (UTM) que leva ao WhatsApp do escritório e grava a origem de quem clicar",
	Esquema: json.RawMessage(`{"type":"object","required":["utmSource","utmMedium","utmCampaign","whatsapp"],` +
		`"additionalProperties":false,"properties":{"utmSource":{"type":"string"},"utmMedium":{"type":"string"},` +
		`"utmCampaign":{"type":"string"},"utmTerm":{"type":"string"},"utmContent":{"type":"string"},` +
		`"whatsapp":{"type":"string"}}}`),
}

var listarLinksUtm = ia.Ferramenta{
	Nome: ferramentaListarLinksUtm, Descricao: "Lista os links de campanha (UTM) do escritório com quantos cliques cada um teve",
	Esquema: json.RawMessage(`{"type":"object","additionalProperties":false,"properties":{}}`),
}

// chamarLinksUtm usa o tenant da conversa; no ensaio não grava.
func (t *Turno) chamarLinksUtm(ctx context.Context, e *execucao, c ia.Chamada) (ia.Resultado, error) {
	if c.Nome == ferramentaListarLinksUtm {
		links, err := t.Captacao.ListarLinksUtm(ctx, e.tenant)
		if err != nil {
			slog.WarnContext(ctx, "agente: listar links utm", "erro", err)
			return recusa("Não deu para ler os links agora."), nil
		}
		itens := make([]map[string]any, len(links))
		for i, l := range links {
			itens[i] = map[string]any{"url": t.Captacao.URLDoLink(l.Codigo), "utmCampaign": l.UtmCampaign.String, "cliques": l.Cliques}
		}
		return emJSON(map[string]any{"itens": itens})
	}
	var in struct{ UtmSource, UtmMedium, UtmCampaign, UtmTerm, UtmContent, WhatsApp string }
	if err := json.Unmarshal(c.Entrada, &in); err != nil {
		return recusa("Informe source, medium, campaign e o WhatsApp do escritório."), nil
	}
	if e.ensaio {
		return emJSON(map[string]string{"url": "https://exemplo.invalid/track?l=ensaio"})
	}
	l, err := t.Captacao.CriarLinkUtm(ctx, e.tenant, captacao.NovoLinkUtm{
		Source: in.UtmSource, Medium: in.UtmMedium, Campaign: in.UtmCampaign, Term: in.UtmTerm,
		Content: in.UtmContent, WhatsApp: in.WhatsApp, CriadoPor: "ia",
	})
	var campo captacao.ErrCampo
	if errors.As(err, &campo) {
		return recusa("Campo inválido: " + campo.Campo + "."), nil
	}
	if err != nil {
		slog.WarnContext(ctx, "agente: criar link utm", "erro", err)
		return recusa("Não deu para gerar o link agora."), nil
	}
	return emJSON(map[string]string{"url": t.Captacao.URLDoLink(l.Codigo)})
}

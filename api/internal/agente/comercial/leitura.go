package comercial

import (
	"context"
	"strings"
	"time"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/funil"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

// maxBusca é o maxLength do parâmetro busca de GET /v1/funil.
const maxBusca = 100

// lead é o que o modelo recebe de cada lead: sem telefone nem ids, com o link da tela.
type lead struct {
	Nome        string    `json:"nome"`
	Etapa       string    `json:"etapa"`
	EtapaDesde  time.Time `json:"etapaDesde"`
	Responsavel string    `json:"responsavel,omitempty"`
	Link        string    `json:"link"`
}

func (v *vez) listarEtapas(ctx context.Context) ia.Resultado {
	l, err := funil.ContagemPorEtapa(ctx, v.a.pool, v.p.Quem.TenantID)
	return equipe.DevolverConteudo(ctx, ListarEtapasFunil.Nome, v.p.Quem.TenantID, "etapas do funil", l, err, "Não consegui ler o funil agora.")
}

func (v *vez) listarLeads(ctx context.Context, etapa string) ia.Resultado {
	t := v.p.Quem.TenantID
	cs, err := funil.Quadro(ctx, v.a.pool, t, "")
	if err != nil {
		return equipe.Devolver(ctx, ListarLeadsDaEtapa.Nome, t, nil, err, "Não consegui ler o funil agora.")
	}
	var achadas []funil.Coluna
	for _, c := range cs {
		if casaEtapa(c.Etapa, etapa) {
			achadas = append(achadas, c)
		}
	}
	if len(achadas) != 1 {
		return equipe.Recusar(ctx, ListarLeadsDaEtapa.Nome, t, "Não achei uma etapa só com esse nome; pergunte qual.")
	}
	c := achadas[0]
	return equipe.DevolverConteudo(ctx, ListarLeadsDaEtapa.Nome, t, "leads do funil", map[string]any{"total": c.Total, "leads": leads(cs, c.Cartoes),
		"temMais": c.Total > int64(len(c.Cartoes)), "ordem": "quem entrou na etapa por último vem primeiro"}, nil, "")
}

func (v *vez) verLead(ctx context.Context, nome string) ia.Resultado {
	t := v.p.Quem.TenantID
	cs, err := buscar(ctx, v, nome)
	if err != nil {
		return equipe.Devolver(ctx, VerLead.Nome, t, nil, err, "Não consegui ler o funil agora.")
	}
	var achados []funil.Cartao
	for _, c := range cs {
		achados = append(achados, c.Cartoes...)
	}
	return equipe.DevolverConteudo(ctx, VerLead.Nome, t, "leads do funil", map[string]any{"leads": leads(cs, achados),
		"onde": "só leads em aberto nas etapas ligadas do funil; quem já é cliente, foi perdido ou não é lead não entra"}, nil, "")
}

// buscar lê o quadro filtrado pela busca da rota; busca vazia ou acima do limite não traz cartão.
func buscar(ctx context.Context, v *vez, nome string) ([]funil.Coluna, error) {
	nome = strings.TrimSpace(nome)
	if nome == "" || len([]rune(nome)) > maxBusca {
		return nil, nil
	}
	return funil.Quadro(ctx, v.a.pool, v.p.Quem.TenantID, nome)
}

// casaEtapa compara o nome dito com o rótulo ou a chave da etapa, sem caixa.
func casaEtapa(e funil.Etapa, dito string) bool {
	dito = strings.TrimSpace(dito)
	return strings.EqualFold(e.Rotulo, dito) || strings.EqualFold(e.Chave, dito)
}

func leads(cs []funil.Coluna, cartoes []funil.Cartao) []lead {
	rotulo := map[string]string{}
	for _, c := range cs {
		rotulo[c.Etapa.ID] = c.Etapa.Rotulo
	}
	out := make([]lead, 0, len(cartoes))
	for _, c := range cartoes {
		l := lead{Nome: c.Nome, Etapa: rotulo[c.EtapaID], EtapaDesde: c.EtapaDesde, Link: link(c)}
		if c.Responsavel != nil {
			l.Responsavel = c.Responsavel.Nome
		}
		out = append(out, l)
	}
	return out
}

// link é a conversa do lead na caixa (web/src/app/router.tsx, /caixa?conversa=); sem conversa, o quadro do funil.
func link(c funil.Cartao) string {
	if c.ConversaID == "" {
		return "/funil-vendas"
	}
	return "/caixa?conversa=" + c.ConversaID
}

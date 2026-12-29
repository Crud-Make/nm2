package financeiro

import (
	"cmp"
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/financeiro/internal/db"
)

// ParcelaDoCliente é o schema ParcelaDoCliente: o que a ferramenta consultar_parcelas entrega ao agente (038-D). Só a
// parcela em aberto do próprio cliente; sem observação, quem baixou nem honorário de outro contato. A equipe recebe
// também a paga e a cancelada, dentro do HonorarioDaEquipe.
type ParcelaDoCliente struct {
	Parcela    string `json:"parcela"`    // "2 de 5" ou "única"
	Valor      string `json:"valor"`      // "R$ 1.500,00"
	Vencimento string `json:"vencimento"` // "10/09/2026"
	Situacao   string `json:"situacao"`   // "vence hoje", "venceu em 10/09 e segue em aberto"
}

// ParcelasDoCliente lê as parcelas em aberto do contato, as mais antigas primeiro (até 20).
func ParcelasDoCliente(ctx context.Context, b Banco, tenant, contato pgtype.UUID, agora time.Time) ([]ParcelaDoCliente, error) {
	linhas, err := db.New(b).ParcelasDoContato(ctx, db.ParcelasDoContatoParams{TenantID: tenant, ContatoID: contato})
	if err != nil {
		return nil, fmt.Errorf("ler parcelas do contato: %w", err)
	}
	hoje := hojeSP(agora)
	saida := make([]ParcelaDoCliente, 0, len(linhas))
	for _, l := range linhas {
		saida = append(saida, ParcelaDoCliente{
			Parcela: rotuloDaParcela(l.Numero, l.TotalParcelas), Valor: reais(l.ValorCentavos), Vencimento: l.Vencimento.Time.Format("02/01/2006"),
			Situacao: situacaoDoVencimento(l.Vencimento.Time, hoje),
		})
	}
	return saida, nil
}

// HonorariosDaEquipe é o que a ferramenta consultar_honorarios entrega ao Caco (spec 114, item 13).
type HonorariosDaEquipe struct {
	Total       int64               `json:"total"`
	TemMais     bool                `json:"temMais"`
	SomaDeTodos *SomasDoHonorario   `json:"somaDeTodos,omitempty"` // mais de um honorário, e só com a lista inteira
	Honorarios  []HonorarioDaEquipe `json:"honorarios"`
}

// HonorarioDaEquipe vai sem telefone, observação nem id.
type HonorarioDaEquipe struct {
	Cliente    string `json:"cliente"`
	Descricao  string `json:"descricao"`
	Forma      string `json:"forma"`
	Situacao   string `json:"situacao"`
	ValorTotal string `json:"valorTotal"`
	SomasDoHonorario
	Parcelas []ParcelaDoCliente `json:"parcelas,omitempty"`
	Aviso    string             `json:"aviso,omitempty"`
}

// SomasDoHonorario vão prontas, porque o modelo não soma; FaltaPagar é o vencido mais o que vai vencer.
type SomasDoHonorario struct {
	VencidoEmAberto string `json:"vencidoEmAberto"`
	AVencer         string `json:"aVencer"`
	FaltaPagar      string `json:"faltaPagar"`
	Pago            string `json:"pago"`
}

type centavosDoHonorario struct{ vencido, aVencer, pago int64 }

func (c centavosDoHonorario) somas() SomasDoHonorario {
	return SomasDoHonorario{reais(c.vencido), reais(c.aVencer), reais(c.vencido + c.aVencer), reais(c.pago)}
}

// LerHonorariosDaEquipe lê a primeira página de Listar para o Caco, com a contagem exata; cliente vazio não filtra.
func LerHonorariosDaEquipe(ctx context.Context, b Banco, tenant pgtype.UUID, cliente string, soAtrasados bool, agora time.Time) (HonorariosDaEquipe, error) {
	p, err := Listar(ctx, b, tenant, Filtro{Busca: cliente, SoAtrasados: soAtrasados}, agora)
	lidos := HonorariosDaEquipe{Total: p.Total, TemMais: p.Total > int64(len(p.Itens)), Honorarios: make([]HonorarioDaEquipe, len(p.Itens))}
	var todos centavosDoHonorario
	for i, h := range p.Itens {
		lidos.Honorarios[i] = honorarioDaEquipe(h, hojeSP(agora), &todos)
	}
	if somas := todos.somas(); len(p.Itens) > 1 && !lidos.TemMais {
		lidos.SomaDeTodos = &somas
	}
	return lidos, err
}

// honorarioDaEquipe acrescenta em todos o que somou deste.
func honorarioDaEquipe(h Honorario, hoje time.Time, todos *centavosDoHonorario) HonorarioDaEquipe {
	var c centavosDoHonorario
	var parcelas []ParcelaDoCliente
	for _, p := range h.Parcelas {
		venc, _ := time.Parse(time.DateOnly, p.Vencimento) // parcelaDe já escreveu neste formato
		situacao := situacaoDoVencimento(venc, hoje)
		switch {
		case p.Vencida:
			c.vencido += p.ValorCentavos
		case p.Situacao == "aberta":
			c.aVencer += p.ValorCentavos
		case p.Situacao == "paga":
			c.pago += p.ValorCentavos
			situacao = "paga em " + p.PagoEm.In(fusoSP).Format("02/01/2006")
		default:
			situacao = p.Situacao // cancelada: fora das somas
		}
		parcelas = append(parcelas, ParcelaDoCliente{
			Parcela: rotuloDaParcela(p.Numero, int32(len(h.Parcelas))), //nolint:gosec // até 120 parcelas (CHECK da 0079)
			Valor:   reais(p.ValorCentavos), Vencimento: venc.Format("02/01/2006"), Situacao: situacao,
		})
	}
	*todos = centavosDoHonorario{todos.vencido + c.vencido, todos.aVencer + c.aVencer, todos.pago + c.pago}
	aviso := ""
	if h.Forma == "exito" {
		aviso = "honorário de êxito não tem parcela nem vencimento; por isso as somas estão zeradas"
	}
	return HonorarioDaEquipe{Cliente: cmp.Or(h.ClienteNome, h.Contato.Nome), Descricao: h.Descricao, Forma: h.Forma, Situacao: h.Situacao,
		ValorTotal: reais(h.ValorTotalCentavos), SomasDoHonorario: c.somas(), Parcelas: parcelas, Aviso: aviso}
}

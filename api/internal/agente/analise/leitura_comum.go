package analise

import (
	"context"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/painel"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

// LeituraDaOperacao é ver_operacao para as outras áreas (spec 117, item 3), a mesma da Análise.
func LeituraDaOperacao(o *painel.Operador) equipe.LeituraComum {
	a := &Agente{op: o}
	return equipe.LeituraComum{Ferramenta: VerOperacao, Ler: func(ctx context.Context, c ia.Chamada, p equipe.Pedido) equipe.Lida {
		var recusou, respondeu, faltou = true, false, false
		r := a.verOperacao(ctx, c, p, func(v painel.Operacao) painel.Operacao { // a recusa sai antes daqui
			recusou, respondeu, faltou = false, v.Respondeu(), len(v.NaoResponderam) > 0
			return v
		})
		return equipe.Lida{Resultado: r, Achou: recusou || respondeu && !r.Erro, NaoLeu: !recusou && (r.Erro || faltou && !respondeu)}
	}}
}

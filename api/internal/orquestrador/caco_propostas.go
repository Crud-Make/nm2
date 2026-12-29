package orquestrador

import (
	"context"
	"fmt"
	"slices"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/conhecimento"
	"github.com/Crud-Make/nm2/api/internal/orquestrador/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// ferramentasSemCaso são as que não leem cliente, processo nem lead. A que não está aqui conta como se lesse.
var ferramentasSemCaso = map[string]bool{
	"buscar_lei": true, "ler_artigo": true, "buscar_no_texto_da_lei": true, "buscar_jurisprudencia": true, "buscar_sumulas": true,
	"buscar_repercussao_geral": true, "buscar_informativos": true, "ler_consumo_da_ia": true, "listar_etapas_funil": true,
	"listar_automacoes": true, "propor_automacao": true, "ler_horarios_livres": true, "listar_tipos_de_calculo": true,
	"propor_ajuste_do_manual": true, "propor_conhecimento": true, "estado_drive": true, "calcular_prazo": true,
	"consultar_area": true, // as ferramentas que a área usou também ficam no pedido
}

// ComPropostas liga a fila da direção: a resposta certa de quem não é da direção vira proposta (spec 112).
func (n *Interno) ComPropostas(sugerir func(ctx context.Context, quem sessao.Identidade, g conhecimento.Sugestao) (bool, error)) *Interno {
	n.sugerirConhecimento = sugerir
	return n
}

// sugestaoDe monta a correção que serve ao escritório; sem resposta certa, ou vinda de tarefa privada, vai sem resposta e
// só retira a que a pessoa já tinha feito desta mensagem. A de quem não é da direção também não pode ter lido um caso.
func sugestaoDe(ctx context.Context, tx pgx.Tx, quem sessao.Identidade, mensagem pgtype.UUID, m db.MensagemDoCacoParaAvaliarRow, motivo, certa string) (conhecimento.Sugestao, error) {
	g := conhecimento.Sugestao{Pergunta: m.Pergunta, RespostaDada: m.Texto, Mensagem: mensagem}
	if certa == "" {
		return g, nil
	}
	deCaso, err := origemPrivada(ctx, tx, quem.TenantID, m.ConversaID, mensagem, m.Pergunta, m.Texto, motivo, certa)
	if err == nil && !deCaso && !quem.Papel.Alcanca(sessao.Admin) {
		deCaso, err = trocaLeuCaso(ctx, db.New(tx), quem.TenantID, m.ConversaID, mensagem)
	}
	if err == nil && !deCaso {
		g.Resposta = certa
	}
	return g, err
}

func trocaLeuCaso(ctx context.Context, q *db.Queries, tenant, conversa, ate pgtype.UUID) (bool, error) {
	ps, err := q.PedidosDaTroca(ctx, db.PedidosDaTrocaParams{TenantID: tenant, ConversaID: conversa, Ate: ate, Limite: falasDaMemoria})
	if err != nil {
		return false, fmt.Errorf("ferramentas da troca: %w", err)
	}
	return slices.ContainsFunc(ps, func(p db.PedidosDaTrocaRow) bool {
		return slices.ContainsFunc(p.Ferramentas, func(f string) bool { return !ferramentasSemCaso[f] })
	}), nil
}

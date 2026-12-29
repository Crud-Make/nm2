package orquestrador

import (
	"context"
	"fmt"
	"slices"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/ensino"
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

// ComEnsino liga o cartão de ensinar ao Caco na conversa livre (spec 112, item 2).
func (n *Interno) ComEnsino(b ensino.Base) *Interno {
	n.ensinar = b
	return n
}

const textoCartaoDeCaso = "Não montei o cartão: esta conversa pode ter informação de cliente ou de tarefa restrita, e isso " +
	"não vira conhecimento do escritório. Conte de novo numa conversa nova, só o procedimento."

const textoCartaoDaInternet = "Não montei o cartão: esta conversa pesquisou na internet, e o que vem de lá não vira conhecimento " +
	"do escritório. Se o procedimento é do escritório, conte numa conversa nova."

// semCartaoDeCaso tira o cartão de ensinar da conversa que é de um cliente ou que pode ter lido tarefa privada (spec 112,
// item 7), ou que pesquisou na internet (item 11); sem conseguir conferir, também tira.
func (n *Interno) semCartaoDeCaso(ctx context.Context, p db.PedidosAgenteInterno, s saida) saida {
	if s.acao == nil || s.acao.Tipo != ensino.TipoProporConhecimento {
		return s
	}
	deCaso := p.ClienteID.Valid
	if !deCaso {
		var err error
		if deCaso, err = origemPrivada(ctx, n.pool, p.TenantID, p.ConversaID, p.MensagemID, s.acao.Resumo); err != nil {
			logFalha(ctx, p, "conferir ensinamento", err)
			deCaso = true
		}
	}
	if deCaso {
		return saida{resultado: resultadoRespondeu, texto: textoCartaoDeCaso}
	}
	if daInternet, err := trocaLeuInternet(ctx, n.pool, p.TenantID, p.ConversaID, p.MensagemID); err != nil || daInternet {
		if err != nil {
			logFalha(ctx, p, "conferir ensinamento", err)
		}
		return saida{resultado: resultadoRespondeu, texto: textoCartaoDaInternet}
	}
	return s
}

// sugestaoDe monta a correção que serve ao escritório; sem resposta certa, de um cliente ou vinda de tarefa privada, vai sem
// resposta e só retira o que a pessoa já tinha ensinado por esta mensagem. A de quem não é da direção também não pode ter
// lido um caso.
func sugestaoDe(ctx context.Context, tx pgx.Tx, quem sessao.Identidade, mensagem pgtype.UUID, m db.MensagemDoCacoParaAvaliarRow, dono donoDaAvaliacao, motivo, certa string) (conhecimento.Sugestao, error) {
	g := conhecimento.Sugestao{Pergunta: m.Pergunta, RespostaDada: m.Texto, Mensagem: mensagem}
	if certa == "" || dono.cliente.Valid {
		return g, nil
	}
	if quem.Papel.Alcanca(sessao.Admin) {
		if !dono.usuario.Valid { // do escritório: donoDaCorrecao já conferiu cliente e tarefa privada
			g.Resposta = certa
		}
		return g, nil
	}
	deCaso, err := origemPrivada(ctx, tx, quem.TenantID, m.ConversaID, mensagem, m.Pergunta, m.Texto, motivo, certa)
	if err == nil && !deCaso {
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

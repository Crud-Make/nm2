package orquestrador

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/ensino"
	"github.com/Crud-Make/nm2/api/internal/conhecimento"
	"github.com/Crud-Make/nm2/api/internal/orquestrador/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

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
		if deCaso, err = origemPrivada(ctx, n.pool, p.TenantID, p.ConversaID, p.MensagemID, nil, comAResposta, s.acao.Resumo); err != nil {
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

// sugestaoDe monta a correção que serve ao escritório. Quem decide é o texto da pergunta, do motivo e da correção, não o que
// o Caco consultou (spec 113, item 11): sem resposta certa, de um cliente ou citando um caso, vai sem resposta e só retira o
// que a pessoa já tinha ensinado por esta mensagem.
func sugestaoDe(ctx context.Context, tx pgx.Tx, quem sessao.Identidade, mensagem pgtype.UUID, m db.MensagemDoCacoParaAvaliarRow, dono donoDaAvaliacao, motivo, certa string) (g conhecimento.Sugestao, err error) {
	g = conhecimento.Sugestao{Pergunta: m.Pergunta, Mensagem: mensagem}
	daDirecao := quem.Papel.Alcanca(sessao.Admin)
	if certa == "" || m.ClienteID.Valid || dono.cliente.Valid || daDirecao && dono.usuario.Valid {
		return g, nil
	}
	if !daDirecao { // a da direção donoDaCorrecao já conferiu
		if cita, err := conhecimento.CitaCaso(ctx, tx, quem.TenantID, m.Pergunta, motivo, certa); cita || err != nil {
			return g, err
		}
	}
	g.Resposta = certa
	g.RespostaDada, err = respostaParaTodos(ctx, tx, quem, mensagem, m)
	return g, err
}

// respostaParaTodos é o que o Caco disse, para a memória do escritório e a fila da direção; vazio quando pode trazer tarefa
// privada (spec 113, item 12), um caso ou, na do escritório, dado só da direção.
func respostaParaTodos(ctx context.Context, tx pgx.Tx, quem sessao.Identidade, mensagem pgtype.UUID, m db.MensagemDoCacoParaAvaliarRow) (string, error) {
	fora, err := trocaLeuTarefa(ctx, db.New(tx), quem.TenantID, m.ConversaID, mensagem, nil, comAResposta)
	if err == nil && !fora && quem.Papel.Alcanca(sessao.Admin) {
		fora, err = leuSoDaDirecao(ctx, tx, quem, m.ConversaID, mensagem, nil, comAResposta)
	}
	if err == nil && !fora {
		fora, err = conhecimento.CitaCaso(ctx, tx, quem.TenantID, m.Texto)
	}
	if fora || err != nil {
		return "", err
	}
	return m.Texto, nil
}

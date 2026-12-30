package atendimento

import (
	"context"
	"encoding/json"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/contato"
	"github.com/Crud-Make/nm2/api/internal/conversa"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

const naoAchou = "Não achei essa conversa."

func (v *vez) buscarContato(ctx context.Context, ch ia.Chamada) ia.Resultado {
	t := v.p.Quem.TenantID
	var e struct{ Termo string }
	if !ler(ch.Entrada, &e) {
		return equipe.Recusar(ctx, ch.Nome, t, "Entrada inválida: termo é o nome ou o telefone.")
	}
	termo, err := contato.NormalizarBusca(e.Termo)
	if err != nil {
		return equipe.Recusar(ctx, ch.Nome, t, "Diga um nome ou pelo menos 4 dígitos do telefone.")
	}
	as, err := contato.Buscar(ctx, v.a.pool, t, termo)
	itens := make([]map[string]any, len(as))
	for i, c := range as {
		itens[i] = map[string]any{"nome": c.Nome, "canal": c.Canal, "link": "/contatos"}
	}
	return equipe.DevolverConteudo(ctx, ch.Nome, t, "contatos", map[string]any{"contatos": itens, "temMais": len(as) == contato.MaxAchados}, err,
		"Não consegui buscar os contatos agora.")
}

func (v *vez) listarConversas(ctx context.Context, ch ia.Chamada) ia.Resultado {
	t := v.p.Quem.TenantID
	var e struct {
		Aba, Busca string
		SoNaoLidas bool
	}
	if !ler(ch.Entrada, &e) {
		return equipe.Recusar(ctx, ch.Nome, t, "Entrada inválida: aba fila, minhas, automatico ou todas.")
	}
	pg, err := conversa.ListarConversas(ctx, v.a.pool, t, conversa.Filtro{Aba: e.Aba, Busca: e.Busca,
		SoNaoLidas: e.SoNaoLidas, UsuarioID: v.p.Quem.UsuarioID, Limite: 20})
	return equipe.DevolverConteudo(ctx, ch.Nome, t, "conversas", map[string]any{"conversas": resumos(pg.Conversas), "temMais": pg.Proximo != "",
		"onde": "só conversas não arquivadas"}, err, "Não consegui ler as conversas agora.")
}

func resumos(rs []conversa.Resumo) []map[string]any {
	itens := make([]map[string]any, len(rs))
	for i, r := range rs {
		itens[i] = map[string]any{"conversaId": r.ID.String(), "contato": r.ContatoNome, "canal": r.Canal,
			"atendimento": r.Atendimento, "previa": r.Previa, "naoLidas": r.NaoLidas, "etiquetas": r.Etiquetas,
			"ultimaMensagemEm": r.UltimaMensagemEm, "link": linkConversa(r.ID)}
	}
	return itens
}

func (v *vez) verConversa(ctx context.Context, ch ia.Chamada) ia.Resultado {
	t := v.p.Quem.TenantID
	var e struct{ ConversaID string }
	var id pgtype.UUID
	if !ler(ch.Entrada, &e) || id.Scan(e.ConversaID) != nil {
		return equipe.Recusar(ctx, ch.Nome, t, "Entrada inválida: conversaId.")
	}
	c, err := conversa.VerConversa(ctx, v.a.pool, t, id)
	if err != nil {
		return equipe.Devolver(ctx, ch.Nome, t, nil, err, naoAchou)
	}
	res, err := conversa.VerResumo(ctx, v.a.pool, t, id)
	if err != nil {
		return equipe.Devolver(ctx, ch.Nome, t, nil, err, naoAchou)
	}
	ms, err := conversa.ListarMensagens(ctx, v.a.pool, t, id, "", 10)
	ultimas := make([]map[string]any, len(ms.Mensagens))
	for i, m := range ms.Mensagens {
		ultimas[i] = map[string]any{"autor": m.Autor, "direcao": m.Direcao, "tipo": m.Tipo,
			"conteudo": json.RawMessage(m.Conteudo), "em": m.EnviadaEm}
	}
	return equipe.DevolverConteudo(ctx, ch.Nome, t, "conversa "+id.String(), map[string]any{"conversa": resumos([]conversa.Resumo{c})[0],
		"janelaAberta": c.JanelaAbertaAte.After(time.Now()), "resumo": res.Resumo, "compromissos": res.Compromissos,
		"ultimasMensagens": ultimas, "temMais": ms.Anterior != ""}, err, naoAchou)
}

func (v *vez) listarAutomacoes(ctx context.Context) ia.Resultado {
	t := v.p.Quem.TenantID
	if !v.p.Quem.Papel.Alcanca(sessao.Admin) {
		return semPermissao(ctx, ListarAutomacoes.Nome, t)
	}
	rs, err := v.a.automacoes.Listar(ctx, t)
	itens := make([]map[string]any, len(rs))
	for i, r := range rs {
		itens[i] = map[string]any{"automacaoId": r.ID.String(), "nome": r.Nome, "ligada": r.Ativa, "link": "/automacoes"}
	}
	return equipe.DevolverConteudo(ctx, ListarAutomacoes.Nome, t, "automações do escritório", map[string]any{"automacoes": itens}, err, "Não consegui ler as automações agora.")
}

// semPermissao não cita papel nem ferramenta: a pessoa pede a alguém da equipe (nm-connect, recusa-para-o-modelo.ts).
func semPermissao(ctx context.Context, ferramenta string, t pgtype.UUID) ia.Resultado {
	return equipe.Recusar(ctx, ferramenta, t, "Isso não dá para fazer por aqui com o acesso de quem pediu; sugira pedir a alguém da equipe que cuida disso.")
}

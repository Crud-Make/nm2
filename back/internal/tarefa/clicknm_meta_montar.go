package tarefa

import (
	"context"
	"fmt"
	"strconv"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

// progressoTarefasAlvo é o que a pessoa vê do alvo Tarefas.
type progressoTarefasAlvo struct{ concluidas, total int }

// dataMeta é o formato do prazo (format: date).
const dataMeta = "2006-01-02"

// montarMetas monta as metas já filtradas pela regra da privada; comHistorico traz o histórico de cada alvo (verMeta).
func montarMetas(ctx context.Context, b Banco, d Donos, quem sessao.Identidade, ms []db.Meta, comHistorico bool) ([]Meta, error) {
	ids, criadores := make([]pgtype.UUID, 0, len(ms)), make([]pgtype.UUID, 0, len(ms))
	for _, m := range ms {
		ids, criadores = append(ids, m.ID), append(criadores, m.CriadoPor)
	}
	q := db.New(b)
	donos, err := donosDasMetas(ctx, q, quem.TenantID, ids)
	if err != nil {
		return nil, err
	}
	nomes, err := d.Nomes(ctx, quem.TenantID, validos(criadores))
	if err != nil {
		return nil, fmt.Errorf("quem criou as metas: %w", err)
	}
	as, err := q.AlvosDasMetas(ctx, db.AlvosDasMetasParams{TenantID: quem.TenantID, MetaIds: ids})
	if err != nil {
		return nil, fmt.Errorf("alvos das metas: %w", err)
	}
	alvos, err := montarAlvos(ctx, q, quem, as, comHistorico)
	if err != nil {
		return nil, err
	}
	porMeta := map[string][]AlvoMeta{}
	for _, a := range alvos {
		porMeta[a.MetaID] = append(porMeta[a.MetaID], a)
	}
	out := make([]Meta, 0, len(ms))
	for _, m := range ms {
		out = append(out, metaDe(m, porMeta[m.ID.String()], donos[m.ID], nomes))
	}
	return out, nil
}

func donosDasMetas(ctx context.Context, q *db.Queries, tenant pgtype.UUID, ids []pgtype.UUID) (map[pgtype.UUID][]Responsavel, error) {
	ds, err := q.DonosDasMetas(ctx, db.DonosDasMetasParams{TenantID: tenant, MetaIds: ids})
	if err != nil {
		return nil, fmt.Errorf("donos das metas: %w", err)
	}
	out := map[pgtype.UUID][]Responsavel{}
	for _, o := range ds {
		out[o.MetaID] = append(out[o.MetaID], Responsavel{ID: o.UsuarioID.String(), Nome: o.Nome})
	}
	return out, nil
}

// montarAlvos põe nos alvos as tarefas escolhidas, o progresso (o do Tarefas conta só as tarefas que a pessoa vê) e,
// com comHistorico, as 50 atualizações mais recentes de cada um (vazio no Tarefas).
func montarAlvos(ctx context.Context, q *db.Queries, quem sessao.Identidade, as []db.MetasAlvo, comHistorico bool) ([]AlvoMeta, error) {
	escolhidas, contas, err := tarefasDosAlvos(ctx, q, quem, as)
	if err != nil {
		return nil, err
	}
	var historico map[pgtype.UUID][]HistoricoAlvoMeta
	if comHistorico {
		if historico, err = historicoDosAlvos(ctx, q, quem.TenantID, as); err != nil {
			return nil, err
		}
	}
	out := make([]AlvoMeta, 0, len(as))
	for _, a := range as {
		r := alvoDe(a, escolhidas[a.ID], contas[a.ID])
		if comHistorico {
			hs := append([]HistoricoAlvoMeta{}, historico[a.ID]...)
			r.Historico = &hs
		}
		out = append(out, r)
	}
	return out, nil
}

func tarefasDosAlvos(ctx context.Context, q *db.Queries, quem sessao.Identidade, as []db.MetasAlvo) (map[pgtype.UUID][]string, map[pgtype.UUID]progressoTarefasAlvo, error) {
	escolhidas, contas := map[pgtype.UUID][]string{}, map[pgtype.UUID]progressoTarefasAlvo{}
	var ids []pgtype.UUID
	for _, a := range as {
		if a.Tipo == alvoTarefas {
			ids = append(ids, a.ID)
		}
	}
	if len(ids) == 0 {
		return escolhidas, contas, nil
	}
	ts, err := q.TarefasDosAlvos(ctx, db.TarefasDosAlvosParams{TenantID: quem.TenantID, AlvoIds: ids})
	if err != nil {
		return nil, nil, fmt.Errorf("tarefas dos alvos: %w", err)
	}
	for _, t := range ts {
		escolhidas[t.AlvoID] = append(escolhidas[t.AlvoID], t.TarefaID.String())
	}
	ps, err := q.ProgressoDosAlvosTarefas(ctx, db.ProgressoDosAlvosTarefasParams{
		TenantID: quem.TenantID, AlvoIds: ids, UsuarioID: quem.UsuarioID, VeEspacosPrivados: podeVerPrivado(quem.Papel),
	})
	if err != nil {
		return nil, nil, fmt.Errorf("progresso dos alvos tarefas: %w", err)
	}
	for _, p := range ps {
		contas[p.AlvoID] = progressoTarefasAlvo{concluidas: int(p.Concluidas), total: int(p.Total)}
	}
	return escolhidas, contas, nil
}

func historicoDosAlvos(ctx context.Context, q *db.Queries, tenant pgtype.UUID, as []db.MetasAlvo) (map[pgtype.UUID][]HistoricoAlvoMeta, error) {
	ids := make([]pgtype.UUID, 0, len(as))
	for _, a := range as {
		ids = append(ids, a.ID)
	}
	linhas, err := q.HistoricoDosAlvos(ctx, db.HistoricoDosAlvosParams{TenantID: tenant, AlvoIds: ids, PorAlvo: maxHistoricoAlvo})
	if err != nil {
		return nil, fmt.Errorf("histórico dos alvos: %w", err)
	}
	out := map[pgtype.UUID][]HistoricoAlvoMeta{}
	for _, h := range linhas {
		out[h.AlvoID] = append(out[h.AlvoID], historicoDe(h))
	}
	return out, nil
}

// alvoDe monta o schema com só os campos do tipo e o progresso calculado.
func alvoDe(a db.MetasAlvo, tarefas []string, c progressoTarefasAlvo) AlvoMeta {
	r := AlvoMeta{ID: a.ID.String(), MetaID: a.MetaID.String(), Nome: a.Nome, Tipo: a.Tipo, Ordem: a.Ordem}
	switch a.Tipo {
	case alvoNumero, alvoMoeda:
		r.Inicio, r.Alvo, r.Atual = numeroMeta(a.Inicio), numeroMeta(a.Alvo), numeroMeta(a.Atual)
		if a.Unidade.Valid {
			r.Unidade = &a.Unidade.String
		}
		r.Progresso = progressoValor(valorOuZero(r.Inicio), valorOuZero(r.Alvo), valorOuZero(r.Atual))
	case alvoSimNao:
		r.Feito = &a.Feito.Bool
		r.Progresso = progressoFeito(a.Feito.Bool)
	default:
		if a.ListaID.Valid {
			l := a.ListaID.String()
			r.ListaID = &l
		} else {
			r.TarefaIDs = append([]string{}, tarefas...)
		}
		r.TarefasConcluidas, r.TarefasTotal = &c.concluidas, &c.total
		r.Progresso = progressoTarefas(c.concluidas, c.total)
	}
	return r
}

func metaDe(m db.Meta, alvos []AlvoMeta, donos []Responsavel, nomes map[pgtype.UUID]string) Meta {
	r := Meta{
		ID: m.ID.String(), Numero: m.Numero, Nome: m.Nome, Privada: m.Privada, Progresso: progressoMeta(alvos),
		Alvos: append([]AlvoMeta{}, alvos...), Donos: append([]Responsavel{}, donos...),
		CriadoPor: Responsavel{ID: m.CriadoPor.String(), Nome: nomes[m.CriadoPor]}, CriadoEm: m.CriadoEm.Time,
		AtualizadoEm: m.AtualizadoEm.Time, ArquivadaEm: instante(m.ArquivadaEm),
	}
	if m.PastaID.Valid {
		p := m.PastaID.String()
		r.PastaID = &p
	}
	if m.Descricao != "" {
		r.Descricao = &m.Descricao
	}
	if m.Cor.Valid {
		r.Cor = &m.Cor.String
	}
	if m.Prazo.Valid {
		p := m.Prazo.Time.Format(dataMeta)
		r.Prazo = &p
	}
	return r
}

func historicoDe(h db.HistoricoDosAlvosRow) HistoricoAlvoMeta {
	r := HistoricoAlvoMeta{ID: h.ID.String(), AlvoID: h.AlvoID.String(), Atual: numeroMeta(h.Atual), Nota: h.Nota.String,
		Usuario: Responsavel{ID: h.UsuarioID.String(), Nome: h.UsuarioNome.String}, CriadoEm: h.CriadoEm.Time}
	if h.Feito.Valid {
		r.Feito = &h.Feito.Bool
	}
	return r
}

// numeroMeta lê o numeric; nulo é ausente.
func numeroMeta(n pgtype.Numeric) *float64 {
	f, err := n.Float64Value()
	if err != nil || !f.Valid {
		return nil
	}
	return &f.Float64
}

// numericMeta grava o número do corpo; nil é nulo.
func numericMeta(f *float64) pgtype.Numeric {
	var n pgtype.Numeric
	if f != nil {
		_ = n.Scan(strconv.FormatFloat(*f, 'f', -1, 64)) // o float finito do JSON sempre vira numeric
	}
	return n
}

func valorOuZero(f *float64) float64 {
	if f == nil {
		return 0
	}
	return *f
}

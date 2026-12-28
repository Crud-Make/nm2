package painel

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/painel/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
)

// statusDasPastas são os 6 valores de StatusCliente, na ordem do contrato.
var statusDasPastas = []string{"falta_documento", "em_andamento", "pronto_para_protocolo", "feito_protocolo", "concluido",
	"acompanhar"}

// VerSemana monta os quatro quadros do Meu Painel na semana de segunda a domingo em São Paulo (spec 088). Tarefas na
// visão de quem pergunta (atendente as próprias, admin todas, como o painel jurídico); centavos só para admin.
func VerSemana(ctx context.Context, b Banco, quem sessao.Identidade, agora time.Time) (Semana, error) {
	hoje := instanteSP(agora.In(fusoSP))
	segunda := hoje.AddDate(0, 0, -((int(hoje.Weekday()) + 6) % 7))
	fim := segunda.AddDate(0, 0, 7)
	admin := quem.Papel.Alcanca(sessao.Admin)
	escopo := quem.UsuarioID
	if admin {
		escopo = pgtype.UUID{}
	}
	s := Semana{Inicio: segunda.Format(time.DateOnly), Fim: segunda.AddDate(0, 0, 6).Format(time.DateOnly),
		Hoje: hoje.Format(time.DateOnly)}
	q := db.New(b)
	seg := pgtype.Date{Time: segunda, Valid: true}
	var err error
	if s.Audiencias, err = lerAudienciasSemana(ctx, q, quem.TenantID, escopo, seg, agora, fim); err != nil {
		return Semana{}, err
	}
	if s.Fazer, err = lerFazerHoje(ctx, b, quem, escopo, agora, hoje); err != nil {
		return Semana{}, err
	}
	if s.Pastas, err = lerPastasSemana(ctx, q, quem.TenantID, segunda); err != nil {
		return Semana{}, err
	}
	if s.Financeiro, err = lerFinanceiroSemana(ctx, q, quem.TenantID, seg, hoje, admin); err != nil {
		return Semana{}, err
	}
	return s, nil
}

func instante(t time.Time) pgtype.Timestamptz { return pgtype.Timestamptz{Time: t, Valid: true} }

func lerAudienciasSemana(ctx context.Context, q *db.Queries, tenant, escopo pgtype.UUID, seg pgtype.Date,
	agora, fim time.Time) (AudienciasSemana, error) {
	dias, err := q.SemanaPorDia(ctx, db.SemanaPorDiaParams{TenantID: tenant, ResponsavelID: escopo, Segunda: seg})
	if err != nil {
		return AudienciasSemana{}, fmt.Errorf("semana por dia: %w", err)
	}
	a := AudienciasSemana{PorDia: make([]DiaDaSemana, len(dias))}
	for i, d := range dias {
		a.PorDia[i] = DiaDaSemana{Dia: d.Dia.Time.Format(time.DateOnly), Audiencias: d.Audiencias, Prazos: d.Prazos}
		a.Total += d.Audiencias
	}
	prox, err := q.SemanaProximasAudiencias(ctx, db.SemanaProximasAudienciasParams{TenantID: tenant,
		Agora: instante(agora), Fim: instante(fim)})
	if err != nil {
		return AudienciasSemana{}, fmt.Errorf("próximas audiências da semana: %w", err)
	}
	a.Proximas = make([]AudienciaProxima, len(prox))
	for i, p := range prox {
		a.Proximas[i] = AudienciaProxima{ID: p.ID.String(), DataHora: p.DataHora.Time.Format(time.RFC3339),
			Titulo: p.Titulo, Tipo: p.Tipo, Link: p.Link}
	}
	return a, nil
}

func lerFazerHoje(ctx context.Context, b Banco, quem sessao.Identidade, escopo pgtype.UUID,
	agora, hoje time.Time) (FazerHoje, error) {
	q := db.New(b)
	amanha := hoje.AddDate(0, 0, 1)
	n, err := q.SemanaFazer(ctx, db.SemanaFazerParams{TenantID: quem.TenantID, UsuarioID: quem.UsuarioID,
		ResponsavelID: escopo, HojeDe: instante(hoje), HojeAte: instante(amanha), Agora: instante(agora)})
	if err != nil {
		return FazerHoje{}, fmt.Errorf("o que fazer hoje: %w", err)
	}
	ts, err := q.SemanaTarefas(ctx, db.SemanaTarefasParams{TenantID: quem.TenantID, ResponsavelID: escopo,
		Agora: instante(agora), HojeAte: instante(amanha)})
	if err != nil {
		return FazerHoje{}, fmt.Errorf("tarefas de hoje: %w", err)
	}
	f := FazerHoje{Hoje: n.Hoje, Atrasadas: n.Atrasadas, Fatais: n.Fatais, ConcluidasHoje: n.ConcluidasHoje,
		Lembretes: n.Lembretes, Tarefas: make([]TarefaDeHoje, len(ts))}
	for i, t := range ts {
		f.Tarefas[i] = TarefaDeHoje{ID: t.ID.String(), Titulo: t.Descricao, Prazo: t.Prazo.Time.Format(time.RFC3339),
			Atrasada: t.Atrasada, ResponsavelNome: t.ResponsavelNome}
	}
	return f, ocultarTarefasDeHoje(ctx, b, quem, ts, f.Tarefas)
}

// ocultarTarefasDeHoje troca o título da tarefa de espaço privado que a responsável não vê; ts e out têm a mesma ordem.
func ocultarTarefasDeHoje(ctx context.Context, b Banco, quem sessao.Identidade, ts []db.SemanaTarefasRow, out []TarefaDeHoje) error {
	ids := make([]pgtype.UUID, len(ts))
	for i, t := range ts {
		ids[i] = t.ID
	}
	ocultas, err := tarefa.Ocultas(ctx, b, quem, ids)
	if err != nil {
		return err
	}
	for i, t := range ts {
		if ocultas[t.ID] {
			out[i].Titulo, out[i].ResponsavelNome = tarefa.TituloOculto, ""
		}
	}
	return nil
}

func lerPastasSemana(ctx context.Context, q *db.Queries, tenant pgtype.UUID, segunda time.Time) (PastasSemana, error) {
	r, err := q.SemanaPastas(ctx, db.SemanaPastasParams{TenantID: tenant, Inicio: instante(segunda)})
	if err != nil {
		return PastasSemana{}, fmt.Errorf("pastas da semana: %w", err)
	}
	totais := []int64{r.FaltaDocumento, r.EmAndamento, r.ProntoParaProtocolo, r.FeitoProtocolo, r.Concluido, r.Acompanhar}
	p := PastasSemana{PendentesDocumento: r.PendentesDocumento, PrecisamAtencao: r.PrecisamAtencao,
		FinalizadasSemana: r.FinalizadasSemana, PorStatus: make([]PastasDoStatus, len(statusDasPastas))}
	for i, st := range statusDasPastas {
		p.PorStatus[i] = PastasDoStatus{Status: st, Total: totais[i]}
	}
	return p, nil
}

func lerFinanceiroSemana(ctx context.Context, q *db.Queries, tenant pgtype.UUID, seg pgtype.Date, hoje time.Time,
	admin bool) (FinanceiroSemana, error) {
	dias, err := q.SemanaComprovantesPorDia(ctx, db.SemanaComprovantesPorDiaParams{TenantID: tenant, Segunda: seg})
	if err != nil {
		return FinanceiroSemana{}, fmt.Errorf("comprovantes da semana: %w", err)
	}
	f := FinanceiroSemana{ComprovantesPorDia: make([]int64, len(dias))}
	var centavos int64
	for i, d := range dias {
		f.ComprovantesPorDia[i] = d.Total
		f.Comprovantes += d.Total
		f.Confirmados += d.Confirmados
		f.AConfirmar += d.AConfirmar
		centavos += d.Centavos
	}
	p, err := q.SemanaParcelas(ctx, db.SemanaParcelasParams{TenantID: tenant, Segunda: seg,
		Hoje: pgtype.Date{Time: hoje, Valid: true}})
	if err != nil {
		return FinanceiroSemana{}, fmt.Errorf("parcelas da semana: %w", err)
	}
	f.ClientesAPagar, f.ParcelasNaSemana, f.ParcelasPagas, f.Atrasadas = p.Clientes, p.Parcelas, p.Pagas, p.Atrasadas
	if admin {
		f.ComprovantesCentavos, f.AReceberCentavos = &centavos, &p.AReceberCentavos
	}
	return f, nil
}

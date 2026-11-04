package painel

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/audiencia"
	"github.com/Crud-Make/nm2/api/internal/aviso"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/processo"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
)

// VerJuridico monta o painel Jurídico de hoje em São Paulo (spec 049-B). O atendente vê só os próprios prazos; os
// campos de admin (parados e produtividade) nem são calculados para quem não é admin (itens 11 e 12).
func VerJuridico(ctx context.Context, b Banco, nomes Nomes, quem sessao.Identidade, agora time.Time) (Juridico, error) {
	hoje := instanteSP(agora.In(fusoSP))
	proxima, doDia, err := audiencia.ParaPainel(ctx, b, quem.TenantID, agora, hoje, hoje.AddDate(0, 0, 1))
	if err != nil {
		return Juridico{}, err
	}
	admin := quem.Papel.Alcanca(sessao.Admin)
	responsavel := quem.UsuarioID
	if admin {
		responsavel = pgtype.UUID{}
	}
	fatais, err := tarefa.PrazosFatais(ctx, b, quem.TenantID, responsavel, agora)
	if err != nil {
		return Juridico{}, err
	}
	avisos, err := aviso.Contar(ctx, b, quem.TenantID)
	if err != nil {
		return Juridico{}, err
	}
	nome, err := primeiroNome(ctx, nomes, quem)
	if err != nil {
		return Juridico{}, err
	}
	p := Juridico{Saudacao: saudar(agora, nome), AudienciasHoje: audienciasHoje(doDia), AvisosAbertos: avisos}
	if proxima != nil {
		p.ProximaAudiencia = &ProximaAudiencia{ID: proxima.ID.String(), Inicio: proxima.Inicio.Format(time.RFC3339),
			DiasQueFaltam: diasEntre(hoje, instanteSP(proxima.Inicio.In(fusoSP))), Titulo: proxima.Titulo}
	}
	if !admin {
		p.PrazosFatais = prazos(fatais, nil)
		return p, nil
	}
	return completarAdmin(ctx, b, nomes, quem, p, fatais, hoje)
}

// completarAdmin acrescenta o que só o admin vê: responsável do prazo, processos parados e produtividade do mês.
func completarAdmin(ctx context.Context, b Banco, nomes Nomes, quem sessao.Identidade, p Juridico,
	fatais []tarefa.Fatal, hoje time.Time) (Juridico, error) {
	total, parados, err := processo.ParadosDoPainel(ctx, b, quem.TenantID, hoje)
	if err != nil {
		return Juridico{}, err
	}
	mes := time.Date(hoje.Year(), hoje.Month(), 1, 0, 0, 0, 0, fusoSP)
	concluidas, err := tarefa.ConcluidasPorPessoa(ctx, b, quem.TenantID, mes, mes.AddDate(0, 1, 0))
	if err != nil {
		return Juridico{}, err
	}
	realizadas, err := audiencia.ContarRealizadas(ctx, b, quem.TenantID, mes, mes.AddDate(0, 1, 0))
	if err != nil {
		return Juridico{}, err
	}
	ids := make([]pgtype.UUID, 0, len(fatais)+len(concluidas))
	for _, f := range fatais {
		ids = append(ids, f.ResponsavelID)
	}
	for _, c := range concluidas {
		ids = append(ids, c.UsuarioID)
	}
	m, err := nomes(ctx, quem.TenantID, ids)
	if err != nil {
		return Juridico{}, fmt.Errorf("nomes da equipe: %w", err)
	}
	p.PrazosFatais = prazos(fatais, m)
	p.ProcessosParados = &ProcessosParados{Total: total, Lista: make([]ProcessoParado, len(parados))}
	for i, x := range parados {
		p.ProcessosParados.Lista[i] = ProcessoParado{ProcessoID: x.ID.String(), Numero: x.Numero, DiasParado: x.DiasParado}
	}
	p.Produtividade = &Produtividade{PorPessoa: make([]ConcluidasDaPessoa, len(concluidas)), AudienciasRealizadas: realizadas}
	for i, c := range concluidas {
		p.Produtividade.PorPessoa[i] = ConcluidasDaPessoa{UsuarioID: c.UsuarioID.String(), Nome: m[c.UsuarioID], TarefasConcluidas: c.Total}
	}
	return p, nil
}

// saudar junta o cumprimento da hora de São Paulo e o primeiro nome, quando houver.
func saudar(agora time.Time, nome *string) string {
	if nome == nil {
		return cumprimento(agora)
	}
	return cumprimento(agora) + ", " + *nome
}

// diasEntre conta dias civis entre duas meias-noites de São Paulo (o horário de verão não desloca a conta).
func diasEntre(de, ate time.Time) int {
	a := time.Date(de.Year(), de.Month(), de.Day(), 0, 0, 0, 0, time.UTC)
	b := time.Date(ate.Year(), ate.Month(), ate.Day(), 0, 0, 0, 0, time.UTC)
	return int(b.Sub(a).Hours() / 24)
}

func audienciasHoje(doDia []audiencia.DoPainel) []AudienciaHoje {
	out := make([]AudienciaHoje, len(doDia))
	for i, a := range doDia {
		out[i] = AudienciaHoje{ID: a.ID.String(), Inicio: a.Inicio.Format(time.RFC3339), Titulo: a.Titulo}
	}
	return out
}

// prazos converte as tarefas; com nomes (admin) cada uma leva o primeiro nome do responsável.
func prazos(fatais []tarefa.Fatal, nomes map[pgtype.UUID]string) []PrazoFatal {
	out := make([]PrazoFatal, len(fatais))
	for i, f := range fatais {
		out[i] = PrazoFatal{TarefaID: f.ID.String(), Titulo: f.Titulo, Prazo: f.Prazo.Format(time.RFC3339), Vencido: f.Vencido}
		if n := primeiraPalavra(nomes[f.ResponsavelID]); n != nil {
			out[i].Responsavel = *n
		}
	}
	return out
}

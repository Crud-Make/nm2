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
	"github.com/Crud-Make/nm2/api/internal/producao"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
)

// VerJuridico monta o painel Jurídico de hoje em São Paulo (spec 049-B), com a mesma disposição do NM ONE
// (PainelJuridico.tsx). O atendente vê só as próprias tarefas e a própria linha da produtividade; o que no NM ONE é
// só de admin (parados, Painel do Escritório, ranking, responsável) nem é calculado para os outros papéis.
func VerJuridico(ctx context.Context, b Banco, nomes Nomes, quem sessao.Identidade, agora time.Time) (Juridico, error) {
	hoje := instanteSP(agora.In(fusoSP))
	admin := quem.Papel.Alcanca(sessao.Admin)
	escopo := quem.UsuarioID
	if admin {
		escopo = pgtype.UUID{}
	}
	p, fatais, resumo, err := lerBase(ctx, b, quem, escopo, agora, hoje)
	if err != nil {
		return Juridico{}, err
	}
	conc, pet, err := lerProdutividade(ctx, b, quem, escopo, agora, hoje, p.Produtividade)
	if err != nil {
		return Juridico{}, err
	}
	if admin {
		if err := completarAdmin(ctx, b, quem, &p, hoje); err != nil {
			return Juridico{}, err
		}
	}
	m, err := nomes(ctx, quem.TenantID, idsParaNomes(quem, fatais, conc, pet, resumo.Ranking))
	if err != nil {
		return Juridico{}, fmt.Errorf("nomes da equipe: %w", err)
	}
	p.Saudacao = saudar(agora, primeiraPalavra(m[quem.UsuarioID]))
	nomear(&p, m, admin, fatais, conc, pet, resumo.Ranking)
	return p, nil
}

// lerBase junta audiências, prazos fatais, avisos e o resumo das tarefas, que todo papel vê.
func lerBase(ctx context.Context, b Banco, quem sessao.Identidade, escopo pgtype.UUID, agora, hoje time.Time) (
	Juridico, []tarefa.Fatal, tarefa.ResumoDoPainel, error) {
	var vazio tarefa.ResumoDoPainel
	proxima, doDia, err := audiencia.ParaPainel(ctx, b, quem.TenantID, agora, hoje, hoje.AddDate(0, 0, 1))
	if err != nil {
		return Juridico{}, nil, vazio, err
	}
	fatais, err := tarefa.PrazosFatais(ctx, b, quem.TenantID, escopo, agora)
	if err != nil {
		return Juridico{}, nil, vazio, err
	}
	resumo, err := tarefa.ResumirParaPainel(ctx, b, quem.TenantID, escopo, agora, hoje)
	if err != nil {
		return Juridico{}, nil, vazio, err
	}
	abertos, err := aviso.Contar(ctx, b, quem.TenantID)
	if err != nil {
		return Juridico{}, nil, vazio, err
	}
	lista, err := aviso.Listar(ctx, b, quem, false, maxAvisos)
	if err != nil {
		return Juridico{}, nil, vazio, err
	}
	p := Juridico{AudienciasHoje: audienciasHoje(doDia), AvisosAbertos: abertos, Avisos: avisosDoPainel(lista),
		Produtividade: &Produtividade{}}
	if proxima != nil {
		p.ProximaAudiencia = &ProximaAudiencia{ID: proxima.ID.String(), Inicio: proxima.Inicio.Format(time.RFC3339),
			DiasQueFaltam: diasEntre(hoje, instanteSP(proxima.Inicio.In(fusoSP))), Titulo: proxima.Titulo}
	}
	preencherTarefas(&p, resumo)
	return p, fatais, resumo, nil
}

// lerProdutividade lê as concluídas do mês, as petições e as audiências realizadas no escopo da pessoa.
// Audiências realizadas são do escritório inteiro para todo papel, como no NM ONE (PainelJuridico.tsx:207).
func lerProdutividade(ctx context.Context, b Banco, quem sessao.Identidade, escopo pgtype.UUID, agora, hoje time.Time,
	pr *Produtividade) ([]tarefa.Concluidas, []producao.Peticoes, error) {
	mes := time.Date(hoje.Year(), hoje.Month(), 1, 0, 0, 0, 0, fusoSP)
	conc, err := tarefa.ConcluidasPorPessoa(ctx, b, quem.TenantID, escopo, mes, mes.AddDate(0, 1, 0))
	if err != nil {
		return nil, nil, err
	}
	pet, err := producao.PeticoesPorAutor(ctx, b, quem.TenantID, escopo)
	if err != nil {
		return nil, nil, err
	}
	if pr.AudienciasRealizadas, err = audiencia.ContarRealizadas(ctx, b, quem.TenantID, time.Unix(0, 0), agora); err != nil {
		return nil, nil, err
	}
	return conc, pet, nil
}

// completarAdmin acrescenta os processos parados e o cartão "Painel do Escritório".
func completarAdmin(ctx context.Context, b Banco, quem sessao.Identidade, p *Juridico, hoje time.Time) error {
	total, parados, err := processo.ParadosDoPainel(ctx, b, quem.TenantID, hoje)
	if err != nil {
		return err
	}
	p.ProcessosParados = &ProcessosParados{Total: total, Lista: make([]ProcessoParado, len(parados))}
	for i, x := range parados {
		p.ProcessosParados.Lista[i] = ProcessoParado{ProcessoID: x.ID.String(), Numero: x.Numero, DiasParado: x.DiasParado}
	}
	p.Escritorio = &Escritorio{ProcessosParados: total, AudienciasHoje: int64(len(p.AudienciasHoje))}
	return nil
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

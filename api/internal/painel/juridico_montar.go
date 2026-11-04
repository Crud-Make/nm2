package painel

import (
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/aviso"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/producao"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
)

// maxAvisos é quantos avisos abertos o painel lista (PainelJuridico.tsx:390, avisos.slice(0, 5)).
const maxAvisos = 5

// preencherTarefas passa o resumo das tarefas para os cartões, os 14 dias, as pendentes e a aba Lista.
func preencherTarefas(p *Juridico, r tarefa.ResumoDoPainel) {
	p.Contadores = Contadores{Finalizadas: r.Finalizadas, Pendentes: r.Pendentes, PrazoFatal: r.PrazoFatal}
	p.PrazosDuasSemanas = make([]DiaDePrazos, len(r.Prazos))
	for i, d := range r.Prazos {
		p.PrazosDuasSemanas[i] = DiaDePrazos{Data: d.Data.Format(time.DateOnly), Fatais: d.Fatais, Comuns: d.Comuns}
	}
	p.MinhasPendentes, p.Tarefas = tarefasDoPainel(r.MinhasPendentes), tarefasDoPainel(r.Lista)
	dias := r.UltimosDias()
	p.Produtividade.ConcluidasPorDia = make([]TotalDoDia, len(dias))
	for i, d := range dias {
		p.Produtividade.ConcluidasPorDia[i] = TotalDoDia{Data: d.Data.Format(time.DateOnly), Total: d.Comuns}
	}
}

func tarefasDoPainel(ts []tarefa.DoPainel) []TarefaDoPainel {
	out := make([]TarefaDoPainel, len(ts))
	for i, t := range ts {
		out[i] = TarefaDoPainel{TarefaID: t.ID.String(), Titulo: t.Titulo, Status: t.Status, PrazoFatal: t.Fatal}
		if t.Prazo != nil {
			s := t.Prazo.Format(time.RFC3339)
			out[i].Prazo = &s
		}
	}
	return out
}

func avisosDoPainel(lista []aviso.Aviso) []AvisoDoPainel {
	out := make([]AvisoDoPainel, len(lista))
	for i, a := range lista {
		out[i] = AvisoDoPainel{ID: a.ID, Titulo: a.Titulo, Gravidade: string(a.Gravidade)}
	}
	return out
}

func idsParaNomes(quem sessao.Identidade, fatais []tarefa.Fatal, conc []tarefa.Concluidas, pet []producao.Peticoes,
	ranking []tarefa.Pessoa) []pgtype.UUID {
	ids := []pgtype.UUID{quem.UsuarioID}
	for _, f := range fatais {
		ids = append(ids, f.ResponsavelID)
	}
	for _, c := range conc {
		ids = append(ids, c.UsuarioID)
	}
	for _, x := range pet {
		ids = append(ids, x.AutorID)
	}
	for _, x := range ranking {
		ids = append(ids, x.UsuarioID)
	}
	return ids
}

// nomear põe os nomes: linhas da produtividade e, só para admin, responsável, ranking e top colaborador.
func nomear(p *Juridico, m map[pgtype.UUID]string, admin bool, fatais []tarefa.Fatal,
	conc []tarefa.Concluidas, pet []producao.Peticoes, ranking []tarefa.Pessoa) {
	p.Produtividade.PorPessoa = make([]ConcluidasDaPessoa, len(conc))
	for i, c := range conc {
		p.Produtividade.PorPessoa[i] = ConcluidasDaPessoa{UsuarioID: c.UsuarioID.String(), Nome: m[c.UsuarioID], TarefasConcluidas: c.Total}
	}
	p.Produtividade.PeticoesPorPessoa = make([]TotalDaPessoa, len(pet))
	for i, x := range pet {
		p.Produtividade.PeticoesPorPessoa[i] = TotalDaPessoa{Nome: m[x.AutorID], Total: x.Total}
	}
	if !admin {
		p.PrazosFatais = prazos(fatais, nil)
		return
	}
	p.PrazosFatais = prazos(fatais, m)
	p.Produtividade.Ranking = make([]LinhaDoRanking, len(ranking))
	for i, x := range ranking {
		nome := m[x.UsuarioID]
		if !x.UsuarioID.Valid {
			nome = "Sem responsável"
		}
		p.Produtividade.Ranking[i] = LinhaDoRanking{Nome: nome, Concluidas: x.Concluidas, Total: x.Total}
	}
	if len(p.Produtividade.Ranking) > 0 {
		top := p.Produtividade.Ranking[0]
		p.Escritorio.TopColaborador = &top
	}
}

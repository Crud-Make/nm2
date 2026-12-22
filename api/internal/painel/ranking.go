package painel

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/painel/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/producao"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
)

// RankingDaSemana é o schema RankingDaSemana do contrato (spec 095).
type RankingDaSemana struct {
	Inicio  string            `json:"inicio"`
	Fim     string            `json:"fim"`
	Pessoas []PessoaDoRanking `json:"pessoas"`
}

// PessoaDoRanking é uma linha do ranking: tarefas concluídas e peças finalizadas na semana.
type PessoaDoRanking struct {
	UsuarioID         pgtype.UUID `json:"usuarioId"`
	Nome              string      `json:"nome"`
	TarefasConcluidas int64       `json:"tarefasConcluidas"`
	PecasFinalizadas  int64       `json:"pecasFinalizadas"`
	Total             int64       `json:"total"`
}

// VerRanking monta o ranking da semana de segunda a domingo em São Paulo, para toda a equipe (spec 095, critério 4):
// tarefas pela data de conclusão e quem concluiu (como o painel jurídico), peças pela autoria e data de finalização.
// Só pessoas ativas do escritório com total acima de zero; ordem pelo total e depois pelo nome.
func VerRanking(ctx context.Context, b Banco, quem sessao.Identidade, agora time.Time) (RankingDaSemana, error) {
	hoje := instanteSP(agora.In(fusoSP))
	segunda := hoje.AddDate(0, 0, -((int(hoje.Weekday()) + 6) % 7))
	fim := segunda.AddDate(0, 0, 7)
	conc, err := tarefa.ConcluidasPorPessoa(ctx, b, quem.TenantID, pgtype.UUID{}, segunda, fim)
	if err != nil {
		return RankingDaSemana{}, err
	}
	pet, err := producao.PeticoesNoPeriodo(ctx, b, quem.TenantID, segunda, fim)
	if err != nil {
		return RankingDaSemana{}, err
	}
	pessoas := somarRanking(conc, pet)
	ids := make([]pgtype.UUID, 0, len(pessoas))
	for id := range pessoas {
		ids = append(ids, id)
	}
	ativos, err := db.New(b).UsuariosAtivosPorID(ctx, db.UsuariosAtivosPorIDParams{TenantID: quem.TenantID, Ids: ids})
	if err != nil {
		return RankingDaSemana{}, fmt.Errorf("ranking: usuários ativos: %w", err)
	}
	r := RankingDaSemana{Inicio: segunda.Format(time.DateOnly), Fim: segunda.AddDate(0, 0, 6).Format(time.DateOnly),
		Pessoas: make([]PessoaDoRanking, 0, len(ativos))}
	for _, u := range ativos {
		p := pessoas[u.ID]
		p.UsuarioID, p.Nome, p.Total = u.ID, u.Nome, p.TarefasConcluidas+p.PecasFinalizadas
		r.Pessoas = append(r.Pessoas, p)
	}
	slices.SortFunc(r.Pessoas, func(a, b PessoaDoRanking) int {
		return cmp.Or(cmp.Compare(b.Total, a.Total), cmp.Compare(a.Nome, b.Nome), cmp.Compare(a.UsuarioID.String(), b.UsuarioID.String()))
	})
	return r, nil
}

// somarRanking junta, por pessoa, as tarefas concluídas e as peças finalizadas (só entra quem tem alguma).
func somarRanking(conc []tarefa.Concluidas, pet []producao.Peticoes) map[pgtype.UUID]PessoaDoRanking {
	m := make(map[pgtype.UUID]PessoaDoRanking, len(conc)+len(pet))
	for _, c := range conc {
		p := m[c.UsuarioID]
		p.TarefasConcluidas += c.Total
		m[c.UsuarioID] = p
	}
	for _, x := range pet {
		p := m[x.AutorID]
		p.PecasFinalizadas += x.Total
		m[x.AutorID] = p
	}
	return m
}

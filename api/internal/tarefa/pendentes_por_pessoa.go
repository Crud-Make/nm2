package tarefa

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// Aberta é uma tarefa não concluída nem arquivada, com todos os responsáveis (spec 096).
type Aberta struct {
	ID, ClienteID pgtype.UUID
	Descricao     string
	ClienteNome   string
	Prazo         *time.Time
	Fatal         bool // a regra do painel: prazo vencido ou em até 48 h
	CriadaEm      time.Time
	Responsaveis  []pgtype.UUID
}

// AbertasComResponsaveis lista as tarefas abertas do tenant, a mais antiga primeiro; usuario zero traz todas, senão
// só as em que a pessoa é responsável.
func AbertasComResponsaveis(ctx context.Context, b Banco, tenant, usuario pgtype.UUID, agora time.Time) ([]Aberta, error) {
	linhas, err := db.New(b).TarefasAbertasComResponsaveis(ctx, db.TarefasAbertasComResponsaveisParams{TenantID: tenant, UsuarioID: usuario})
	if err != nil {
		return nil, fmt.Errorf("tarefas abertas com responsáveis: %w", err)
	}
	out := make([]Aberta, len(linhas))
	for i, l := range linhas {
		a := Aberta{ID: l.ID, ClienteID: l.ClienteID, Descricao: l.Descricao, ClienteNome: l.ClienteNome.String,
			CriadaEm: l.CriadaEm.Time, Responsaveis: l.Responsaveis}
		if l.Prazo.Valid {
			p := l.Prazo.Time
			a.Prazo, a.Fatal = &p, !p.After(agora.Add(janelaFatal))
		}
		out[i] = a
	}
	return out, nil
}

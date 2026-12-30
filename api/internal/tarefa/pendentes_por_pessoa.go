package tarefa

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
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
	MovidaEm      time.Time // último comentário ou mudança; a importação e o sistema não contam (spec 115)
	Prioridade    string
	Responsaveis  []pgtype.UUID
}

// AbertasComResponsaveis lista as tarefas abertas do tenant, a mais antiga primeiro; usuario zero traz todas, senão
// só as em que a pessoa é responsável. A de espaço privado que quem lê não vê sai com o TituloOculto e sem cliente.
func AbertasComResponsaveis(ctx context.Context, b Banco, quem sessao.Identidade, usuario pgtype.UUID, agora time.Time) ([]Aberta, error) {
	linhas, err := db.New(b).TarefasAbertasComResponsaveis(ctx, db.TarefasAbertasComResponsaveisParams{TenantID: quem.TenantID, UsuarioID: usuario})
	if err != nil {
		return nil, fmt.Errorf("tarefas abertas com responsáveis: %w", err)
	}
	ids := make([]pgtype.UUID, len(linhas))
	for i, l := range linhas {
		ids[i] = l.ID
	}
	ocultas, err := Ocultas(ctx, b, quem, ids)
	if err != nil {
		return nil, err
	}
	out := make([]Aberta, len(linhas))
	for i, l := range linhas {
		a := Aberta{ID: l.ID, ClienteID: l.ClienteID, Descricao: l.Descricao, ClienteNome: l.ClienteNome.String,
			CriadaEm: l.CriadaEm.Time, MovidaEm: l.MovidaEm.Time, Prioridade: l.Prioridade, Responsaveis: l.Responsaveis}
		if l.Prazo.Valid {
			p := l.Prazo.Time
			a.Prazo, a.Fatal = &p, !p.After(agora.Add(janelaFatal))
		}
		if ocultas[l.ID] {
			a.Descricao, a.ClienteNome, a.ClienteID = TituloOculto, "", pgtype.UUID{}
		}
		out[i] = a
	}
	return out, nil
}

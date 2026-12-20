package conhecimento

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/conhecimento/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// FonteDaTarefa é uma fonte do acervo com trecho de uma tarefa do ClickUp.
type FonteDaTarefa struct{ Nome, Caminho string }

// FontesDasTarefas devolve, por ID do ClickUp, as fontes ativas com trecho dele que a pessoa pode ver: a mesma regra
// do Caco do acervo (admin = direção, vê tudo; os outros, a fonte sem área e a das próprias áreas, sem a da direção).
func (s *Servico) FontesDasTarefas(ctx context.Context, quem sessao.Identidade, ids []string) (map[string][]FonteDaTarefa, error) {
	direcao, areas := quem.Papel == sessao.Admin, quem.Areas
	if areas == nil {
		areas = []string{}
	}
	linhas, err := db.New(s.pool).FontesDasTarefas(ctx, db.FontesDasTarefasParams{TenantID: quem.TenantID, Ids: ids,
		Direcao: direcao, Areas: areas})
	if err != nil {
		return nil, fmt.Errorf("fontes das tarefas: %w", err)
	}
	out := map[string][]FonteDaTarefa{}
	for _, l := range linhas {
		out[l.TarefaID] = append(out[l.TarefaID], FonteDaTarefa{Nome: l.FonteNome, Caminho: l.Caminho})
	}
	return out, nil
}

// SituacaoNoAcervo diz se a tarefa tem trecho em fonte ativa, se só em fonte arquivada, e os nomes das fontes.
type SituacaoNoAcervo struct {
	Ativo, SoArquivada bool
	Fontes             []string
}

// TarefasNoAcervo devolve a situação no acervo de cada tarefa do ClickUp citada em trecho (reconciliação, admin).
func (s *Servico) TarefasNoAcervo(ctx context.Context, tenant pgtype.UUID) (map[string]SituacaoNoAcervo, error) {
	linhas, err := db.New(s.pool).TarefasNoAcervo(ctx, tenant)
	if err != nil {
		return nil, fmt.Errorf("tarefas no acervo: %w", err)
	}
	out := make(map[string]SituacaoNoAcervo, len(linhas))
	for _, l := range linhas {
		out[l.TarefaID] = SituacaoNoAcervo{Ativo: l.Ativo, SoArquivada: l.SoArquivada, Fontes: l.Fontes}
	}
	return out, nil
}

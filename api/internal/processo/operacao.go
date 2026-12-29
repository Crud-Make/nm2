package processo

import (
	"context"
	"fmt"
	"math"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/processo/internal/db"
)

// PrazoAte é um prazo não cumprido, com o processo dele (spec 110).
type PrazoAte struct {
	ID, ProcessoID         pgtype.UUID
	Numero, ParteContraria string
	DataLimite             time.Time // o dia, em 00:00 UTC, como HojeSP
	Dias                   int       // o tamanho do prazo, não o que falta
	Corrido                bool
	Tipo, Resumo           string // da leitura da movimentação; vazios enquanto não foi lida
}

// PrazosEmAbertoAte devolve todos os prazos não cumpridos com data limite até o dia dado, vencidos incluídos.
func PrazosEmAbertoAte(ctx context.Context, b Banco, tenant pgtype.UUID, ate time.Time) ([]PrazoAte, error) {
	linhas, err := db.New(b).PrazosEmAbertoAte(ctx, db.PrazosEmAbertoAteParams{TenantID: tenant, Ate: diaPG(ate)})
	if err != nil {
		return nil, fmt.Errorf("prazos em aberto até a data: %w", err)
	}
	out := make([]PrazoAte, len(linhas))
	for i, l := range linhas {
		out[i] = PrazoAte{ID: l.ID, ProcessoID: l.ProcessoID, Numero: FormatarCNJ(l.NumeroCnj), ParteContraria: l.ParteContraria,
			DataLimite: data(l.DataLimite.Time), Dias: int(l.Dias), Corrido: l.Corrido, Tipo: l.Tipo, Resumo: l.ResumoEquipe}
	}
	return out, nil
}

// Responsaveis devolve quem responde por cada processo do tenant (caixa, advogado e estagiário da pasta), só gente ativa;
// processo sem ninguém não está no mapa.
func Responsaveis(ctx context.Context, b Banco, tenant pgtype.UUID) (map[pgtype.UUID][]pgtype.UUID, error) {
	linhas, err := db.New(b).ResponsaveisDosProcessos(ctx, tenant)
	if err != nil {
		return nil, fmt.Errorf("responsáveis dos processos: %w", err)
	}
	m := make(map[pgtype.UUID][]pgtype.UUID, len(linhas))
	for _, l := range linhas {
		m[l.ProcessoID] = l.Responsaveis
	}
	return m, nil
}

// ListarTodos devolve a lista de processos da tela sem paginar, pela mesma consulta e com os mesmos filtros.
func ListarTodos(ctx context.Context, b Banco, tenant pgtype.UUID, f Filtro) ([]Processo, error) {
	pg, err := listarProcessos(ctx, b, tenant, f, math.MaxInt32-1)
	return pg.Itens, err
}

package processo

import (
	"context"
	"fmt"
	"math"
	"slices"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/contato"
	"github.com/Crud-Make/nm2/api/internal/processo/internal/db"
)

// PrazoAte é um prazo não cumprido, com o processo dele (spec 110).
type PrazoAte struct {
	ID, ProcessoID         pgtype.UUID
	Numero, ParteContraria string
	Cliente                string    // o nome do contato ligado ao processo; vazio sem ligação
	DataLimite             time.Time // o dia, em 00:00 UTC, como HojeSP
	Dias                   int       // o tamanho do prazo, não o que falta
	Corrido                bool
	Tipo, Resumo           string // da leitura da movimentação; vazios enquanto não foi lida
}

// PrazosEmAbertoAte devolve todos os prazos não cumpridos com data limite até o dia dado, vencidos incluídos, e o primeiro
// depois dele (nil quando não há): sem ele, "nada até amanhã" esconderia qual é o próximo.
func PrazosEmAbertoAte(ctx context.Context, b Banco, tenant pgtype.UUID, ate time.Time) ([]PrazoAte, *PrazoAte, error) {
	// um ano a mais alcança todos: nenhum prazo passa de 180 dias (migration 0060)
	linhas, err := db.New(b).PrazosEmAbertoAte(ctx, db.PrazosEmAbertoAteParams{TenantID: tenant, Ate: diaPG(ate.AddDate(1, 0, 0))})
	if err != nil {
		return nil, nil, fmt.Errorf("prazos em aberto até a data: %w", err)
	}
	contatos := make([]pgtype.UUID, len(linhas))
	for i, l := range linhas {
		contatos[i] = l.ContatoID
	}
	nomes, err := contato.Nomes(ctx, b, tenant, contatos)
	if err != nil {
		return nil, nil, fmt.Errorf("clientes dos prazos: %w", err)
	}
	out := make([]PrazoAte, len(linhas))
	for i, l := range linhas {
		out[i] = PrazoAte{ID: l.ID, ProcessoID: l.ProcessoID, Numero: FormatarCNJ(l.NumeroCnj), ParteContraria: l.ParteContraria,
			Cliente: nomes[l.ContatoID], DataLimite: data(l.DataLimite.Time), Dias: int(l.Dias), Corrido: l.Corrido, Tipo: l.Tipo, Resumo: l.ResumoEquipe}
	}
	if i := slices.IndexFunc(out, func(p PrazoAte) bool { return p.DataLimite.After(data(ate)) }); i >= 0 {
		return out[:i], &out[i], nil
	}
	return out, nil, nil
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

// Pastas devolve o nome e o ID da pasta do cliente de cada processo; o contato ligado a ele pode ter outro nome.
func Pastas(ctx context.Context, b Banco, tenant pgtype.UUID) (nomes map[pgtype.UUID]string, clientes map[pgtype.UUID]pgtype.UUID, err error) {
	linhas, err := db.New(b).PastasDosProcessos(ctx, tenant)
	if err != nil {
		return nil, nil, fmt.Errorf("pastas dos processos: %w", err)
	}
	nomes, clientes = make(map[pgtype.UUID]string, len(linhas)), make(map[pgtype.UUID]pgtype.UUID, len(linhas))
	for _, l := range linhas {
		nomes[l.ProcessoID], clientes[l.ProcessoID] = l.Nome, l.ClienteID
	}
	return nomes, clientes, nil
}

// ListarTodos devolve a lista de processos da tela sem paginar, pela mesma consulta e com os mesmos filtros.
func ListarTodos(ctx context.Context, b Banco, tenant pgtype.UUID, f Filtro) ([]Processo, error) {
	pg, err := listarProcessos(ctx, b, tenant, f, math.MaxInt32-1)
	return pg.Itens, err
}

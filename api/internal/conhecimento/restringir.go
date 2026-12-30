package conhecimento

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/conhecimento/internal/db"
	"github.com/Crud-Make/nm2/api/internal/controladoria"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
)

// Travados é o que a base não mostra fora da direção (spec 116, item 1a): as fontes dos clientes com processamento travado
// e os trechos das tarefas do ClickUp que no NM são deles.
type Travados struct {
	Clientes []pgtype.UUID
	Tarefas  []string // IDs do ClickUp
}

// LerTravados lê a trava a cada consulta; para a direção, nada fica de fora. Com erro não se busca: sem saber quem está
// travado, a base devolveria tudo.
func LerTravados(ctx context.Context, b controladoria.Banco, tenant pgtype.UUID, direcao bool) (t Travados, err error) {
	if direcao {
		return t, nil
	}
	if t.Clientes, err = controladoria.ClientesTravados(ctx, b, tenant); err != nil || len(t.Clientes) == 0 {
		return t, err
	}
	t.Tarefas, err = tarefa.IDsClickUpDosClientes(ctx, b, tenant, t.Clientes)
	return t, err
}

// AlgumaRestrita diz se alguma das fontes, pelo nome que a busca devolve, é só da direção ou de uma área.
func AlgumaRestrita(ctx context.Context, b db.DBTX, tenant pgtype.UUID, nomes []string) (bool, error) {
	tem, err := db.New(b).TemFonteRestrita(ctx, db.TemFonteRestritaParams{TenantID: tenant, Nomes: nomes})
	if err != nil {
		return false, fmt.Errorf("conferir fontes restritas: %w", err)
	}
	return tem, nil
}

// TemTarefaRestrita diz se quem lê uma tarefa pelo ID pode receber da base um texto que outros não recebem.
func TemTarefaRestrita(ctx context.Context, b db.DBTX, tenant pgtype.UUID) (bool, error) {
	tem, err := db.New(b).TemTarefaRestrita(ctx, tenant)
	if err != nil {
		return false, fmt.Errorf("conferir texto de tarefa restrito: %w", err)
	}
	return tem, nil
}

// MarcarRestrita marca ou desmarca a fonte como só da direção; vale também para a importada e não reindexa.
func (s *Servico) MarcarRestrita(ctx context.Context, tenant, id pgtype.UUID, restrita bool) (Fonte, error) {
	f, err := db.New(s.pool).MarcarRestritaDirecao(ctx, db.MarcarRestritaDirecaoParams{TenantID: tenant, ID: id, Restrita: restrita})
	if errors.Is(err, pgx.ErrNoRows) {
		return Fonte{}, ErrNaoEncontrada
	}
	if err != nil {
		return Fonte{}, fmt.Errorf("marcar fonte restrita: %w", err)
	}
	return deFonte(f), nil
}

// MarcarAreas troca as áreas da fonte (vazio: toda a equipe); não reindexa.
func (s *Servico) MarcarAreas(ctx context.Context, tenant, id pgtype.UUID, areas []string) (Fonte, error) {
	f, err := db.New(s.pool).MarcarAreas(ctx, db.MarcarAreasParams{TenantID: tenant, ID: id, Areas: areas})
	if errors.Is(err, pgx.ErrNoRows) {
		return Fonte{}, ErrNaoEncontrada
	}
	if err != nil {
		return Fonte{}, fmt.Errorf("marcar áreas da fonte: %w", err)
	}
	return deFonte(f), nil
}

// comAreas marca as áreas logo depois de criar ou enviar; o trecho só responde depois do job, então não vaza.
func (s *Servico) comAreas(ctx context.Context, tenant pgtype.UUID, f Fonte, areas []string) (Fonte, error) {
	if len(areas) == 0 {
		return f, nil
	}
	var id pgtype.UUID
	if err := id.Scan(f.ID); err != nil {
		return f, fmt.Errorf("id da fonte: %w", err)
	}
	return s.MarcarAreas(ctx, tenant, id, areas)
}

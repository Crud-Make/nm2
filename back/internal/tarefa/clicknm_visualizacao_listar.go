package tarefa

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

// Configs de fábrica da primeira leitura (spec 055-D, item 28): a Lista e o Quadro agrupados por status e a Minhas
// tarefas com o filtro responsavel = eu (o eu é resolvido na consulta).
var (
	configListaPadrao  = []byte(`{"agruparPor":{"tipo":"status"},"subtarefas":"recolhidas"}`)
	configQuadroPadrao = []byte(`{"agruparPor":{"tipo":"status"},"subtarefas":"recolhidas","cartao":{"tamanho":"medio"}}`)
	configMinhas       = []byte(`{"agruparPor":{"tipo":"nenhum"},"subtarefas":"recolhidas","filtros":{"ligacao":"e","condicoes":[{"campo":"responsavel","operador":"e","valores":["eu"]}]}}`)
)

// ListarVisualizacoes devolve as visualizações que a pessoa vê no nó, fixadas primeiro. Na primeira leitura, a lista
// sem nenhuma ganha a Lista (padrão) e o Quadro; o espaço e a pasta sem nenhuma ganham a Lista (padrão); o escritório
// ganha a "Todas as tarefas" (padrão) e a Minhas tarefas da pessoa. A Minhas tarefas e a padrão não se apagam, então
// o que foi apagado de propósito não volta.
func ListarVisualizacoes(ctx context.Context, b Transacional, dn Donos, quem sessao.Identidade, d DonoVisualizacao) ([]Visualizacao, error) {
	q := db.New(b)
	dono, err := resolverDono(ctx, q, quem, d)
	if err != nil {
		return nil, err
	}
	p := db.ListarVisualizacoesParams{TenantID: quem.TenantID, UsuarioID: quem.UsuarioID, EspacoID: dono.espaco,
		PastaID: dono.pasta, ListaID: dono.lista}
	rows, err := q.ListarVisualizacoes(ctx, p)
	if err != nil {
		return nil, fmt.Errorf("listar visualizações: %w", err)
	}
	if faltaPrimeira(dono, rows) {
		if err := eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error { return semearVisualizacoes(ctx, db.New(tx), quem, dono) }); err != nil {
			return nil, err
		}
		if rows, err = q.ListarVisualizacoes(ctx, p); err != nil {
			return nil, fmt.Errorf("listar visualizações: %w", err)
		}
	}
	return visualizacoesDe(ctx, dn, quem, rows)
}

// faltaPrimeira: o nó sem nenhuma visualização ou o escritório sem a Minhas tarefas desta pessoa ou sem nenhuma
// outra além dela.
func faltaPrimeira(d donoVis, rows []db.Visualizaco) bool {
	if d.Tipo != donoEscritorio {
		return len(rows) == 0
	}
	minhas, outras := false, false
	for _, r := range rows {
		minhas, outras = minhas || r.Minhas, outras || !r.Minhas
	}
	return !minhas || !outras
}

// semearVisualizacoes cria as de fábrica sob a trava da árvore; as queries são idempotentes (ON CONFLICT).
func semearVisualizacoes(ctx context.Context, q *db.Queries, quem sessao.Identidade, d donoVis) error {
	if err := travarArvore(ctx, q, quem.TenantID); err != nil {
		return err
	}
	if d.Tipo != noLista {
		return semearPadraoDoNo(ctx, q, quem, d)
	}
	_, err := q.CriarVisualizacoesPadrao(ctx, db.CriarVisualizacoesPadraoParams{ConfigLista: configListaPadrao,
		ConfigQuadro: configQuadroPadrao, TenantID: quem.TenantID, ListaIds: []pgtype.UUID{d.lista}})
	if err != nil {
		return fmt.Errorf("criar visualizações padrão: %w", err)
	}
	return nil
}

// semearPadraoDoNo: a Lista padrão do espaço ou da pasta; no escritório, a "Todas as tarefas" e a Minhas tarefas.
func semearPadraoDoNo(ctx context.Context, q *db.Queries, quem sessao.Identidade, d donoVis) error {
	nome := "Lista"
	if d.Tipo == donoEscritorio {
		nome = "Todas as tarefas"
		if err := q.CriarMinhasTarefas(ctx, db.CriarMinhasTarefasParams{TenantID: quem.TenantID, UsuarioID: quem.UsuarioID, Config: configMinhas}); err != nil {
			return fmt.Errorf("criar minhas tarefas: %w", err)
		}
	}
	_, err := q.CriarVisualizacaoPadraoDoNo(ctx, db.CriarVisualizacaoPadraoDoNoParams{TenantID: quem.TenantID, Nome: nome,
		EspacoID: d.espaco, PastaID: d.pasta, Config: configListaPadrao})
	if err != nil {
		return fmt.Errorf("criar visualização padrão do nó: %w", err)
	}
	return nil
}

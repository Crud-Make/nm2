package tarefa

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

// Nomes da primeira execução (cenário 69).
const (
	nomeEspacoPadrao = "Equipe"
	nomeEntrada      = "Entrada"
	nomeModeloPadrao = "Simples"
)

// PrimeiraExecucao cria, uma vez por tenant, o espaço padrão com o template Simples e a lista Entrada, e leva para
// ela as tarefas sem lista. Já feita, só lê a Entrada; a trava serializa duas primeiras leituras ao mesmo tempo.
func PrimeiraExecucao(ctx context.Context, b Transacional, tenant pgtype.UUID) error {
	if _, err := db.New(b).BuscarEntrada(ctx, tenant); err == nil {
		return nil
	} else if !semLinha(err) {
		return fmt.Errorf("buscar entrada: %w", err)
	}
	return eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error { return semear(ctx, db.New(tx), tenant) })
}

func semear(ctx context.Context, q *db.Queries, tenant pgtype.UUID) error {
	if err := travarArvore(ctx, q, tenant); err != nil {
		return err
	}
	if err := q.SemearModelosStatus(ctx, tenant); err != nil {
		return fmt.Errorf("semear modelos: %w", err)
	}
	ordem, err := ordemNoFimEspaco(ctx, q, tenant)
	if err != nil {
		return err
	}
	espaco, err := q.CriarEspacoPadrao(ctx, db.CriarEspacoPadraoParams{TenantID: tenant, Nome: nomeEspacoPadrao, Ordem: ordem})
	if semLinha(err) {
		return nil // outra leitura terminou antes, dentro da trava
	}
	if err != nil {
		return fmt.Errorf("criar espaço padrão: %w", err)
	}
	if err := copiarModelo(ctx, q, tenant, espaco, pgtype.UUID{}); err != nil {
		return err
	}
	primeira, err := ChaveEntre("", "")
	if err != nil {
		return fmt.Errorf("ordem da entrada: %w", err)
	}
	lista, err := q.CriarListaEntrada(ctx, db.CriarListaEntradaParams{TenantID: tenant, EspacoID: espaco, Nome: nomeEntrada, Ordem: primeira})
	if err != nil {
		return fmt.Errorf("criar entrada: %w", err)
	}
	p := db.MoverTarefasSemListaParaEntradaParams{TenantID: tenant, ListaID: lista}
	if _, err := q.MoverTarefasSemListaParaEntrada(ctx, p); err != nil {
		return fmt.Errorf("mover tarefas para a entrada: %w", err)
	}
	return avisarClickNM(ctx, q, tenant, espaco, lista)
}

// copiarModelo grava no espaço os status do template dado (inválido = Simples); template inexistente é 422.
func copiarModelo(ctx context.Context, q *db.Queries, tenant, espaco, modelo pgtype.UUID) error {
	linhas, err := q.ListarModelosStatus(ctx, tenant)
	if err != nil {
		return fmt.Errorf("listar modelos: %w", err)
	}
	p := db.GravarStatusDoDonoParams{TenantID: tenant, EspacoID: espaco}
	for _, l := range linhas {
		if (modelo.Valid && l.ModeloID == modelo) || (!modelo.Valid && l.DeFabrica && l.ModeloNome == nomeModeloPadrao) {
			p.Ids = append(p.Ids, pgtype.UUID{})
			p.Nomes, p.Cores = append(p.Nomes, l.Nome), append(p.Cores, l.Cor)
			p.Grupos, p.Ordens = append(p.Grupos, l.Grupo), append(p.Ordens, l.Ordem)
		}
	}
	if len(p.Ids) == 0 {
		return regra422("Template de status não encontrado")
	}
	if _, err := q.GravarStatusDoDono(ctx, p); err != nil {
		return fmt.Errorf("gravar status do espaço: %w", err)
	}
	return nil
}

// entrarNaEntrada leva a tarefa recém-criada sem lista para a Entrada (item 7); sem Entrada ainda, fica sem lista e
// a primeira execução a leva depois.
func entrarNaEntrada(ctx context.Context, tx pgx.Tx, tenant, tarefa pgtype.UUID) error {
	q := db.New(tx)
	// a mesma trava da primeira execução: a tarefa criada durante ela vê a Entrada depois do commit
	if err := travarArvore(ctx, q, tenant); err != nil {
		return err
	}
	e, err := q.BuscarEntrada(ctx, tenant)
	if semLinha(err) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("buscar entrada: %w", err)
	}
	p := db.MoverTarefasSemListaParaEntradaParams{TenantID: tenant, TarefaID: tarefa, ListaID: e.ListaID}
	n, err := q.MoverTarefasSemListaParaEntrada(ctx, p)
	if err != nil {
		return fmt.Errorf("pôr tarefa na entrada: %w", err)
	}
	if n == 0 {
		return nil
	}
	return avisarClickNM(ctx, q, tenant, e.EspacoID, e.ListaID)
}

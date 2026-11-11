package tarefa

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

// aplicacao cria os nós de uma estrutura na transação de quem pediu; comTarefas copia as tarefas das listas de origem.
type aplicacao struct {
	tx         pgx.Tx
	q          *db.Queries
	quem       sessao.Identidade
	comTarefas bool
}

// no cria o nó do tipo dado: o espaço na raiz, a pasta no espaço, a lista no espaço e na pasta (nula = solta).
func (a aplicacao) no(ctx context.Context, tipo string, espaco, pasta pgtype.UUID, e estruturaNo, chave pgtype.UUID) (pgtype.UUID, bool, error) {
	switch tipo {
	case noEspaco:
		return a.espaco(ctx, e, chave)
	case noPasta:
		return a.pasta(ctx, espaco, e, chave)
	}
	return a.lista(ctx, espaco, pasta, e, chave)
}

// espaco cria o espaço da estrutura no fim da ordem (nunca padrão) e o que está dentro; a chave repetida devolve o já
// criado sem copiar de novo (criado falso).
func (a aplicacao) espaco(ctx context.Context, e estruturaNo, chave pgtype.UUID) (pgtype.UUID, bool, error) {
	t := a.quem.TenantID
	ordem, err := ordemNoFimEspaco(ctx, a.q, t)
	if err != nil {
		return pgtype.UUID{}, false, err
	}
	id, err := a.q.CriarEspaco(ctx, db.CriarEspacoParams{TenantID: t, Nome: e.Nome, Cor: textoOuNulo(e.Cor),
		Icone: textoOuNulo(e.Icone), Privado: e.Privado, Ordem: ordem, CriadoPor: a.quem.UsuarioID, Chave: chave})
	if semLinha(err) && chave.Valid {
		id, err = a.q.EspacoPorChave(ctx, db.EspacoPorChaveParams{TenantID: t, Chave: chave})
		return id, false, embrulhar("espaço por chave", err)
	}
	if err != nil {
		return id, false, fmt.Errorf("criar espaço: %w", err)
	}
	if e.Privado {
		membros := append([]pgtype.UUID{a.quem.UsuarioID}, e.membros...)
		if err := a.q.TrocarMembrosEspaco(ctx, db.TrocarMembrosEspacoParams{TenantID: t, EspacoID: id,
			UsuarioIds: membrosValidos(membros)}); err != nil {
			return id, false, fmt.Errorf("membros do espaço: %w", err)
		}
	}
	if err := a.conteudo(ctx, noEspaco, id, id, e); err != nil {
		return id, false, err
	}
	for _, p := range e.Pastas {
		if _, _, err := a.pasta(ctx, id, p, pgtype.UUID{}); err != nil {
			return id, false, err
		}
	}
	return id, true, a.listas(ctx, id, pgtype.UUID{}, e.Listas)
}

// pasta cria a pasta no fim do espaço com as listas dela.
func (a aplicacao) pasta(ctx context.Context, espaco pgtype.UUID, e estruturaNo, chave pgtype.UUID) (pgtype.UUID, bool, error) {
	t := a.quem.TenantID
	ordem, err := ordemNoFimPasta(ctx, a.q, t, espaco)
	if err != nil {
		return pgtype.UUID{}, false, err
	}
	id, err := a.q.CriarPasta(ctx, db.CriarPastaParams{TenantID: t, EspacoID: espaco, Nome: e.Nome, Cor: textoOuNulo(e.Cor),
		Ordem: ordem, Chave: chave})
	if semLinha(err) && chave.Valid {
		p, err := a.q.PastaPorChave(ctx, db.PastaPorChaveParams{TenantID: t, Chave: chave})
		return p.ID, false, embrulhar("pasta por chave", err)
	}
	if err != nil {
		return id, false, fmt.Errorf("criar pasta: %w", err)
	}
	if err := a.conteudo(ctx, noPasta, id, espaco, e); err != nil {
		return id, false, err
	}
	return id, true, a.listas(ctx, espaco, id, e.Listas)
}

func (a aplicacao) listas(ctx context.Context, espaco, pasta pgtype.UUID, ls []estruturaNo) error {
	for _, l := range ls {
		if _, _, err := a.lista(ctx, espaco, pasta, l, pgtype.UUID{}); err != nil {
			return err
		}
	}
	return nil
}

// lista cria a lista no fim (nunca Entrada) e, com tarefas, copia as da lista de origem.
func (a aplicacao) lista(ctx context.Context, espaco, pasta pgtype.UUID, e estruturaNo, chave pgtype.UUID) (pgtype.UUID, bool, error) {
	t := a.quem.TenantID
	ordem, err := ordemNoFimLista(ctx, a.q, t, espaco, pasta)
	if err != nil {
		return pgtype.UUID{}, false, err
	}
	id, err := a.q.CriarLista(ctx, db.CriarListaParams{TenantID: t, EspacoID: espaco, PastaID: pasta, Nome: e.Nome,
		Cor: textoOuNulo(e.Cor), Ordem: ordem, Chave: chave})
	if semLinha(err) && chave.Valid {
		l, err := a.q.ListaPorChave(ctx, db.ListaPorChaveParams{TenantID: t, Chave: chave})
		return l.ID, false, embrulhar("lista por chave", err)
	}
	if err != nil {
		return id, false, fmt.Errorf("criar lista: %w", err)
	}
	if err := a.conteudo(ctx, noLista, id, espaco, e); err != nil {
		return id, false, err
	}
	if a.comTarefas && e.origem.Valid {
		return id, true, copiarTarefasDaLista(ctx, a.tx, a.quem, e.origem, id)
	}
	return id, true, nil
}

// membrosValidos tira o usuário nulo (o agente não é membro).
func membrosValidos(ids []pgtype.UUID) []pgtype.UUID {
	saida := []pgtype.UUID{}
	for _, id := range ids {
		if id.Valid {
			saida = append(saida, id)
		}
	}
	return saida
}

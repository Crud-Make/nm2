package tarefa

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

// RespostaFuncoes é o corpo do GET e do PUT de funções (spec 055-A2, item 2).
type RespostaFuncoes struct {
	Funcoes        []FuncaoLigada `json:"funcoes"`
	LigouTambem    []string       `json:"ligouTambem,omitempty"`
	DesligouTambem []string       `json:"desligouTambem,omitempty"`
}

// linhagem são os donos de função do nó: o próprio e os de cima (pasta e lista nulas quando não se aplicam).
type linhagem struct {
	tipo                     string
	espaco, pasta, lista, id pgtype.UUID
}

// linhagemDe monta a linhagem a partir do nó já carregado.
func linhagemDe(n noA2) linhagem {
	l := linhagem{tipo: n.tipo, id: n.id, espaco: n.espacoID, pasta: n.pastaID}
	switch n.tipo {
	case noPasta:
		l.pasta = n.id
	case noLista:
		l.lista = n.id
	}
	return l
}

// funcoesDaLinhagem lê numa consulta só as linhas próprias da linhagem e resolve a herança (nunca mais de 3 níveis).
func funcoesDaLinhagem(ctx context.Context, q *db.Queries, tenant pgtype.UUID, l linhagem) ([]FuncaoLigada, error) {
	rows, err := q.FuncoesLigadasDosDonos(ctx, db.FuncoesLigadasDosDonosParams{TenantID: tenant, EspacoID: l.espaco,
		PastaID: l.pasta, ListaID: l.lista})
	if err != nil {
		return nil, fmt.Errorf("funções da linhagem: %w", err)
	}
	doEspaco, daPasta, daLista := map[string]bool{}, map[string]bool{}, map[string]bool{}
	for _, r := range rows {
		switch {
		case r.ListaID.Valid:
			daLista[r.Chave] = r.Ligada
		case r.PastaID.Valid:
			daPasta[r.Chave] = r.Ligada
		default:
			doEspaco[r.Chave] = r.Ligada
		}
	}
	switch l.tipo {
	case noEspaco:
		return resolverFuncoes(doEspaco), nil
	case noPasta:
		return resolverFuncoes(daPasta, doEspaco), nil
	}
	return resolverFuncoes(daLista, daPasta, doEspaco), nil
}

// VerFuncoes devolve as funções em vigor no nó, com a herança.
func VerFuncoes(ctx context.Context, b Banco, quem sessao.Identidade, tipo string, id pgtype.UUID) (RespostaFuncoes, error) {
	q := db.New(b)
	n, err := carregarNoA2(ctx, q, quem, tipo, id, false)
	if err != nil {
		return RespostaFuncoes{}, err
	}
	fs, err := funcoesDaLinhagem(ctx, q, quem.TenantID, linhagemDe(n))
	return RespostaFuncoes{Funcoes: fs}, err
}

// AjustarFuncoes grava o pedido com a cascata da dependência numa transação; só grava linha do que muda o valor
// resolvido, então o mesmo pedido de novo não grava nada.
func AjustarFuncoes(ctx context.Context, b Transacional, quem sessao.Identidade, tipo string, id pgtype.UUID, pedido map[string]bool) (RespostaFuncoes, error) {
	for k := range pedido {
		if _, ok := funcaoDoCatalogo(k); !ok {
			return RespostaFuncoes{}, ErrPedidoInvalido
		}
	}
	var r RespostaFuncoes
	err := eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		q := db.New(tx)
		n, err := carregarNoA2(ctx, q, quem, tipo, id, false)
		if err != nil {
			return err
		}
		l := linhagemDe(n)
		atuais, err := funcoesDaLinhagem(ctx, q, quem.TenantID, l)
		if err != nil {
			return err
		}
		atual := estadoDe(atuais)
		final, ligou, desligou := cascatear(atual, pedido)
		if err := gravarFuncoes(ctx, q, quem.TenantID, l, atual, final); err != nil {
			return err
		}
		r.LigouTambem, r.DesligouTambem = ligou, desligou
		r.Funcoes, err = funcoesDaLinhagem(ctx, q, quem.TenantID, l)
		return err
	})
	return r, err
}

// gravarFuncoes grava como próprias do nó as chaves cujo valor final difere do resolvido.
func gravarFuncoes(ctx context.Context, q *db.Queries, tenant pgtype.UUID, l linhagem, atual, final map[string]bool) error {
	p := db.GravarFuncoesDoDonoParams{TenantID: tenant}
	switch l.tipo {
	case noEspaco:
		p.EspacoID = l.id
	case noPasta:
		p.PastaID = l.id
	default:
		p.ListaID = l.id
	}
	for _, f := range CatalogoFuncoes {
		if final[f.Chave] != atual[f.Chave] {
			p.Chaves, p.Ligadas = append(p.Chaves, f.Chave), append(p.Ligadas, final[f.Chave])
		}
	}
	if len(p.Chaves) == 0 {
		return nil
	}
	if err := q.GravarFuncoesDoDono(ctx, p); err != nil {
		return fmt.Errorf("gravar funções: %w", err)
	}
	return nil
}

// funcaoNaLista diz se a função vale na lista (tarefa sem lista usa o catálogo); é a leitura das três funções com
// efeito no back, sem a regra do privado (quem escreve já passou por ela).
func funcaoNaLista(ctx context.Context, q *db.Queries, tenant, lista pgtype.UUID, chave string) (bool, error) {
	f, _ := funcaoDoCatalogo(chave)
	if !lista.Valid {
		return f.NasceLigada, nil
	}
	l, err := q.BuscarLista(ctx, db.BuscarListaParams{TenantID: tenant, ID: lista})
	if errors.Is(err, pgx.ErrNoRows) {
		return f.NasceLigada, nil
	}
	if err != nil {
		return false, fmt.Errorf("lista da função: %w", err)
	}
	fs, err := funcoesDaLinhagem(ctx, q, tenant, linhagem{tipo: noLista, id: l.ID, espaco: l.EspacoID, pasta: l.PastaID, lista: l.ID})
	if err != nil {
		return false, err
	}
	return estadoDe(fs)[chave], nil
}

// funcaoNaTarefa é a funcaoNaLista da lista em que a tarefa está.
func funcaoNaTarefa(ctx context.Context, q *db.Queries, tenant, tarefa pgtype.UUID, chave string) (bool, error) {
	a, err := q.AcessoDaTarefa(ctx, db.AcessoDaTarefaParams{TenantID: tenant, ID: tarefa})
	if err != nil {
		return false, fmt.Errorf("lista da tarefa: %w", err)
	}
	return funcaoNaLista(ctx, q, tenant, a.ListaID, chave)
}

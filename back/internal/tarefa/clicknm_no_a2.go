package tarefa

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

// noA2 é o espaço, pasta ou lista como as rotas da 055-A2 precisam: onde está, o que o protege e se está arquivado ou
// na lixeira.
type noA2 struct {
	tipo                  string
	id, espacoID, pastaID pgtype.UUID
	nome, cor             string
	padrao, entrada       bool
	statusProprios        bool
	arquivadoEm           pgtype.Timestamptz
	apagadoEm             pgtype.Timestamptz
}

// carregarNoA2 lê o nó com a regra do espaço privado (404 para quem não vê); o da lixeira só com naLixeira, senão
// também é 404 (arquivar, funções, duplicar e template não mexem no que foi apagado).
func carregarNoA2(ctx context.Context, q *db.Queries, quem sessao.Identidade, tipo string, id pgtype.UUID, naLixeira bool) (noA2, error) {
	var n noA2
	var err error
	switch tipo {
	case noEspaco:
		var e db.BuscarEspacoRow
		e, err = espacoVisivel(ctx, q, quem, id)
		n = noA2{tipo: tipo, id: e.ID, espacoID: e.ID, nome: e.Nome, cor: e.Cor, padrao: e.Padrao, statusProprios: true,
			arquivadoEm: e.ArquivadoEm, apagadoEm: e.ApagadoEm}
	case noPasta:
		var p db.BuscarPastaRow
		p, err = pastaVisivel(ctx, q, quem, id)
		n = noA2{tipo: tipo, id: p.ID, espacoID: p.EspacoID, nome: p.Nome, cor: p.Cor, statusProprios: p.StatusProprios,
			arquivadoEm: p.ArquivadoEm, apagadoEm: p.ApagadoEm}
	default:
		var l db.BuscarListaRow
		l, err = listaVisivel(ctx, q, quem, id)
		n = noA2{tipo: noLista, id: l.ID, espacoID: l.EspacoID, pastaID: l.PastaID, nome: l.Nome, cor: l.Cor,
			entrada: l.Entrada, statusProprios: l.StatusProprios, arquivadoEm: l.ArquivadoEm, apagadoEm: l.ApagadoEm}
	}
	if err != nil {
		return n, err
	}
	if n.apagadoEm.Valid && !naLixeira {
		return n, ErrNoNaoEncontrado
	}
	return n, nil
}

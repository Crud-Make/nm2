package tarefa

import (
	"context"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

// PedidoDuplicarNo é o corpo do POST .../duplicar.
type PedidoDuplicarNo struct {
	Nome       *string `json:"nome"`
	ComTarefas *bool   `json:"comTarefas"`
}

// DuplicarNo copia o nó e tudo dentro (pastas, listas, status, campos e funções) para o fim do mesmo pai, com
// " (cópia)" no nome quando o nome não vem (spec 055-A2, item 9); com tarefas, cada lista leva as dela. A cópia nunca
// é o espaço padrão nem a Entrada. A mesma chave devolve a cópia já feita. Responde no tipo do nó.
func DuplicarNo(ctx context.Context, b Transacional, quem sessao.Identidade, tipo string, id pgtype.UUID, p PedidoDuplicarNo, chave pgtype.UUID) (any, error) {
	if p.Nome != nil {
		if t := conferirNomeCor(p.Nome, nil); t != "" {
			return nil, regra422(t)
		}
	}
	var n noA2
	var nova pgtype.UUID
	err := eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		q := db.New(tx)
		var err error
		if n, err = carregarNoA2(ctx, q, quem, tipo, id, false); err != nil {
			return err
		}
		e, err := capturarEstrutura(ctx, q, quem.TenantID, n, false)
		if err != nil {
			return err
		}
		e.Nome = nomeDaCopiaNo(n.nome, p.Nome)
		a := aplicacao{tx: tx, q: q, quem: quem, comTarefas: *p.ComTarefas}
		var criada bool
		if nova, criada, err = a.no(ctx, tipo, n.espacoID, n.pastaID, e, chave); err != nil || !criada {
			return err
		}
		espaco := n.espacoID
		if tipo == noEspaco {
			espaco = nova
		}
		return avisarClickNM(ctx, q, quem.TenantID, espaco, pgtype.UUID{})
	})
	if err != nil {
		return nil, err
	}
	return noCriado(ctx, db.New(b), quem, tipo, n.espacoID, nova)
}

// noCriado relê o nó criado no formato da árvore.
func noCriado(ctx context.Context, q *db.Queries, quem sessao.Identidade, tipo string, espaco, id pgtype.UUID) (any, error) {
	switch tipo {
	case noEspaco:
		return espacoUnico(ctx, q, quem, id)
	case noPasta:
		return pastaUnica(ctx, q, quem, espaco, id)
	}
	return listaUnica(ctx, q, quem, espaco, id)
}

// nomeDaCopiaNo é o nome dado ou o de origem com o sufixo, sem passar dos 100 caracteres do nó.
func nomeDaCopiaNo(origem string, dado *string) string {
	if dado != nil {
		return strings.TrimSpace(*dado)
	}
	r := []rune(origem)
	if limite := 100 - utf8.RuneCountInString(sufixoCopia); len(r) > limite {
		r = r[:limite]
	}
	return string(r) + sufixoCopia
}

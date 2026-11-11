package tarefa

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

// novoDoModelo é o criar espaço, pasta ou lista com modeloEstruturaId (spec 055-A2, item 9): onde cria, o template e
// o que o corpo troca nele (nome, cor e, no espaço, ícone, privado e membros).
type novoDoModelo struct {
	tipo          string
	espaco, pasta pgtype.UUID
	modelo        string
	nome          string
	cor, icone    *string
	privado       bool
	membros       []string
	chave         pgtype.UUID
}

// criarDoModelo cria o nó com a estrutura salva em vez do padrão vazio, numa transação; a chave repetida devolve o
// já criado.
func criarDoModelo(ctx context.Context, b Transacional, quem sessao.Identidade, n novoDoModelo) (pgtype.UUID, pgtype.UUID, error) {
	var id pgtype.UUID
	espaco := n.espaco
	err := eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		q := db.New(tx)
		if err := conferirDestinoDoModelo(ctx, q, quem, n); err != nil {
			return err
		}
		e, err := estruturaDoModelo(ctx, q, quem.TenantID, n.modelo, n.tipo)
		if err != nil {
			return err
		}
		if e.membros, err = membrosDe(n.membros, pgtype.UUID{}); err != nil {
			return err
		}
		e.Nome, e.Cor, e.Icone, e.Privado = n.nome, textoOu(n.cor, e.Cor), textoOu(n.icone, ""), n.privado
		a := aplicacao{tx: tx, q: q, quem: quem}
		var criado bool
		id, criado, err = a.no(ctx, n.tipo, n.espaco, n.pasta, e, n.chave)
		if n.tipo == noEspaco {
			espaco = id
		}
		if err != nil || !criado {
			return err
		}
		return avisarClickNM(ctx, q, quem.TenantID, espaco, pgtype.UUID{})
	})
	return espaco, id, err
}

// conferirDestinoDoModelo: o espaço (e a pasta) onde a pasta ou lista nasce precisa ser visível; o espaço novo precisa dos
// templates de status semeados (o template sem status cai no Simples).
func conferirDestinoDoModelo(ctx context.Context, q *db.Queries, quem sessao.Identidade, n novoDoModelo) error {
	if n.tipo == noEspaco {
		return embrulhar("semear modelos", q.SemearModelosStatus(ctx, quem.TenantID))
	}
	if _, err := espacoVisivel(ctx, q, quem, n.espaco); err != nil {
		return err
	}
	return pastaDoEspaco(ctx, q, quem, n.espaco, n.pasta)
}

func textoOu(s *string, padrao string) string {
	if s == nil {
		return padrao
	}
	return *s
}

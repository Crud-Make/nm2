package main

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/back/internal/minutas"
	"github.com/Crud-Make/nm2/back/internal/producao"
)

// leitorArtigos entrega ao MinutoNM a leitura do acervo de legislação do producao (spec 056, item 18), sem o minutas
// importar o banco de outro módulo.
func leitorArtigos(pool *pgxpool.Pool) minutas.LeitorArtigos {
	return func(ctx context.Context, escolhidos []minutas.ArtigoEscolhido) ([]minutas.ArtigoLido, error) {
		normas, numeros := make([]string, len(escolhidos)), make([]string, len(escolhidos))
		for i, e := range escolhidos {
			normas[i], numeros[i] = e.Norma, e.Numero
		}
		lidos, err := producao.LerArtigos(ctx, pool, normas, numeros)
		if err != nil {
			return nil, err
		}
		saida := make([]minutas.ArtigoLido, 0, len(lidos))
		for _, l := range lidos {
			saida = append(saida, minutas.ArtigoLido{Norma: l.Norma, Numero: l.Numero, Texto: l.Texto})
		}
		return saida, nil
	}
}

package main

import (
	"context"
	"slices"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/contato"
	"github.com/Crud-Make/nm2/api/internal/controladoria"
	"github.com/Crud-Make/nm2/api/internal/orquestrador"
	"github.com/Crud-Make/nm2/api/internal/processo"
	"github.com/Crud-Make/nm2/api/internal/recrutamento"
	"github.com/Crud-Make/nm2/api/internal/usuario"
)

// nomesDoEscritorio acha os clientes, contatos, leads, partes contrárias, candidatos e pessoas da equipe que o tema da pesquisa pode citar (spec 107).
// Falhou um, falhou tudo: sem a lista inteira, o tema não sai.
func nomesDoEscritorio(pool *pgxpool.Pool) orquestrador.NomesComPalavra {
	return func(ctx context.Context, tenant pgtype.UUID, palavras []string) ([]string, error) {
		clientes, err := controladoria.NomesDeClientesComPalavra(ctx, pool, tenant, palavras)
		if err != nil {
			return nil, err
		}
		contatos, err := contato.NomesComPalavra(ctx, pool, tenant, palavras)
		if err != nil {
			return nil, err
		}
		partes, err := processo.NomesDePartesComPalavra(ctx, pool, tenant, palavras)
		if err != nil {
			return nil, err
		}
		candidatos, err := recrutamento.NomesDeCandidatosComPalavra(ctx, pool, tenant, palavras)
		if err != nil {
			return nil, err
		}
		equipe, err := usuario.NomesDeUsuariosComPalavra(ctx, pool, tenant, palavras)
		return slices.Concat(clientes, contatos, partes, candidatos, equipe), err
	}
}

package main

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"

	"github.com/Crud-Make/nm2/api/internal/agente/acervo"
	"github.com/Crud-Make/nm2/api/internal/agente/processos"
	"github.com/Crud-Make/nm2/api/internal/chat"
	"github.com/Crud-Make/nm2/api/internal/plataforma/config"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/usuario"
)

// ligarDemorada registra os jobs do que a pessoa pede ao Caco e passa do tempo da conversa: a redação de documento
// (spec 090) e a importação de pasta do Drive (spec 089), com o aviso na conversa dela.
func ligarDemorada(cfg config.Config, workers *river.Workers, pool *pgxpool.Pool, m modulos) {
	nomes := usuario.New(pool).Nomes
	avisar := func(ctx context.Context, tx pgx.Tx, quem sessao.Identidade, texto string) error {
		return chat.AvisarComoCaco(ctx, tx, nomes, quem, texto, pgtype.UUID{})
	}
	river.AddWorker(workers, processos.NovaRedacao(pool, montarIAJuridica(cfg, pool, nomes, m), avisar))
	if d, err := moduloDrive(cfg, pool, m.base); err == nil { // sem a chave de cifra a ferramenta também não aparece
		river.AddWorker(workers, acervo.NovaImportacao(pool, d, avisar))
	}
}

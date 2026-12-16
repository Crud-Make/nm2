package main

import (
	"crypto/sha256"
	"log/slog"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"

	"github.com/Crud-Make/nm2/api/internal/conhecimento"
	"github.com/Crud-Make/nm2/api/internal/drive"
	"github.com/Crud-Make/nm2/api/internal/plataforma/cifra"
	"github.com/Crud-Make/nm2/api/internal/plataforma/config"
	gdrive "github.com/Crud-Make/nm2/api/internal/plataforma/drive"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
)

// Google Drive do escritório (spec 076). Sem GOOGLE_CLIENT_ID, GOOGLE_CLIENT_SECRET e GOOGLE_DRIVE_MEMORIA_REDIRECT_URL o
// servidor sobe, o GET diz configurada=false, o autorizar responde 503 e o job não importa nada.
func init() {
	registrar(func(d dependencias) []rota.Rota {
		m, err := moduloDrive(d.cfg, d.pool, d.m.base)
		if err != nil {
			slog.Error("drive memoria: chave de cifra", "erro", err)
			return nil
		}
		return m.Rotas(d.usuarios.Validador())
	})
}

// ligarDrive registra a importação periódica do Drive (a cada 5 min) para a base de conhecimento.
func ligarDrive(cfg config.Config, pool *pgxpool.Pool, workers *river.Workers, base *conhecimento.Servico) []*river.PeriodicJob {
	m, err := moduloDrive(cfg, pool, base)
	if err != nil {
		slog.Error("drive: importação desligada", "erro", err)
		return nil
	}
	river.AddWorker(workers, drive.NewImportador(m))
	return []*river.PeriodicJob{drive.ImportacaoPeriodica()}
}

func moduloDrive(cfg config.Config, pool *pgxpool.Pool, base *conhecimento.Servico) (*drive.Modulo, error) {
	c, err := cifra.New(cfg.ChaveCifra)
	if err != nil {
		return nil, err
	}
	var google *gdrive.Cliente
	if gcfg, err := gdrive.ConfigDoAmbiente(os.Getenv); err != nil {
		slog.Warn("drive da memoria desligado", "erro", err)
	} else {
		google = gdrive.Novo(gcfg)
	}
	k := sha256.Sum256([]byte("drive-state:" + cfg.ChaveCifra))
	return drive.New(pool, c, google, k[:], base), nil
}

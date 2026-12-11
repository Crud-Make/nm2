package main

import (
	"crypto/sha256"
	"log/slog"
	"os"

	"github.com/Crud-Make/nm2/api/internal/minutas"
	"github.com/Crud-Make/nm2/api/internal/minutas/drive"
	"github.com/Crud-Make/nm2/api/internal/plataforma/cifra"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
)

// Google Drive do MinutoNM (spec 066-I). Sem GOOGLE_CLIENT_ID, GOOGLE_CLIENT_SECRET e GOOGLE_DRIVE_REDIRECT_URL o
// servidor sobe e as rotas do Drive respondem 503.
func init() {
	registrar(func(d dependencias) []rota.Rota {
		c, err := cifra.New(d.cfg.ChaveCifra)
		if err != nil {
			slog.Error("drive: chave de cifra", "erro", err)
			return nil
		}
		var g *drive.Cliente
		if gcfg, err := drive.ConfigDoAmbiente(os.Getenv); err != nil {
			slog.Warn("google drive desligado", "erro", err)
		} else {
			g = drive.Novo(gcfg)
		}
		chave := sha256.Sum256([]byte("drive-state:" + d.cfg.ChaveCifra))
		return minutas.NovoDrive(d.m.minutas, d.m.arquivos, g, c, chave[:]).Rotas(d.usuarios.Validador(), d.fila)
	})
}

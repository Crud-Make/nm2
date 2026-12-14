package main

import (
	"crypto/sha256"
	"log/slog"
	"os"

	"github.com/Crud-Make/nm2/api/internal/plataforma/cifra"
	"github.com/Crud-Make/nm2/api/internal/plataforma/config"
	"github.com/Crud-Make/nm2/api/internal/plataforma/gmail"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/processo"
)

// Gmail do escritório (spec 067). Sem GOOGLE_CLIENT_ID, GOOGLE_CLIENT_SECRET e GOOGLE_GMAIL_REDIRECT_URL o servidor
// sobe, o GET diz configurada=false e o autorizar responde 503.
func init() {
	registrar(func(d dependencias) []rota.Rota {
		c, err := cifra.New(d.cfg.ChaveCifra)
		if err != nil {
			slog.Error("gmail: chave de cifra", "erro", err)
			return nil
		}
		m := processo.New(d.pool, c, nil)
		m.LigarGmail(gmailDoAmbiente(), chaveGmail(d.cfg))
		return m.RotasGmail(d.usuarios.Validador())
	})
}

// gmailDoAmbiente devolve nil sem as variáveis do Google: o Gmail fica desligado.
func gmailDoAmbiente() *gmail.Cliente {
	gcfg, err := gmail.ConfigDoAmbiente(os.Getenv)
	if err != nil {
		slog.Warn("gmail desligado", "erro", err)
		return nil
	}
	return gmail.Novo(gcfg)
}

func chaveGmail(cfg config.Config) []byte {
	k := sha256.Sum256([]byte("gmail-state:" + cfg.ChaveCifra))
	return k[:]
}

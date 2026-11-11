package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"strings"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/instagram"
	"github.com/Crud-Make/nm2/back/internal/plataforma/banco"
	"github.com/Crud-Make/nm2/back/internal/plataforma/cifra"
	"github.com/Crud-Make/nm2/back/internal/plataforma/config"
	"github.com/Crud-Make/nm2/back/internal/whatsapp"
)

// tokenMax: o access token da Meta tem poucas centenas de bytes; mais que isso é arquivo errado.
const tokenMax = 4096

// gravarToken cifra o access token da Meta no canal; o token vem do stdin, nunca de argumento (histórico do shell).
func gravarToken(ctx context.Context, cfg config.Config, args []string) error {
	fs := flag.NewFlagSet("gravar-token", flag.ContinueOnError)
	canal := fs.String("canal", "", "whatsapp ou instagram")
	tenant := fs.String("tenant", "", "id do escritório")
	conta := fs.String("conta", "", "phone_number_id (whatsapp) ou ig_conta_id (instagram)")
	if err := fs.Parse(args); err != nil {
		return fmt.Errorf("gravar-token: %w", err)
	}
	var tenantID pgtype.UUID
	if tenantID.Scan(*tenant) != nil || *conta == "" || *canal != "whatsapp" && *canal != "instagram" {
		return errors.New(uso)
	}
	if cfg.ChaveCifra == "" {
		return errors.New("gravar-token: falta CHAVE_CIFRA")
	}
	token, err := lerToken(os.Stdin)
	if err != nil {
		return err
	}
	c, err := cifra.New(cfg.ChaveCifra)
	if err != nil {
		return err
	}
	pool, err := banco.Abrir(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()
	if *canal == "whatsapp" {
		err = whatsapp.NovoEnvio(pool, c, http.DefaultClient, whatsapp.GraphURL).GravarToken(ctx, tenantID, *conta, token)
	} else {
		err = instagram.NovoEnvio(pool, c, http.DefaultClient, instagram.GraphURL).GravarToken(ctx, tenantID, *conta, token)
	}
	if err != nil {
		return fmt.Errorf("gravar-token: %w", err)
	}
	slog.InfoContext(ctx, "token da meta gravado", "canal", *canal, "tenant_id", tenantID.String())
	return nil
}

func lerToken(r io.Reader) (string, error) {
	bruto, err := io.ReadAll(io.LimitReader(r, tokenMax+1))
	if err != nil {
		return "", fmt.Errorf("ler token do stdin: %w", err)
	}
	token := strings.TrimSpace(string(bruto))
	if token == "" || len(token) > tokenMax || strings.ContainsAny(token, " \n\t") {
		return "", errors.New("gravar-token: o stdin precisa ter só o token")
	}
	return token, nil
}

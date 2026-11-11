package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"strings"

	"github.com/Crud-Make/nm2/back/internal/plataforma/banco"
	"github.com/Crud-Make/nm2/back/internal/plataforma/config"
	"github.com/Crud-Make/nm2/back/internal/usuario"
)

// criarAdmin cria o escritório e o primeiro admin; a senha vem de NM_SENHA_ADMIN ou da 1ª linha do stdin, nunca de flag (ficaria no histórico).
func criarAdmin(ctx context.Context, cfg config.Config, args []string) error {
	fs := flag.NewFlagSet("criar-admin", flag.ContinueOnError)
	email := fs.String("email", "", "e-mail do admin")
	nome := fs.String("nome", "", "nome do admin")
	escritorio := fs.String("escritorio", "", "nome do escritório (tenant novo)")
	if err := fs.Parse(args); err != nil {
		return fmt.Errorf("criar-admin: %w", err)
	}
	if *email == "" || *nome == "" || *escritorio == "" {
		return errors.New(uso)
	}
	senha, err := lerSenha()
	if err != nil {
		return err
	}
	pool, err := banco.Abrir(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()
	tenantID, err := usuario.CriarAdmin(ctx, pool, *escritorio, usuario.Novo{Email: *email, Nome: *nome, Senha: senha})
	if err != nil {
		return fmt.Errorf("criar-admin: %w", err)
	}
	slog.InfoContext(ctx, "admin criado", "tenant_id", tenantID.String())
	return nil
}

func lerSenha() (string, error) {
	if s := os.Getenv("NM_SENHA_ADMIN"); s != "" {
		return s, nil
	}
	linha, err := bufio.NewReader(os.Stdin).ReadString('\n')
	if err != nil && linha == "" {
		return "", fmt.Errorf("ler senha do stdin: %w", err)
	}
	return strings.TrimRight(linha, "\r\n"), nil
}

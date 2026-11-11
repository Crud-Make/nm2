package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"

	"github.com/Crud-Make/nm2/back/internal/contato"
	"github.com/Crud-Make/nm2/back/internal/plataforma/banco"
	"github.com/Crud-Make/nm2/back/internal/plataforma/cifra"
	"github.com/Crud-Make/nm2/back/internal/plataforma/config"
	"github.com/Crud-Make/nm2/back/internal/plataforma/microsoft"
	"github.com/Crud-Make/nm2/back/internal/processo"
)

// conectarOutlook faz o login da Microsoft por código e grava a caixa do escritório com o token cifrado.
func conectarOutlook(ctx context.Context, cfg config.Config, tenant string) error {
	var tenantID pgtype.UUID
	if err := tenantID.Scan(tenant); err != nil {
		return fmt.Errorf("tenant-id inválido: %w", err)
	}
	pool, err := banco.Abrir(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()
	ms := microsoft.New(cfg.MicrosoftClientID)
	modulo, err := moduloProcesso(cfg, pool, ms)
	if err != nil {
		return err
	}
	codigo, err := ms.IniciarLogin(ctx)
	if err != nil {
		return err
	}
	// Mensagem para a pessoa no terminal, fora do log JSON.
	fmt.Fprintln(os.Stderr, codigo.Mensagem)
	// O código da Microsoft vence em 15 min; esperar mais não adianta.
	ctxLogin, cancelar := context.WithTimeout(ctx, 15*time.Minute)
	defer cancelar()
	tok, endereco, err := ms.EsperarLogin(ctxLogin, codigo)
	if err != nil {
		return err
	}
	if err := modulo.Conectar(ctx, tenantID, endereco, tok); err != nil {
		return err
	}
	slog.InfoContext(ctx, "outlook conectado", "tenant_id", tenant)
	return nil
}

func moduloProcesso(cfg config.Config, pool *pgxpool.Pool, ms processo.Microsoft) (*processo.Modulo, error) {
	if err := cfg.ExigirOutlook(); err != nil {
		return nil, err
	}
	c, err := cifra.New(cfg.ChaveCifra)
	if err != nil {
		return nil, err
	}
	return processo.New(pool, c, ms), nil
}

// ligarLeituraEmail registra a leitura do e-mail e devolve o módulo para receber a fila; sem o app da Microsoft, o
// servidor sobe sem ela (a CHAVE_CIFRA sozinha não liga nada: o envio pela Meta também a exige).
func ligarLeituraEmail(cfg config.Config, pool *pgxpool.Pool, workers *river.Workers) (*processo.Modulo, []*river.PeriodicJob, error) {
	if cfg.MicrosoftClientID == "" {
		slog.Info("leitura de e-mail desligada: MICROSOFT_CLIENT_ID ausente")
		return nil, nil, nil
	}
	modulo, err := moduloProcesso(cfg, pool, microsoft.New(cfg.MicrosoftClientID))
	if err != nil {
		return nil, nil, err
	}
	river.AddWorker(workers, processo.NewLeitorEmails(modulo))
	return modulo, []*river.PeriodicJob{processo.LeituraPeriodica()}, nil
}

// montarChaveCPF lê a CPF_CHAVE (spec 026, cenário 11); vazia, o servidor sobe com o CPF desligado e a consulta passa
// ao advogado; inválida, não sobe.
func montarChaveCPF(cfg config.Config) (contato.ChaveCPF, error) {
	if err := cfg.ExigirCPF(); err != nil {
		slog.Warn("CPF desligado: a consulta do processo pelo WhatsApp passa ao advogado", "erro", err)
	}
	k, err := contato.NovaChaveCPF(cfg.CPFChave)
	if err != nil {
		return contato.ChaveCPF{}, fmt.Errorf("CPF_CHAVE: %w", err)
	}
	return k, nil
}

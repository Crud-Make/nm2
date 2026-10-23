package main

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/contato"
	"github.com/Crud-Make/nm2/api/internal/conversa"
	"github.com/Crud-Make/nm2/api/internal/instagram"
	"github.com/Crud-Make/nm2/api/internal/midia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/cifra"
	"github.com/Crud-Make/nm2/api/internal/plataforma/config"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/whatsapp"
)

// envio junta o que o servidor precisa para mandar e guardar mídia (spec 005, decisão 008).
type envio struct {
	midias *midia.Modulo
	wa     *whatsapp.Envio
	ig     *instagram.Envio
	// templates é o espelho dos templates da Meta, o criar e o apagar (spec 009).
	templates *whatsapp.Templates
	pool      *pgxpool.Pool
}

func montarEnvio(cfg config.Config, pool *pgxpool.Pool) (envio, error) {
	if err := cfg.ExigirServidor(); err != nil {
		return envio{}, err
	}
	c, err := cifra.New(cfg.ChaveCifra)
	if err != nil {
		return envio{}, err
	}
	chave, err := base64.StdEncoding.DecodeString(cfg.MidiaChaveURL)
	if err != nil {
		return envio{}, fmt.Errorf("MIDIA_CHAVE_URL em base64 inválido: %w", err)
	}
	midias, err := midia.New(pool, midia.Config{Dir: cfg.MidiaDir, ChaveURL: chave, URLPublica: cfg.APIURLPublica})
	if err != nil {
		return envio{}, fmt.Errorf("montar mídia: %w", err)
	}
	// O teto de cada chamada é o contexto (meta.PrazoEnvio, meta.PrazoUpload); este é a rede de segurança.
	cliente := &http.Client{Timeout: 2 * time.Minute}
	wa := whatsapp.NovoEnvio(pool, c, cliente, whatsapp.GraphURL)
	return envio{
		midias:    midias,
		wa:        wa,
		ig:        instagram.NovoEnvio(pool, c, cliente, instagram.GraphURL),
		templates: whatsapp.NovoTemplates(pool, wa),
		pool:      pool,
	}, nil
}

// rotas são as do envio e as da mídia.
func (e envio) rotas(conversas *conversa.Modulo, v sessao.Validador) []rota.Rota {
	enviadores := map[string]conversa.Enviador{"whatsapp": e.wa, "instagram": e.ig}
	rotas := append(conversas.RotasEnvio(v, enviadores), e.midias.Rotas(v)...)
	rotas = append(rotas, conversas.RotasEnvioTemplate(v, e.templates, bloqueioDeEnvio(e.pool))...)
	return append(rotas, e.templates.Rotas(v)...)
}

// bloqueioDeEnvio liga a conferência de opt-out do contato (spec 008) ao envio de template.
func bloqueioDeEnvio(pool *pgxpool.Pool) conversa.ConferirBloqueio {
	return func(ctx context.Context, tenantID, contatoID, usuarioID pgtype.UUID, confirmar bool) error {
		err := contato.ConferirBloqueio(ctx, pool, tenantID, contatoID, usuarioID, confirmar)
		if errors.Is(err, contato.ErrBloqueado) {
			return conversa.ErrClienteBloqueado
		}
		return err
	}
}

// prontidao é o /readyz: banco de pé e diretório de mídia gravável.
type prontidao struct {
	pool   *pgxpool.Pool
	midias *midia.Modulo
}

func (p prontidao) Ping(ctx context.Context) error {
	return errors.Join(p.pool.Ping(ctx), p.midias.Pronto(ctx))
}

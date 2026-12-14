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

	"github.com/Crud-Make/nm2/api/internal/agenda"
	"github.com/Crud-Make/nm2/api/internal/captacao/webhook"
	"github.com/Crud-Make/nm2/api/internal/conversa"
	"github.com/Crud-Make/nm2/api/internal/evolution"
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
	ev     *evolution.Modulo // WhatsApp por QR code (spec 068)
	// templates é o espelho dos templates da Meta, o criar e o apagar (spec 009).
	templates *whatsapp.Templates
	pool      *pgxpool.Pool
	// webhooks avisa os sistemas do escritório (spec 017).
	webhooks *webhook.Modulo
	// cifra guarda token de terceiro (o do ClickUp na importação, spec 055-K).
	cifra *cifra.Cifra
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
		ev:        evolution.New(pool, cliente, cfg.EvolutionURL, cfg.EvolutionAPIKey, cfg.APIURLPublica),
		templates: whatsapp.NovoTemplates(pool, wa),
		pool:      pool,
		webhooks:  webhook.New(pool, c, recarregadores(pool)),
		cifra:     c,
	}, nil
}

// rotas são as do envio, as da mídia e os números do WhatsApp.
func (e envio) rotas(conversas *conversa.Modulo, v sessao.Validador) []rota.Rota {
	enviadores := map[string]conversa.Enviador{"whatsapp": e.wa, "instagram": e.ig, "evolution": e.ev}
	rotas := append(conversas.RotasEnvio(v, enviadores), e.midias.Rotas(v)...)
	rotas = append(rotas, conversas.RotasEnvioTemplate(v, e.templates)...)
	rotas = append(rotas, e.templates.Rotas(v)...)
	rotas = append(rotas, e.webhooks.Rotas(v)...)
	return append(rotas, e.wa.Rotas(v)...)
}

// prontidao é o /readyz: banco de pé e diretório de mídia gravável.
type prontidao struct {
	pool   *pgxpool.Pool
	midias *midia.Modulo
}

func (p prontidao) Ping(ctx context.Context) error {
	return errors.Join(p.pool.Ping(ctx), p.midias.Pronto(ctx))
}

// recarregadores dizem ao reenvio do webhook onde reler os dados atuais de cada evento (spec 017, item 15).
func recarregadores(pool *pgxpool.Pool) map[webhook.Evento]webhook.Recarregador {
	conversaAtual := func(ctx context.Context, t pgtype.UUID, d map[string]any) (map[string]any, error) {
		return conversa.RecarregarParaWebhook(ctx, pool, t, d)
	}
	reuniaoAtual := func(ctx context.Context, t pgtype.UUID, d map[string]any) (map[string]any, error) {
		return agenda.RecarregarParaWebhook(ctx, pool, t, d)
	}
	return map[webhook.Evento]webhook.Recarregador{
		webhook.LeadRecebido: conversaAtual, webhook.MensagemRecebida: conversaAtual, webhook.MensagemEnviada: conversaAtual,
		webhook.ConversaPassadaHumano: conversaAtual, webhook.ReuniaoMarcada: reuniaoAtual, webhook.ReuniaoDesmarcada: reuniaoAtual,
	}
}

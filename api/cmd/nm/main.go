// Comando nm é o binário único do NM 2.0: nm servidor | nm migrar | nm conectar-outlook | nm criar-admin | nm teto-ia.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"

	"github.com/Crud-Make/nm2/api/internal/agenda"
	"github.com/Crud-Make/nm2/api/internal/agente"
	"github.com/Crud-Make/nm2/api/internal/automacao"
	"github.com/Crud-Make/nm2/api/internal/aviso"
	"github.com/Crud-Make/nm2/api/internal/captacao"
	"github.com/Crud-Make/nm2/api/internal/captacao/webhook"
	"github.com/Crud-Make/nm2/api/internal/conexao"
	"github.com/Crud-Make/nm2/api/internal/conhecimento"
	"github.com/Crud-Make/nm2/api/internal/contato"
	"github.com/Crud-Make/nm2/api/internal/conversa"
	"github.com/Crud-Make/nm2/api/internal/instagram"
	"github.com/Crud-Make/nm2/api/internal/midia"
	"github.com/Crud-Make/nm2/api/internal/minutas"
	"github.com/Crud-Make/nm2/api/internal/plataforma/banco"
	"github.com/Crud-Make/nm2/api/internal/plataforma/config"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/meta"
	"github.com/Crud-Make/nm2/api/internal/plataforma/servidor"
	"github.com/Crud-Make/nm2/api/internal/plataforma/temporeal"
	"github.com/Crud-Make/nm2/api/internal/processo"
	"github.com/Crud-Make/nm2/api/internal/usuario"
	"github.com/Crud-Make/nm2/api/internal/whatsapp"
	"github.com/Crud-Make/nm2/api/migrations"
)

// versao vem do build: -ldflags "-X main.versao=<commit>".
var versao = "dev"

const uso = "uso: nm servidor | nm migrar | nm conectar-outlook <tenant-id> | nm criar-admin -email E -nome N -escritorio X | " +
	"nm gravar-token -canal whatsapp|instagram -tenant T -conta ID < arquivo-do-token | nm teto-ia <tenant-id> <dolares>|padrao"

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
	if err := executar(os.Args[1:]); err != nil {
		slog.Error("nm parou com erro", "erro", err)
		os.Exit(1)
	}
}

func executar(args []string) error {
	if len(args) == 0 {
		return errors.New(uso)
	}
	ctx, parar := signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)
	defer parar()

	cfg, err := config.Carregar(os.Getenv)
	if err != nil {
		return err
	}
	switch {
	case len(args) == 1 && args[0] == "servidor":
		return servir(ctx, cfg)
	case len(args) == 1 && args[0] == "migrar":
		return migrations.Aplicar(ctx, cfg.DatabaseURL)
	case len(args) == 2 && args[0] == "conectar-outlook":
		return conectarOutlook(ctx, cfg, args[1])
	case args[0] == "criar-admin":
		return criarAdmin(ctx, cfg, args[1:])
	case args[0] == "gravar-token":
		return gravarToken(ctx, cfg, args[1:])
	case len(args) == 3 && args[0] == "teto-ia":
		return tetoIA(ctx, cfg, args[1], args[2])
	default:
		return fmt.Errorf("comando desconhecido %q: %s", args[0], uso)
	}
}

// servir espera as requisições em andamento no SIGTERM: deploy sem queda.
func servir(ctx context.Context, cfg config.Config) (err error) {
	pool, err := banco.Abrir(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	e, err := montarEnvio(cfg, pool)
	if err != nil {
		return err
	}
	m, err := montarModulos(cfg, pool, e)
	if err != nil {
		return err
	}
	fila, err := montarFila(cfg, pool, e, m)
	if err != nil {
		return err
	}
	// O hub vive até o SIGTERM; o mesmo ctx encerra os streams abertos para o Shutdown não esperar por eles.
	go m.hub.Rodar(ctx)
	// A fila liga depois das rotas: o turno do agente e as automações enviam pelos enviadores que as rotas registram.
	srv := montarServidor(ctx, cfg, pool, fila, e, m)
	// O Start usa um contexto que o SIGTERM não cancela, porque cancelar abortaria os jobs e quem para é o Stop.
	if err := fila.Start(context.WithoutCancel(ctx)); err != nil {
		return fmt.Errorf("iniciar fila: %w", err)
	}
	// O defer cobre também a falha do ListenAndServe: a fila já está rodando e precisa parar.
	defer func() { err = errors.Join(err, desligar(srv, fila)) }()

	falhou := make(chan error, 1)
	go func() { falhou <- srv.ListenAndServe() }()
	slog.InfoContext(ctx, "servidor no ar", "endereco", cfg.Endereco, "versao", versao)

	select {
	case err := <-falhou:
		return fmt.Errorf("servidor http: %w", err)
	case <-ctx.Done():
		return nil
	}
}

// modulos são os módulos com rotas montados no servir, agrupados para montarServidor não crescer em parâmetros.
type modulos struct {
	conversas *conversa.Modulo
	agenda    *agenda.Modulo
	conexoes  *conexao.Modulo
	captacao  *captacao.Modulo
	automacao *automacao.Modulo
	hub       *temporeal.Hub
	agentes   *agente.Modulo
	turno     *agente.Turno
	modelo    ia.Modelo
	minutas   *minutas.Modulo
	arquivos  *minutas.Arquivos
	base      *conhecimento.Servico
}

func montarModulos(cfg config.Config, pool *pgxpool.Pool, e envio) (modulos, error) {
	m := modulos{conversas: conversa.New(pool, e.midias), modelo: montarModelo(cfg.AnthropicAPIKey)}
	var err error
	if m.arquivos, err = minutas.NovoArquivos(pool, cfg.MidiaDir); err != nil {
		return modulos{}, err
	}
	// O MinutoNM gera com a chave dele (spec 019, item 19): custo medido e limitado à parte do agente.
	m.minutas = minutas.New(pool, montarModelo(cfg.MinutasAPIKey), m.arquivos)
	if m.base, err = montarConhecimento(cfg, pool); err != nil {
		return modulos{}, err
	}
	if m.agenda, err = montarAgenda(cfg, pool); err != nil {
		return modulos{}, err
	}
	m.turno, m.agentes = montarAgentes(cfg, pool, e, m)
	if m.conexoes, err = montarConexoes(cfg, pool, e, m.conversas, m.agenda); err != nil {
		return modulos{}, err
	}
	if m.captacao, err = montarCaptacao(cfg, pool, m.conversas); err != nil {
		return modulos{}, err
	}
	if m.automacao, err = montarAutomacao(pool, m.conversas); err != nil {
		return modulos{}, err
	}
	if m.hub, err = temporeal.New(cfg.DatabaseURL); err != nil {
		return modulos{}, fmt.Errorf("montar tempo real: %w", err)
	}
	return m, nil
}

// montarServidor recebe o ctx do sinal: cancelado no SIGTERM, ele fecha os streams de /v1/eventos.
func montarServidor(ctx context.Context, cfg config.Config, pool *pgxpool.Pool, fila *river.Client[pgx.Tx], e envio, m modulos) *http.Server {
	wa := whatsapp.New(pool, fila, []byte(cfg.MetaAppSecret))
	ig := instagram.New(pool, fila, []byte(cfg.InstagramAppSecret), meta.HashToken(cfg.InstagramVerifyToken))
	usuarios := usuario.New(pool)
	rotas := append(append(wa.Rotas(), ig.Rotas()...), usuarios.Rotas()...)
	rotas = append(rotas, m.conversas.RotasCaixa(usuarios.Validador(), usuarios.Nomes)...)
	rotas = append(rotas, e.rotas(m.conversas, usuarios.Validador())...)
	rotas = append(rotas, processo.Rotas(usuarios.Validador(), pool)...)
	rotas = append(rotas, contato.Rotas(usuarios.Validador(), pool)...)
	rotas = append(rotas, m.agenda.Rotas(usuarios.Validador())...)
	rotas = append(rotas, m.conexoes.Rotas(usuarios.Validador())...)
	rotas = append(rotas, m.captacao.Rotas(usuarios.Validador())...)
	rotas = append(rotas, m.hub.Rotas(ctx, usuarios.Validador())...)
	rotas = append(rotas, aviso.Rotas(usuarios.Validador(), pool)...)
	rotas = append(rotas, m.automacao.Rotas(usuarios.Validador())...)
	rotas = append(rotas, m.agentes.Rotas(usuarios.Validador())...)
	rotas = append(rotas, m.minutas.Rotas(usuarios.Validador())...)
	rotas = append(rotas, m.arquivos.Rotas(usuarios.Validador(), fila)...)
	rotas = append(rotas, m.base.Rotas(usuarios.Validador())...)
	return &http.Server{
		Addr:              cfg.Endereco,
		Handler:           servidor.New(prontidao{pool: pool, midias: e.midias}, versao, rotas...),
		ReadHeaderTimeout: 5 * time.Second,
		// O upload de mídia vai até 100 MB (spec 005); o cabeçalho lento continua barrado em 5 s.
		ReadTimeout: 2 * time.Minute,
		IdleTimeout: 60 * time.Second,
	}
}

// desligar para de aceitar requisições e espera as em andamento e os jobs já pegos, até 20 s.
func desligar(srv *http.Server, fila *river.Client[pgx.Tx]) error {
	ctx, cancelar := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancelar()
	var errs []error
	if err := srv.Shutdown(ctx); err != nil {
		errs = append(errs, fmt.Errorf("desligar servidor: %w", err))
	}
	// A fila para mesmo se o servidor falhou ao desligar, para nenhum job ficar sem dono.
	if err := fila.Stop(ctx); err != nil {
		errs = append(errs, fmt.Errorf("parar fila: %w", err))
	}
	slog.InfoContext(ctx, "servidor desligado")
	return errors.Join(errs...)
}

func montarFila(cfg config.Config, pool *pgxpool.Pool, e envio, m modulos) (*river.Client[pgx.Tx], error) {
	workers := river.NewWorkers()
	river.AddWorker(workers, midia.NewBaixador(e.midias, e.wa.Token))
	river.AddWorker(workers, whatsapp.NewProcessador(pool))
	river.AddWorker(workers, instagram.NewProcessador(pool))
	river.AddWorker(workers, conversa.NewFalhadorDePresas(pool))
	river.AddWorker(workers, whatsapp.NewSincronizador(e.templates))
	river.AddWorker(workers, webhook.NewEntregador(e.webhooks))
	river.AddWorker(workers, webhook.NewLimpador(pool))
	ligarAgentes(cfg, workers, pool, m)
	river.AddWorker(workers, minutas.NewGerador(m.minutas))
	river.AddWorker(workers, minutas.NovoExtrator(m.arquivos))
	river.AddWorker(workers, minutas.NewRevisor(m.minutas))
	river.AddWorker(workers, conhecimento.NewIndexador(m.base))
	periodicos, err := ligarLeituraEmail(cfg, pool, workers)
	if err != nil {
		return nil, err
	}
	periodicos = append(periodicos, conversa.PresasPeriodico(), whatsapp.SincronizarPeriodico(), webhook.LimpezaPeriodica())
	periodicos = append(periodicos, ligarAutomacao(workers, pool, m.automacao)...)
	fila, err := river.NewClient(riverpgxv5.New(pool), &river.Config{
		Queues:       map[string]river.QueueConfig{river.QueueDefault: {MaxWorkers: 10}, webhook.Fila: {MaxWorkers: 5}},
		Workers:      workers,
		PeriodicJobs: periodicos,
	})
	if err != nil {
		return nil, fmt.Errorf("criar fila: %w", err)
	}
	m.minutas.LigarFila(fila)
	m.base.LigarFila(fila)
	return fila, nil
}

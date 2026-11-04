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

	"github.com/Crud-Make/nm2/api/internal/agenda"
	"github.com/Crud-Make/nm2/api/internal/agente"
	"github.com/Crud-Make/nm2/api/internal/audiencia"
	"github.com/Crud-Make/nm2/api/internal/automacao"
	"github.com/Crud-Make/nm2/api/internal/aviso"
	"github.com/Crud-Make/nm2/api/internal/calculo"
	"github.com/Crud-Make/nm2/api/internal/captacao"
	"github.com/Crud-Make/nm2/api/internal/conexao"
	"github.com/Crud-Make/nm2/api/internal/conhecimento"
	"github.com/Crud-Make/nm2/api/internal/contato"
	"github.com/Crud-Make/nm2/api/internal/controladoria"
	"github.com/Crud-Make/nm2/api/internal/conversa"
	"github.com/Crud-Make/nm2/api/internal/instagram"
	"github.com/Crud-Make/nm2/api/internal/ligacao"
	"github.com/Crud-Make/nm2/api/internal/minutas"
	"github.com/Crud-Make/nm2/api/internal/orquestrador"
	"github.com/Crud-Make/nm2/api/internal/plataforma/banco"
	"github.com/Crud-Make/nm2/api/internal/plataforma/chaves"
	"github.com/Crud-Make/nm2/api/internal/plataforma/config"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/meta"
	"github.com/Crud-Make/nm2/api/internal/plataforma/servidor"
	"github.com/Crud-Make/nm2/api/internal/plataforma/temporeal"
	"github.com/Crud-Make/nm2/api/internal/processo"
	"github.com/Crud-Make/nm2/api/internal/producao"
	"github.com/Crud-Make/nm2/api/internal/recrutamento"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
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
	conversas    *conversa.Modulo
	agenda       *agenda.Modulo
	conexoes     *conexao.Modulo
	captacao     *captacao.Modulo
	automacao    *automacao.Modulo
	hub          *temporeal.Hub
	agentes      *agente.Modulo
	turno        *agente.Turno
	modelo       ia.Modelo
	minutas      *minutas.Modulo
	arquivos     *minutas.Arquivos
	base         *conhecimento.Servico
	chaves       *chaves.Modulo
	chaveCPF     contato.ChaveCPF
	recrutamento *recrutamento.Servico
	ligacoes     *ligacao.Servico
	pautas       *audiencia.Pautas
}

func montarModulos(cfg config.Config, pool *pgxpool.Pool, e envio) (modulos, error) {
	m := modulos{conversas: conversa.New(pool, e.midias)}
	var err error
	if m.chaves, err = montarChaves(cfg, pool); err != nil {
		return modulos{}, err
	}
	m.modelo = montarModelo(m.chaves.Fonte())
	if m.arquivos, err = minutas.NovoArquivos(pool, cfg.MidiaDir); err != nil {
		return modulos{}, err
	}
	// O MinutoNM gera com a chave dele (spec 019, item 19): custo medido e limitado à parte do agente.
	// O MinutoNM gera com a chave dele, da Central de chaves (spec 019, item 19; spec 025).
	m.minutas = minutas.New(pool, ia.NovoAnthropic(m.chaves.Fonte().De(chaves.MinutoNM), &http.Client{}), m.arquivos)
	if m.base, err = montarConhecimento(cfg, pool, m.chaves.Fonte()); err != nil {
		return modulos{}, err
	}
	if m.recrutamento, err = montarRecrutamento(cfg, pool, m.modelo); err != nil {
		return modulos{}, err
	}
	if m.ligacoes, m.pautas, err = montarLigacao(cfg, pool, m.modelo, m.chaves.Fonte()); err != nil {
		return modulos{}, err
	}
	if m.agenda, err = montarAgenda(cfg, pool); err != nil {
		return modulos{}, err
	}
	if m.chaveCPF, err = montarChaveCPF(cfg); err != nil {
		return modulos{}, err
	}
	if m.captacao, err = montarCaptacao(cfg, pool, m.conversas); err != nil {
		return modulos{}, err
	}
	m.turno, m.agentes = montarAgentes(cfg, pool, e, m)
	m.conversas.QuandoAssumir(agente.CancelarAoAssumir)     // assumir cancela o retorno agendado (spec 028, cenário 10)
	m.conversas.QuandoPassar(agente.FecharConsultaAoPassar) // passar ao humano fecha a consulta aberta (spec 021)
	if m.conexoes, err = montarConexoes(cfg, pool, e, m.conversas, m.agenda); err != nil {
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
	usuarios := usuario.New(pool, cfg.DonosPlataforma...)
	rotas := append(append(wa.Rotas(), ig.Rotas()...), usuarios.Rotas()...)
	rotas = append(rotas, m.conversas.RotasCaixa(usuarios.Validador(), usuarios.Nomes)...)
	rotas = append(rotas, e.rotas(m.conversas, usuarios.Validador())...)
	rotas = append(rotas, processo.Rotas(usuarios.Validador(), pool, fila)...)
	rotas = append(rotas, contato.Rotas(usuarios.Validador(), pool)...)
	rotas = append(rotas, append(controladoria.Rotas(usuarios.Validador(), pool, usuarios.Nomes), controladoria.RotasAnexos(usuarios.Validador(), pool, e.midias)...)...)
	rotas = append(rotas, append(producao.Rotas(usuarios.Validador(), pool, usuarios.Nomes),
		producao.RotasLegislacao(usuarios.Validador(), pool, montarFundamentador(cfg, pool, m.modelo), producao.FilaDoRiver(fila))...)...)
	rotas = append(rotas, append(audiencia.Rotas(usuarios.Validador(), pool), m.pautas.Rotas(usuarios.Validador())...)...)
	rotas = append(rotas, tarefa.Rotas(usuarios.Validador(), pool, tarefa.Donos{Nomes: usuarios.Nomes})...)
	rotas = append(rotas, rotasDoEmpresarial(usuarios, pool, m.hub, montarParecer(cfg, pool, m.modelo))...)
	rotas = append(rotas, append(contato.RotasCPF(usuarios.Validador(), pool, m.chaveCPF), conversa.RotasCPF(usuarios.Validador(), pool, m.chaveCPF)...)...)
	rotas = append(rotas, processo.RotasConsulta(usuarios.Validador(), pool)...)
	rotas = append(rotas, calculo.Rotas(usuarios.Validador(), pool)...)
	rotas = append(rotas, m.agenda.Rotas(usuarios.Validador())...)
	rotas = append(rotas, m.conexoes.Rotas(usuarios.Validador())...)
	rotas = append(rotas, m.captacao.Rotas(usuarios.Validador())...)
	rotas = append(rotas, m.hub.Rotas(ctx, usuarios.Validador())...)
	rotas = append(rotas, append(aviso.Rotas(usuarios.Validador(), pool), orquestrador.New(pool, m.conversas).Rotas(usuarios.Validador())...)...)
	rotas = append(rotas, m.automacao.Rotas(usuarios.Validador())...)
	rotas = append(rotas, m.agentes.Rotas(usuarios.Validador())...)
	rotas = append(rotas, m.agentes.RotasRetorno(usuarios.Validador(), fila)...)
	rotas = append(rotas, m.agentes.RotasConsultaEquipe(usuarios.Validador(), fila)...)
	rotas = append(rotas, m.agentes.RotasConsultaAgente(usuarios.Validador())...)
	rotas = append(rotas, m.minutas.Rotas(usuarios.Validador())...)
	rotas = append(rotas, m.arquivos.Rotas(usuarios.Validador(), fila)...)
	rotas = append(rotas, m.base.Rotas(usuarios.Validador())...)
	rotas = append(rotas, append(m.recrutamento.Rotas(usuarios.Validador()), m.ligacoes.Rotas(usuarios.Validador())...)...)
	rotas = append(rotas, m.chaves.Rotas(usuarios.Validador())...)
	rotas = append(rotas, montarBI(cfg, pool, m.modelo).Rotas(usuarios.Validador())...)
	return &http.Server{
		Addr:              cfg.Endereco,
		Handler:           servidor.New(prontidao{pool: pool, midias: e.midias}, versao, rotas...),
		ReadHeaderTimeout: 5 * time.Second,
		// O upload de mídia vai até 100 MB (spec 005); o cabeçalho lento continua barrado em 5 s.
		ReadTimeout: 2 * time.Minute,
		IdleTimeout: 60 * time.Second,
	}
}

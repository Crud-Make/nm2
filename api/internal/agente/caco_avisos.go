package agente

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"

	"github.com/Crud-Make/nm2/api/internal/agente/internal/db"
	"github.com/Crud-Make/nm2/api/internal/aviso"
	"github.com/Crud-Make/nm2/api/internal/chat"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/processo"
)

// horaDoAviso: o aviso do dia sai a partir das 8 h de São Paulo.
const horaDoAviso = 8

var fusoSP = func() *time.Location {
	if f, err := time.LoadLocation("America/Sao_Paulo"); err == nil {
		return f
	}
	return time.FixedZone("-03", -3*60*60)
}()

// CacoAvisosArgs é o job do aviso diário do Caco.
type CacoAvisosArgs struct{}

// Kind identifica o job no River; mudar o nome órfã os jobs já na fila.
func (CacoAvisosArgs) Kind() string { return "caco.avisos" }

// CacoAvisos é o worker do job caco.avisos.
type CacoAvisos struct {
	river.WorkerDefaults[CacoAvisosArgs]
	Pool  *pgxpool.Pool
	Nomes chat.Nomes
}

// Work atende a interface do River; o trabalho fica em AvisarDoDia, testável sem a fila.
func (w *CacoAvisos) Work(ctx context.Context, _ *river.Job[CacoAvisosArgs]) error {
	return AvisarDoDia(ctx, w.Pool, w.Nomes, time.Now())
}

// CacoAvisosPeriodico roda de hora em hora: a chave aviso:<usuario>:<data> deixa uma mensagem por pessoa por dia, então
// a primeira rodada depois das 8 h manda e as outras só alcançam quem ganhou um prazo urgente depois.
func CacoAvisosPeriodico() *river.PeriodicJob {
	return river.NewPeriodicJob(river.PeriodicInterval(time.Hour), func() (river.JobArgs, *river.InsertOpts) {
		return CacoAvisosArgs{}, &river.InsertOpts{UniqueOpts: river.UniqueOpts{ByPeriod: time.Hour}}
	}, &river.PeriodicJobOpts{RunOnStart: true})
}

// AvisarDoDia manda, por tenant com o Caco ligado, uma mensagem por responsável: em dia útil tudo (prazos até 2 dias
// úteis e vencidos, processos parados, pendências velhas); fora dele só os prazos. Sem item, sem mensagem.
func AvisarDoDia(ctx context.Context, pool *pgxpool.Pool, nomes chat.Nomes, agora time.Time) error {
	local := agora.In(fusoSP)
	if local.Hour() < horaDoAviso {
		return nil
	}
	hoje := time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, time.UTC)
	ts, err := db.New(pool).ListarTenantsCacoLigado(ctx)
	if err != nil {
		return fmt.Errorf("tenants do aviso do caco: %w", err)
	}
	var falhas []error
	for _, t := range ts {
		if err := avisarTenant(ctx, pool, nomes, t.TenantID, hoje); err != nil {
			falhas = append(falhas, err)
		}
	}
	return errors.Join(falhas...)
}

func avisarTenant(ctx context.Context, pool *pgxpool.Pool, nomes chat.Nomes, tenant pgtype.UUID, hoje time.Time) error {
	itens, err := db.New(pool).ItensDoAvisoDoCaco(ctx, db.ItensDoAvisoDoCacoParams{TenantID: tenant,
		Hoje:   pgtype.Date{Time: hoje, Valid: true},
		Limite: pgtype.Date{Time: doisDiasUteis(hoje), Valid: true}, Completo: processo.DiaUtil(hoje)})
	if err != nil {
		return fmt.Errorf("itens do aviso do caco: %w", err)
	}
	for _, grupo := range porUsuario(itens) {
		if err := avisarPessoa(ctx, pool, nomes, tenant, grupo, hoje); err != nil {
			return err
		}
	}
	return nil
}

// doisDiasUteis é o fim da janela dos prazos vencendo: o segundo dia útil depois de hoje.
func doisDiasUteis(d time.Time) time.Time {
	for n := 0; n < 2; {
		d = d.AddDate(0, 0, 1)
		if processo.DiaUtil(d) {
			n++
		}
	}
	return d
}

func porUsuario(itens []db.ItensDoAvisoDoCacoRow) [][]db.ItensDoAvisoDoCacoRow {
	var grupos [][]db.ItensDoAvisoDoCacoRow
	for i, it := range itens {
		if i == 0 || it.UsuarioID != itens[i-1].UsuarioID {
			grupos = append(grupos, nil)
		}
		grupos[len(grupos)-1] = append(grupos[len(grupos)-1], it)
	}
	return grupos
}

// avisarPessoa grava a chave do dia, a mensagem do chat e o aviso do sino numa transação só: repetida, nada sai.
func avisarPessoa(ctx context.Context, pool *pgxpool.Pool, nomes chat.Nomes, tenant pgtype.UUID, itens []db.ItensDoAvisoDoCacoRow, hoje time.Time) error {
	usuario := itens[0].UsuarioID
	chave := "aviso:" + usuario.String() + ":" + hoje.Format(time.DateOnly)
	texto := textoDoAviso(itens)
	enviado := false
	err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		a, err := db.New(tx).InserirCacoAcao(ctx, db.InserirCacoAcaoParams{TenantID: tenant, RodadaID: usuario,
			Tipo: "aviso", Alvo: usuario.String(), Chave: chave, Resumo: fmt.Sprintf("Aviso do dia com %d itens", len(itens))})
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("chave do aviso do caco: %w", err)
		}
		quem := sessao.Identidade{TenantID: tenant, UsuarioID: usuario, Papel: sessao.Admin}
		if err := chat.AvisarComoCaco(ctx, tx, nomes, quem, texto, a.ID); err != nil {
			return err
		}
		enviado = true
		return aviso.Trocar(ctx, tx, aviso.Novo{TenantID: tenant, Tipo: aviso.AvisoCaco, Gravidade: aviso.Atencao,
			Titulo: "Avisos do Caco de " + hoje.Format("02/01"), Corpo: texto, RefTipo: "usuario", RefID: usuario})
	})
	if err != nil {
		return fmt.Errorf("aviso do caco: %w", err)
	}
	if enviado {
		slog.InfoContext(ctx, "caco.aviso.enviado.v1", "itens", len(itens))
	}
	return nil
}

var cabecalhos = map[string]string{
	"vencido":   "Prazo vencido sem baixa",
	"vencendo":  "Prazo vencendo em até 2 dias úteis",
	"parado":    "Processo parado há mais de 30 dias",
	"pendencia": "Pendência da Controladoria aberta há mais de 7 dias",
}

// textoDoAviso monta a mensagem sem LLM: curta, agrupada por tipo, um link por item.
func textoDoAviso(itens []db.ItensDoAvisoDoCacoRow) string {
	var b strings.Builder
	b.WriteString("Oxe, bom dia! Separei o que precisa do seu olho hoje:\n")
	for _, tipo := range []string{"vencido", "vencendo", "parado", "pendencia"} {
		primeiro := true
		for _, it := range itens {
			if it.Tipo != tipo {
				continue
			}
			if primeiro {
				b.WriteString("\n" + cabecalhos[tipo] + ":\n")
				primeiro = false
			}
			b.WriteString("- " + linhaDoItem(it) + "\n")
		}
	}
	b.WriteString("\nQualquer coisa, é só me chamar aqui, viu?")
	return b.String()
}

func linhaDoItem(it db.ItensDoAvisoDoCacoRow) string {
	if it.Tipo == "pendencia" {
		return it.Rotulo + " /controladoria/" + it.RefID.String()
	}
	l := it.Rotulo
	if it.Data.Valid && it.Tipo != "parado" {
		l += " (" + it.Data.Time.Format("02/01") + ")"
	}
	return l + " /processos?aberto=" + it.RefID.String()
}

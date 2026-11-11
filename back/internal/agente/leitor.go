package agente

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"

	"github.com/Crud-Make/nm2/back/internal/agente/internal/db"
	"github.com/Crud-Make/nm2/back/internal/aviso"
	"github.com/Crud-Make/nm2/back/internal/contato"
	"github.com/Crud-Make/nm2/back/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/back/internal/processo"
)

var errLeituraInvalida = errors.New("leitura: o modelo não devolveu o JSON pedido")

// Leitor é o worker do papel Leitor de movimentações: lê a movimentação e grava a leitura (spec 026, parte E).
// Não tem ferramenta de envio (cenário 27): quem fala com o cliente é o job movimentacao.avisar, nascido da leitura.
type Leitor struct {
	river.WorkerDefaults[processo.LerMovimentacaoArgs]
	pool    *pgxpool.Pool
	modelo  ia.Modelo
	consumo consumo
	cpf     contato.ChaveCPF
	agora   func() time.Time // relógio da espera do pendente; o teste fixa o dia
}

// NewLeitor recebe pool, modelo e a chave do CPF do main; o teto é o do turno (spec 023): a leitura soma no mesmo mês.
func NewLeitor(pool *pgxpool.Pool, modelo ia.Modelo, tetoPadraoDolares float64, cpf contato.ChaveCPF) *Leitor {
	return &Leitor{pool: pool, modelo: modelo, consumo: novoConsumo(pool, tetoPadraoDolares), cpf: cpf, agora: time.Now}
}

// Timeout cobre duas chamadas ao modelo (a 2ª é a correção), cada uma com o teto de 120 s do pacote ia.
func (*Leitor) Timeout(*river.Job[processo.LerMovimentacaoArgs]) time.Duration {
	return 5 * time.Minute
}

// Work atende a interface do River; o trabalho fica em ler, testável com a fila do teste.
func (l *Leitor) Work(ctx context.Context, job *river.Job[processo.LerMovimentacaoArgs]) error {
	return l.ler(ctx, river.ClientFromContext[pgx.Tx](ctx), job.Args, ultimaTentativa(job.JobRow))
}

// ler só roda com o Leitor ligado; parado, a movimentação espera até 7 dias e depois fica "a conferir" (spec 027, 5).
func (l *Leitor) ler(ctx context.Context, fila *river.Client[pgx.Tx], args processo.LerMovimentacaoArgs, ultima bool) error {
	tenant, mov, err := idsDoJob(args.TenantID, args.MovimentacaoID)
	if err != nil {
		return err
	}
	m, err := processo.MovimentacaoParaLer(ctx, l.pool, tenant, mov)
	if errors.Is(err, processo.ErrNaoEncontrada) {
		return river.JobCancel(err)
	}
	if err != nil || m.Lida { // job repetido reaproveita a leitura gravada (cenário 28)
		return err
	}
	papel, pode, err := papelLigado(ctx, l.pool, l.consumo, tenant, PapelLeitor)
	if err != nil {
		return err
	}
	if !pode && !venceu(m.Data, l.agora()) {
		return river.JobSnooze(esperaPendente)
	}
	leitura, partes := conferirLeitura(leituraDoModelo{}, m.Texto, ia.Uso{}), []string(nil)
	if pode {
		var seguir bool
		if leitura, partes, seguir, err = l.perguntar(ctx, tenant, papel.Instrucoes, m, ultima); err != nil || !seguir {
			return err
		}
	}
	err = l.gravar(ctx, fila, tenant, m, leitura, partes)
	if err != nil && ultima { // a leitura não gravou e o River não repete: o aviso sai mesmo assim (spec 027, cenário 3)
		return errors.Join(err, aviso.Abrir(ctx, l.pool, avisoAConferir(tenant, m)))
	}
	return err
}

// perguntar lê pelo modelo; seguir=false é aviso de sistema descartado, que não grava leitura (cenário 26).
func (l *Leitor) perguntar(ctx context.Context, tenant pgtype.UUID, instrucoes string, m processo.ParaLer, ultima bool,
) (processo.NovaLeitura, []string, bool, error) {
	lido, uso, err := perguntarJSON(ctx, l.modelo, pedidoDaLeitura(instrucoes, m.Texto), lerLeitura)
	l.consumo.somar(ctx, tenant, uso.CustoCentavos)
	if err := l.falhaDoModelo(ctx, tenant, err, ultima); err != nil {
		return processo.NovaLeitura{}, nil, false, err
	}
	if lido.Descartar {
		slog.InfoContext(ctx, "agente.leitura.descartada", "tenant_id", tenant.String(), "movimentacao_id", m.ID.String())
		return processo.NovaLeitura{}, nil, false, nil
	}
	return conferirLeitura(lido, m.Texto, uso), partesDoModelo(lido.Partes, m.Texto), true, nil
}

// falhaDoModelo devolve nil quando a leitura segue "a conferir" e o erro quando o River deve repetir ou cancelar.
func (l *Leitor) falhaDoModelo(ctx context.Context, tenant pgtype.UUID, err error, ultima bool) error {
	switch {
	case errors.Is(err, ia.ErrChaveRecusada): // repetir não adianta; a Central avisa (spec 018, cenário 12)
		return river.JobCancel(errors.Join(err, avisarLeitorSemChave(ctx, l.pool, tenant)))
	case err == nil, errors.Is(err, errLeituraInvalida), errors.Is(err, ia.ErrRecusado): // não entendeu ou recusou (026, 26)
		return nil
	case !ultima:
		return err
	}
	slog.WarnContext(ctx, "agente.leitura.tentativas_acabaram", "tenant_id", tenant.String())
	return nil
}

// gravar procura o cliente, grava a leitura e o aviso "a conferir" numa transação só.
func (l *Leitor) gravar(ctx context.Context, fila *river.Client[pgx.Tx], tenant pgtype.UUID, m processo.ParaLer,
	leitura processo.NovaLeitura, partes []string,
) error {
	gravou := false
	err := pgx.BeginFunc(ctx, l.pool, func(tx pgx.Tx) error {
		if !m.ContatoID.Valid {
			var err error
			if m.ContatoID, err = l.procurarCliente(ctx, tx, tenant, m, partes); err != nil {
				return err
			}
		}
		var err error
		if gravou, err = processo.GravarLeitura(ctx, tx, fila, tenant, m, leitura); err != nil || !gravou {
			return err
		}
		if leitura.Situacao != processo.LeituraAConferir {
			return nil
		}
		return aviso.Abrir(ctx, tx, avisoAConferir(tenant, m))
	})
	if err != nil {
		return fmt.Errorf("gravar leitura: %w", err)
	}
	slog.InfoContext(ctx, "agente.leitura.concluida", "tenant_id", tenant.String(), "movimentacao_id", m.ID.String(),
		"situacao", leitura.Situacao, "gravou", gravou, "modelo", leitura.Modelo, "tokens_entrada", leitura.TokensEntrada,
		"tokens_saida", leitura.TokensSaida, "custo_centavos", leitura.CustoCentavos)
	return nil
}

// avisoAConferir pede à equipe que leia a movimentação na ficha; nada foi ao cliente.
func avisoAConferir(tenant pgtype.UUID, m processo.ParaLer) aviso.Novo {
	return aviso.Novo{
		TenantID: tenant, Tipo: aviso.MovimentacaoAConferir, Gravidade: aviso.Atencao, RefTipo: "processo", RefID: m.ProcessoID,
		Titulo: "Movimentação a conferir no processo final " + processo.NumeroFinal(m.NumeroCNJ),
		Corpo:  "O agente não leu o texto; nada foi enviado ao cliente.",
	}
}

// corpoLeitorSemChave diz à equipe o que ficou parado e como recuperar: a movimentação não volta à fila sozinha.
const corpoLeitorSemChave = "O Leitor de movimentações parou: o que chegar fica sem leitura e sem aviso ao cliente " +
	"até a chave ser trocada. As que chegaram nesse meio-tempo a equipe lê e resume na ficha do processo."

// avisarLeitorSemChave abre o mesmo aviso crítico do turno com a chave recusada, um só por escritório enquanto aberto.
func avisarLeitorSemChave(ctx context.Context, pool *pgxpool.Pool, tenant pgtype.UUID) error {
	err := aviso.Abrir(ctx, pool, aviso.Novo{
		TenantID: tenant, Tipo: aviso.AgenteFalhou, Gravidade: aviso.Critico, Titulo: aviso.TituloChaveIARecusada,
		Corpo: corpoLeitorSemChave,
	})
	if err != nil {
		return fmt.Errorf("aviso do leitor sem chave: %w", err)
	}
	return nil
}

// papelLigado lê o papel e diz se ele roda agora: ligado e fora do teto do mês (spec 023).
func papelLigado(ctx context.Context, pool *pgxpool.Pool, c consumo, tenant pgtype.UUID, papel string) (db.LerPapelParaTurnoRow, bool, error) {
	p, err := db.New(pool).LerPapelParaTurno(ctx, db.LerPapelParaTurnoParams{TenantID: tenant, Papel: papel})
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && !p.Ligado) {
		return p, false, nil
	}
	if err != nil {
		return p, false, fmt.Errorf("ler papel %s: %w", papel, err)
	}
	if c.bloqueado(ctx, tenant) {
		slog.InfoContext(ctx, "agente: papel parado", "papel", papel, "motivo", "limite_do_mes")
		return p, false, nil
	}
	return p, true, nil
}

// perguntarJSON chama o modelo e, se o JSON vier inválido, pede uma correção (uma vez só); soma o uso das duas.
func perguntarJSON[T any](ctx context.Context, m ia.Modelo, p ia.Pedido, ler func(string) (T, bool)) (T, ia.Uso, error) {
	var total ia.Uso
	var zero T
	for tentativa := range 2 {
		r, err := m.Conversar(ctx, p)
		total = somar(total, r.Uso) // a chamada que falhou também gastou (spec 023, cenário 1)
		if err != nil {
			return zero, total, fmt.Errorf("chamar modelo: %w", err)
		}
		if v, ok := ler(r.Texto); ok {
			return v, total, nil
		}
		slog.WarnContext(ctx, "agente.leitura.json_invalido", "tentativa", tentativa+1)
		p.Mensagens = append(p.Mensagens, r.Mensagem(), ia.Mensagem{Papel: ia.PapelUsuario, Texto: pedidoDeCorrecao})
	}
	return zero, total, errLeituraInvalida
}

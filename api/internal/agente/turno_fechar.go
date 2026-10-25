package agente

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/riverqueue/river"

	"github.com/Crud-Make/nm2/api/internal/agente/internal/db"
	"github.com/Crud-Make/nm2/api/internal/aviso"
	"github.com/Crud-Make/nm2/api/internal/contato"
	"github.com/Crud-Make/nm2/api/internal/conversa"
)

// passar avisa o cliente e só depois passa a conversa ao humano (ordem obrigatória, cenários 13 e 16).
// Janela fechada ou contato bloqueado não deixam avisar: a conversa passa mesmo assim.
func (t *Turno) passar(ctx context.Context, e *execucao, motivo string) error {
	texto := AvisoDaPassagem(motivo, primeira(e.saidas))
	_, err := t.Conversas.EnviarDoAgente(ctx, conversa.PedidoDoAgente{
		Tenant: e.tenant, Conversa: e.conv, Chave: chaveDoTurno(e.turno, "aviso"), Texto: texto,
	})
	switch {
	case errors.Is(err, conversa.ErrNaoEstaComIA):
		e.encerrar(resultadoFiltrado, "A conversa saiu do atendimento automático")
		return nil
	case err != nil && !errors.Is(err, conversa.ErrJanelaFechada) && !errors.Is(err, contato.ErrBloqueado):
		return fmt.Errorf("aviso da passagem: %w", err)
	}
	_, err = conversa.Passar(ctx, t.Pool, e.tenant, e.conv, motivo)
	if err != nil && !errors.Is(err, conversa.ErrNaoEstaComIA) {
		return fmt.Errorf("passar ao humano: %w", err)
	}
	e.encerrar(resultadoPassou, motivo)
	return nil
}

// falhar abre o aviso crítico na Central, passa a conversa e fecha o turno como falhou (cenário 12).
func (t *Turno) falhar(ctx context.Context, fila *river.Client[pgx.Tx], e *execucao, motivo string) error {
	err := aviso.Abrir(ctx, t.Pool, aviso.Novo{
		TenantID: e.tenant, Tipo: aviso.AgenteFalhou, Gravidade: aviso.Critico, Titulo: motivo,
		Corpo: "A conversa passou para a equipe.", RefTipo: "conversa", RefID: e.conv,
	})
	if err != nil {
		return fmt.Errorf("aviso da falha do agente: %w", err)
	}
	e.resultado = ""
	if err := t.passar(ctx, e, motivo); err != nil {
		return err
	}
	e.encerrar(resultadoFalhou, motivo)
	return t.fechar(ctx, fila, e)
}

// fechar grava o registro do turno (cenário 25) e, se a conversa andou, enfileira o fechamento na mesma transação.
func (t *Turno) fechar(ctx context.Context, fila *river.Client[pgx.Tx], e *execucao) error {
	vetos, err := json.Marshal(naoNulo(e.vetos))
	if err != nil {
		return fmt.Errorf("vetos do turno: %w", err)
	}
	ferramentas, err := json.Marshal(naoNulo(e.ferramentas))
	if err != nil {
		return fmt.Errorf("ferramentas do turno: %w", err)
	}
	err = pgx.BeginFunc(ctx, t.Pool, func(tx pgx.Tx) error {
		_, err := db.New(tx).FecharTurno(ctx, db.FecharTurnoParams{
			Resultado: e.resultado, Motivo: e.motivo, Vetos: vetos, Ferramentas: ferramentas, Modelo: e.uso.Modelo,
			TokensEntrada: int32(e.uso.Entrada), TokensSaida: int32(e.uso.Saida), // #nosec G115 -- teto de tokens do turno cabe em int32
			CustoCentavos: e.uso.CustoCentavos, TenantID: e.tenant, ID: e.turno,
		})
		if err != nil {
			return fmt.Errorf("fechar turno: %w", err)
		}
		if e.resultado != resultadoRespondeu && e.resultado != resultadoPassou && e.resultado != resultadoFalhou {
			return nil
		}
		args := FechamentoArgs{TenantID: e.tenant.String(), ConversaID: e.conv.String()}
		if _, err := fila.InsertTx(ctx, tx, args, nil); err != nil {
			return fmt.Errorf("enfileirar fechamento: %w", err)
		}
		return nil
	})
	if err != nil {
		return err
	}
	slog.InfoContext(ctx, "agente.turno.concluido.v1", "resultado", e.resultado, "motivo", e.motivo,
		"vetos", len(e.vetos), "ferramentas", len(e.ferramentas), "modelo", e.uso.Modelo,
		"tokens_entrada", e.uso.Entrada, "tokens_saida", e.uso.Saida, "custo_centavos", e.uso.CustoCentavos)
	return nil
}

func naoNulo(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}

func primeira(s []string) string {
	if len(s) == 0 {
		return ""
	}
	return s[0]
}

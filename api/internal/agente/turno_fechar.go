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
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

// passar avisa o cliente e só depois passa a conversa ao humano (ordem obrigatória, cenários 13 e 16).
// Janela fechada ou contato bloqueado não deixam avisar: a conversa passa mesmo assim. Se o canal recusou tudo o que o
// turno mandou, nem tenta avisar por ele, e é esse o motivo que a fila mostra.
func (t *Turno) passar(ctx context.Context, e *execucao, m motivo) error {
	if e.ensaio {
		e.encerrar(resultadoPassou, m)
		return nil
	}
	var err error
	if e.enviadas == 0 && e.recusadas > 0 {
		m = fimCanalRecusou
	} else {
		_, err = t.Conversas.EnviarDoAgente(ctx, conversa.PedidoDoAgente{
			Tenant: e.tenant, Conversa: e.conv, Chave: chaveDoTurno(e.turno, "aviso"), Texto: AvisoDaPassagem(m.texto, primeira(e.saidas)),
		})
	}
	switch {
	case errors.Is(err, conversa.ErrEquipeNoCelular):
		e.encerrar(resultadoFiltrado, fimCelular)
		return nil
	case errors.Is(err, conversa.ErrNaoEstaComIA):
		e.encerrar(resultadoFiltrado, fimForaDaIA)
		return nil
	case err != nil && !errors.Is(err, conversa.ErrJanelaFechada) && !errors.Is(err, contato.ErrBloqueado):
		return fmt.Errorf("aviso da passagem: %w", err)
	}
	_, err = conversa.Passar(ctx, t.Pool, e.tenant, e.conv, m.texto, FecharConsultaAoPassar)
	if err != nil && !errors.Is(err, conversa.ErrNaoEstaComIA) {
		return fmt.Errorf("passar ao humano: %w", err)
	}
	e.encerrar(resultadoPassou, m)
	return nil
}

// falhar abre o aviso crítico na Central, passa a conversa e fecha o turno como falhou (cenário 12).
func (t *Turno) falhar(ctx context.Context, fila *river.Client[pgx.Tx], e *execucao, m motivo) error {
	err := aviso.Abrir(ctx, t.Pool, aviso.Novo{
		TenantID: e.tenant, Tipo: aviso.AgenteFalhou, Gravidade: aviso.Critico, Titulo: m.texto,
		Corpo: "A conversa passou para a equipe.", RefTipo: "conversa", RefID: e.conv,
	})
	if err != nil {
		return fmt.Errorf("aviso da falha do agente: %w", err)
	}
	e.resultado = ""
	if err := t.passar(ctx, e, m); err != nil {
		return err
	}
	e.encerrar(resultadoFalhou, m)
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
	falhas, err := json.Marshal(naoNulo(e.falhas))
	if err != nil {
		return fmt.Errorf("falhas das ferramentas do turno: %w", err)
	}
	err = pgx.BeginFunc(ctx, t.Pool, func(tx pgx.Tx) error {
		_, err := db.New(tx).FecharTurno(ctx, db.FecharTurnoParams{
			Resultado: e.resultado, Motivo: e.motivo.texto, Vetos: vetos, Ferramentas: ferramentas,
			FalhasFerramentas: falhas, TenantID: e.tenant, ID: e.turno,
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
	slog.InfoContext(ctx, "agente.turno.concluido.v1", "resultado", e.resultado, "motivo", e.motivo.codigo,
		"vetos", len(e.vetos), "ferramentas", len(e.ferramentas))
	return nil
}

// gravarUso soma no turno e no mês do escritório os tokens e o custo desta tentativa; roda mesmo com o job no fim do prazo.
func (t *Turno) gravarUso(ctx context.Context, e *execucao) error {
	if e.uso == (ia.Uso{}) {
		return nil
	}
	ctx, cancelar := context.WithTimeout(context.WithoutCancel(ctx), prazoGravar)
	defer cancelar()
	_, err := db.New(t.Pool).SomarUsoDoTurno(ctx, db.SomarUsoDoTurnoParams{
		Modelo: e.uso.Modelo, TokensEntrada: int32(e.uso.Entrada), TokensSaida: int32(e.uso.Saida), // #nosec G115 -- teto de tokens do turno cabe em int32
		CustoCentavos: e.uso.CustoCentavos, TenantID: e.tenant, ID: e.turno,
	})
	if err != nil {
		return fmt.Errorf("somar uso do turno: %w", err)
	}
	t.consumo.somar(ctx, e.tenant, e.uso.CustoCentavos)
	slog.InfoContext(ctx, "agente: uso do turno", "modelo", e.uso.Modelo, "tokens_entrada", e.uso.Entrada,
		"tokens_saida", e.uso.Saida, "custo_centavos", e.uso.CustoCentavos)
	e.uso = ia.Uso{}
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

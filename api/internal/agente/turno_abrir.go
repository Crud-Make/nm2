package agente

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/internal/db"
	"github.com/Crud-Make/nm2/api/internal/conversa"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

// Resultados do turno (coluna turnos_agente.resultado).
const (
	resultadoRespondeu = "respondeu"
	resultadoPassou    = "passou"
	resultadoFiltrado  = "filtrado"
	resultadoFalhou    = "falhou"
)

// execucao é o estado de um turno aberto: o que o modelo viu, o que saiu e o que barrou.
type execucao struct {
	tenant, conv, turno pgtype.UUID
	c                   conversa.Contexto
	papel               db.LerPapelParaTurnoRow
	rajada              []string // as entradas depois da última saída: o que o turno responde
	saidas              []string // as últimas saídas, a mais nova primeiro (veto de repetição e aviso)
	inicio              time.Time
	enviadas            int
	vetos               []string
	contaVeto           map[string]int
	ferramentas         []string
	uso                 ia.Uso
	resultado, motivo   string
}

func (e *execucao) encerrar(resultado, motivo string) { e.resultado, e.motivo = resultado, motivo }

func (e *execucao) terminou() bool { return e.resultado != "" }

func (e *execucao) somar(u ia.Uso) {
	if u.Modelo != "" {
		e.uso.Modelo = u.Modelo
	}
	e.uso.Entrada += u.Entrada + u.CacheLida + u.CacheEscrita
	e.uso.Saida += u.Saida
	e.uso.CustoCentavos += u.CustoCentavos
}

// abrir devolve nil sem erro quando não há o que responder: agente desligado, sem entrada ou gatilho já respondido.
func (t *Turno) abrir(ctx context.Context, tenant, conv pgtype.UUID, inicio time.Time) (*execucao, error) {
	c, err := conversa.ContextoDoAgente(ctx, t.Pool, tenant, conv)
	if errors.Is(err, conversa.ErrNaoEncontrada) || (err == nil && !c.UltimaEntradaID.Valid) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("contexto do turno: %w", err)
	}
	q := db.New(t.Pool)
	papel, err := q.LerPapelParaTurno(ctx, db.LerPapelParaTurnoParams{TenantID: tenant, Papel: PapelAtendimento})
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && !papel.Ligado) {
		slog.InfoContext(ctx, "agente: turno filtrado", "motivo", "agente desligado")
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("ler papel do turno: %w", err)
	}
	turno, err := q.AbrirTurno(ctx, db.AbrirTurnoParams{TenantID: tenant, ConversaID: conv, MensagemGatilhoID: c.UltimaEntradaID})
	if errors.Is(err, pgx.ErrNoRows) {
		slog.InfoContext(ctx, "agente: turno filtrado", "motivo", "mensagem já respondida")
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("abrir turno: %w", err)
	}
	e := &execucao{tenant: tenant, conv: conv, turno: turno, c: c, papel: papel, inicio: inicio,
		rajada: rajada(c.Mensagens), contaVeto: map[string]int{}}
	return e, t.preparar(ctx, e)
}

// preparar aplica os filtros sem modelo (cenário 3) e lê as últimas saídas.
func (t *Turno) preparar(ctx context.Context, e *execucao) error {
	if resultado, motivo := filtro(e.c); resultado != "" {
		e.encerrar(resultado, motivo)
		return nil
	}
	var err error
	if e.saidas, err = conversa.UltimasSaidas(ctx, t.Pool, e.tenant, e.conv); err != nil {
		return fmt.Errorf("últimas saídas: %w", err)
	}
	return nil
}

// filtro devolve o resultado e o motivo de um turno que termina sem modelo; vazio é seguir.
func filtro(c conversa.Contexto) (resultado, motivo string) {
	ms := c.Mensagens
	switch {
	case c.CanalCaiu:
		return resultadoFiltrado, "canal desconectado"
	case c.Atendimento != "ia":
		return resultadoFiltrado, "A conversa não está com o atendimento automático"
	case c.Bloqueado:
		return resultadoFiltrado, "Contato bloqueado"
	case len(ms) > 0 && ms[len(ms)-1].Direcao != "entrada" && ms[len(ms)-1].Autor == "ia":
		// Só um turno retomado chega aqui com a resposta da IA por último: ela saiu antes da falha.
		return resultadoRespondeu, "A resposta saiu antes da falha"
	case len(ms) > 0 && ms[len(ms)-1].Direcao != "entrada":
		return resultadoFiltrado, "Mensagem já respondida"
	}
	return "", ""
}

// rajada são os textos das entradas depois da última saída: o pedido de pessoa olha todos (cenário 14).
func rajada(ms []conversa.MensagemDoContexto) []string {
	i := len(ms)
	for i > 0 && ms[i-1].Direcao == "entrada" {
		i--
	}
	textos := make([]string, 0, len(ms)-i)
	for _, m := range ms[i:] {
		textos = append(textos, m.Texto)
	}
	return textos
}

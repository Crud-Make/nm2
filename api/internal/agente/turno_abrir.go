package agente

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/riverqueue/river"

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
	audio               bool     // a rajada tem áudio, que o modelo ainda não lê
	saidas              []string // as últimas saídas, a mais nova primeiro (veto de repetição e aviso)
	inicio              time.Time
	enviadas            int
	vetos               []string
	contaVeto           map[string]int
	ferramentas         []string
	falhas              []string // ferramentas cujo resultado voltou com erro (spec 024)
	uso                 ia.Uso
	resultado           string
	motivo              motivo
	ensaio              bool                  // o teste da tela (cenário 31): todo efeito de chamar e passar confere ensaio
	respostas           []string              // no ensaio, o que responder_cliente teria enviado
	material            []string              // trechos do material consultados no turno, que o veto de promessa vê (spec 027)
	fila                *river.Client[pgx.Tx] // agenda o disparo do retorno; nil no ensaio
	retorno             *Retorno              // o retorno vivo, que o modelo vê no contexto (spec 028, cenário 9)
	agendouRetorno      bool                  // agendou ou remarcou neste turno: a promessa de retorno passa (cenário 4)
	combinado           *Retorno              // no turno do disparo, o retorno que chegou a hora (cenário 5)
	consulta            *Consulta             // a consulta à equipe aberta, que o modelo vê no contexto (spec 021, cenários 8 e 9)
	resposta            *RespostaDaEquipe     // no turno da resposta da equipe, a decisão a levar ao cliente (spec 021, cenário 7)
}

func (e *execucao) encerrar(resultado string, m motivo) { e.resultado, e.motivo = resultado, m }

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
	turno, err := q.AbrirTurno(ctx, db.AbrirTurnoParams{
		TenantID: tenant, ConversaID: conv, MensagemGatilhoID: c.UltimaEntradaID, VersaoID: papel.VersaoID,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		slog.InfoContext(ctx, "agente: turno filtrado", "motivo", "mensagem já respondida")
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("abrir turno: %w", err)
	}
	e := &execucao{tenant: tenant, conv: conv, turno: turno, c: c, papel: papel, inicio: inicio, contaVeto: map[string]int{}}
	e.rajada, e.audio = rajada(c.Mensagens)
	return e, t.preparar(ctx, e)
}

// preparar aplica os filtros sem modelo (cenário 3), lê as últimas saídas, o retorno agendado e a consulta aberta.
// O contato que pediu para parar perde o retorno (spec 028, cenário 10).
func (t *Turno) preparar(ctx context.Context, e *execucao) error {
	if resultado, m := filtro(e.c); resultado != "" {
		e.encerrar(resultado, m)
		if m == fimBloqueado {
			return cancelarPeloSistema(ctx, t.Pool, e.tenant, e.conv, canceladoOptOut)
		}
		return nil
	}
	var err error
	if e.saidas, err = conversa.UltimasSaidas(ctx, t.Pool, e.tenant, e.conv); err != nil {
		return fmt.Errorf("últimas saídas: %w", err)
	}
	if err := t.lerRetorno(ctx, e); err != nil {
		return err
	}
	return t.lerConsulta(ctx, e)
}

// filtro devolve o resultado e o motivo de um turno que termina sem modelo; vazio é seguir.
func filtro(c conversa.Contexto) (string, motivo) {
	ms := c.Mensagens
	switch {
	case c.CanalCaiu:
		return resultadoFiltrado, fimCanal
	case c.Atendimento != "ia":
		return resultadoFiltrado, fimForaDaIA
	case c.Bloqueado:
		return resultadoFiltrado, fimBloqueado
	case len(ms) > 0 && ms[len(ms)-1].Direcao != "entrada" && ms[len(ms)-1].Autor == "ia":
		// Só um turno retomado chega aqui com a resposta da IA por último: ela saiu antes da falha.
		return resultadoRespondeu, fimRespondeuAntes
	case len(ms) > 0 && ms[len(ms)-1].Direcao != "entrada":
		return resultadoFiltrado, fimJaRespondida
	}
	return "", motivo{}
}

// rajada são os textos das entradas depois da última saída: o pedido de pessoa olha todos (cenário 14).
// audio diz se alguma delas é áudio, que ainda não vira texto; reação, foto, botão e o resto vão ao modelo pelo nome.
func rajada(ms []conversa.MensagemDoContexto) (textos []string, audio bool) {
	i := len(ms)
	for i > 0 && ms[i-1].Direcao == "entrada" {
		i--
	}
	textos = make([]string, 0, len(ms)-i)
	for _, m := range ms[i:] {
		textos = append(textos, m.Texto)
		audio = audio || m.Tipo == "audio"
	}
	return textos, audio
}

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
	// resultadoAguardando: modo assistido; vira respondeu quando a equipe envia o rascunho (spec 053).
	resultadoAguardando = "aguardando_aprovacao"
)

// execucao é o estado de um turno aberto: o que o modelo viu, o que saiu e o que barrou.
type execucao struct {
	tenant, conv, turno pgtype.UUID
	c                   conversa.Contexto
	papel               db.LerPapelParaTurnoRow
	agente              pgtype.UUID // o agente criado que responde (spec 029); zero = Atendimento geral
	rajada              []string    // as entradas depois da última saída: o que o turno responde
	audio               bool        // a rajada tem áudio, que o modelo ainda não lê
	saidas              []string    // as últimas saídas, a mais nova primeiro (veto de repetição e aviso)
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
	represadas          []string              // no modo assistido, o que espera a equipe aprovar (spec 053)
	material            []string              // trechos do material consultados no turno, que o veto de promessa vê (spec 027)
	fila                *river.Client[pgx.Tx] // agenda o disparo do retorno; nil no ensaio
	retorno             *Retorno              // o retorno vivo, que o modelo vê no contexto (spec 028, cenário 9)
	agendouRetorno      bool                  // agendou ou remarcou neste turno: a promessa de retorno passa (cenário 4)
	combinado           *Retorno              // no turno do disparo, o retorno que chegou a hora (cenário 5)
	consulta            *Consulta             // a consulta à equipe aberta, que o modelo vê no contexto (spec 021, cenários 8 e 9)
	resposta            *RespostaDaEquipe     // no turno da resposta da equipe, a decisão a levar ao cliente (spec 021, cenário 7)
	playbook            string                // o playbook da etapa do funil do contato, já em texto; vazio sem playbook
}

// chave é a do agente que responde, como a base de conhecimento a lê: o id do criado ou o papel Atendimento.
func (e *execucao) chave() string {
	if e.agente.Valid {
		return e.agente.String()
	}
	return PapelAtendimento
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
	r, err := t.quemResponde(ctx, tenant, conv, c)
	if r == nil || err != nil {
		t.semTurno(ctx, tenant, r)
		return nil, err
	}
	turno, err := db.New(t.Pool).AbrirTurno(ctx, db.AbrirTurnoParams{
		TenantID: tenant, ConversaID: conv, MensagemGatilhoID: c.UltimaEntradaID, VersaoID: r.papel.VersaoID,
	})
	if err != nil {
		t.semTurno(ctx, tenant, r)
	}
	if errors.Is(err, pgx.ErrNoRows) {
		slog.InfoContext(ctx, "agente: turno filtrado", "motivo", "mensagem já respondida")
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("abrir turno: %w", err)
	}
	e := &execucao{tenant: tenant, conv: conv, turno: turno, c: c, papel: r.papel, agente: r.agente, inicio: inicio, contaVeto: map[string]int{}}
	e.somar(r.uso) // o gasto da escolha soma no turno e no consumo do mês (spec 023)
	t.registrarEscolha(ctx, e, *r)
	e.rajada, e.audio = rajada(c.Mensagens)
	return e, t.preparar(ctx, e)
}

// semTurno: a escolha que não virou turno (gatilho já respondido, falha ao abrir) soma o gasto no mês mesmo assim (spec 023).
func (t *Turno) semTurno(ctx context.Context, tenant pgtype.UUID, r *decisao) {
	if r != nil {
		t.consumo.somar(ctx, tenant, r.uso.CustoCentavos)
	}
}

// quemResponde lê o Atendimento e passa pelo roteador da spec 029; turno que o filtro vai encerrar não gasta com a escolha.
// Atendimento geral desligado é o interruptor da IA: nenhum agente responde, nem os criados (risco aceito na spec 029).
func (t *Turno) quemResponde(ctx context.Context, tenant, conv pgtype.UUID, c conversa.Contexto) (*decisao, error) {
	papel, err := db.New(t.Pool).LerPapelParaTurno(ctx, db.LerPapelParaTurnoParams{TenantID: tenant, Papel: PapelAtendimento})
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && !papel.Ligado) {
		slog.InfoContext(ctx, "agente: turno filtrado", "motivo", "agente desligado")
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("ler papel do turno: %w", err)
	}
	if resultado, _ := filtro(c); resultado != "" {
		return &decisao{papel: papel}, nil
	}
	r, err := t.rotear(ctx, tenant, conv, c, papel)
	return &r, err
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
	if err := t.lerPlaybook(ctx, e); err != nil {
		return err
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

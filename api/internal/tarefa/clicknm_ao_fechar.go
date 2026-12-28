package tarefa

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// EventoDesbloqueada sai para a tarefa que esperava só pela que fechou (spec 055-B, item 13), só com o id.
var EventoDesbloqueada = eventos.Declarar("tarefa.desbloqueada.v1")

// avisoDependenciaAberta é o aviso de fechar uma tarefa que ainda espera por outra aberta; avisa e não bloqueia.
const avisoDependenciaAberta = "dependencia_aberta"

// aoFecharTarefa roda na transação que fechou a tarefa (spec 055-B): devolve o aviso "dependencia_aberta", publica
// tarefa.desbloqueada.v1 para quem esperava só por ela e gera a recorrência (a nova ou a mesma reaberta).
func aoFecharTarefa(ctx context.Context, tx pgx.Tx, quem sessao.Identidade, tarefa pgtype.UUID) ([]string, error) {
	q := db.New(tx)
	var avisos []string
	aberta, err := q.EsperaPorAberta(ctx, db.EsperaPorAbertaParams{TenantID: quem.TenantID, TarefaID: tarefa,
		VePrivado: podeVerPrivado(quem.Papel), UsuarioID: quem.UsuarioID})
	if err != nil {
		return nil, fmt.Errorf("espera por aberta: %w", err)
	}
	if aberta { // a função aviso_dependencia desligada na lista da tarefa cala o aviso (spec 055-A2)
		if aberta, err = funcaoNaTarefa(ctx, q, quem.TenantID, tarefa, funcaoAvisoDependencia); err != nil {
			return nil, err
		}
	}
	if aberta {
		avisos = append(avisos, avisoDependenciaAberta)
	}
	if err := publicarDesbloqueadas(ctx, tx, quem.TenantID, tarefa, fonteDe(ctx, quem)); err != nil {
		return nil, err
	}
	return avisos, repetir(ctx, tx, quem, tarefa)
}

func publicarDesbloqueadas(ctx context.Context, tx pgx.Tx, tenant, tarefa pgtype.UUID, fonte Fonte) error {
	ids, err := db.New(tx).DesbloqueadasAoFechar(ctx, db.DesbloqueadasAoFecharParams{TenantID: tenant, TarefaID: tarefa})
	if err != nil {
		return fmt.Errorf("desbloqueadas: %w", err)
	}
	// fechar, reabrir e fechar de novo desbloqueia de novo: a chave leva o instante
	instante := time.Now().UTC().Format(time.RFC3339Nano)
	for _, id := range ids {
		ev := eventos.Evento{Nome: EventoDesbloqueada, Chave: id.String() + "|" + tarefa.String() + "|" + instante,
			Dados: dadosDoFato(id, fonte)}
		if err := eventos.Publicar(ctx, tx, tenant, ev); err != nil {
			return fmt.Errorf("publicar desbloqueada: %w", err)
		}
	}
	return nil
}

// repetir aplica a recorrência da tarefa fechada; sem recorrência não faz nada.
func repetir(ctx context.Context, tx pgx.Tx, quem sessao.Identidade, tarefa pgtype.UUID) error {
	q := db.New(tx)
	t, err := q.TravarTarefa(ctx, db.TravarTarefaParams{TenantID: quem.TenantID, ID: tarefa})
	if err != nil {
		return fmt.Errorf("travar tarefa fechada: %w", err)
	}
	r, ok, err := regraDe(t.Recorrencia)
	if err != nil || !ok {
		return err
	}
	ciclo, err := cicloDe(ctx, q, t, r)
	if err != nil {
		return err
	}
	if r.Acao == "reabrir" {
		return reabrir(ctx, tx, t, ciclo)
	}
	return gerarProxima(ctx, tx, quem, t, r, ciclo)
}

// cicloNovo são as datas e o status da tarefa do ciclo seguinte.
type cicloNovo struct {
	prazo, inicio pgtype.Timestamptz
	statusID      pgtype.UUID
}

// cicloDe calcula o próximo prazo (o início anda junto) e o primeiro status não iniciado da lista.
func cicloDe(ctx context.Context, q *db.Queries, t db.Tarefa, r Regra) (cicloNovo, error) {
	agora := time.Now()
	base := agora
	if t.Prazo.Valid {
		base = t.Prazo.Time
	}
	proximo := r.proximo(base, agora)
	c := cicloNovo{prazo: pgtype.Timestamptz{Time: proximo, Valid: true}}
	if t.Inicio.Valid {
		c.inicio = pgtype.Timestamptz{Time: proximo.Add(t.Inicio.Time.Sub(base)), Valid: true}
	}
	if !t.ListaID.Valid {
		return c, nil
	}
	var err error
	c.statusID, err = primeiroNaoIniciado(ctx, q, t.TenantID, t.ListaID)
	return c, err
}

// reabrir volta a mesma tarefa a não iniciada com as datas do ciclo novo, com o histórico e o aviso da tela.
func reabrir(ctx context.Context, tx pgx.Tx, t db.Tarefa, c cicloNovo) error {
	q := db.New(tx)
	p := db.ReabrirRecorrenciaParams{StatusID: c.statusID, Prazo: c.prazo, Inicio: c.inicio, TenantID: t.TenantID, ID: t.ID}
	if _, err := q.ReabrirRecorrencia(ctx, p); err != nil {
		return fmt.Errorf("reabrir recorrência: %w", err)
	}
	err := gravarHistorico(ctx, tx, t.TenantID, t.ID, pgtype.UUID{}, FonteAutomacao,
		Mudanca{Campo: "statusId", Antes: idOuVazio(t.StatusID), Depois: idOuVazio(c.statusID)},
		Mudanca{Campo: "prazo", Antes: instante(t.Prazo), Depois: instante(c.prazo)})
	if err != nil {
		return err
	}
	return avisarTelaDaTarefa(ctx, tx, t.TenantID, t.ID)
}

// avisarTelaDaTarefa manda o clicknm.mudou.v1 da lista da tarefa, lida sem a regra do privado (a escrita é do sistema).
func avisarTelaDaTarefa(ctx context.Context, tx pgx.Tx, tenant, tarefa pgtype.UUID) error {
	acesso, err := tarefaVisivel(ctx, tx, identidadeDoAgente(tenant), tarefa)
	if err != nil {
		return err
	}
	return avisarListaDaTarefa(ctx, tx, tenant, acesso)
}

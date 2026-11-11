package agenda

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/agenda/google"
	"github.com/Crud-Make/nm2/back/internal/agenda/internal/db"
	"github.com/Crud-Make/nm2/back/internal/captacao/webhook"
)

// PedidoMarcar é o que a marcação precisa; a chave de idempotência dá o id do evento no Google.
type PedidoMarcar struct {
	TenantID   pgtype.UUID
	ConversaID pgtype.UUID
	Inicio     time.Time
	Chave      pgtype.UUID
}

// Marcar cria a reunião: relê o freeBusy, cria o evento e grava. A mesma chave devolve a mesma reunião.
func (m *Modulo) Marcar(ctx context.Context, p PedidoMarcar) (db.Reunio, error) {
	q := db.New(m.pool)
	if err := m.conversaDoTenant(ctx, q, p.TenantID, p.ConversaID); err != nil {
		return db.Reunio{}, err
	}
	repetida, err := q.BuscarReuniaoPorChave(ctx, db.BuscarReuniaoPorChaveParams{TenantID: p.TenantID, ChaveIdempotencia: p.Chave})
	if err == nil {
		return repetida, conferirConversa(repetida, p)
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return db.Reunio{}, fmt.Errorf("buscar reunião pela chave: %w", err)
	}
	if !p.Inicio.After(m.agora()) || !noAtendimento(p.Inicio.In(m.fuso)) {
		return db.Reunio{}, ErrForaDoHorario
	}
	if err := m.semReuniaoFutura(ctx, q, p.TenantID, p.ConversaID); err != nil {
		return db.Reunio{}, err
	}
	ctx, cancelar := context.WithTimeout(ctx, prazoGoogle)
	defer cancelar()
	con, ev, err := m.criarEvento(ctx, p)
	if err != nil {
		return db.Reunio{}, err
	}
	r, err := m.gravar(ctx, p, ev)
	if errors.Is(err, ErrJaTemReuniao) {
		if e := con.cal.ApagarEvento(ctx, con.calendarioID, ev.ID); e != nil {
			slog.WarnContext(ctx, "agenda: apagar evento sobrando", "erro", e)
		}
	}
	return r, err
}

func conferirConversa(r db.Reunio, p PedidoMarcar) error {
	if r.ConversaID != p.ConversaID {
		return ErrChaveEmUso
	}
	return nil
}

func (m *Modulo) conversaDoTenant(ctx context.Context, q *db.Queries, tenant, conversa pgtype.UUID) error {
	existe, err := q.ConversaExiste(ctx, db.ConversaExisteParams{TenantID: tenant, ID: conversa})
	if err != nil {
		return fmt.Errorf("buscar conversa: %w", err)
	}
	if !existe {
		return ErrNaoEncontrada
	}
	return nil
}

// semReuniaoFutura confere pela data: reunião que já passou não bloqueia a próxima (cenário 11).
func (m *Modulo) semReuniaoFutura(ctx context.Context, q *db.Queries, tenant, conversa pgtype.UUID) error {
	_, err := q.BuscarReuniaoFutura(ctx, db.BuscarReuniaoFuturaParams{
		TenantID: tenant, ConversaID: conversa, Agora: pgtype.Timestamptz{Time: m.agora(), Valid: true},
	})
	if err == nil {
		return ErrJaTemReuniao
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("buscar reunião futura: %w", err)
	}
	return nil
}

// criarEvento relê o freeBusy do bloco (cenário 9) e cria o evento; nenhuma transação aberta durante a chamada.
func (m *Modulo) criarEvento(ctx context.Context, p PedidoMarcar) (conexao, google.Evento, error) {
	con, err := m.abrir(ctx, p.TenantID)
	if err != nil {
		return con, google.Evento{}, err
	}
	fim := p.Inicio.Add(duracao)
	ocupados, err := con.cal.Livres(ctx, con.calendarioID, p.Inicio, fim)
	if err != nil {
		return con, google.Evento{}, m.tratar(ctx, p.TenantID, fmt.Errorf("ler freebusy: %w", err))
	}
	if sobrepoe(Horario{Inicio: p.Inicio, Fim: fim}, ocupados) {
		return con, google.Evento{}, ErrOcupado
	}
	novo := google.NovoEvento{Titulo: "Reunião com cliente", Descricao: "Marcada pelo NM 2.0", Inicio: p.Inicio, Fim: fim}
	ev, err := con.cal.CriarEvento(ctx, con.calendarioID, p.Chave.String(), novo)
	if err != nil {
		return con, ev, m.tratar(ctx, p.TenantID, fmt.Errorf("criar evento: %w", err))
	}
	return con, ev, nil
}

// gravar guarda a reunião e avisa a conversa na mesma transação; a trava da conversa evita duas marcações juntas.
func (m *Modulo) gravar(ctx context.Context, p PedidoMarcar, ev google.Evento) (db.Reunio, error) {
	tx, err := m.pool.Begin(ctx)
	if err != nil {
		return db.Reunio{}, fmt.Errorf("abrir transação: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }() // depois do commit não faz nada
	q := db.New(tx)
	if err := q.TravarConversa(ctx, p.ConversaID.String()); err != nil {
		return db.Reunio{}, fmt.Errorf("travar conversa: %w", err)
	}
	if err := m.semReuniaoFutura(ctx, q, p.TenantID, p.ConversaID); err != nil {
		return db.Reunio{}, err
	}
	r, err := q.InserirReuniao(ctx, db.InserirReuniaoParams{
		TenantID: p.TenantID, ConversaID: p.ConversaID, EventoGoogleID: ev.ID, Link: ev.Link,
		Inicio: pgtype.Timestamptz{Time: p.Inicio, Valid: true}, Fim: pgtype.Timestamptz{Time: p.Inicio.Add(duracao), Valid: true},
		MarcadaPor: "usuario", ChaveIdempotencia: p.Chave,
	})
	if errors.Is(err, pgx.ErrNoRows) { // outra chamada com a mesma chave gravou primeiro
		return db.New(m.pool).BuscarReuniaoPorChave(ctx, db.BuscarReuniaoPorChaveParams{TenantID: p.TenantID, ChaveIdempotencia: p.Chave})
	}
	if err != nil {
		return db.Reunio{}, fmt.Errorf("inserir reunião: %w", err)
	}
	if err := q.AvisarConversa(ctx, db.AvisarConversaParams{TenantID: p.TenantID, ConversaID: p.ConversaID, Tipo: EventoMarcada}); err != nil {
		return db.Reunio{}, fmt.Errorf("avisar conversa: %w", err)
	}
	if err := emitirReuniao(ctx, tx, webhook.ReuniaoMarcada, r); err != nil {
		return db.Reunio{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return db.Reunio{}, fmt.Errorf("gravar reunião: %w", err)
	}
	return r, nil
}

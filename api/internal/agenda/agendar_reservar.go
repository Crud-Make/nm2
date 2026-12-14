package agenda

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agenda/internal/db"
	"github.com/Crud-Make/nm2/api/internal/conversa"
	"github.com/Crud-Make/nm2/api/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
)

// Eventos do agendamento por link (spec 047, valor e medição; sem dado pessoal).
var (
	EventoLinkGerado         = eventos.Declarar("agendamento.link_gerado.v1")
	EventoAgendamentoMarcado = eventos.Declarar("agendamento.marcado.v1")
)

// ErrModalidade vira 422: só presencial ou telefone (regra 5).
var ErrModalidade = errors.New("modalidade desconhecida")

// Reserva é o atendimento marcado pelo link.
type Reserva struct {
	Horario    HorarioLink
	Modalidade string
}

// reserva carrega o que a transação precisa do link e da configuração.
type reserva struct {
	link       db.BuscarLinkPorTokenRow
	cfg        ConfigAgendamento
	regra      regra
	inicio     time.Time
	modalidade string
	google     []ocupado
}

// Reservar marca o horário escolhido no link (regra 5): lock por tenant, revalida a grade, grava atendimento, tarefa,
// uso do link e nota interna na mesma transação e enfileira a confirmação ao cliente (a Meta fica fora da transação).
func (m *Modulo) Reservar(ctx context.Context, token string, inicio time.Time, modalidade string) (Reserva, error) {
	if modalidade == "" {
		modalidade = "presencial"
	}
	if modalidade != "presencial" && modalidade != "telefone" {
		return Reserva{}, ErrModalidade
	}
	link, err := m.buscarLink(ctx, token)
	if err != nil {
		return Reserva{}, err
	}
	if link.UsadoEm.Valid {
		return Reserva{}, ErrLinkUsado
	}
	if !link.ExpiraEm.Time.After(m.agora()) {
		return Reserva{}, ErrLinkExpirado
	}
	cfg, err := lerConfig(ctx, db.New(m.pool), link.TenantID)
	if err != nil {
		return Reserva{}, err
	}
	r, err := regraDe(cfg)
	if err != nil {
		return Reserva{}, fmt.Errorf("config do agendamento gravada inválida: %w", err)
	}
	if r, err = comPessoaDoLink(ctx, db.New(m.pool), link.TenantID, r); err != nil {
		return Reserva{}, err
	}
	p := reserva{link: link, cfg: cfg, regra: r, inicio: inicio, modalidade: modalidade}
	p.google = m.ocupadosGoogle(ctx, link.TenantID, m.agora(), m.agora().AddDate(0, 0, r.horizonte+1))
	var h HorarioLink
	err = pgx.BeginTxFunc(ctx, m.pool, pgx.TxOptions{}, func(tx pgx.Tx) error {
		h, err = m.reservarNaTx(ctx, tx, p)
		return err
	})
	if err != nil {
		return Reserva{}, err
	}
	return Reserva{Horario: h, Modalidade: modalidade}, nil
}

func (m *Modulo) reservarNaTx(ctx context.Context, tx pgx.Tx, p reserva) (HorarioLink, error) {
	q, tenant := db.New(tx), p.link.TenantID
	if err := q.TravarAgendaTenant(ctx, tenant); err != nil {
		return HorarioLink{}, fmt.Errorf("travar agenda: %w", err)
	}
	agora := m.agora()
	ocupados, err := ocupadosInternos(ctx, q, tenant, agora, agora.AddDate(0, 0, p.regra.horizonte+1), p.regra.duracao)
	if err != nil {
		return HorarioLink{}, err
	}
	h, ok := escolhido(grade(p.regra, agora, m.fuso, append(ocupados, p.google...)), p.inicio)
	if !ok {
		return HorarioLink{}, ErrHorarioOcupado
	}
	resp, err := q.ResponsavelPadrao(ctx, tenant)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return HorarioLink{}, fmt.Errorf("responsável padrão: %w", err)
	}
	quando := porExtenso(h.Inicio, m.fuso)
	tarefaID, _, err := tarefa.CriarPeloAgente(ctx, tx, tenant, tarefa.Pedido{
		Origem: tarefa.OrigemAgenteTarefas, ChaveOrigem: "agendamento:" + p.link.ID.String(),
		Motivo: "O cliente marcou atendimento pelo link", Descricao: "Atendimento " + p.modalidade + " com " + p.link.PrimeiroNome + ", " + quando,
		ResponsavelID: resp, Prazo: pgtype.Timestamptz{Time: h.Inicio, Valid: true},
	})
	if err != nil {
		return HorarioLink{}, fmt.Errorf("tarefa do atendimento: %w", err)
	}
	if err := gravarAtendimento(ctx, q, p, h, resp, tarefaID); err != nil {
		return HorarioLink{}, err
	}
	return h, m.avisarReserva(ctx, tx, p, quando)
}

// gravarAtendimento: o EXCLUDE (23P01) é a segunda barreira contra sobreposição; o UNIQUE do link, contra repetição.
func gravarAtendimento(ctx context.Context, q *db.Queries, p reserva, h HorarioLink, resp, tarefaID pgtype.UUID) error {
	a, err := q.InserirAtendimentoMarcado(ctx, db.InserirAtendimentoMarcadoParams{
		TenantID: p.link.TenantID, ContatoID: p.link.ContatoID, ResponsavelID: resp, Modalidade: p.modalidade,
		Inicio: pgtype.Timestamptz{Time: h.Inicio, Valid: true}, Fim: pgtype.Timestamptz{Time: h.Fim, Valid: true},
		TarefaID: tarefaID, LinkID: p.link.ID,
	})
	if e, ok := errors.AsType[*pgconn.PgError](err); ok && e.Code == "23P01" {
		return ErrHorarioOcupado
	}
	if e, ok := errors.AsType[*pgconn.PgError](err); ok && e.Code == "23505" {
		return ErrLinkUsado
	}
	if err != nil {
		return fmt.Errorf("gravar atendimento: %w", err)
	}
	n, err := q.MarcarLinkUsado(ctx, db.MarcarLinkUsadoParams{TenantID: p.link.TenantID, ID: p.link.ID, AtendimentoID: a.ID})
	if err != nil {
		return fmt.Errorf("marcar link usado: %w", err)
	}
	if n == 0 {
		return ErrLinkUsado
	}
	return nil
}

// avisarReserva grava a nota interna (regra 7) e enfileira a confirmação; sem conversa, só o evento.
func (m *Modulo) avisarReserva(ctx context.Context, tx pgx.Tx, p reserva, quando string) error {
	err := eventos.Publicar(ctx, tx, p.link.TenantID, eventos.Evento{Nome: EventoAgendamentoMarcado, Chave: p.link.ID.String(),
		Dados: eventos.Dados{"linkId": p.link.ID.String(), "contatoId": p.link.ContatoID.String()}})
	if err != nil {
		return fmt.Errorf("publicar %s: %w", EventoAgendamentoMarcado, err)
	}
	if !p.link.ConversaID.Valid {
		return nil
	}
	nota := "O cliente marcou atendimento " + p.modalidade + " para " + quando + " pelo link. Já está na agenda."
	if err := conversa.CriarNotaDoSistema(ctx, tx, p.link.TenantID, p.link.ConversaID, "agendamento", nota); err != nil {
		return fmt.Errorf("nota do agendamento: %w", err)
	}
	args := ConfirmarArgs{
		TenantID: p.link.TenantID.String(), ConversaID: p.link.ConversaID.String(), LinkID: p.link.ID.String(),
		Texto: textoConfirmacao(p, quando), Nome: p.link.PrimeiroNome, Quando: quando, Endereco: p.cfg.Endereco,
	}
	if p.cfg.TemplateConfirmacao != nil {
		args.Template = *p.cfg.TemplateConfirmacao
	}
	if _, err := m.fila.InsertTx(ctx, tx, args, nil); err != nil {
		return fmt.Errorf("enfileirar confirmação: %w", err)
	}
	return nil
}

func textoConfirmacao(p reserva, quando string) string {
	if p.modalidade == "telefone" {
		return "Prontinho, " + p.link.PrimeiroNome + "! Seu atendimento por telefone ficou marcado para " + quando + ". Vamos te ligar nesse horário."
	}
	return "Prontinho, " + p.link.PrimeiroNome + "! Seu atendimento ficou marcado para " + quando + ", aqui no escritório (" + p.cfg.Endereco + ")."
}

func escolhido(livres []HorarioLink, inicio time.Time) (HorarioLink, bool) {
	for _, h := range livres {
		if h.Inicio.Equal(inicio) {
			return h, true
		}
	}
	return HorarioLink{}, false
}

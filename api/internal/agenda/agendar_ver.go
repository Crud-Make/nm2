package agenda

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agenda/internal/db"
)

// Erros públicos do link (spec 047): viram o title do problem+json, sem detalhe interno.
var (
	ErrLinkInvalido   = errors.New("link_invalido")
	ErrLinkExpirado   = errors.New("expirado")
	ErrLinkUsado      = errors.New("ja_usado")
	ErrHorarioOcupado = errors.New("horario_ocupado")
)

// VistaLink é o que o cliente vê ao abrir o link: só o primeiro nome, nada do caso (regra 1).
type VistaLink struct {
	Usado          bool
	PrimeiroNome   string
	NomeEscritorio string
	Endereco       string
	MarcadoPara    *HorarioLink
	Horarios       []HorarioLink
}

// VerLink acha o link pelo sha256 do token; inexistente e de outro escritório respondem igual (cenário 3).
func (m *Modulo) VerLink(ctx context.Context, token string) (VistaLink, error) {
	link, err := m.buscarLink(ctx, token)
	if err != nil {
		return VistaLink{}, err
	}
	q := db.New(m.pool)
	c, err := lerConfig(ctx, q, link.TenantID)
	if err != nil {
		return VistaLink{}, err
	}
	v := VistaLink{PrimeiroNome: link.PrimeiroNome, NomeEscritorio: c.NomeEscritorio, Endereco: c.Endereco, Horarios: []HorarioLink{}}
	if link.UsadoEm.Valid {
		a, err := q.BuscarAtendimentoMarcado(ctx, db.BuscarAtendimentoMarcadoParams{TenantID: link.TenantID, ID: link.AtendimentoID})
		if err != nil {
			return VistaLink{}, fmt.Errorf("buscar atendimento do link: %w", err)
		}
		v.Usado, v.MarcadoPara = true, &HorarioLink{Inicio: a.Inicio.Time, Fim: a.Fim.Time}
		return v, nil
	}
	if !link.ExpiraEm.Time.After(m.agora()) {
		return VistaLink{}, ErrLinkExpirado
	}
	r, err := regraDe(c)
	if err != nil {
		return VistaLink{}, fmt.Errorf("config do agendamento gravada inválida: %w", err)
	}
	if r, err = comPessoaDoLink(ctx, q, link.TenantID, r); err != nil {
		return VistaLink{}, err
	}
	livres, err := m.livresDoLink(ctx, q, link.TenantID, r)
	if err != nil {
		return VistaLink{}, err
	}
	v.Horarios = livres
	return v, nil
}

// buscarLink: token fora do formato nem chega ao banco.
func (m *Modulo) buscarLink(ctx context.Context, token string) (db.BuscarLinkPorTokenRow, error) {
	bruto, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil || len(bruto) != 32 {
		return db.BuscarLinkPorTokenRow{}, ErrLinkInvalido
	}
	hash := sha256.Sum256([]byte(token))
	link, err := db.New(m.pool).BuscarLinkPorToken(ctx, hash[:])
	if errors.Is(err, pgx.ErrNoRows) {
		return link, ErrLinkInvalido
	}
	if err != nil {
		return link, fmt.Errorf("buscar link de agendamento: %w", err)
	}
	return link, nil
}

// livresDoLink junta a agenda interna e, se conectado, o Google (cenário 7).
func (m *Modulo) livresDoLink(ctx context.Context, q *db.Queries, tenant pgtype.UUID, r regra) ([]HorarioLink, error) {
	agora := m.agora()
	ate := agora.AddDate(0, 0, r.horizonte+1)
	ocupados, err := ocupadosInternos(ctx, q, tenant, agora, ate, r.duracao)
	if err != nil {
		return nil, err
	}
	ocupados = append(ocupados, m.ocupadosGoogle(ctx, tenant, agora, ate)...)
	return grade(r, agora, m.fuso, ocupados), nil
}

func ocupadosInternos(ctx context.Context, q *db.Queries, tenant pgtype.UUID, de, ate time.Time, duracao int) ([]ocupado, error) {
	linhas, err := q.ListarOcupados(ctx, db.ListarOcupadosParams{
		TenantID: tenant, De: pgtype.Timestamptz{Time: de, Valid: true}, Ate: pgtype.Timestamptz{Time: ate, Valid: true},
		DuracaoMin: int32(duracao), //nolint:gosec // duração validada entre 15 e 240
	})
	if err != nil {
		return nil, fmt.Errorf("listar ocupados: %w", err)
	}
	out := make([]ocupado, 0, len(linhas))
	for _, l := range linhas {
		out = append(out, ocupado{l.Inicio.Time, l.Fim.Time})
	}
	return out, nil
}

// ocupadosGoogle: sem Google ou com ele fora do ar, a lista segue só com a agenda interna e o aviso fica no log.
func (m *Modulo) ocupadosGoogle(ctx context.Context, tenant pgtype.UUID, de, ate time.Time) []ocupado {
	ctx, cancelar := context.WithTimeout(ctx, prazoGoogle)
	defer cancelar()
	con, err := m.abrir(ctx, tenant)
	if errors.Is(err, ErrNaoConectada) {
		return nil
	}
	if err == nil {
		blocos, e := con.cal.Livres(ctx, con.calendarioID, de, ate)
		if e == nil {
			out := make([]ocupado, 0, len(blocos))
			for _, b := range blocos {
				out = append(out, ocupado{b.Inicio, b.Fim})
			}
			return out
		}
		err = m.tratar(ctx, tenant, e)
	}
	slog.WarnContext(ctx, "agenda: google fora no link de agendamento", "erro", err)
	return nil
}

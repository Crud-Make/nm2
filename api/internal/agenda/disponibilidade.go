package agenda

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agenda/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// ErrSemPermissao vira 403: só o admin mexe na disponibilidade de outra pessoa.
var ErrSemPermissao = errors.New("sem permissão")

// FaixaDoDia é um pedaço do horário de trabalho da pessoa num dia da semana (0 = domingo).
type FaixaDoDia struct {
	DiaSemana int32  `json:"diaSemana"`
	De        string `json:"de"`
	Ate       string `json:"ate"`
}

// semanaDaPessoa são as faixas em minutos por dia da semana; nil = vale o expediente do escritório.
type semanaDaPessoa map[time.Weekday][][2]int

// podeVer: cada um vê e edita o seu; o admin, o de todos.
func podeVer(quem sessao.Identidade, usuario pgtype.UUID) error {
	if quem.Papel != sessao.Admin && quem.UsuarioID != usuario {
		return ErrSemPermissao
	}
	return nil
}

// VerDisponibilidade devolve as faixas da pessoa (vazio = usa o horário do escritório).
func (m *Modulo) VerDisponibilidade(ctx context.Context, quem sessao.Identidade, usuario pgtype.UUID) ([]FaixaDoDia, error) {
	if err := podeVer(quem, usuario); err != nil {
		return nil, err
	}
	q := db.New(m.pool)
	if err := usuarioExiste(ctx, q, quem.TenantID, usuario); err != nil {
		return nil, err
	}
	linhas, err := q.ListarDisponibilidadeUsuario(ctx, db.ListarDisponibilidadeUsuarioParams{TenantID: quem.TenantID, UsuarioID: usuario})
	if err != nil {
		return nil, fmt.Errorf("listar disponibilidade: %w", err)
	}
	out := make([]FaixaDoDia, 0, len(linhas))
	for _, l := range linhas {
		out = append(out, FaixaDoDia{DiaSemana: int32(l.DiaSemana), De: hhmm(l.De), Ate: hhmm(l.Ate)})
	}
	return out, nil
}

// SalvarDisponibilidade troca todas as faixas da pessoa; lista vazia volta ao horário do escritório.
func (m *Modulo) SalvarDisponibilidade(ctx context.Context, quem sessao.Identidade, usuario pgtype.UUID, faixas []FaixaDoDia) ([]FaixaDoDia, error) {
	if err := podeVer(quem, usuario); err != nil {
		return nil, err
	}
	if _, err := semanaDe(faixas); err != nil {
		return nil, err
	}
	err := pgx.BeginTxFunc(ctx, m.pool, pgx.TxOptions{}, func(tx pgx.Tx) error {
		q := db.New(tx)
		if err := usuarioExiste(ctx, q, quem.TenantID, usuario); err != nil {
			return err
		}
		if err := q.ApagarDisponibilidadeUsuario(ctx, db.ApagarDisponibilidadeUsuarioParams{TenantID: quem.TenantID, UsuarioID: usuario}); err != nil {
			return fmt.Errorf("apagar disponibilidade: %w", err)
		}
		for _, f := range faixas {
			de, _ := minutos(f.De)
			ate, _ := minutos(f.Ate)
			err := q.InserirDisponibilidadeUsuario(ctx, db.InserirDisponibilidadeUsuarioParams{
				TenantID: quem.TenantID, UsuarioID: usuario, DiaSemana: int16(f.DiaSemana), //nolint:gosec // validado entre 0 e 6 em semanaDe
				De: horaPG(de), Ate: horaPG(ate),
			})
			if err != nil {
				return fmt.Errorf("gravar disponibilidade: %w", err)
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return m.VerDisponibilidade(ctx, quem, usuario)
}

func usuarioExiste(ctx context.Context, q *db.Queries, tenant, usuario pgtype.UUID) error {
	ok, err := q.UsuarioDoTenant(ctx, db.UsuarioDoTenantParams{TenantID: tenant, ID: usuario})
	if err != nil {
		return fmt.Errorf("conferir usuário: %w", err)
	}
	if !ok {
		return ErrNaoEncontrada
	}
	return nil
}

// semanaDe valida as faixas (HH:MM, de < ate, sem sobrepor no mesmo dia, até 20) e agrupa por dia.
func semanaDe(faixas []FaixaDoDia) (semanaDaPessoa, error) {
	if len(faixas) > 20 {
		return nil, ErrConfigInvalida
	}
	s := semanaDaPessoa{}
	for _, f := range faixas {
		de, ok1 := minutos(f.De)
		ate, ok2 := minutos(f.Ate)
		if !ok1 || !ok2 || de >= ate || f.DiaSemana < 0 || f.DiaSemana > 6 {
			return nil, ErrConfigInvalida
		}
		d := time.Weekday(f.DiaSemana)
		if slices.ContainsFunc(s[d], func(x [2]int) bool { return de < x[1] && x[0] < ate }) {
			return nil, ErrConfigInvalida
		}
		s[d] = append(s[d], [2]int{de, ate})
	}
	return s, nil
}

// semanaGravada lê a disponibilidade da pessoa; sem faixa (ou sem pessoa) devolve nil e vale o escritório.
func semanaGravada(ctx context.Context, q *db.Queries, tenant, usuario pgtype.UUID) (semanaDaPessoa, error) {
	if !usuario.Valid {
		return nil, nil
	}
	linhas, err := q.ListarDisponibilidadeUsuario(ctx, db.ListarDisponibilidadeUsuarioParams{TenantID: tenant, UsuarioID: usuario})
	if err != nil {
		return nil, fmt.Errorf("listar disponibilidade: %w", err)
	}
	if len(linhas) == 0 {
		return nil, nil
	}
	s := semanaDaPessoa{}
	for _, l := range linhas {
		d := time.Weekday(l.DiaSemana)
		s[d] = append(s[d], [2]int{minutosPG(l.De), minutosPG(l.Ate)})
	}
	return s, nil
}

// comPessoaDoLink aplica o horário de quem recebe o atendimento do link (o admin padrão, spec 047 regra 6).
func comPessoaDoLink(ctx context.Context, q *db.Queries, tenant pgtype.UUID, r regra) (regra, error) {
	resp, err := q.ResponsavelPadrao(ctx, tenant)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return r, fmt.Errorf("responsável padrão: %w", err)
	}
	s, err := semanaGravada(ctx, q, tenant, resp)
	return r.comPessoa(s), err
}

// comPessoa troca dias, expediente e pausa do escritório pelas faixas da pessoa, se ela tiver.
func (r regra) comPessoa(s semanaDaPessoa) regra {
	if s != nil {
		r.pessoa, r.temPausa = s, false
	}
	return r
}

// janelas são os intervalos de trabalho do dia: os da pessoa ou o expediente do escritório.
func (r regra) janelas(d time.Weekday) [][2]int {
	if r.pessoa != nil {
		return r.pessoa[d]
	}
	if !slices.ContainsFunc(r.dias, func(x int32) bool { return time.Weekday(x) == d }) {
		return nil
	}
	return [][2]int{{r.abre, r.fecha}}
}

func minutosPG(t pgtype.Time) int {
	return int(t.Microseconds / int64(time.Minute/time.Microsecond))
}

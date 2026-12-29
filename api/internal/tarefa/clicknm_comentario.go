package tarefa

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// EventoComentada sai a cada comentário novo (spec 055-B), só com os ids.
var EventoComentada = eventos.Declarar("tarefa.comentada.v1")

// ErrComentarioNaoEncontrado vira 404: inexistente, de outro tenant ou de tarefa que a pessoa não vê.
var ErrComentarioNaoEncontrado = errors.New("comentário não encontrado")

// ErrSoAutor vira 403: texto, menções e apagar são só de quem escreveu.
var ErrSoAutor = errors.New("só o autor pode mudar o comentário")

const tituloComentarioNaoEncontrado = "Comentário não encontrado"

// Reacao é o schema ReacaoChat: o emoji e quem reagiu, na ordem.
type Reacao struct {
	Emoji      string   `json:"emoji"`
	UsuarioIDs []string `json:"usuarioIds"`
}

// ComentarioTarefa é o schema ComentarioTarefa do contrato.
type ComentarioTarefa struct {
	ID           string        `json:"id"`
	TarefaID     string        `json:"tarefaId"`
	PaiID        string        `json:"paiId,omitempty"`
	Autor        *Responsavel  `json:"autor,omitempty"`
	Texto        string        `json:"texto"`
	Mencionados  []string      `json:"mencionados"`
	AtribuidoA   *Responsavel  `json:"atribuidoA,omitempty"`
	ResolvidoEm  *time.Time    `json:"resolvidoEm,omitempty"`
	ResolvidoPor *Responsavel  `json:"resolvidoPor,omitempty"`
	EditadoEm    *time.Time    `json:"editadoEm,omitempty"`
	Reacoes      []Reacao      `json:"reacoes"`
	Anexos       []AnexoTarefa `json:"anexos"`
	Respostas    *int          `json:"respostas,omitempty"`
	CriadoEm     time.Time     `json:"criadoEm"`
}

// extrasDosComentarios são as reações, os anexos e os nomes que os comentários de uma tarefa usam.
type extrasDosComentarios struct {
	reacoes map[pgtype.UUID][]Reacao
	anexos  map[pgtype.UUID][]AnexoTarefa
	nomes   map[pgtype.UUID]string
}

// carregarExtras lê de uma vez as reações e os anexos da tarefa e os nomes de quem foi atribuído ou resolveu.
func carregarExtras(ctx context.Context, b Banco, d Donos, tenant, tarefa pgtype.UUID, ls []db.ComentariosDaTarefaRow) (extrasDosComentarios, error) {
	q := db.New(b)
	e := extrasDosComentarios{reacoes: map[pgtype.UUID][]Reacao{}, anexos: map[pgtype.UUID][]AnexoTarefa{}}
	rs, err := q.ReacoesDaTarefa(ctx, db.ReacoesDaTarefaParams{TenantID: tenant, TarefaID: tarefa})
	if err != nil {
		return e, fmt.Errorf("reações da tarefa: %w", err)
	}
	for _, r := range rs {
		e.reacoes[r.ComentarioID] = append(e.reacoes[r.ComentarioID], Reacao{Emoji: r.Emoji, UsuarioIDs: textos(r.Usuarios)})
	}
	as, err := anexosDaTarefaTodos(ctx, q, tenant, tarefa)
	if err != nil {
		return e, err
	}
	for _, a := range as {
		e.anexos[a.comentario] = append(e.anexos[a.comentario], a.AnexoTarefa)
	}
	var ids []pgtype.UUID
	for _, l := range ls {
		ids = append(ids, l.AtribuidoA, l.ResolvidoPor)
	}
	if e.nomes, err = d.Nomes(ctx, tenant, Validos(ids)); err != nil {
		return e, fmt.Errorf("nomes dos comentários: %w", err)
	}
	return e, nil
}

func (e extrasDosComentarios) pessoa(id pgtype.UUID) *Responsavel {
	if !id.Valid {
		return nil
	}
	return &Responsavel{ID: id.String(), Nome: e.nomes[id]}
}

// comentario monta o schema da linha com as reações, os anexos e os nomes já carregados.
func (e extrasDosComentarios) comentario(tarefa pgtype.UUID, l db.ComentariosDaTarefaRow) ComentarioTarefa {
	c := ComentarioTarefa{
		ID: l.ID.String(), TarefaID: tarefa.String(), PaiID: IDOuVazio(l.PaiID), Autor: responsavel(l.AutorID, l.AutorNome),
		Texto: l.Texto, Mencionados: textos(l.Mencionados), AtribuidoA: e.pessoa(l.AtribuidoA),
		ResolvidoEm: Instante(l.ResolvidoEm), ResolvidoPor: e.pessoa(l.ResolvidoPor), EditadoEm: Instante(l.EditadoEm),
		Reacoes: e.reacoes[l.ID], Anexos: e.anexos[l.ID], CriadoEm: l.CriadoEm.Time,
	}
	if c.Reacoes == nil {
		c.Reacoes = []Reacao{}
	}
	if c.Anexos == nil {
		c.Anexos = []AnexoTarefa{}
	}
	return c
}

// comentarioVisivel lê o comentário e confere que a pessoa vê a tarefa dele (espaço privado = 404).
func comentarioVisivel(ctx context.Context, b Banco, quem sessao.Identidade, id pgtype.UUID) (db.BuscarComentarioRow, error) {
	c, err := db.New(b).BuscarComentario(ctx, db.BuscarComentarioParams{TenantID: quem.TenantID, ID: id})
	if errors.Is(err, pgx.ErrNoRows) {
		return c, ErrComentarioNaoEncontrado
	}
	if err != nil {
		return c, fmt.Errorf("buscar comentário: %w", err)
	}
	if _, err := TarefaVisivel(ctx, b, quem, c.TarefaID); err != nil {
		if errors.Is(err, ErrNaoEncontrada) {
			return c, ErrComentarioNaoEncontrado
		}
		return c, err
	}
	return c, nil
}

// verComentario devolve o comentário montado (resposta do POST, do PATCH e da reação).
func verComentario(ctx context.Context, b Banco, d Donos, quem sessao.Identidade, id pgtype.UUID) (ComentarioTarefa, error) {
	c, err := comentarioVisivel(ctx, b, quem, id)
	if err != nil {
		return ComentarioTarefa{}, err
	}
	l := linhaDoComentario(c)
	e, err := carregarExtras(ctx, b, d, quem.TenantID, c.TarefaID, []db.ComentariosDaTarefaRow{l})
	if err != nil {
		return ComentarioTarefa{}, err
	}
	return e.comentario(c.TarefaID, l), nil
}

func linhaDoComentario(c db.BuscarComentarioRow) db.ComentariosDaTarefaRow {
	return db.ComentariosDaTarefaRow{ID: c.ID, PaiID: c.PaiID, AutorID: c.AutorID, AutorNome: c.AutorNome, Texto: c.Texto,
		Mencionados: c.Mencionados, AtribuidoA: c.AtribuidoA, ResolvidoEm: c.ResolvidoEm, ResolvidoPor: c.ResolvidoPor,
		EditadoEm: c.EditadoEm, CriadoEm: c.CriadoEm}
}

func textos(ids []pgtype.UUID) []string {
	s := make([]string, 0, len(ids))
	for _, id := range ids {
		s = append(s, id.String())
	}
	return s
}

// Validos tira os ids nulos.
func Validos(ids []pgtype.UUID) []pgtype.UUID {
	var v []pgtype.UUID
	for _, id := range ids {
		if id.Valid {
			v = append(v, id)
		}
	}
	return v
}

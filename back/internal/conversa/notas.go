package conversa

import (
	"context"
	"errors"
	"fmt"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/conversa/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/eventos"
)

// AvisoNotaCriada avisa as outras telas do escritório que a conversa ganhou uma nota interna.
const AvisoNotaCriada = "nota.criada.v1"

// Limite do texto da nota, igual ao do contrato (em caracteres).
const notaMaxima = 4096

// ErrNotaInvalida vira 400: texto vazio ou acima do limite.
var ErrNotaInvalida = errors.New("nota inválida")

// Nota é um recado interno da equipe na conversa; nunca vai a nenhum canal.
type Nota struct {
	ID       pgtype.UUID
	AutorID  pgtype.UUID // inválido na nota do sistema
	Origem   string      // preenchida só na nota do sistema
	Texto    string
	CriadaEm time.Time
}

// ListarNotas devolve as notas da mais antiga para a mais nova; conversa de outro tenant é ErrNaoEncontrada.
func ListarNotas(ctx context.Context, b Banco, tenantID, conversaID pgtype.UUID) ([]Nota, error) {
	q := db.New(b)
	if err := conferirConversa(ctx, q, tenantID, conversaID); err != nil {
		return nil, err
	}
	linhas, err := q.ListarNotas(ctx, db.ListarNotasParams{TenantID: tenantID, ConversaID: conversaID})
	if err != nil {
		return nil, fmt.Errorf("listar notas: %w", err)
	}
	notas := make([]Nota, len(linhas))
	for i, l := range linhas {
		notas[i] = Nota{ID: l.ID, AutorID: l.AutorID, Origem: l.Origem.String, Texto: l.Texto, CriadaEm: l.CriadaEm.Time}
	}
	return notas, nil
}

// conferirConversa devolve ErrNaoEncontrada se a conversa não é do tenant.
func conferirConversa(ctx context.Context, q *db.Queries, tenantID, conversaID pgtype.UUID) error {
	existe, err := q.ConversaExiste(ctx, db.ConversaExisteParams{TenantID: tenantID, ID: conversaID})
	if err != nil {
		return fmt.Errorf("conferir conversa: %w", err)
	}
	if !existe {
		return ErrNaoEncontrada
	}
	return nil
}

// CriarNota grava a nota e avisa na mesma transação. Texto vazio ou com mais de 4096 caracteres é ErrNotaInvalida.
func CriarNota(ctx context.Context, tx pgx.Tx, tenantID, conversaID, autorID pgtype.UUID, texto string) (Nota, error) {
	if n := utf8.RuneCountInString(texto); n == 0 || n > notaMaxima {
		return Nota{}, ErrNotaInvalida
	}
	q := db.New(tx)
	r, err := q.CriarNota(ctx, db.CriarNotaParams{TenantID: tenantID, ConversaID: conversaID, AutorID: autorID, Texto: texto})
	if errors.Is(err, pgx.ErrNoRows) {
		return Nota{}, ErrNaoEncontrada
	}
	if err != nil {
		return Nota{}, fmt.Errorf("criar nota: %w", err)
	}
	err = q.AvisarConversa(ctx, db.AvisarConversaParams{TenantID: tenantID, ConversaID: conversaID, Tipo: AvisoNotaCriada})
	if err != nil {
		return Nota{}, fmt.Errorf("avisar %s: %w", AvisoNotaCriada, err)
	}
	err = eventos.Publicar(ctx, tx, tenantID, eventos.Evento{Nome: eventoNotaCriada, Chave: r.ID.String(),
		Dados: eventos.Dados{"notaId": r.ID.String(), "conversaId": conversaID.String()}})
	if err != nil {
		return Nota{}, err
	}
	return Nota{ID: r.ID, AutorID: autorID, Texto: texto, CriadaEm: r.CriadaEm.Time}, nil
}

// CriarNotaDoSistema grava a nota que o próprio sistema escreve (ex.: os campos do formulário do lead), sem autor.
func CriarNotaDoSistema(ctx context.Context, tx pgx.Tx, tenantID, conversaID pgtype.UUID, origem, texto string) error {
	if n := utf8.RuneCountInString(texto); n == 0 || n > notaMaxima {
		return ErrNotaInvalida
	}
	q := db.New(tx)
	_, err := q.CriarNotaDoSistema(ctx, db.CriarNotaDoSistemaParams{TenantID: tenantID, ConversaID: conversaID, Origem: origem, Texto: texto})
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNaoEncontrada
	}
	if err != nil {
		return fmt.Errorf("criar nota do sistema: %w", err)
	}
	return nil
}

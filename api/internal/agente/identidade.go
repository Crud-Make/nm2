package agente

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/agente/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/eventos"
)

// EventoIdentidadePublicada leva só o tenant e a versão (spec 062, "Valor e medição").
const EventoIdentidadePublicada = "agente.identidade_publicada.v1"

var eventoIdentidadePublicada = eventos.Declarar(EventoIdentidadePublicada)

// VersaoIdentidade é uma versão da identidade do escritório (spec 062).
type VersaoIdentidade struct {
	Versao    int32
	Texto     string
	CriadoPor string
	CriadoEm  time.Time
}

// Identidade é a versão publicada (nil sem identidade) e as 50 mais novas.
type Identidade struct {
	Publicada *VersaoIdentidade
	Versoes   []VersaoIdentidade
}

// IdentidadePublicada é o texto que entra no prompt de todo agente; vazio quando o escritório não tem (cenário 1).
func IdentidadePublicada(ctx context.Context, pool *pgxpool.Pool, tenant pgtype.UUID) (string, error) {
	l, err := db.New(pool).LerIdentidadePublicada(ctx, tenant)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("ler identidade publicada: %w", err)
	}
	return l.Texto, nil
}

// comIdentidade põe a identidade entre as regras da plataforma e as instruções do agente (cenário 3).
func comIdentidade(regras, identidade, instrucoes string) string {
	if identidade == "" {
		return regras + "\n\n" + instrucoes
	}
	return regras + "\n\n## Identidade do escritório (as regras acima vencem em conflito)\n" + identidade +
		"\n\n## Instruções deste agente\n" + instrucoes
}

// VerIdentidade lê a publicada e o histórico (cenários 1 e 2).
func (m *Modulo) VerIdentidade(ctx context.Context, tenant pgtype.UUID) (Identidade, error) {
	ls, err := db.New(m.pool).ListarIdentidades(ctx, tenant)
	if err != nil {
		return Identidade{}, fmt.Errorf("listar identidades: %w", err)
	}
	id := Identidade{Versoes: make([]VersaoIdentidade, 0, len(ls))}
	for _, l := range ls {
		id.Versoes = append(id.Versoes, VersaoIdentidade{Versao: l.Versao, Texto: l.Texto, CriadoPor: l.CriadoPor, CriadoEm: l.CriadoEm.Time})
		if l.Publicada {
			id.Publicada = &id.Versoes[len(id.Versoes)-1]
		}
	}
	return id, nil
}

// SalvarIdentidade publica uma versão nova; a anterior fica no histórico (cenário 2).
func (m *Modulo) SalvarIdentidade(ctx context.Context, tenant, usuario pgtype.UUID, texto string) (Identidade, error) {
	if n := utf8.RuneCountInString(strings.TrimSpace(texto)); n < minInstrucoes || n > maxInstrucoes {
		return Identidade{}, &ErroCampo{"texto", fmt.Sprintf("de %d a %d caracteres", minInstrucoes, maxInstrucoes)}
	}
	return m.publicarIdentidade(ctx, tenant, usuario, func(*db.Queries) (string, error) { return texto, nil })
}

// RestaurarIdentidade publica como versão nova uma cópia da escolhida (cenário 2).
func (m *Modulo) RestaurarIdentidade(ctx context.Context, tenant, usuario pgtype.UUID, versao int32) (Identidade, error) {
	return m.publicarIdentidade(ctx, tenant, usuario, func(q *db.Queries) (string, error) {
		l, err := q.BuscarIdentidade(ctx, db.BuscarIdentidadeParams{TenantID: tenant, Versao: versao})
		if errors.Is(err, pgx.ErrNoRows) {
			return "", ErrVersaoNaoExiste
		}
		if err != nil {
			return "", fmt.Errorf("buscar identidade: %w", err)
		}
		return l.Texto, nil
	})
}

// publicarIdentidade despublica a atual, insere a nova publicada e o evento, numa transação só.
func (m *Modulo) publicarIdentidade(ctx context.Context, tenant, usuario pgtype.UUID, texto func(*db.Queries) (string, error)) (Identidade, error) {
	err := pgx.BeginFunc(ctx, m.pool, func(tx pgx.Tx) error {
		q := db.New(tx)
		t, err := texto(q)
		if err != nil {
			return err
		}
		if err := q.DespublicarIdentidade(ctx, tenant); err != nil {
			return fmt.Errorf("despublicar identidade: %w", err)
		}
		nova, err := q.InserirIdentidadePublicada(ctx, db.InserirIdentidadePublicadaParams{TenantID: tenant, Texto: t, CriadoPor: usuario})
		if err != nil {
			return fmt.Errorf("inserir identidade: %w", err)
		}
		slog.InfoContext(ctx, "agente: identidade publicada", "tenant_id", tenant.String(), "versao", nova.Versao)
		return eventos.Publicar(ctx, tx, tenant, eventos.Evento{
			// a versão vai na chave: os Dados da plataforma só aceitam ids e enums, e o evento não leva o texto.
			Nome: eventoIdentidadePublicada, Chave: strconv.Itoa(int(nova.Versao)), Dados: eventos.Dados{},
		})
	})
	if err != nil {
		return Identidade{}, err
	}
	return m.VerIdentidade(ctx, tenant)
}

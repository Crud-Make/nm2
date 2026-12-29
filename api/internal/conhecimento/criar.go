package conhecimento

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/conhecimento/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Criar grava material interno (e-mail, acervo); o agente de atendimento nunca o recebe.
func (s *Servico) Criar(ctx context.Context, quem sessao.Identidade, nome, tipo, texto string) (Fonte, error) {
	return s.criar(ctx, quem, nome, tipo, texto, true, false)
}

// criar grava FAQ ou texto colado em indexando e põe o job na mesma transação (spec 022, cenários 1 e 2).
func (s *Servico) criar(ctx context.Context, quem sessao.Identidade, nome, tipo, texto string, interno, restrita bool) (Fonte, error) {
	if tipo == tipoFAQ && len(dividirFAQ(texto)) == 0 {
		return Fonte{}, errFAQVazio
	}
	var f db.FontesConhecimento
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var err error
		f, err = criarFonte(ctx, tx, db.CriarFonteParams{
			TenantID: quem.TenantID, Nome: nome, Tipo: tipo, Texto: texto, HashConteudo: hashDe([]byte(texto)), CriadaPor: quem.UsuarioID, Interno: interno,
			RestritaDirecao: restrita,
		})
		if err != nil {
			return err
		}
		return s.enfileirar(ctx, tx, f.TenantID, f.ID)
	})
	if err != nil {
		return Fonte{}, err
	}
	return deFonte(f), nil
}

// criarFonte traduz o nome repetido entre as ativas (índice único) no 409.
func criarFonte(ctx context.Context, tx pgx.Tx, p db.CriarFonteParams) (db.FontesConhecimento, error) {
	f, err := db.New(tx).CriarFonte(ctx, p)
	if violouUnico(err) {
		return f, errNomeRepetido
	}
	if err != nil {
		return f, fmt.Errorf("criar fonte: %w", err)
	}
	return f, nil
}

func violouUnico(err error) bool {
	pg, ok := errors.AsType[*pgconn.PgError](err)
	return ok && pg.Code == "23505"
}

// hashDe identifica o conteúdo: igual ao da versão ativa e do mesmo modelo, o job não reindexa (cenário 8).
func hashDe(dados []byte) string {
	soma := sha256.Sum256(dados)
	return hex.EncodeToString(soma[:])
}

// deFonte converte a linha no schema do contrato.
func deFonte(f db.FontesConhecimento) Fonte {
	if f.Areas == nil {
		f.Areas = []string{}
	}
	return Fonte{
		ID: f.ID.String(), Nome: f.Nome, Tipo: f.Tipo, Estado: f.Estado, Motivo: f.Motivo, NomeArquivo: f.NomeArquivo.String,
		CriadaEm: f.CriadaEm.Time, AtualizadaEm: f.AtualizadaEm.Time, RestritaDirecao: f.RestritaDirecao, Areas: f.Areas,
	}
}

// deLida acrescenta o que vem da versão ativa.
func deLida(l db.LerFonteRow) Fonte {
	f := deFonte(db.FontesConhecimento{
		ID: l.ID, Nome: l.Nome, Tipo: l.Tipo, Estado: l.Estado, Motivo: l.Motivo, NomeArquivo: l.NomeArquivo,
		CriadaEm: l.CriadaEm, AtualizadaEm: l.AtualizadaEm, RestritaDirecao: l.RestritaDirecao, Areas: l.Areas,
	})
	f.Trechos, f.IndexadaEm = l.Trechos, momento(l.IndexadaEm)
	return f.comMarca(l.SituacaoAtual, l.Situacao, l.ValeAte)
}

func momento(t pgtype.Timestamptz) *time.Time {
	if !t.Valid {
		return nil
	}
	return &t.Time
}

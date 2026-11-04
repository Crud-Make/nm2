package ligacao

import (
	"context"
	"crypto/rand"
	"fmt"
	"math"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/ligacao/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Enviar guarda o áudio cifrado, cria a ligação em ouvindo e enfileira o job na mesma transação (itens 1 e 2).
// A mesma Idempotency-Key devolve a ligação já criada, sem job novo.
func (s *Servico) Enviar(ctx context.Context, q sessao.Identidade, contato pgtype.UUID, chave string, audio []byte) (Detalhe, error) {
	if len(audio) > AudioMaximo {
		return Detalhe{}, ErrGrande
	}
	if _, ok := tipoAudio(audio); !ok {
		return Detalhe{}, ErrInvalido
	}
	existe, err := s.q.ContatoDoTenant(ctx, db.ContatoDoTenantParams{ContatoID: contato, TenantID: q.TenantID})
	if err != nil {
		return Detalhe{}, fmt.Errorf("achar contato: %w", err)
	}
	if !existe {
		return Detalhe{}, ErrNaoEncontrado
	}
	seg, err := s.duracao(ctx, audio)
	if err != nil {
		return Detalhe{}, fmt.Errorf("%w: %w", ErrInvalido, err)
	}
	midia, err := novoID()
	if err != nil {
		return Detalhe{}, err
	}
	if err := s.gravarAudio(q.TenantID, midia, audio); err != nil {
		return Detalhe{}, err
	}
	id, err := s.criar(ctx, q, contato, midia, chave, seg)
	if err != nil {
		_ = s.raiz.Remove(caminhoAudio(q.TenantID, midia)) // a transação não confirmou
		return Detalhe{}, fmt.Errorf("criar ligação: %w", err)
	}
	return s.Ver(ctx, q.TenantID, id)
}

// criar devolve o id da ligação; se a chave já existia, apaga o arquivo repetido e não enfileira.
func (s *Servico) criar(ctx context.Context, q sessao.Identidade, contato, midia pgtype.UUID, chave string, seg float64) (pgtype.UUID, error) {
	var id pgtype.UUID
	repetida := false
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		qt := s.q.WithTx(tx)
		l, err := qt.CriarLigacao(ctx, db.CriarLigacaoParams{
			TenantID: q.TenantID, ContatoID: contato, MidiaID: midia, EnviadoPor: q.UsuarioID,
			ChaveIdempotencia: pgtype.Text{String: chave, Valid: chave != ""},
		})
		if err != nil {
			return err
		}
		if id, repetida = l.ID, l.MidiaID != midia; repetida {
			return nil
		}
		dur := pgtype.Int4{Int32: int32(min(math.Round(seg), math.MaxInt32)), Valid: true}
		if err := qt.GravarDuracao(ctx, db.GravarDuracaoParams{DuracaoSegundos: dur, ID: id, TenantID: q.TenantID}); err != nil {
			return err
		}
		if err := s.enfileirar(ctx, tx, q.TenantID, id); err != nil {
			return err
		}
		return eventos.Publicar(ctx, tx, q.TenantID, eventos.Evento{Nome: eventoEnviada, Chave: id.String(),
			Dados: eventos.Dados{"ligacaoId": id.String(), "contatoId": contato.String()}})
	})
	if err == nil && repetida {
		_ = s.raiz.Remove(caminhoAudio(q.TenantID, midia)) // a ligação da chave já tem o seu áudio
	}
	return id, err
}

// novoID gera o nome do arquivo no disco (uuid v4).
func novoID() (pgtype.UUID, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return pgtype.UUID{}, fmt.Errorf("gerar id: %w", err)
	}
	b[6], b[8] = b[6]&0x0f|0x40, b[8]&0x3f|0x80
	return pgtype.UUID{Bytes: b, Valid: true}, nil
}

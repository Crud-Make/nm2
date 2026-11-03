package recrutamento

import (
	"bytes"
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/recrutamento/internal/db"
)

// fotoMaxima é o limite do contrato (8 MB).
const fotoMaxima = 8 << 20

// tipoFoto reconhece JPEG, PNG e HEIC pelo conteúdo, nunca pelo nome.
func tipoFoto(dados []byte) (string, bool) {
	switch t := http.DetectContentType(dados); t {
	case "image/jpeg", "image/png":
		return t, true
	}
	if len(dados) >= 12 && bytes.Equal(dados[4:8], []byte("ftyp")) {
		switch string(dados[8:12]) {
		case "heic", "heix", "mif1", "msf1":
			return "image/heic", true
		}
	}
	return "", false
}

// EnviarFoto guarda a foto cifrada (tenant como dado associado), gasta o link e enfileira a análise na mesma transação.
func (s *Servico) EnviarFoto(ctx context.Context, token string, dados []byte) (Publico, error) {
	mime, ok := tipoFoto(dados)
	if !ok {
		return Publico{}, ErrInvalido
	}
	l, c, err := s.porToken(ctx, token)
	if err != nil {
		return Publico{}, err
	}
	midia, err := novoID()
	if err != nil {
		return Publico{}, err
	}
	if err := s.gravarFoto(l.TenantID, midia, dados); err != nil {
		return Publico{}, err
	}
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		if _, err := q.UsarLink(ctx, db.UsarLinkParams{TenantID: l.TenantID, TokenHash: l.TokenHash}); err != nil {
			return err
		}
		if _, err := q.GravarAssinatura(ctx, db.GravarAssinaturaParams{TenantID: l.TenantID, CandidatoID: c.ID, MidiaID: midia, Mime: mime}); err != nil {
			return err
		}
		_, err := s.fila.InsertTx(ctx, tx, AnalisarArgs{
			TenantID: l.TenantID.String(), CandidatoID: c.ID.String(), MidiaID: midia.String(),
		}, nil)
		return err
	})
	if err != nil {
		_ = s.raiz.Remove(caminhoFoto(l.TenantID, midia)) // a transação não confirmou; o arquivo fica órfão
		if errors.Is(err, pgx.ErrNoRows) {
			return Publico{}, ErrNaoEncontrado
		}
		return Publico{}, fmt.Errorf("gravar assinatura: %w", err)
	}
	return Publico{Nome: c.Nome, Vaga: c.Vaga, FotoEnviada: true}, nil
}

func caminhoFoto(tenant, midia pgtype.UUID) string {
	return path.Join(tenant.String(), "recrutamento", midia.String())
}

func (s *Servico) gravarFoto(tenant, midia pgtype.UUID, dados []byte) error {
	cifrado, err := s.cifra.Cifrar(dados, []byte(tenant.String()))
	if err != nil {
		return fmt.Errorf("cifrar foto: %w", err)
	}
	if err := s.raiz.MkdirAll(path.Join(tenant.String(), "recrutamento"), 0o700); err != nil {
		return fmt.Errorf("criar pasta: %w", err)
	}
	if err := s.raiz.WriteFile(caminhoFoto(tenant, midia), cifrado, 0o600); err != nil {
		return fmt.Errorf("gravar foto: %w", err)
	}
	return nil
}

// Foto devolve a imagem decifrada e o tipo; só o tenant dono a acha.
func (s *Servico) Foto(ctx context.Context, tenant, id pgtype.UUID) ([]byte, string, error) {
	a, err := s.q.AcharAssinatura(ctx, db.AcharAssinaturaParams{TenantID: tenant, CandidatoID: id})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, "", ErrNaoEncontrado
	}
	if err != nil {
		return nil, "", fmt.Errorf("achar assinatura: %w", err)
	}
	cifrado, err := s.raiz.ReadFile(caminhoFoto(tenant, a.MidiaID))
	if errors.Is(err, os.ErrNotExist) {
		return nil, "", ErrNaoEncontrado
	}
	if err != nil {
		return nil, "", fmt.Errorf("ler foto: %w", err)
	}
	dados, err := s.cifra.Decifrar(cifrado, []byte(tenant.String()))
	if err != nil {
		return nil, "", fmt.Errorf("decifrar foto: %w", err)
	}
	return dados, a.Mime, nil
}

// novoID gera o id do arquivo no disco (uuid v4).
func novoID() (pgtype.UUID, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return pgtype.UUID{}, fmt.Errorf("gerar id: %w", err)
	}
	b[6], b[8] = b[6]&0x0f|0x40, b[8]&0x3f|0x80
	return pgtype.UUID{Bytes: b, Valid: true}, nil
}

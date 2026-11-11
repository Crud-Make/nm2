package conhecimento

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/conhecimento/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// Enviar confere o tipo pelos bytes, grava a fonte e o arquivo e põe o job; o texto é extraído no job (cenários 2 a 6).
func (s *Servico) Enviar(ctx context.Context, quem sessao.Identidade, nome, nomeArquivo string, dados []byte) (Fonte, error) {
	if _, err := tipoDoArquivo(dados); err != nil {
		return Fonte{}, err
	}
	var f db.FontesConhecimento
	gravou := false
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var err error
		f, err = criarFonte(ctx, tx, db.CriarFonteParams{
			TenantID: quem.TenantID, Nome: nome, Tipo: tipoDocumento, HashConteudo: hashDe(dados),
			NomeArquivo: pgtype.Text{String: nomeArquivo, Valid: true}, CriadaPor: quem.UsuarioID,
		})
		if err != nil {
			return err
		}
		// O arquivo é gravado antes do commit, para o job nunca achar a fonte sem ele.
		if err := s.arquivos.gravar(quem.TenantID.String(), f.ID.String(), dados); err != nil {
			return err
		}
		gravou = true
		return s.enfileirar(ctx, tx, f.TenantID, f.ID)
	})
	if err != nil && gravou {
		s.arquivos.apagar(quem.TenantID.String(), f.ID.String())
	}
	if err != nil {
		return Fonte{}, err
	}
	return deFonte(f), nil
}

package conhecimento

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/conhecimento/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Enviar grava material interno (Drive, anexo do Caco, e-mail): o agente de atendimento nunca o recebe.
// Confere o tipo pelos bytes, grava a fonte e o arquivo e põe o job; o texto é extraído no job (cenários 2 a 6).
func (s *Servico) Enviar(ctx context.Context, quem sessao.Identidade, nome, nomeArquivo string, dados []byte) (Fonte, error) {
	return s.enviar(ctx, quem, nome, nomeArquivo, dados, pgtype.UUID{}, pgtype.UUID{}, true, false)
}

// EnviarDoCliente guarda o documento como fonte ligada à pasta (e ao processo) do cliente (spec 077); o Caco filtra por ela.
// Tipo de arquivo não legível ou nome já usado não é erro: o documento já está na pasta, só não entra na memória.
func (s *Servico) EnviarDoCliente(ctx context.Context, quem sessao.Identidade, cliente, processo pgtype.UUID, nome string, dados []byte) error {
	_, err := s.enviar(ctx, quem, nome, nome, dados, cliente, processo, true, false)
	if errors.Is(err, errNomeRepetido) || errors.As(err, new(*recusaArquivo)) {
		return nil
	}
	return err
}

// enviar grava a fonte nova; nome repetido vira nova versão da fonte (ou nome com sufixo), nunca pedido de renomear.
func (s *Servico) enviar(ctx context.Context, quem sessao.Identidade, nome, nomeArquivo string, dados []byte, cliente, processo pgtype.UUID, interno, restrita bool) (Fonte, error) {
	if _, err := tipoDoArquivo(dados); err != nil {
		return Fonte{}, err
	}
	f, err := s.enviarNova(ctx, quem, nome, nomeArquivo, dados, cliente, processo, interno, restrita)
	if !errors.Is(err, errNomeRepetido) {
		return f, err
	}
	return s.versionar(ctx, quem, nome, nomeArquivo, dados, cliente, processo, interno, restrita)
}

func (s *Servico) enviarNova(ctx context.Context, quem sessao.Identidade, nome, nomeArquivo string, dados []byte, cliente, processo pgtype.UUID, interno, restrita bool) (Fonte, error) {
	var f db.FontesConhecimento
	gravou := false
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var err error
		f, err = criarFonte(ctx, tx, db.CriarFonteParams{
			TenantID: quem.TenantID, Nome: nome, Tipo: tipoDocumento, HashConteudo: hashDe(dados),
			NomeArquivo: pgtype.Text{String: nomeArquivo, Valid: true}, CriadaPor: quem.UsuarioID, ClienteID: cliente, ProcessoID: processo, Interno: interno, RestritaDirecao: restrita,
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

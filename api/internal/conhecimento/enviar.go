package conhecimento

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/conhecimento/internal/db"
	"github.com/Crud-Make/nm2/api/internal/midia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Enviar grava material interno (Drive, anexo do Caco, e-mail): o agente de atendimento nunca o recebe.
// Confere o tipo pelos bytes, grava a fonte e o arquivo e põe o job; o texto é extraído no job (cenários 2 a 6).
func (s *Servico) Enviar(ctx context.Context, quem sessao.Identidade, nome, nomeArquivo string, dados []byte) (Fonte, error) {
	return s.EnviarConteudo(ctx, quem, nome, nomeArquivo, bytes.NewReader(dados))
}

// EnviarConteudo é o Enviar que lê aos pedaços, sem o arquivo inteiro na memória (o anexo da conversa com o Caco).
func (s *Servico) EnviarConteudo(ctx context.Context, quem sessao.Identidade, nome, nomeArquivo string, conteudo io.Reader) (Fonte, error) {
	return s.receberEEnviar(ctx, quem, nome, nomeArquivo, conteudo, pgtype.UUID{}, pgtype.UUID{}, nil)
}

// receberEEnviar põe o conteúdo no disco e cria a fonte interna; o que não virou fonte some.
func (s *Servico) receberEEnviar(ctx context.Context, quem sessao.Identidade, nome, nomeArquivo string, conteudo io.Reader, cliente, processo pgtype.UUID, herda *pgtype.UUID) (Fonte, error) {
	dados, err := s.arquivos.receber(quem.TenantID.String(), conteudo)
	if err != nil {
		return Fonte{}, err
	}
	defer dados.Fechar()
	return s.enviar(ctx, quem, nome, nomeArquivo, dados, cliente, processo, true, false, herda)
}

// EnviarVersao é o Enviar da versão nova de um documento já arquivado (Drive): nasce com a restrita_direcao e as áreas
// da fonte anterior, na mesma transação. anterior nula: herda da última fonte com o mesmo nome, se houver.
func (s *Servico) EnviarVersao(ctx context.Context, quem sessao.Identidade, anterior pgtype.UUID, nome, nomeArquivo string, dados []byte) (Fonte, error) {
	return s.receberEEnviar(ctx, quem, nome, nomeArquivo, bytes.NewReader(dados), pgtype.UUID{}, pgtype.UUID{}, &anterior)
}

// EnviarDoCliente guarda o documento como fonte ligada à pasta (e ao processo) do cliente (spec 077); o Caco filtra por ela.
// Tipo de arquivo não legível ou nome já usado não é erro: o documento já está na pasta, só não entra na memória.
func (s *Servico) EnviarDoCliente(ctx context.Context, quem sessao.Identidade, cliente, processo pgtype.UUID, nome string, dados []byte) error {
	_, err := s.receberEEnviar(ctx, quem, nome, nome, bytes.NewReader(dados), cliente, processo, nil)
	if errors.Is(err, errNomeRepetido) || errors.As(err, new(*recusaArquivo)) {
		return nil
	}
	return err
}

// enviar grava a fonte nova; nome repetido vira nova versão da fonte (ou nome com sufixo), nunca pedido de renomear.
// herda (nil: não herda) é a fonte anterior do EnviarVersao. Quem chama fecha o arquivo recebido.
func (s *Servico) enviar(ctx context.Context, quem sessao.Identidade, nome, nomeArquivo string, dados *midia.Parcial, cliente, processo pgtype.UUID, interno, restrita bool, herda *pgtype.UUID) (Fonte, error) {
	if err := conferirVazio(dados.Conteudo()); err != nil {
		return Fonte{}, err
	}
	f, err := s.enviarNova(ctx, quem, nome, nomeArquivo, dados, cliente, processo, interno, restrita, herda)
	if !errors.Is(err, errNomeRepetido) {
		return f, err
	}
	return s.versionar(ctx, quem, nome, nomeArquivo, dados, cliente, processo, interno, restrita, herda)
}

func (s *Servico) enviarNova(ctx context.Context, quem sessao.Identidade, nome, nomeArquivo string, dados *midia.Parcial, cliente, processo pgtype.UUID, interno, restrita bool, herda *pgtype.UUID) (Fonte, error) {
	var f db.FontesConhecimento
	gravou := false
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var err error
		f, err = criarFonte(ctx, tx, db.CriarFonteParams{
			TenantID: quem.TenantID, Nome: nome, Tipo: tipoDocumento, HashConteudo: dados.Soma,
			NomeArquivo: pgtype.Text{String: nomeArquivo, Valid: true}, CriadaPor: quem.UsuarioID, ClienteID: cliente, ProcessoID: processo, Interno: interno, RestritaDirecao: restrita,
		})
		if err != nil {
			return err
		}
		if herda != nil {
			if err := herdarMarcas(ctx, tx, &f, *herda); err != nil {
				return err
			}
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

// herdarMarcas copia para a fonte recém-criada a restrita_direcao, as áreas e a situação da anterior (nula: a última de mesmo nome).
func herdarMarcas(ctx context.Context, tx pgx.Tx, f *db.FontesConhecimento, anterior pgtype.UUID) error {
	err := tx.QueryRow(ctx, `UPDATE fontes_conhecimento n SET restrita_direcao = a.restrita_direcao, areas = a.areas,
			situacao = a.situacao, vale_ate = a.vale_ate, situacao_por = a.situacao_por, situacao_em = a.situacao_em
		FROM (SELECT restrita_direcao, areas, situacao, vale_ate, situacao_por, situacao_em FROM fontes_conhecimento
			WHERE tenant_id = $1 AND id <> $2 AND (id = $3 OR $3::uuid IS NULL AND lower(nome) = lower($4))
			ORDER BY atualizada_em DESC LIMIT 1) a
		WHERE n.tenant_id = $1 AND n.id = $2 RETURNING n.restrita_direcao, n.areas`,
		f.TenantID, f.ID, anterior, f.Nome).Scan(&f.RestritaDirecao, &f.Areas)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) { // sem linha: primeira versão, nada a herdar
		return fmt.Errorf("herdar marcas da fonte anterior: %w", err)
	}
	return nil
}

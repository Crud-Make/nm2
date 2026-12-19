package conhecimento

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strconv"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// versionar (restrita só aperta: a versão nova nunca solta a marca da direção) trata o nome já usado por uma fonte ativa: mesmo conteúdo reaproveita a fonte; conteúdo diferente num
// documento da mesma pasta vira nova versão (o job abre a versão em versoes_conhecimento e troca a ativa); senão
// (FAQ, texto colado ou documento de outra pasta) grava com " (2)", " (3)"...
func (s *Servico) versionar(ctx context.Context, quem sessao.Identidade, nome, nomeArquivo string, dados []byte, cliente, processo pgtype.UUID, interno, restrita bool) (Fonte, error) {
	hash := hashDe(dados)
	var f Fonte
	cabe := false
	gravou := false
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var id pgtype.UUID
		var atual string
		err := tx.QueryRow(ctx, `SELECT id, hash_conteudo, nome_arquivo IS NOT NULL AND cliente_id IS NOT DISTINCT FROM $3
			FROM fontes_conhecimento WHERE tenant_id = $1 AND lower(nome) = lower($2) AND estado <> 'arquivada' AND interno = $4 FOR UPDATE`,
			quem.TenantID, nome, cliente, interno).Scan(&id, &atual, &cabe)
		if errors.Is(err, pgx.ErrNoRows) {
			return errNomeRepetido // arquivada no meio: o chamador tenta de novo pelo sufixo
		}
		if err != nil {
			return fmt.Errorf("ler fonte de mesmo nome: %w", err)
		}
		if atual == hash {
			lida, err := lerFonte(ctx, tx, quem.TenantID, id)
			f, cabe = deLida(lida), true
			return err
		}
		if !cabe {
			return nil
		}
		if _, err := tx.Exec(ctx, `UPDATE fontes_conhecimento SET hash_conteudo = $3, nome_arquivo = $4, estado = 'indexando',
			motivo = '', restrita_direcao = restrita_direcao OR $5, atualizada_em = now() WHERE tenant_id = $1 AND id = $2`, quem.TenantID, id, hash, nomeArquivo, restrita); err != nil {
			return fmt.Errorf("abrir nova versao da fonte: %w", err)
		}
		// Gravado antes do commit, como no envio: o job nunca lê o arquivo antigo com o hash novo.
		if err := s.arquivos.gravar(quem.TenantID.String(), id.String(), dados); err != nil {
			return err
		}
		gravou = true
		if err := s.enfileirar(ctx, tx, quem.TenantID, id); err != nil {
			return err
		}
		lida, err := lerFonte(ctx, tx, quem.TenantID, id)
		f = deLida(lida)
		return err
	})
	if err != nil && gravou {
		slog.WarnContext(ctx, "conhecimento: nova versao nao gravada, arquivo trocado", "tenant_id", quem.TenantID.String(), "erro", err)
	}
	if err != nil && !errors.Is(err, errNomeRepetido) {
		return Fonte{}, err
	}
	if cabe && err == nil {
		return f, nil
	}
	for n := 2; n <= 50; n++ {
		f, err := s.enviarNova(ctx, quem, comSufixo(nome, n), nomeArquivo, dados, cliente, processo, interno, restrita)
		if !errors.Is(err, errNomeRepetido) {
			return f, err
		}
	}
	return Fonte{}, errNomeRepetido
}

// comSufixo põe " (n)" cortando o nome para caber nos 120 caracteres da coluna.
func comSufixo(nome string, n int) string {
	suf := " (" + strconv.Itoa(n) + ")"
	r := []rune(nome)
	if max := 120 - len([]rune(suf)); len(r) > max {
		r = r[:max]
	}
	return string(r) + suf
}

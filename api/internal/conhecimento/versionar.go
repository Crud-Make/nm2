package conhecimento

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strconv"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/midia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// versionar (restrita só aperta: a versão nova nunca solta a marca da direção) trata o nome já usado por uma fonte ativa: mesmo conteúdo reaproveita a fonte; conteúdo diferente num
// documento da mesma pasta vira nova versão (o job abre a versão em versoes_conhecimento e troca a ativa); senão
// (FAQ, texto colado, documento de outra pasta ou com marcas de acesso diferentes das da fonte herdada) grava com " (2)", " (3)"...
func (s *Servico) versionar(ctx context.Context, quem sessao.Identidade, nome, nomeArquivo string, dados *midia.Parcial, cliente, processo pgtype.UUID, interno, restrita bool, herda *pgtype.UUID) (Fonte, error) {
	hash := dados.Soma
	var f Fonte
	cabe := false
	gravou := false
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var id pgtype.UUID
		var atual string
		var mesmasMarcas bool // sem isto a versão nova entraria numa fonte homônima mais aberta que a anterior
		err := tx.QueryRow(ctx, `SELECT f.id, f.hash_conteudo, f.nome_arquivo IS NOT NULL AND f.cliente_id IS NOT DISTINCT FROM $3,
			NOT EXISTS (SELECT 1 FROM fontes_conhecimento a WHERE a.tenant_id = $1 AND a.id = $5
				AND (a.restrita_direcao <> f.restrita_direcao OR a.areas <> f.areas
					OR a.situacao IS DISTINCT FROM f.situacao OR a.vale_ate IS DISTINCT FROM f.vale_ate))
			FROM fontes_conhecimento f WHERE f.tenant_id = $1 AND lower(f.nome) = lower($2) AND f.estado <> 'arquivada' AND f.interno = $4 FOR UPDATE`,
			quem.TenantID, nome, cliente, interno, herda).Scan(&id, &atual, &cabe, &mesmasMarcas)
		if errors.Is(err, pgx.ErrNoRows) {
			return errNomeRepetido // arquivada no meio: o chamador tenta de novo pelo sufixo
		}
		if err != nil {
			return fmt.Errorf("ler fonte de mesmo nome: %w", err)
		}
		if herda != nil && !herda.Valid {
			herda = &id // o nome com sufixo não acharia a anterior pelo nome
		}
		cabe = cabe && mesmasMarcas
		if atual == hash && mesmasMarcas {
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
		f, err := s.enviarNova(ctx, quem, ComSufixo(nome, n), nomeArquivo, dados, cliente, processo, interno, restrita, herda)
		if !errors.Is(err, errNomeRepetido) {
			return f, err
		}
	}
	return Fonte{}, errNomeRepetido
}

// ComSufixo põe " (n)" cortando o nome para caber nos 120 caracteres da coluna.
func ComSufixo(nome string, n int) string {
	suf := " (" + strconv.Itoa(n) + ")"
	r := []rune(nome)
	if max := 120 - len([]rune(suf)); len(r) > max {
		r = r[:max]
	}
	return string(r) + suf
}

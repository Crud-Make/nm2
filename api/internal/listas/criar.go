package listas

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
)

var (
	semAcento = strings.NewReplacer("á", "a", "à", "a", "â", "a", "ã", "a", "é", "e", "ê", "e", "í", "i",
		"ó", "o", "ô", "o", "õ", "o", "ú", "u", "ü", "u", "ç", "c")
	naoChave = regexp.MustCompile(`[^a-z0-9]+`)
)

// chaveDe deriva a chave do rótulo: minúscula, sem acento, só letras, números e "_" (como o NM ONE).
func chaveDe(rotulo string) string {
	c := strings.Trim(naoChave.ReplaceAllString(semAcento.Replace(strings.ToLower(rotulo)), "_"), "_")
	if len(c) > 60 {
		c = strings.TrimRight(c[:60], "_")
	}
	return c
}

// Criar acrescenta uma opção própria do tenant no fim da lista, já ligada.
func Criar(ctx context.Context, b Banco, tenant pgtype.UUID, tipo, rotulo string) (Opcao, error) {
	rotulo = strings.TrimSpace(rotulo)
	chave := chaveDe(rotulo)
	if _, ok := padroes[tipo]; !ok {
		return Opcao{}, ErrNaoEncontrado
	}
	if !rotuloValido(rotulo) || chave == "" {
		return Opcao{}, ErrInvalido
	}
	if _, err := Listar(ctx, b, tenant, tipo); err != nil { // garante as padrão antes, para a ordem e a chave
		return Opcao{}, err
	}
	o, err := ler(b.QueryRow(ctx, `INSERT INTO listas_opcoes (tenant_id, tipo, chave, rotulo, ordem, propria)
		VALUES ($1, $2, $3, $4, (SELECT coalesce(max(ordem), 0) + 1 FROM listas_opcoes WHERE tenant_id = $1 AND tipo = $2), true)
		RETURNING `+colunas, tenant, tipo, chave, rotulo))
	var pg *pgconn.PgError
	if errors.As(err, &pg) && pg.Code == "23505" {
		return o, ErrDuplicada
	}
	if err != nil {
		return o, fmt.Errorf("criar opção: %w", err)
	}
	return o, nil
}

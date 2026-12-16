package conhecimento

import (
	"context"
	"fmt"
	"regexp"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

// senhaAnotada acha "senha: valor" (e password, pwd, login/senha, "senha do PJe = valor"): só o valor depois do ":" ou
// "=" vira [protegida], até o espaço ou o fim da linha. Sem ":"/"=" não mexe, para "senha incorreta" ficar intacta.
var senhaAnotada = regexp.MustCompile(`(?i)(\b(?:senha|password|passwd|pwd)\b[^\n:=]{0,30}?[ \t]*[:=][ \t]*)[^\s]+`)

const protegida = "[protegida]"

// mascararSenhas troca o valor de cada senha anotada no texto por [protegida]; é idempotente.
func mascararSenhas(texto string) string {
	return senhaAnotada.ReplaceAllString(texto, "${1}"+protegida)
}

// MascararSenhasExistentes aplica a máscara nos trechos já gravados de todos os escritórios e refaz o embedding só dos
// que mudaram, um por vez (VPS de 2 GB). Devolve quantos mudaram. Uso único pelo comando nm mascarar-senhas.
func (s *Servico) MascararSenhasExistentes(ctx context.Context) (int, error) {
	rows, err := s.pool.Query(ctx, `SELECT id, conteudo FROM trechos_conhecimento WHERE conteudo ~* '(senha|password|passwd|pwd)[^\n:=]{0,30}[:=]'`)
	if err != nil {
		return 0, fmt.Errorf("listar trechos com senha: %w", err)
	}
	type trecho struct {
		id       pgtype.UUID
		conteudo string
	}
	lista, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (trecho, error) {
		var t trecho
		return t, r.Scan(&t.id, &t.conteudo)
	})
	if err != nil {
		return 0, fmt.Errorf("listar trechos com senha: %w", err)
	}
	mudaram := 0
	for _, t := range lista {
		novo := mascararSenhas(t.conteudo)
		if novo == t.conteudo {
			continue
		}
		cctx, cancelar := context.WithTimeout(ctx, time.Minute)
		r, err := s.embedder.Embedar(cctx, []string{novo})
		cancelar()
		if err != nil {
			return mudaram, fmt.Errorf("embedar trecho %s: %w", t.id.String(), traduzir(err))
		}
		if _, err := s.pool.Exec(ctx, `UPDATE trechos_conhecimento SET conteudo = $2, embedding = $3::vector WHERE id = $1`,
			t.id, novo, vetorTexto(r.Vetores[0])); err != nil {
			return mudaram, fmt.Errorf("gravar trecho %s: %w", t.id.String(), err)
		}
		mudaram++
	}
	return mudaram, nil
}

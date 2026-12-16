package main

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/conhecimento"
	"github.com/Crud-Make/nm2/api/internal/plataforma/microsoft"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// corpoMaximoDoEmail corta o e-mail gigante (newsletter, cadeia longa) antes de indexar.
const corpoMaximoDoEmail = 100_000

// memoriaDoEmail guarda cada e-mail novo do Gmail como material da base de conhecimento: o acervo do chat interno
// passa a responder por ele. Não é ligado a nenhum agente de atendimento, então o cliente nunca recebe trecho de
// e-mail. O nome leva o id do Gmail: a leitura repetida bate no nome único e não duplica.
func memoriaDoEmail(pool *pgxpool.Pool, base *conhecimento.Servico) func(context.Context, pgtype.UUID, microsoft.Email) {
	sp, err := time.LoadLocation("America/Sao_Paulo")
	if err != nil {
		sp = time.FixedZone("-03", -3*60*60)
	}
	return func(ctx context.Context, tenant pgtype.UUID, e microsoft.Email) {
		if !daCaixaDeEntrada(e.Rotulos) || strings.TrimSpace(e.Texto) == "" && strings.TrimSpace(e.Assunto) == "" {
			return
		}
		// a fonte precisa de um autor (criada_por): o admin mais antigo do escritório
		var admin pgtype.UUID
		if err := pool.QueryRow(ctx, `SELECT id FROM usuarios WHERE tenant_id = $1 AND papel = 'admin' AND ativo
			ORDER BY criado_em LIMIT 1`, tenant).Scan(&admin); err != nil {
			slog.WarnContext(ctx, "memoria do e-mail: sem admin para assinar a fonte", "tenant_id", tenant.String(), "erro", err)
			return
		}
		quando := e.RecebidoEm.In(sp).Format("02/01/2006 15:04")
		nome := cortar(fmt.Sprintf("E-mail %s · %s", quando, cortar(e.Assunto, 60)), 100) + " · " + cortar(strings.TrimPrefix(e.ID, "gmail:"), 16)
		texto := cortar(fmt.Sprintf("E-mail recebido em %s\nDe: %s\nAssunto: %s\n\n%s", quando, e.Remetente, e.Assunto, e.Texto), corpoMaximoDoEmail)
		f, err := base.Criar(ctx, sessao.Identidade{TenantID: tenant, UsuarioID: admin}, nome, "documento", texto)
		if _, repetido := conhecimento.MotivoDaRecusa(err); err != nil && !repetido {
			slog.WarnContext(ctx, "memoria do e-mail: não guardou", "tenant_id", tenant.String(), "erro", err)
		}
		if err != nil {
			return
		}
		// liga a fonte à pasta do cliente quando o remetente é o e-mail cadastrado de uma pasta ativa
		if _, err := pool.Exec(ctx, `UPDATE fontes_conhecimento SET cliente_id = (SELECT c.id FROM clientes c
			WHERE c.tenant_id = $1 AND c.arquivado_em IS NULL AND lower(c.email) = $2 LIMIT 1)
			WHERE tenant_id = $1 AND id = $3::uuid`, tenant, strings.ToLower(e.Remetente), f.ID); err != nil {
			slog.WarnContext(ctx, "memoria do e-mail: não ligou à pasta", "tenant_id", tenant.String(), "erro", err)
		}
	}
}

// daCaixaDeEntrada barra spam, promoções e social; sem rótulo (Outlook) guarda.
func daCaixaDeEntrada(rotulos []string) bool {
	if len(rotulos) == 0 {
		return true
	}
	entrada := false
	for _, r := range rotulos {
		switch r {
		case "SPAM", "TRASH", "CATEGORY_PROMOTIONS", "CATEGORY_SOCIAL":
			return false
		case "INBOX":
			entrada = true
		}
	}
	return entrada
}

// cortar limita o texto a n caracteres.
func cortar(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:n])
	}
	return s
}
